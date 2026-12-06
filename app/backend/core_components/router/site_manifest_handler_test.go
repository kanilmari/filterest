// site_manifest_handler_test.go
// Proves the web app manifest names the same home-screen icons the page heads link.
// Exercises the registered public route, sign-in-required browsing, HEAD and revalidation.
// Guards the 404 for icons without hand-drawn sizes, so no site links an empty manifest.
package router

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	backend "easelect/backend/core_components"
	frontendassets "easelect/backend/core_components/frontend_assets"
	"easelect/backend/core_components/middlewares"
	"easelect/backend/pipeline"
)

const testKotirobottiIcon = "site-kotirobotti-k-v1-16.png"

var testKotirobottiManifestIcons = []frontendassets.SiteManifestIcon{
	{Src: "/frontend/icons/site_favicons/site-kotirobotti-k-v1-192.png", Sizes: "192x192", Type: "image/png"},
	{Src: "/frontend/icons/site_favicons/site-kotirobotti-k-v1-512.png", Sizes: "512x512", Type: "image/png"},
	{Src: "/frontend/icons/site_favicons/site-kotirobotti-k-v1-192-maskable.png", Sizes: "192x192", Type: "image/png", Purpose: "maskable"},
	{Src: "/frontend/icons/site_favicons/site-kotirobotti-k-v1-512-maskable.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
}

// setupSiteManifestRoute copies the real Kotirobotti icon family and the default
// F (which has no home-screen sizes) into an isolated frontend directory.
func setupSiteManifestRoute(t *testing.T, siteName *string, selected *string) http.Handler {
	t.Helper()
	previousDir, previousName, previousIcon := localFrontendDir, configuredSiteNameReader, configuredFaviconReader
	frontendDir := t.TempDir()
	assetDir := filepath.Join(frontendDir, "icons", "site_favicons")
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{testDefaultSiteIcon, testKotirobottiIcon, "site-kotirobotti-k-v1-180.png", "site-kotirobotti-k-v1-192.png", "site-kotirobotti-k-v1-512.png", "site-kotirobotti-k-v1-192-maskable.png", "site-kotirobotti-k-v1-512-maskable.png"} {
		content, err := os.ReadFile(filepath.Join("..", "..", "..", "frontend", "icons", "site_favicons", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(assetDir, name), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	configuredSiteNameReader = func(context.Context, *sql.DB) string { return *siteName }
	configuredFaviconReader = func(context.Context, *sql.DB) string { return *selected }
	RegisterRoutes(frontendDir, t.TempDir())
	t.Cleanup(func() {
		ResetRouteDefinitions()
		localFrontendDir, configuredSiteNameReader, configuredFaviconReader = previousDir, previousName, previousIcon
	})
	mux := http.NewServeMux()
	registered := 0
	for _, route := range GetRouteDefinitions() {
		if route.HandlerName != "router.siteManifestHandler" {
			continue
		}
		if route.UrlPattern != frontendassets.SiteManifestPath || !slices.Equal(route.Methods, []string{http.MethodGet, http.MethodHead}) || pipeline.DescribeRouteProfile(route.HandlerName).ProfileName != "public" {
			t.Fatalf("manifest route must declare public GET/HEAD at %s: %+v", frontendassets.SiteManifestPath, route)
		}
		mux.HandleFunc(route.UrlPattern, route.HandlerFunc)
		registered++
	}
	if registered != 1 {
		t.Fatalf("manifest routes = %d, want 1", registered)
	}
	return mux
}

func siteManifestRequest(handler http.Handler, method, etag string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, frontendassets.SiteManifestPath, nil)
	if etag != "" {
		request.Header.Set("If-None-Match", etag)
	}
	response := httptest.NewRecorder()
	serveSiteFaviconTestRequest(handler, response, request)
	return response
}

func assertSiteManifestResponse(t *testing.T, response *httptest.ResponseRecorder, siteName string, head bool) {
	t.Helper()
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/manifest+json" {
		t.Fatalf("manifest response = %d %v %q", response.Code, response.Header(), response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "public, no-cache" || response.Header().Get("ETag") == "" {
		t.Fatalf("manifest must revalidate: %v", response.Header())
	}
	if response.Header().Get("Location") != "" || response.Header().Get("Set-Cookie") != "" {
		t.Fatalf("public manifest created a login redirect or session: %v", response.Header())
	}
	if head {
		if response.Body.Len() != 0 {
			t.Fatal("HEAD returned a body")
		}
		return
	}
	var manifest struct {
		Name      string                            `json:"name"`
		ShortName string                            `json:"short_name"`
		Scope     string                            `json:"scope"`
		Display   string                            `json:"display"`
		Icons     []frontendassets.SiteManifestIcon `json:"icons"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &manifest); err != nil {
		t.Fatalf("manifest is not JSON: %v %q", err, response.Body.String())
	}
	if manifest.Name != siteName || manifest.ShortName != siteName || manifest.Scope != "/" || manifest.Display != "browser" {
		t.Fatalf("manifest fields = %+v", manifest)
	}
	// Without start_url a shortcut opens the page it was added from, not Home;
	// even an explicit null would be a different manifest.
	var members map[string]json.RawMessage
	if err := json.Unmarshal(response.Body.Bytes(), &members); err != nil {
		t.Fatal(err)
	}
	if _, present := members["start_url"]; present {
		t.Fatalf("manifest names a start_url: %s", response.Body.String())
	}
	if !reflect.DeepEqual(manifest.Icons, testKotirobottiManifestIcons) {
		t.Fatalf("manifest icons = %+v, want %+v", manifest.Icons, testKotirobottiManifestIcons)
	}
}

func TestSiteManifestNamesTheHeadsHomeScreenIcons(t *testing.T) {
	siteName, selected := "Kotirobotti", testKotirobottiIcon
	handler := setupSiteManifestRoute(t, &siteName, &selected)
	links := frontendassets.NewSiteFaviconData(localFrontendDir, resolvePageSiteName(httptest.NewRequest(http.MethodGet, "/", nil)), selected)
	if links.ManifestPath != frontendassets.SiteManifestPath || links.AppleTouchIconPath != "/frontend/icons/site_favicons/site-kotirobotti-k-v1-180.png" {
		t.Fatalf("head links = %+v", links)
	}
	get := siteManifestRequest(handler, http.MethodGet, "")
	assertSiteManifestResponse(t, get, "Kotirobotti", false)
	head := siteManifestRequest(handler, http.MethodHead, "")
	assertSiteManifestResponse(t, head, "Kotirobotti", true)
	for _, name := range []string{"Content-Type", "Content-Length", "ETag", "Cache-Control"} {
		if head.Header().Get(name) != get.Header().Get(name) {
			t.Fatalf("HEAD %s = %q, GET = %q", name, head.Header().Get(name), get.Header().Get(name))
		}
	}
	etag := get.Header().Get("ETag")
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		unchanged := siteManifestRequest(handler, method, etag)
		if unchanged.Code != http.StatusNotModified || unchanged.Body.Len() != 0 || unchanged.Header().Get("ETag") != etag {
			t.Fatalf("unchanged manifest = %d %v", unchanged.Code, unchanged.Header())
		}
	}
	// A renamed site is a different manifest: the old validator must not match.
	siteName = "Kotirobotti.fi"
	renamed := siteManifestRequest(handler, http.MethodGet, etag)
	assertSiteManifestResponse(t, renamed, "Kotirobotti.fi", false)
	if renamed.Header().Get("ETag") == etag {
		t.Fatal("renamed site retained the previous manifest's validator")
	}
}

func TestSiteManifestIsAbsentForIconsWithoutHomeScreenSizes(t *testing.T) {
	siteName, selected := "Filterest", ""
	handler := setupSiteManifestRoute(t, &siteName, &selected)
	for _, choice := range []string{"", "unknown.png", "../" + testKotirobottiIcon, testDefaultSiteIcon} {
		selected = choice
		links := frontendassets.NewSiteFaviconData(localFrontendDir, siteName, selected)
		if links.ManifestPath != "" || links.AppleTouchIconPath != "" {
			t.Fatalf("selection %q links home-screen icons: %+v", choice, links)
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			response := siteManifestRequest(handler, method, "")
			if response.Code != http.StatusNotFound || response.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("selection %q %s manifest = %d %v", choice, method, response.Code, response.Header())
			}
		}
	}
	// Selecting the icon family brings the manifest without a restart.
	selected = testKotirobottiIcon
	assertSiteManifestResponse(t, siteManifestRequest(handler, http.MethodGet, ""), "Filterest", false)
}

func TestSiteManifestRemainsPublicWithLoginRequired(t *testing.T) {
	siteName, selected := "Kotirobotti", testKotirobottiIcon
	setupSiteManifestRoute(t, &siteName, &selected)
	setupRootHandlerMockDB(t, true)
	setupRootHandlerSessionStore(t)
	if required, err := middlewares.CheckLoginToBrowse(); err != nil || !required {
		t.Fatalf("fixture must require sign-in: %v, %v", required, err)
	}
	browser := buildRootHandlerBrowserSession(t, 42, "signed-in-device", "signed-in-fingerprint")
	invalid := &http.Cookie{Name: browser.sessionCookie.Name, Value: "not-a-session"}
	// Debug request logging opens the session and would clear an invalid cookie;
	// a publicly cacheable manifest must still carry no Set-Cookie.
	for _, debug := range []string{"false", "true"} {
		t.Setenv("REQUEST_LOGGING_DEBUG", debug)
		mux := http.NewServeMux()
		for _, route := range GetRouteDefinitions() {
			if route.HandlerName == "router.siteManifestHandler" {
				ctx := pipeline.RouteContext{URLPattern: route.UrlPattern, HandlerName: route.HandlerName, DB: backend.Db}
				mux.HandleFunc(route.UrlPattern, pipeline.BuildHandler(route.HandlerFunc, ctx, pipeline.GetProfile(route.HandlerName)))
			}
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			for _, cookie := range []*http.Cookie{nil, browser.sessionCookie, invalid} {
				request := httptest.NewRequest(method, frontendassets.SiteManifestPath, nil)
				if cookie != nil {
					request.AddCookie(cookie)
				}
				response := httptest.NewRecorder()
				serveSiteFaviconTestRequest(mux, response, request)
				assertSiteManifestResponse(t, response, "Kotirobotti", method == http.MethodHead)
			}
		}
		// The 404 for an icon without home-screen sizes carries no cookie either.
		selected = ""
		request := httptest.NewRequest(http.MethodGet, frontendassets.SiteManifestPath, nil)
		request.AddCookie(invalid)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		// Result() holds the headers as sent. The audit stage opens the session
		// only after a failed response is written, when a cookie can no longer
		// reach the browser; the recorder's live map would still show it.
		sent := response.Result().Header
		if response.Code != http.StatusNotFound || sent.Get("Cache-Control") != "no-store" || sent.Get("Set-Cookie") != "" {
			t.Fatalf("absent manifest with debug=%s = %d %v", debug, response.Code, sent)
		}
		selected = testKotirobottiIcon
	}
}

// The real shell document links the home-screen icons of the selected icon and
// only those: a site whose icon has no such sizes keeps its earlier head.
func TestShellDocumentLinksOnlyExistingHomeScreenIcons(t *testing.T) {
	t.Setenv("FILTEREST_FRONTEND_ASSET_MODE", "source")
	for _, tc := range []struct {
		name, site, icon string
		linked           bool
	}{
		{"Kotirobotti", "Kotirobotti", testKotirobottiIcon, true},
		{"Fintravel", "Fintravel", "site-fintravel-ft-v1-16.png", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupSitePreviewIdentity(t, tc.site, tc.icon)
			setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{})
			setupRootHandlerSessionStore(t)
			response := httptest.NewRecorder()
			rootHandler(response, httptest.NewRequest(http.MethodGet, "https://travel.example/", nil))
			if response.Code != http.StatusOK {
				t.Fatalf("shell = %d", response.Code)
			}
			body := response.Body.String()
			for _, link := range []string{
				`<link rel="icon" type="image/png" sizes="32x32" href="/frontend/icons/site_favicons/site-kotirobotti-k-v1-32.png">`,
				`<link rel="icon" type="image/png" sizes="48x48" href="/frontend/icons/site_favicons/site-kotirobotti-k-v1-48.png">`,
				`<link rel="apple-touch-icon" sizes="180x180" href="/frontend/icons/site_favicons/site-kotirobotti-k-v1-180.png">`,
				`<link rel="manifest" href="/manifest.webmanifest">`,
			} {
				if strings.Contains(body, link) != tc.linked {
					t.Errorf("link %s present = %v, want %v", link, !tc.linked, tc.linked)
				}
			}
			if !tc.linked && (strings.Contains(body, `rel="apple-touch-icon"`) || strings.Contains(body, `rel="manifest"`) || strings.Contains(body, `sizes="32x32"`)) {
				t.Fatal("icon without home-screen sizes gained optional links")
			}
		})
	}
}
