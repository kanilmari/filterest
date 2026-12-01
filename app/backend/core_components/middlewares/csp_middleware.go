// csp_middleware.go
// Middleware that sets Content Security Policy headers on all HTTP responses.
// Bridges the CSP configuration and the response writer with per-request nonce generation.
// Exists to restrict script, style, and resource origins to prevent XSS attacks.
package middlewares

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
)

// ---------- 0) Context-avain ja apufunktio noncea varten -----------------------

type contextKey string

const cspNonceKey contextKey = "csp_nonce"

// GetCSPNonce palauttaa pyynnön CSP-nonce-arvon templateja varten.
func GetCSPNonce(r *http.Request) string {
	if val, ok := r.Context().Value(cspNonceKey).(string); ok {
		return val
	}
	return ""
}

// newCSPNonce returns a fresh 128-bit nonce for one response. crypto/rand.Read never
// returns an error (Go 1.24): a system without randomness stops the program instead, so
// no response is ever sent without its policy.
func newCSPNonce() string {
	randomByteSlice := make([]byte, 16)
	_, _ = rand.Read(randomByteSlice)
	return base64.StdEncoding.EncodeToString(randomByteSlice)
}

// ---------- 1) Varsinainen middleware -----------------------------------------

func WithCSP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		/* 1) Luo 128-bittinen (16 tavua) nonce ja base64-enkoodaa se ---------- */
		nonceString := newCSPNonce()

		/* 2) Rakenna CSP-header – kaikki yhdessä rivissä ---------------------- */
		cspHeaderValue := fmt.Sprintf(
			"default-src 'self'; "+
				"object-src 'none'; "+
				"script-src 'self' 'nonce-%[1]s'; "+
				"style-src 'self' 'nonce-%[1]s'; "+
				"connect-src 'self'; "+
				// The authenticated web-image picker previews bytes fetched through
				// Filterest's same-origin proxy as an in-memory object URL. Keep
				// remote image hosts blocked while allowing that local blob only.
				"img-src 'self' blob:; "+
				// Home's settings preview a chosen background video the same way
				// before it is uploaded; remote media hosts stay blocked.
				"media-src 'self' blob:; "+
				"font-src    'self'; "+
				"frame-src   'self' https://maps.google.com https://www.google.com https://embed.here.com/; "+
				"base-uri    'self'; "+
				"form-action 'self'; "+
				"frame-ancestors 'self';",
			nonceString,
		)

		w.Header().Set("Content-Security-Policy", cspHeaderValue)

		/* 3) Välitä nonce eteenpäin, jotta templaten skriptit/tyylit voivat käyttää sitä */
		rWithNonce := r.WithContext(context.WithValue(r.Context(), cspNonceKey, nonceString))

		next.ServeHTTP(w, rWithNonce)
	})
}
