// browsing_unix_proxy_test.go
// Keeps the private reader's Unix proxy boundary distinct from caller headers.
// Reuses normal validated forwarding precedence only on its fixed local socket.
// Ordinary network requests cannot opt into this trust with an address/header.
package firewall

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"easelect/backend/core_components/browsing_mode"
)

func TestBrowsingUnixProxyTrustUsesLocalListener(t *testing.T) {
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format("2006-01-02T15:04:05Z"))
	browsing_mode.Configure(browsing_mode.Mode)
	defer browsing_mode.Configure("")
	for _, local := range []net.Addr{nil, &net.UnixAddr{Name: "/tmp/not-approved.sock", Net: "unix"}, &net.UnixAddr{Name: browsing_mode.HTTPSocketPath, Net: "unix"}} {
		r := httptest.NewRequest("GET", "https://example.invalid/", nil)
		r.RemoteAddr = "@"
		r.Header.Set("X-Real-IP", "192.0.2.42")
		if local != nil {
			r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, local))
		}
		want := "@"
		if local != nil && local.String() == browsing_mode.HTTPSocketPath {
			want = "192.0.2.42"
		}
		if got := getClientIP(r); got != want {
			t.Fatalf("local transport=%v got %q want %q", local, got, want)
		}
	}
}
