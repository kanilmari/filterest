// www_redirect_handler.go
// Leads a page opened at the www twin of the site's own address to that address, when the site's settings ask for it.
// Between rootHandler and publicArticlesHandler, which answer pages, and the site's public address (BASE_URL).
// Exists so a site without a web server rule of its own has one host for people and search engines (K24, K44).
package router

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// wwwRedirectSetting turns the redirect on ("true"). Off is the default, because a
// site whose web server already leads its own address to the www one would loop.
const wwwRedirectSetting = "FILTEREST_REDIRECT_WWW"

// wwwRedirectExemptSegments are the first path segments that are never led to
// the other host: an open page's own requests must keep working where it was
// opened, and the sign-in and administration pages keep their host's session.
var wwwRedirectExemptSegments = map[string]bool{
	"admin": true, "api": true, "apps": true, "components": true, "first-run": true,
	"frontend": true, "health": true, "login": true, "storage": true, "system": true,
}

// redirectFromWWWTwin answers a page request that arrived at the twin host of the
// site's address with a permanent redirect to the same page there, and reports
// whether it did. Only the request's own Host is compared, never a forwarded
// header, and the target is always the site's own address, so a forged host leads
// nowhere else. The answer must be asked for again each time, so a mistaken
// setting is not remembered by browsers. Documents other than pages (robots.txt,
// the sitemap, the feed, data and files) are answered where they were asked for.
func redirectFromWWWTwin(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(os.Getenv(wwwRedirectSetting)), "true") {
		return false
	}
	siteHost, twinHost := siteHostAndWWWTwin(os.Getenv("BASE_URL"))
	if twinHost == "" || requestedHost(r.Host) != twinHost || !isPagePathToRedirect(r.URL.Path) {
		return false
	}
	// A path with a host in front can only be a path of that host, whatever it holds.
	target := url.URL{Scheme: "https", Host: siteHost, Path: r.URL.Path, RawPath: r.URL.RawPath, RawQuery: r.URL.RawQuery}
	w.Header().Set("Cache-Control", "no-cache")
	http.Redirect(w, r, target.String(), http.StatusMovedPermanently)
	return true
}

// siteHostAndWWWTwin answers the host of the site's public address and its twin:
// the same name with www. in front, or without it when the site itself has it.
// Anything but a plain https name of a public site has no twin: no address at
// all, http, a port, a path, an IP address, or a name without a dot such as
// localhost, as in local development.
func siteHostAndWWWTwin(baseURL string) (siteHost, twinHost string) {
	address, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || address.Scheme != "https" || address.User != nil || strings.Trim(address.Path, "/") != "" ||
		address.RawQuery != "" || address.Fragment != "" || address.Host != address.Hostname() {
		return "", ""
	}
	siteHost = strings.ToLower(address.Host)
	bare, hasWWW := strings.CutPrefix(siteHost, "www.")
	if !strings.Contains(bare, ".") || strings.HasSuffix(bare, ".") || strings.HasSuffix(bare, ".localhost") || net.ParseIP(bare) != nil {
		return "", ""
	}
	if hasWWW {
		return siteHost, bare
	}
	return siteHost, "www." + siteHost
}

// requestedHost is a request's host name without the port of https itself.
func requestedHost(host string) string {
	return strings.TrimSuffix(strings.TrimSuffix(strings.ToLower(host), ":443"), ".")
}

// isPagePathToRedirect reports whether a path can be a page of the application:
// Home, or a path whose last part is no file name, outside the exempt segments
// and the reserved addresses that begin with a dot (/.well-known, /.site_root).
func isPagePathToRedirect(path string) bool {
	if path == "/" {
		return true
	}
	first, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	return isSpaDeepLinkPath(path) && !strings.HasPrefix(first, ".") && !wwwRedirectExemptSegments[first]
}
