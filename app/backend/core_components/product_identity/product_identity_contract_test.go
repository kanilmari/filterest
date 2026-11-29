// product_identity_contract_test.go
// Verifies the guest HTTP response on a build with populated diagnostic fields.
package productidentity

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicIdentityJSONTagContract(t *testing.T) {
	root := t.TempDir()
	doc := writeBuildIdentityFixture(t, root, ReleaseChannelStable, ArtifactTypeRuntime, ReleaseMaturityCandidate)
	t.Chdir(root)
	rec := httptest.NewRecorder()
	Handler(rec, httptest.NewRequest(http.MethodGet, "/api/product-identity", nil))
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || !maps.Equal(got, map[string]string{"name": "Filterest", "version": doc.AppVersion}) {
		t.Fatalf("public identity = %d %v", rec.Code, got)
	}
}

func TestHTMLShellExtensionFollowsTheRunningComposition(t *testing.T) {
	resetPrivateFrontendExtensionsForTest(t)
	const module = "/frontend/example-private/register.js"
	RegisterPrivateFrontendExtension(module)
	for _, tc := range []struct{ marker, want string }{{"VERSION_EASELECT", module}, {"VERSION_APP", ""}} {
		t.Run(tc.marker, func(t *testing.T) {
			root := t.TempDir()
			writeMarker(t, root, tc.marker, "9.6.2")
			t.Chdir(root)
			if got := FrontendExtensionModuleURL(); got != tc.want {
				t.Fatalf("extension = %q, want %q", got, tc.want)
			}
		})
	}
}
