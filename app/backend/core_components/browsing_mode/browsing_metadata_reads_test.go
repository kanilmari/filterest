// browsing_metadata_reads_test.go
// Keeps metadata reads available without admitting the same handler's writes.
// Exercises HTTP admission before any actual pipeline or database work.
package browsing_mode

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBrowsingMetadataReadMethodsCannotReachPreferenceWrites(t *testing.T) {
	activateFixture(t)
	for _, path := range []string{"/api/comments/create", "/api/comments/delete", "/api/child-tab-config/save", "/api/child-tab-config/"} {
		if Allowed("GET", path) || Allowed("POST", path) {
			t.Fatalf("mutation or incomplete path admitted: %s", path)
		}
	}
	for _, path := range []string{"/api/comments", "/api/child-tab-config/fixture", "/api/view-field-settings/article-section-defaults", "/api/admin/ui-feature-flags", "/api/asset-linking/status", "/config.json", "/api/user-filterbar-preference", "/api/filterbar-section-layout", "/api/view-field-sets", "/rss.xml", "/rss-all.xml"} {
		for _, method := range []string{"GET", "HEAD", "POST", "PATCH", "DELETE"} {
			called, verified := false, false
			h := Guard(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }), func(context.Context) error { verified = true; return nil })
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
			allowed := method == "GET" || method == "HEAD"
			if called != allowed || verified != allowed || (!allowed && w.Code != 503) {
				t.Fatalf("method boundary failed: %s %s called=%t verified=%t status=%d", method, path, called, verified, w.Code)
			}
		}
	}
}
