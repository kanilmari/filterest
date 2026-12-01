// anonymous_cookie_boundary.go
// Allows only explicitly recorded anonymous session cookies through the reader.
// The session writer records exact bytes after checking the identity is a guest.
// Public browsing needs stateless CSRF while authenticated cookies never renew.
package browsing_mode

import (
	"context"
	"net/http"
	"slices"
	"sync"
)

type anonymousCookiesKey struct{}
type anonymousCookies struct {
	sync.Mutex
	exact    map[string]bool
	received []string
}

// PermitAnonymousCookie records one cookie created by the checked guest-only writer.
func PermitAnonymousCookie(r *http.Request, cookie string) {
	state, _ := r.Context().Value(anonymousCookiesKey{}).(*anonymousCookies)
	if state == nil {
		return
	}
	state.Lock()
	defer state.Unlock()
	state.exact[cookie] = true
}

func withAnonymousCookieBoundary(r *http.Request) (*http.Request, *anonymousCookies) {
	state := &anonymousCookies{exact: map[string]bool{}, received: slices.Clone(r.Header.Values("Cookie"))}
	return r.WithContext(context.WithValue(r.Context(), anonymousCookiesKey{}, state)), state
}

// OriginalCookieRequest retains the incoming cookies even when a downstream
// guest fallback removes them from its own request.
func OriginalCookieRequest(r *http.Request) *http.Request {
	state, _ := r.Context().Value(anonymousCookiesKey{}).(*anonymousCookies)
	if state == nil {
		return nil
	}
	return &http.Request{Header: http.Header{"Cookie": slices.Clone(state.received)}}
}

func (w *cookieReadOnlyWriter) filterCookies() {
	values := append([]string(nil), w.Header().Values("Set-Cookie")...)
	w.Header().Del("Set-Cookie")
	if w.anonymous == nil {
		return
	}
	w.anonymous.Lock()
	defer w.anonymous.Unlock()
	for _, value := range values {
		if w.anonymous.exact[value] {
			w.Header().Add("Set-Cookie", value)
		}
	}
}
