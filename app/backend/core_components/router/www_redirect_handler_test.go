// www_redirect_handler_test.go
// Pins which page requests at the www twin of the site's address are led to the site itself, and everything that is not.
// Between the root page and the plain lists, opened through a mux with the router's own patterns, and the site's settings.
// Exists because a redirect that reaches one request too many can lock people, probes or certificates out of a site (K24, K44).
package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	backend "easelect/backend/core_components"
)

const (
	wwwTestSite = "https://visitor.example"
	wwwTestTwin = "www.visitor.example"
)

// setupWWWSite opens a public site at visitor.example whose settings ask for the redirect.
func setupWWWSite(t *testing.T) *http.ServeMux {
	t.Helper()
	setupPlainArticlePages(t, false, 3)
	t.Setenv("BASE_URL", wwwTestSite)
	t.Setenv(wwwRedirectSetting, "true")
	mux := http.NewServeMux()
	for pattern, handler := range map[string]http.HandlerFunc{
		"/": rootHandler, "/articles": publicArticlesHandler, "/articles/": publicArticlesHandler,
		"/.site_root/": serveSiteRoot, "/robots.txt": robotsHandler, "/sitemap.xml": sitemapHandler, publicFeedPath: publicFeedHandler,
		"/favicon.ico": faviconHandler, "/frontend/": handleFrontend, "/health": healthHandler, "/admin/": adminHandler,
	} {
		mux.HandleFunc(pattern, handler)
	}
	return mux
}

func openAt(mux *http.ServeMux, method, host, target string, change ...func(*http.Request)) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, nil)
	request.Host = host
	for _, apply := range change {
		apply(request)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

// leadsToTheSite reports whether an answer sends the request to another host.
func leadsToTheSite(response *httptest.ResponseRecorder) bool {
	return strings.Contains(response.Header().Get("Location"), "//")
}

func TestWWWPagesLeadToTheSamePageOfTheSite(t *testing.T) {
	mux := setupWWWSite(t)
	for target, location := range map[string]string{
		"/":                               "/",
		"/?lang=fi":                       "/?lang=fi",
		"/?login-entry=1":                 "/?login-entry=1",
		"/service_catalog":                "/service_catalog",
		"/service_catalog/":               "/service_catalog/",
		"/service_catalog/125-old-words":  "/service_catalog/125-old-words", // K428 answers at the site itself
		"/service_catalog/125?lang=fi&a=": "/service_catalog/125?lang=fi&a=",
		"/articles":                       "/articles",
		"/articles/service_catalog?page=2&x=a%26b": "/articles/service_catalog?page=2&x=a%26b",
		"/t%C3%A4rke%C3%A4t%2Fa":                   "/t%C3%A4rke%C3%A4t%2Fa",
		"/unknown-page":                            "/unknown-page",
		"/a?next=https://elsewhere.example/":       "/a?next=https://elsewhere.example/",
		"/%5Celsewhere.example%2Fa":                "/%5Celsewhere.example%2Fa",
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			response := openAt(mux, method, wwwTestTwin, target)
			if response.Code != http.StatusMovedPermanently || response.Header().Get("Location") != wwwTestSite+location {
				t.Errorf("%s %s: status %d Location %q, want 301 to %s", method, target, response.Code, response.Header().Get("Location"), wwwTestSite+location)
			}
			if cache := response.Header().Get("Cache-Control"); cache != "no-cache" {
				t.Errorf("%s %s: Cache-Control %q, a browser must not remember the answer", method, target, cache)
			}
		}
	}
	for _, host := range []string{"WWW.Visitor.Example", "www.visitor.example:443", "www.visitor.example."} {
		if response := openAt(mux, http.MethodGet, host, "/"); response.Header().Get("Location") != wwwTestSite+"/" {
			t.Errorf("%s: Location %q", host, response.Header().Get("Location"))
		}
	}
	// The first page of a site that still waits for its administrator is led over before it leads on.
	setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{instanceRole: backend.EaselectInstanceRoleApplication, firstRun: true})
	if response := openAt(mux, http.MethodGet, wwwTestTwin, "/"); response.Header().Get("Location") != wwwTestSite+"/" {
		t.Errorf("first run: Location %q", response.Header().Get("Location"))
	}
	if response := openAt(mux, http.MethodGet, "visitor.example", "/"); response.Header().Get("Location") != "/first-run" {
		t.Errorf("first run at the site itself: Location %q", response.Header().Get("Location"))
	}
	setupRootHandlerMockDB(t, true)
	if response := openAt(mux, http.MethodGet, wwwTestTwin, "/service_catalog"); response.Header().Get("Location") != wwwTestSite+"/service_catalog" {
		t.Errorf("sign-in-only site: Location %q", response.Header().Get("Location"))
	}
}

