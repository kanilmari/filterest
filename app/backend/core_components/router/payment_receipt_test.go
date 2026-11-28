// payment_receipt_test.go
// Exercises the payment status route with bound account sessions, guest receipts
// and historical records in a disposable local PostgreSQL cluster.
package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"easelect/backend/core_components/payment_gateway"
	e_sessions "easelect/backend/core_components/sessions"
	"easelect/backend/pipeline"
)

func TestPaymentReceiptAccessPostgres(t *testing.T) {
	_, routes := matrixRegistration(t)
	f := newMatrixFixture(t, routes)
	matrixExec(t, f.db, `CREATE TABLE payments (
		id serial PRIMARY KEY, payment_token uuid UNIQUE, status text, amount_cents int,
		currency text, paid_at timestamptz, revolut_order_id text, created_at timestamptz, metadata jsonb
	)`)
	const account = "00000000-0000-4000-8000-000000000001"
	const guest = "00000000-0000-4000-8000-000000000002"
	const expired = "00000000-0000-4000-8000-000000000003"
	const legacy = "00000000-0000-4000-8000-000000000004"
	matrixExec(t, f.db, `INSERT INTO payments(payment_token,status,amount_cents,currency,created_at,metadata)
		VALUES($1,'completed',1250,'EUR',now(),'{"owner_user_id":"42","guest_receipt":"true"}')`, legacy)
	matrixExec(t, f.db, `CREATE TABLE IF NOT EXISTS system_data_repair_records(migration text, action text, detail jsonb)`)
	migration, err := os.ReadFile("../../../server_tools/migrations/20261129001005_add_payment_receipt_access.sql")
	if err != nil {
		t.Fatal(err)
	}
	matrixExec(t, f.db, string(migration))
	matrixExec(t, f.db, string(migration))
	matrixExec(t, f.db, `INSERT INTO payments(payment_token,status,amount_cents,currency,revolut_order_id,created_at,owner_user_id,guest_receipt_expires_at) VALUES
		($1,'completed',1250,'EUR','synthetic-provider-reference',now()-interval '2 days',42,NULL),
		($2,'completed',1250,'EUR','private-provider-reference',now(),NULL,now()+interval '1 hour'),
		($3,'completed',1250,'EUR','private-provider-reference',now()-interval '2 days',NULL,now()-interval '1 hour')`, account, guest, expired)
	const name = "payment_gateway.GetPaymentStatusHandler"
	handler := pipeline.BuildHandler(payment_gateway.GetPaymentStatusHandler, pipeline.RouteContext{URLPattern: "/api/payments/", HandlerName: name, DB: f.db}, pipeline.GetProfile(name))
	for _, tc := range []struct {
		name, persona, token, suffix string
		code                         int
		minimal                      bool
	}{
		{"owner", "user", account, "/status", 200, false},
		{"owner alias", "user", account, "", 200, false},
		{"another signed-in user", "admin", account, "/status", 404, false},
		{"signed-out", "anon", account, "/status", 404, false},
		{"public browsing", "guest", account, "", 404, false},
		{"issued guest receipt", "anon", guest, "/status", 200, true},
		{"signed in with guest receipt", "admin", guest, "", 200, true},
		{"expired guest", "anon", expired, "/status", 404, false},
		{"unattributed legacy", "user", legacy, "/status", 404, false},
		{"legacy guest metadata", "anon", legacy, "/status", 404, false},
		{"receipt from invalid path", "user", account, "/unrelated/status", 404, false},
		{"owner session without browser bindings", "user", account, "/status", 404, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.setPersona(t, tc.persona)
			req := f.request(t, matrixExpectation{Path: "/api/payments/" + tc.token + tc.suffix}, tc.persona, "nogrant", http.MethodGet, false)
			if tc.name == "owner session without browser bindings" {
				identity, err := req.Cookie(e_sessions.SessionName)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Del("Cookie")
				req.AddCookie(identity)
			}
			rec := httptest.NewRecorder()
			handler(rec, req)
			if rec.Code != tc.code {
				t.Fatalf("HTTP %d, want %d: %s", rec.Code, tc.code, rec.Body.String())
			}
			if rec.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatalf("unprotected cache header %v", rec.Header())
			}
			if tc.code != http.StatusOK {
				return
			}
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got["status"] != "completed" || got["amount_cents"] != float64(1250) || got["currency"] != "EUR" {
				t.Fatalf("wrong receipt: %v", got)
			}
			if tc.minimal && len(got) != 3 {
				t.Fatalf("unexpected guest receipt data: %v", got)
			}
			if !tc.minimal && (got["payment_token"] != account || got["revolut_order_id"] != "synthetic-provider-reference") {
				t.Fatalf("owner lost payment detail: %v", got)
			}
		})
	}
}
