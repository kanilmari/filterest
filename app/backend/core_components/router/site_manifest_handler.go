// site_manifest_handler.go
// Serves the site's web app manifest, which names its Android home-screen icons.
// Connects the shared favicon resolver to the manifest link in the document heads.
// Exists only for a selected icon with hand-drawn manifest sizes; others answer 404.
package router

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	backend "easelect/backend/core_components"
	frontendassets "easelect/backend/core_components/frontend_assets"
)

// siteManifest is the small manifest a phone reads when the page is added to
// its home screen. It names no start_url, so the added icon opens the page it
// was added from, as it did without a manifest. "browser" display keeps an
// Android home-screen shortcut opening in the browser (installing the site as an
// app stays a separate choice in Chrome); Safari on iOS 26 decides that itself
// and opens home-screen sites as web apps by default.
type siteManifest struct {
	Name      string                            `json:"name"`
	ShortName string                            `json:"short_name"`
	Scope     string                            `json:"scope"`
	Display   string                            `json:"display"`
	Icons     []frontendassets.SiteManifestIcon `json:"icons"`
}

// siteManifestHandler answers /manifest.webmanifest: the site name and the
// home-screen icons of the site's selected icon, resolved like /favicon.ico on
// every request, without a session or browse-policy check, because a browser
// fetches the manifest without the visitor's cookies. A selected icon without
// hand-drawn manifest sizes has no manifest (404), and its pages do not link one.
func siteManifestHandler(w http.ResponseWriter, r *http.Request) {
	// A publicly cacheable answer carries no cookie. Debug request logging may
	// already have queued the removal of an invalid session cookie; the next
	// page request removes it instead.
	w.Header().Del("Set-Cookie")
	siteName := resolvePageSiteName(r)
	iconPath := frontendassets.SiteFaviconPath(localFrontendDir, siteName, configuredFaviconReader(r.Context(), backend.Db))
	icons := frontendassets.SiteManifestIcons(localFrontendDir, iconPath)
	if len(icons) == 0 {
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
		return
	}
	content, err := json.Marshal(siteManifest{Name: siteName, ShortName: siteName, Scope: "/", Display: "browser", Icons: icons})
	if err != nil {
		log.Printf("\033[31m[siteManifestHandler] encode: %v\033[0m", err)
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "site manifest unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/manifest+json")
	w.Header().Set("Cache-Control", "public, no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(content)))
	http.ServeContent(w, r, "manifest.webmanifest", time.Time{}, bytes.NewReader(content))
}
