// site_favicon.go
// Resolves the configured site favicon, its display variants and optional home-screen icons.
// Connects safe maintained filenames to shell, login and first-run head metadata and the manifest.
// Preserves administrator selection, site-initial fallbacks and regular-file checks.
package frontendassets

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

const defaultSiteFaviconPath = "/frontend/icons/site_favicons/site-initial-f-v1-16.png"

// SiteManifestPath is the address of the site's web app manifest, which names the
// Android home-screen icons. Documents link it only when the manifest has an icon.
const SiteManifestPath = "/manifest.webmanifest"

var safeSiteFaviconFilename = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,127}\.png$`)

// SiteFaviconData supplies head links, optional Home dark metadata and the
// optional home-screen links from one choice. The optional paths are empty when
// the selected 16 px icon has no such hand-drawn sibling, and documents then
// leave the link out instead of pointing a phone at a blurry enlargement.
type SiteFaviconData struct {
	FaviconPath        string
	Favicon128Path     string
	Favicon128DarkPath string
	Favicon32Path      string
	Favicon48Path      string
	AppleTouchIconPath string
	ManifestPath       string
}

// SiteManifestIcon is one icon entry of the web app manifest.
type SiteManifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose,omitempty"`
}

// siteManifestIconSiblings lists the manifest's optional siblings in the order
// the manifest names them. Maskable icons keep the letter inside the launcher's
// safe zone, so Android may crop them to its own shape.
var siteManifestIconSiblings = []struct{ suffix, sizes, purpose string }{
	{"-192.png", "192x192", ""},
	{"-512.png", "512x512", ""},
	{"-192-maskable.png", "192x192", "maskable"},
	{"-512-maskable.png", "512x512", "maskable"},
}

// NewSiteFaviconData preserves 16px resolution and derives its optional variants.
func NewSiteFaviconData(frontendDir, siteName, configuredFile string) SiteFaviconData {
	path := SiteFaviconPath(frontendDir, siteName, configuredFile)
	data := SiteFaviconData{
		FaviconPath:        path,
		Favicon128Path:     SiteFavicon128Path(frontendDir, path),
		Favicon128DarkPath: SiteFavicon128DarkPath(frontendDir, path),
		Favicon32Path:      siteFaviconSibling(frontendDir, path, "-32.png"),
		Favicon48Path:      siteFaviconSibling(frontendDir, path, "-48.png"),
		AppleTouchIconPath: siteFaviconSibling(frontendDir, path, "-180.png"),
	}
	if len(SiteManifestIcons(frontendDir, path)) > 0 {
		data.ManifestPath = SiteManifestPath
	}
	return data
}

// SiteManifestIcons lists the existing safe manifest siblings of the resolved
// 16px path. An icon without them, or an administrator-supplied file outside the
// maintained family, has none, and the site then has no manifest.
func SiteManifestIcons(frontendDir, resolvedPath string) []SiteManifestIcon {
	var icons []SiteManifestIcon
	for _, sibling := range siteManifestIconSiblings {
		if path := siteFaviconSibling(frontendDir, resolvedPath, sibling.suffix); path != "" {
			icons = append(icons, SiteManifestIcon{Src: path, Sizes: sibling.sizes, Type: "image/png", Purpose: sibling.purpose})
		}
	}
	return icons
}

// SiteFavicon128DarkPath offers Home's optional colour swap, retaining the normal
// display path when the offline generator rejected the art or the file is unsafe.
func SiteFavicon128DarkPath(frontendDir, resolvedPath string) string {
	if path := siteFaviconSibling(frontendDir, resolvedPath, "-128-dark-v1.png"); path != "" {
		return path
	}
	return SiteFavicon128Path(frontendDir, resolvedPath)
}

// SiteFavicon128Path derives only a sibling of the resolved 16px path. Missing,
// non-regular or unsafe variants retain the original; selection rules stay in SiteFaviconPath.
func SiteFavicon128Path(frontendDir, resolvedPath string) string {
	if path := siteFaviconSibling(frontendDir, resolvedPath, "-128.png"); path != "" {
		return path
	}
	return resolvedPath
}

// siteFaviconSibling returns the address of an existing safe regular sibling of
// a maintained 16px icon, or "" for any other path or a missing, unsafe file.
func siteFaviconSibling(frontendDir, resolvedPath, suffix string) string {
	const prefix = "/frontend/icons/site_favicons/"
	if !strings.HasPrefix(resolvedPath, prefix) || !strings.HasSuffix(resolvedPath, "-16.png") {
		return ""
	}
	fileName := strings.TrimSuffix(strings.TrimPrefix(resolvedPath, prefix), "-16.png") + suffix
	return existingSiteFaviconPath(frontendDir, fileName)
}

// SiteFaviconPath resolves the favicon using the administrator's explicit file
// first, then a multi-word initial such as ES, then the first site-name letter.
// Only existing PNG basenames inside the favicon asset directory are accepted;
// missing assets and unsupported scripts retain the Filterest F.
func SiteFaviconPath(frontendDir string, siteName string, configuredFile string) string {
	if path := existingSiteFaviconPath(frontendDir, strings.TrimSpace(configuredFile)); path != "" {
		return path
	}

	initials := siteNameInitials(siteName)
	if len(initials) > 1 {
		if path := existingSiteFaviconPath(frontendDir, "site-initial-"+initials+"-v1-16.png"); path != "" {
			return path
		}
	}
	if len(initials) > 0 {
		if path := existingSiteFaviconPath(frontendDir, "site-initial-"+initials[:1]+"-v1-16.png"); path != "" {
			return path
		}
	}

	return defaultSiteFaviconPath
}

func existingSiteFaviconPath(frontendDir string, fileName string) string {
	if fileName == "" || !safeSiteFaviconFilename.MatchString(fileName) || filepath.Base(fileName) != fileName {
		return ""
	}
	diskPath := filepath.Join(frontendDir, "icons", "site_favicons", fileName)
	if info, err := os.Lstat(diskPath); err == nil && info.Mode().IsRegular() {
		return "/frontend/icons/site_favicons/" + fileName
	}
	return ""
}

func siteNameInitials(siteName string) string {
	var initials strings.Builder
	for _, word := range strings.Fields(strings.TrimSpace(siteName)) {
		for _, value := range word {
			if !unicode.IsLetter(value) {
				continue
			}
			initial := unicode.ToLower(value)
			if initial < 'a' || initial > 'z' {
				break
			}
			initials.WriteRune(initial)
			break
		}
	}
	return initials.String()
}