func TestASiteThatIsItselfAtWWWLeadsItsShortNameThere(t *testing.T) {
	mux := setupWWWSite(t)
	for _, base := range []string{"https://www.visitor.example", "HTTPS://WWW.visitor.example/"} {
		t.Setenv("BASE_URL", base)
		if response := openAt(mux, http.MethodGet, "visitor.example", "/service_catalog?lang=fi"); response.Code != http.StatusMovedPermanently ||
			response.Header().Get("Location") != "https://www.visitor.example/service_catalog?lang=fi" {
			t.Errorf("%s: status %d Location %q", base, response.Code, response.Header().Get("Location"))
		}
		if response := openAt(mux, http.MethodGet, wwwTestTwin, "/service_catalog"); leadsToTheSite(response) {
			t.Errorf("%s leads to itself: %q", base, response.Header().Get("Location"))
		}
	}
}

func TestOnlyPagesAreLedToTheSite(t *testing.T) {
	mux := setupWWWSite(t)
	for _, target := range []string{
		"/api/unknown", "/api", "/storage/unknown", "/frontend/unknown", "/frontend/root_handler_fixture.css", "/system/unknown", "/health", "/health/",
		"/apps/unknown", "/components/unknown", "/admin/", "/admin", "/admin/permissions", "/login", "/login/", "/first-run",
		"/.well-known/acme-challenge/token", "/.well-known/security.txt", "/.site_root", "/.site_root/", "/.site_root/styles/site.css", "/.git/config",
		"/robots.txt", "/sitemap.xml", "/rss.xml", "/rss-all.xml", "/favicon.ico", "/root_handler_fixture.css", "/logo.png", "/service_catalog/file.jpg", "/wp-login.php",
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			if response := openAt(mux, method, wwwTestTwin, target); leadsToTheSite(response) {
				t.Errorf("%s %s is led away: %q", method, target, response.Header().Get("Location"))
			}
		}
	}
	// The rule holds also for a path the router gives to another handler today.
	for path, page := range map[string]bool{"/": true, "/news": true, "/news/": true, "/news/1-words": true, "/administration": true, "/apis/a": true,
		"": false, "/admin": false, "/admin/": false, "/admin/users": false, "/api/x": false, "/apps/x": false, "/components/x": false, "/first-run": false,
		"/frontend/x": false, "/health": false, "/login": false, "/storage/7/1": false, "/system/health": false, "/.well-known/x": false, "/a/b.txt": false} {
		if isPagePathToRedirect(path) != page {
			t.Errorf("path %q counts as a page: %v", path, !page)
		}
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions, "PROPFIND"} {
		for _, target := range []string{"/", "/service_catalog", "/articles"} {
			if response := openAt(mux, method, wwwTestTwin, target); leadsToTheSite(response) {
				t.Errorf("%s %s is led away: %q", method, target, response.Header().Get("Location"))
			}
		}
	}
}

// Only the request's own host counts, and only the exact twin: no other name,
// forwarded header or forged host is led anywhere, and nothing leads off the site.
func TestOnlyTheExactTwinHostIsLedToTheSite(t *testing.T) {
	mux := setupWWWSite(t)
	for _, host := range []string{
		"visitor.example", "visitor.example:443", "www.www.visitor.example", "ww.visitor.example", "wwwvisitor.example", "m.visitor.example",
		"www.visitor.example.elsewhere.example", "www.elsewhere.example", "elsewhere.example", "www.visitor.example:8443", "www.visitor.example:80",
		"localhost", "localhost:8082", "127.0.0.1", "127.0.0.1:8082", "[::1]:8082", "www.", "www", "", "www.visitor.example@elsewhere.example",
	} {
		for _, target := range []string{"/", "/service_catalog", "/articles"} {
			if response := openAt(mux, http.MethodGet, host, target); leadsToTheSite(response) {
				t.Errorf("host %q, %s: led to %q", host, target, response.Header().Get("Location"))
			}
		}
	}
	forwarded := func(request *http.Request) {
		for _, header := range []string{"X-Forwarded-Host", "X-Original-Host", "Forwarded"} {
			request.Header.Set(header, wwwTestTwin)
		}
	}
	if response := openAt(mux, http.MethodGet, "visitor.example", "/", forwarded); leadsToTheSite(response) {
		t.Errorf("a forwarded host is read: %q", response.Header().Get("Location"))
	}
	elsewhere := func(request *http.Request) { request.Header.Set("X-Forwarded-Host", "elsewhere.example") }
	if response := openAt(mux, http.MethodGet, wwwTestTwin, "/", elsewhere); response.Header().Get("Location") != wwwTestSite+"/" {
		t.Errorf("a forwarded host decides where to lead: %q", response.Header().Get("Location"))
	}
	// Whatever the path, the target's host is the site's own.
	for _, path := range []string{"//elsewhere.example", "//elsewhere.example/a", `/\elsewhere.example`, `/\elsewhere.example/a`, "@elsewhere.example", ".elsewhere.example/a", "@elsewhere", ":80/a", ""} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Host, request.URL.Path = wwwTestTwin, path
		response := httptest.NewRecorder()
		redirectFromWWWTwin(response, request)
		if location := response.Header().Get("Location"); location != "" && !strings.HasPrefix(location, wwwTestSite+"/") {
			t.Errorf("path %q leads to %q", path, location)
		}
	}
}

