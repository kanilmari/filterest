// datasets_redirect_test.go
// Pins where old /datasets/… addresses lead.
// Between the legacy address and the site's own pages: the target is always a path on this site.
package router

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestDatasetsRedirectStaysOnThisSite(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/datasets/", datasetsRedirectHandler)
	for target, want := range map[string]string{
		"/datasets/":                            "/",
		"/datasets/travel_deals":                "/travel_deals",
		"/datasets/travel_deals/386-levi":       "/travel_deals/386-levi",
		"/datasets/travel_deals/":               "/travel_deals/",
		"/datasets/t%C3%A4rkeät":                "/t%C3%A4rke%C3%A4t",
		"/datasets/%2Fexample.invalid":          "/example.invalid",
		"/datasets/%2F%2F%2Fexample.invalid/a":  "/example.invalid/a",
		"/datasets/%5Cexample.invalid":          "/example.invalid",
		"/datasets/%5C%2F%5Cexample.invalid":    "/example.invalid",
		"/datasets/%2F%5C":                      "/",
		"/datasets/%09%2Fexample.invalid":       "/%09/example.invalid",
		"/datasets/%0A%2Fexample.invalid":       "/%0A/example.invalid",
		"/datasets/%0D%0ASet-Cookie:%20a=b":     "/%0D%0ASet-Cookie:%20a=b",
		"/datasets/https:%2F%2Fexample.invalid": "/https:/example.invalid",
		"/datasets/%3Fnext=%2F%2Fexample":       "/%3Fnext=/example",
		"/datasets/a%23b":                       "/a%23b",
	} {
		request := httptest.NewRequest(http.MethodGet, "https://site.example/", nil)
		parsed, err := url.ParseRequestURI(target)
		if err != nil {
			t.Fatal(target, err)
		}
		request.URL = parsed
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		// The mux first leads a path with doubled slashes to its clean form.
		for hop := 0; hop < 3 && response.Code == http.StatusTemporaryRedirect; hop++ {
			request.URL, _ = url.ParseRequestURI(response.Header().Get("Location"))
			response = httptest.NewRecorder()
			mux.ServeHTTP(response, request)
		}
		location := response.Header().Get("Location")
		if response.Code != http.StatusMovedPermanently || location != want {
			t.Errorf("%s = %d %q, want %q", target, response.Code, location, want)
		}
		// What a browser makes of it: control characters dropped, backslashes read as slashes.
		seen := strings.ReplaceAll(strings.Map(func(character rune) rune {
			if character < ' ' {
				return -1
			}
			return character
		}, location), `\\`, "/")
		base, _ := url.Parse("https://site.example/datasets/")
		if resolved, err := base.Parse(seen); err != nil || resolved.Host != "site.example" || strings.HasPrefix(seen, "//") {
			t.Errorf("%s leads a browser to %q (%v)", target, seen, err)
		}
	}
}
