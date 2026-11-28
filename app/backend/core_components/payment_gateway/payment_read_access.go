// payment_read_access.go
// Issues and reads local payment receipts for account holders and guest checkout.
// Both public URL forms use the same decision and never refresh provider state.
package payment_gateway

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/httpresponse"
	e_sessions "easelect/backend/core_components/sessions"

	"github.com/google/uuid"
)

var errInvalidPaymentAccess = errors.New("invalid payment read access")

// The same route also serves guest receipts. An account read must validate
// both browser bindings and the live account/sign-in state before using its ID.
func paymentAccountID(r *http.Request) (int, error) {
	if _, err := r.Cookie(e_sessions.SessionName); err != nil {
		return 0, nil
	}
	if e_sessions.GetStore() == nil {
		return 0, errors.New("session store unavailable")
	}
	session, err := e_sessions.Load(r)
	if err != nil || !e_sessions.SessionRequiresBrowserBinding(session) || !e_sessions.RequestCarriesSessionBinding(r, session) {
		return 0, nil
	}
	userID := session.Values["user_id"].(int)
	valid, err := backend.AuthenticatedSessionMatches(r.Context(), backend.DbConfidential, session, userID)
	if !valid || err != nil {
		return 0, err
	}
	return userID, nil
}

// GetPaymentStatusHandler handles GET /api/payments/{token} and its /status alias.
func GetPaymentStatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	path, ok := strings.CutPrefix(strings.TrimSuffix(r.URL.Path, "/"), "/api/payments/")
	token := strings.TrimSuffix(path, "/status")
	if !ok || len(token) != 36 || uuid.Validate(token) != nil {
		httpresponse.RespondWithError(w, http.StatusNotFound, "Payment not found")
		return
	}
	userID, err := paymentAccountID(r)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusServiceUnavailable, "authentication state unavailable")
		return
	}
	var status PaymentStatusResponse
	var paidAt *time.Time
	var guest bool
	err = backend.Db.QueryRowContext(r.Context(), `
		SELECT id, payment_token, status, amount_cents, currency, paid_at,
		       COALESCE(revolut_order_id, ''), created_at, owner_user_id IS NULL
		FROM public.payments
		WHERE payment_token = $1 AND (
			($2::bigint > 1 AND owner_user_id = $2)
			OR (owner_user_id IS NULL AND guest_receipt_expires_at > CURRENT_TIMESTAMP)
		)
	`, token, userID).Scan(&status.PaymentID, &status.PaymentToken, &status.Status,
		&status.AmountCents, &status.Currency, &paidAt, &status.RevolutOrderID, &status.CreatedAt, &guest)
	if errors.Is(err, sql.ErrNoRows) {
		httpresponse.RespondWithError(w, http.StatusNotFound, "Payment not found")
		return
	}
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusServiceUnavailable, "payment status unavailable")
		return
	}
	if guest {
		httpresponse.RespondWithJSON(w, http.StatusOK, struct {
			Status      string `json:"status"`
			AmountCents int    `json:"amount_cents"`
			Currency    string `json:"currency"`
		}{status.Status, status.AmountCents, status.Currency})
		return
	}
	if paidAt != nil {
		formatted := paidAt.Format(time.RFC3339)
		status.PaidAt = &formatted
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, status)
}