func TestTheRedirectIsOffUnlessTheSitesSettingsTurnItOn(t *testing.T) {
	mux := setupWWWSite(t)
	for setting, on := range map[string]bool{"": false, "false": false, "0": false, "1": false, "yes": false, "on": false, "true": true, "TRUE": true, " true ": true} {
		t.Setenv(wwwRedirectSetting, setting)
		for _, target := range []string{"/", "/service_catalog", "/articles"} {
			if response := openAt(mux, http.MethodGet, wwwTestTwin, target); leadsToTheSite(response) != on {
				t.Errorf("setting %q, %s: status %d Location %q", setting, target, response.Code, response.Header().Get("Location"))
			}
		}
	}
}

// Without a plain public https address of its own a site has no twin: local
// development, a bare address, and an address with a port or a path stay as they are.
func TestASiteWithoutAPlainPublicAddressHasNoTwin(t *testing.T) {
	mux := setupWWWSite(t)
	for _, base := range []string{
		"", "visitor.example", "//visitor.example", "http://visitor.example", "ftp://visitor.example", "https://visitor.example:8443", "https://visitor.example:443",
		"https://visitor.example:", "https://visitor.example/app", "https://visitor.example/app/", "https://visitor.example?x=1", "https://visitor.example#a",
		"https://user@visitor.example", "https://localhost", "https://localhost:8082", "https://site.localhost", "https://127.0.0.1", "https://192.0.2.7",
		"https://[::1]", "https://www.192.0.2.7", "https://example", "https://www.example", "https://www.", "https://", "https://visitor.example.", "::",
	} {
		t.Setenv("BASE_URL", base)
		if site, twin := siteHostAndWWWTwin(base); site != "" || twin != "" {
			t.Errorf("BASE_URL %q has the twin %q of %q", base, twin, site)
		}
		for _, host := range []string{wwwTestTwin, "visitor.example", "www.localhost", "www.127.0.0.1", "www.192.0.2.7", "192.0.2.7", "www.example", "example", "www.", ""} {
			if response := openAt(mux, http.MethodGet, host, "/service_catalog"); leadsToTheSite(response) {
				t.Errorf("BASE_URL %q, host %q: led to %q", base, host, response.Header().Get("Location"))
			}
		}
	}
	for base, want := range map[string][2]string{
		"https://visitor.example":         {"visitor.example", "www.visitor.example"},
		"https://visitor.example/":        {"visitor.example", "www.visitor.example"},
		" https://Visitor.Example ":       {"visitor.example", "www.visitor.example"},
		"https://www.visitor.example":     {"www.visitor.example", "visitor.example"},
		"https://shop.visitor.example":    {"shop.visitor.example", "www.shop.visitor.example"},
		"https://wwwvisitor.example":      {"wwwvisitor.example", "www.wwwvisitor.example"},
		"https://www.www.visitor.example": {"www.www.visitor.example", "www.visitor.example"},
	} {
		if site, twin := siteHostAndWWWTwin(base); [2]string{site, twin} != want {
			t.Errorf("BASE_URL %q: %q, %q, want %v", base, site, twin, want)
		}
	}
}

// An operator's own Home document is private to its reader; its address leads to
// the site like any page, and the answer keeps that document's stricter cache rule.
func TestAnOperatorsOwnHomeIsLedToTheSiteAndStaysPrivate(t *testing.T) {
	setupCustomRootFixture(t, true, true, false)
	t.Setenv("BASE_URL", wwwTestSite)
	t.Setenv(wwwRedirectSetting, "true")
	mux := http.NewServeMux()
	mux.HandleFunc("/", rootHandler)
	open := func(host, target string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, target, nil)
		request.Host = host
		response := httptest.NewRecorder()
		WithCustomRootCachePolicy(mux).ServeHTTP(response, request)
		return response
	}
	if response := open(wwwTestTwin, "/?a=1"); response.Header().Get("Location") != wwwTestSite+"/?a=1" || response.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("www Home: Location %q Cache-Control %q", response.Header().Get("Location"), response.Header().Get("Cache-Control"))
	}
	if response := open("visitor.example", "/"); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "custom-root-document") {
		t.Errorf("Home at the site itself: %d %s", response.Code, response.Body.String())
	}
	if response := open(wwwTestTwin, "/.site_root/styles/site.css"); response.Code != http.StatusOK || leadsToTheSite(response) {
		t.Errorf("a file of the document: %d Location %q", response.Code, response.Header().Get("Location"))
	}
}
