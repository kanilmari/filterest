// maintenance_page_test.go
// Proves the maintenance page cannot be turned into a script by the site's own name, and carries its own protections.
// Bridges the saved site identity, the outermost middleware and the browser that shows the page.
// Exists because the page is answered outside WithCSP and WithSecurityHeaders, so it has to bring both itself.
package middlewares

import (
	"context"
	"database/sql"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func maintenancePageResponse(t *testing.T, siteName, path, accept string) *httptest.ResponseRecorder {
	t.Helper()
	original := configuredMaintenanceSiteNameReader
	configuredMaintenanceSiteNameReader = func(context.Context, *sql.DB) string { return siteName }
	t.Setenv("MAINTENANCE_MODE", "true")
	InitMaintenanceMode()
	t.Cleanup(func() {
		SetMaintenanceMode(false)
		configuredMaintenanceSiteNameReader = original
	})
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("Accept", accept)
	response := httptest.NewRecorder()
	WithMaintenanceMode(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("maintenance reached downstream")
	})).ServeHTTP(response, request)
	return response
}

var (
	maintenanceHeading = regexp.MustCompile(`(?s)<span id="site-name">(.*?)</span>`)
	maintenanceTitle   = regexp.MustCompile(`(?s)<title>(.*?) — Maintenance</title>`)
	maintenanceScript  = regexp.MustCompile(`(?s)<script[^>]*>(.*?)</script>`)
	maintenanceInline  = regexp.MustCompile(`<(script|style)([^>]*)>`)
	maintenanceNonce   = regexp.MustCompile(`'nonce-([A-Za-z0-9+/=]+)'`)
)

func TestMaintenancePageWritesTheSiteNameAsText(t *testing.T) {
	var firstScript string
	for _, siteName := range []string{
		"Fintravel",
		`Räty & Pojat <Oy> "1"`,
		`</title><script>alert(1)</script>`,
		`"; alert(1); //`,
		`</script><script>alert(1)</script>`,
		"line\nbreak   \\u0022",
		`{{SITE_NAME}} {{.SiteName}} <!-- `,
	} {
		t.Run(siteName, func(t *testing.T) {
			page := maintenancePageResponse(t, siteName, "/", "text/html").Body.String()
			heading, title := maintenanceHeading.FindStringSubmatch(page), maintenanceTitle.FindStringSubmatch(page)
			if heading == nil || html.UnescapeString(heading[1]) != siteName {
				t.Errorf("the heading does not show the site's name: %q", heading)
			}
			if title == nil || html.UnescapeString(title[1]) != siteName {
				t.Errorf("the title does not show the site's name: %q", title)
			}
			for _, shown := range [][]string{heading, title} {
				if shown != nil && strings.ContainsAny(shown[1], `<>"`) {
					t.Errorf("the name is written as markup: %q", shown[1])
				}
			}
			if count := strings.Count(page, "<script"); count != 1 {
				t.Errorf("the page has %d scripts, want its own one", count)
			}
			// The page's script is the same for every name, so no name can become part of it.
			scripts := maintenanceScript.FindStringSubmatch(page)
			if scripts == nil {
				t.Fatal("the page has no script")
			}
			if firstScript == "" {
				firstScript = scripts[1]
			}
			if scripts[1] != firstScript {
				t.Error("the site's name changes the page's script")
			}
		})
	}
}

func TestMaintenancePageBringsItsOwnProtections(t *testing.T) {
	seen := map[string]bool{}
	for _, request := range []struct {
		path, accept string
		status       int
	}{
		{"/", "text/html", http.StatusOK},
		{"/some/page", "text/html,application/xhtml+xml", http.StatusOK},
		{"/api/get-results", "text/html", http.StatusServiceUnavailable},
		{"/frontend/main.js", "*/*", http.StatusServiceUnavailable},
	} {
		response := maintenancePageResponse(t, "Fintravel", request.path, request.accept)
		header := response.Header()
		if response.Code != request.status {
			t.Errorf("%s: status %d, want %d", request.path, response.Code, request.status)
		}
		for name, want := range map[string]string{
			"Cache-Control":             "no-store",
			"Retry-After":               "300",
			"Content-Type":              "text/html; charset=utf-8",
			"Strict-Transport-Security": "max-age=63072000; includeSubDomains",
			"X-Frame-Options":           "DENY",
			"X-Content-Type-Options":    "nosniff",
			"Referrer-Policy":           "no-referrer",
		} {
			if got := header.Get(name); got != want {
				t.Errorf("%s: %s = %q, want %q", request.path, name, got, want)
			}
		}
		policy := header.Get("Content-Security-Policy")
		nonces := maintenanceNonce.FindAllStringSubmatch(policy, -1)
		for _, directive := range []string{"default-src 'none'", "script-src 'nonce-", "style-src 'nonce-", "img-src 'self'",
			"base-uri 'none'", "form-action 'none'", "frame-ancestors 'none'"} {
			if !strings.Contains(policy, directive) {
				t.Errorf("%s: the policy lacks %s: %q", request.path, directive, policy)
			}
		}
		if strings.Contains(policy, "unsafe") || len(nonces) != 2 || nonces[0][1] != nonces[1][1] {
			t.Fatalf("%s: policy %q", request.path, policy)
		}
		if seen[nonces[0][1]] {
			t.Error("a nonce was used for two responses")
		}
		seen[nonces[0][1]] = true
		// The policy lets exactly the page's own inline style and script run.
		inline := maintenanceInline.FindAllStringSubmatch(response.Body.String(), -1)
		if len(inline) != 2 {
			t.Fatalf("%s: %d inline blocks", request.path, len(inline))
		}
		for _, block := range inline {
			if html.UnescapeString(block[2]) != ` nonce="`+nonces[0][1]+`"` {
				t.Errorf("%s: <%s%s> does not carry the response's nonce", request.path, block[1], block[2])
			}
		}
		if regexp.MustCompile(`\son[a-z]+=|\sstyle=`).MatchString(response.Body.String()) {
			t.Errorf("%s: an inline handler or style attribute would be blocked", request.path)
		}
	}
}
