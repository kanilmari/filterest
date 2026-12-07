// seo_meta_builder.go
// Helpers for generating SEO metadata (title, description, og: tags) for dynamic table and
// app pages. Shares shell Home translations, the site's share image and the resolved site favicon.
// Keeps previews aligned with site identity without reading row content; Home presentation selects the description policy.
package router

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dataset_routes"
	frontendassets "easelect/backend/core_components/frontend_assets"
	"easelect/backend/core_components/lang"
	productidentity "easelect/backend/core_components/product_identity"
)

// pageMeta holds all SEO-relevant fields that are injected into the
// index.html Go template alongside the existing indexTemplateData fields.
type pageMeta struct {
	frontendassets.SiteFaviconData
	ShellBoot                         frontendassets.ShellBootData
	PrivateFrontendExtensionModuleURL string
	PageTitle                         string // <title> tag content
	MetaDescription                   string // <meta name="description">
	CanonicalURL                      string // <link rel="canonical">
	OGTitle                           string // og:title
	OGDescription                     string // og:description
	OGType                            string // og:type  (website)
	OGURL                             string // og:url
	OGImage                           string // og:image and twitter:image (absolute URL)
	OGImageWidth                      int    // known pixel width of OGImage; zero omits both dimensions
	OGImageHeight                     int    // known pixel height of OGImage
	TwitterCard                       string // summary, or summary_large_image for a share image
	SiteName                          string // og:site_name and title suffix
	OGLocale                          string // og:locale (e.g. fi_FI, en_US)
	LangCode                          string // negotiated language code for <html lang="">
	// Language versions of this page (WL175, D3, K44): one address per published
	// language plus x-default, and their Open Graph locales.
	Alternates         []pageAlternate
	OGLocaleAlternates []string
	// FeedURL is the site's RSS feed in the page's language (public_feed.go); the
	// template names it only on a page search engines may list, as the feed exists then.
	FeedURL string
}

// pageAlternate is one <link rel="alternate" hreflang> of a page.
type pageAlternate struct {
	Lang string
	URL  string
}

// isIndexingAllowed reports whether search engines may index the site. It is
// false whenever that cannot be known: robots.txt, the sitemap and every page
// then keep search engines out until the settings can be read again.
func isIndexingAllowed() bool {
	allowed, known := readIndexingPolicy()
	return allowed && known
}

// readIndexingPolicy reads system_config's 'allow_search_indexing' and
// 'login_to_browse'. Indexing is blocked when:
//   - allow_search_indexing is explicitly set to false, OR
//   - login_to_browse is true (content is behind authentication).
//
// A setting that does not exist leaves indexing allowed, as before; a setting
// that cannot be read answers known=false, so a database failure can no longer
// open a closed site to search engines.
func readIndexingPolicy() (allowed bool, known bool) {
	return readIndexingPolicyContext(context.Background())
}

// readIndexingPolicyContext is readIndexingPolicy bounded by ctx: a setting that
// cannot be read in time counts as unknown.
func readIndexingPolicyContext(ctx context.Context) (allowed bool, known bool) {
	if backend.Db == nil {
		return true, true
	}
	for _, setting := range []struct {
		key     string
		query   string
		blocked bool // the value that keeps search engines out
	}{
		{"allow_search_indexing", `SELECT boolean_value FROM system_config WHERE key = 'allow_search_indexing'`, false},
		{"login_to_browse", `SELECT boolean_value FROM system_config WHERE key = 'login_to_browse'`, true},
	} {
		var value sql.NullBool
		err := backend.Db.QueryRowContext(ctx, setting.query).Scan(&value)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			continue
		case err != nil:
			log.Printf("\033[31m[seo] indexing setting %s unreadable; search engines kept out: %v\033[0m", setting.key, err)
			return false, false
		case value.Valid && value.Bool == setting.blocked:
			return false, true
		}
	}
	return true, true
}

// resolvePageMeta inspects the request URL and returns SEO metadata.
// It tries to match the first URL segment to a dataset name and fetch
// translated titles/descriptions from system_lang_keys.
func resolvePageMeta(r *http.Request) pageMeta {
	segment := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/"), "/", 2)[0]
	dataset, exists := resolveDocumentDataset(segment)
	if !exists || segment == "admin" {
		return resolvePageMetaForDataset(r, nil)
	}
	return resolvePageMetaForDataset(r, &dataset)
}

// resolvePageMetaForDataset uses the exact pool rootHandler already authorized.
// Re-resolving its name here could select a different UID after an alias change.
// A generic or sign-in shell supplies nil and publishes only site metadata.
func resolvePageMetaForDataset(r *http.Request, dataset *dataset_routes.DatasetNamePool) pageMeta {
	siteName := resolvePageSiteName(r)
	// One language for the whole page, negotiated against the site's own enabled
	// languages and default (an explicit ?lang= first, then the browser's
	// weighted preferences), the same as the recovery and sign-in copy.
	language := lang.ResolvePageLanguage(r)
	shellBoot := frontendassets.NewShellBootData(r, language)
	favicon := frontendassets.NewSiteFaviconData(localFrontendDir, siteName, configuredFaviconReader(r.Context(), backend.Db))
	baseURL := resolveBaseURL(r)
	canonicalPath := r.URL.Path

	meta := pageMeta{
		SiteFaviconData:                   favicon,
		ShellBoot:                         shellBoot,
		PrivateFrontendExtensionModuleURL: productidentity.FrontendExtensionModuleURL(),
		PageTitle:                         siteName,
		MetaDescription:                   siteName,
		CanonicalURL:                      baseURL + canonicalPath,
		OGTitle:                           siteName,
		OGDescription:                     siteName,
		OGType:                            "website",
		OGURL:                             baseURL + canonicalPath,
		OGImage:                           baseURL + favicon.Favicon128Path,
		TwitterCard:                       "summary",
		SiteName:                          siteName,
		OGLocale:                          langToLocale(language),
		LangCode:                          language,
	}
	// Missing variants retain the resolver's original image; do not claim 128 px
	// dimensions for a 16 px or administrator-supplied PNG of unknown size.
	if strings.HasSuffix(favicon.Favicon128Path, "-128.png") {
		meta.OGImageWidth, meta.OGImageHeight = 128, 128
	}
	// K68: the site's share image, when one is set, replaces the icon on every page
	// that has no picture of its own. Without it, or when it cannot be read, previews
	// keep the icon exactly as before.
	applyShareImage(&meta, baseURL, backend.SiteShareImageVariantKey(readSiteShareImageForPage(r)))

	if dataset == nil {
		preset := "default"
		if presentation, _, err := backend.ReadFrontPagePresentation(r.Context(), backend.Db); err == nil {
			preset = presentation.TextStyle.Preset
		}
		meta.MetaDescription = sitePreviewDescription(siteName, shellBoot.Texts, preset)
		meta.OGDescription = meta.MetaDescription
		return meta
	}

	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "" {
		return meta
	}
	segments := strings.SplitN(path, "/", 3)
	datasetName := dataset.DatasetName
	canonicalPath = buildCanonicalDatasetPath(dataset.PreferredName, segments)
	meta.CanonicalURL = baseURL + canonicalPath
	meta.OGURL = meta.CanonicalURL

	title := resolveDatasetTabTitle(datasetName, dataset.TableUID, language)

	// Fetch description / search slogan
	sloganKey := "search_slogan_" + datasetName
	description := fetchTranslation(sloganKey, language)
	if description == "" {
		// Fallback: use table description from system_db_tables
		description = fetchDatasetDescription(dataset.TableUID)
	}
	if description == "" {
		description = title
	}
	if description == "" {
		description = siteName
	}

	meta.PageTitle = composeBrowserTabTitle("", title, siteName)
	meta.MetaDescription = description
	meta.OGTitle = title
	meta.OGDescription = description
	meta.OGType = "website"
	// K68: a dataset's own share image comes before the site's for its pages.
	applyShareImage(&meta, baseURL, readDatasetShareImageForPage(r, dataset.TableUID))

	// A row address (/{dataset}/{id}-{slug}) still gets the dataset's head here.
	// This function does not read rows: an earlier version printed the row's
	// header column with no rights or row rule (WL140). The article's own head is
	// added afterwards by applyArticleHead, from resolveArticleDocument, which reads
	// the row only as the signed-out visitor through the canonical row reader and
	// its rights, presentation and visibility checks (WL175).

	return meta
}

// applyArticleHead replaces the dataset head with the article's own: its title
// first in the browser tab, its description, its picture, og:type article and
// the address in the language the opener asked for, which stays og:url while
// applyLanguageAddresses decides the canonical one. Everything comes from the
// visitor's read.
func applyArticleHead(meta *pageMeta, document articleDocument, baseURL string) {
	article := document.article
	datasetTitle := meta.OGTitle
	if article.Title != "" {
		meta.PageTitle = composeBrowserTabTitle(article.Title, datasetTitle, meta.SiteName)
		meta.OGTitle = article.Title
	}
	if description := articleExcerpt(article.Description, 300); description != "" {
		meta.MetaDescription = description
		meta.OGDescription = description
	} else if article.Title != "" {
		meta.MetaDescription = article.Title
		meta.OGDescription = article.Title
	}
	meta.OGType = "article"
	if document.openedPath != "" {
		meta.CanonicalURL = baseURL + document.openedPath
		meta.OGURL = meta.CanonicalURL
	}
	if image := absoluteSiteURL(baseURL, article.ImagePath); image != "" {
		meta.OGImage = image
		meta.OGImageWidth, meta.OGImageHeight = 0, 0
		// An article picture has no known frame, so its card stays the small one it always was.
		meta.TwitterCard = "summary"
	}
}

// siteShareImageReader is the settings read behind readSiteShareImageForPage, named
// so a test can answer it without a database.
var siteShareImageReader = backend.ReadSiteShareImage

// datasetShareImageReader answers a dataset's cropped share image; a test answers it in memory.
var datasetShareImageReader = backend.ReadDatasetShareImageVariantKey

// readDatasetShareImageForPage answers the storage key of the dataset's cropped share
// image, or "" when it has none or it cannot be read: the site's image or icon then stays.
func readDatasetShareImageForPage(r *http.Request, tableUID int) string {
	ctx := context.Background()
	if r != nil {
		ctx = r.Context()
	}
	key, err := datasetShareImageReader(ctx, backend.Db, tableUID)
	if err != nil {
		return ""
	}
	return key
}

// readSiteShareImageForPage answers the site's share image, or nil when none is set
// or the setting cannot be read: a page head never fails for it, and the Home
// settings screen reports a malformed setting instead.
func readSiteShareImageForPage(r *http.Request) *backend.SiteShareImage {
	ctx := context.Background()
	if r != nil {
		ctx = r.Context()
	}
	image, err := siteShareImageReader(ctx, backend.Db)
	if err != nil {
		return nil
	}
	return image
}

// applyShareImage points og:image and twitter:image at a cropped share image
// (storage key of its 1200×630 variant) and states its frame. An empty key, or a crop
// that is not on disk, changes nothing, so the head keeps the next picture in line
// instead of advertising one storage would answer 404 for.
func applyShareImage(meta *pageMeta, baseURL, variantKey string) {
	if variantKey == "" || !shareImageStored(variantKey) {
		return
	}
	meta.OGImage = baseURL + "/storage/" + variantKey
	meta.OGImageWidth, meta.OGImageHeight = backend.ShareImageWidth, backend.ShareImageHeight
	meta.TwitterCard = "summary_large_image"
}

// browserTabTitleSeparator joins the parts of the browser tab title.
// Its frontend twin is BROWSER_TAB_TITLE_SEPARATOR in
// app/frontend/core_components/navigation/nav_engine/browser_tab_title_writer.js.
const browserTabTitleSeparator = " — "

// resolveDatasetTabTitle answers what the application's own tab calls this dataset.
// Between the translated interface copy and the first-load browser tab title.
// Why: the browser tab must open with the words the tab bar prints, and the tab bar
// labels a dataset tab by the language key that is the dataset's own name
// (main_tab_lang_keys.js). The remaining steps are the fallback chain for an
// installation that has not translated that label, in the same order as
// resolveTabTitleForBrowserTab in
// app/frontend/core_components/navigation/nav_engine/browser_tab_title_writer.js.
func resolveDatasetTabTitle(datasetName string, tableUID int, lang string) string {
	return datasetTabTitleFrom(datasetName, tableUID, lang, datasetTitleTranslationReader, datasetDisplayNameReader)
}

// datasetTabTitleFrom is resolveDatasetTabTitle with the reads its caller chooses,
// for a document whose reads share one deadline (public_feed.go).
func datasetTabTitleFrom(datasetName string, tableUID int, lang string,
	translation func(langKey, language string) string, displayName func(tableUID int) string) string {
	if title := translation(mainTabLangKey(datasetName), lang); title != "" {
		return title
	}
	if title := translation(datasetName+"_front_page", lang); title != "" {
		return title
	}
	if title := displayName(tableUID); title != "" {
		return title
	}
	return humanizeDatasetNameForTitle(datasetName)
}

// The dataset title sources this package reads, named so a test can answer them without a
// database, the same way configuredSiteNameReader does for the site identity.
var (
	datasetTitleTranslationReader = fetchTranslation
	datasetDisplayNameReader      = fetchDatasetDisplayName
)

// mainTabLangKeyOverrides lists the tabs whose visible label comes from a different
// language key than the tab's own name. Everything else is labelled by its own name.
// Its frontend twin is MAIN_TAB_LANG_KEY_OVERRIDES in
// app/frontend/core_components/navigation/main_tabs/main_tab_lang_keys.js, and both are
// checked against the same examples in
// app/testing/shared_contracts/site_name_in_title_examples.json.
var mainTabLangKeyOverrides = map[string]string{
	// The people dataset is named system_users, but its tab says "Users".
	"system_users": "users",
	// The account view is named user, but its tab says "Account".
	"user": "account",
}

// mainTabLangKey answers which language key the application's own tab bar prints for
// one tab. Its frontend twin is getMainTabLangKey in main_tab_lang_keys.js.
func mainTabLangKey(tabIdentity string) string {
	identity := strings.TrimSpace(tabIdentity)
	if identity == "" {
		return ""
	}
	if labelKey, overridden := mainTabLangKeyOverrides[identity]; overridden {
		return labelKey
	}
	return identity
}

// humanizeDatasetNameForTitle turns a raw dataset name into readable copy.
// Its frontend twin is humanizeDatasetNameForTitle in
// app/frontend/core_components/navigation/nav_engine/browser_tab_title_writer.js.
func humanizeDatasetNameForTitle(datasetName string) string {
	readable := strings.ReplaceAll(datasetName, "_", " ")
	return strings.Title(readable) //nolint:staticcheck
}

// composeBrowserTabTitle joins the first-load browser tab title in the order the
// application keeps after it takes the title over: the open article, then the
// application tab's own label, then the site name. Empty parts are dropped. The
// server itself always passes an empty article title, because it never reads a row
// before authorisation (WL140); the parameter keeps the twin and the shared
// examples in step.
// Its frontend twin is composeBrowserTabTitle in
// app/frontend/core_components/navigation/nav_engine/browser_tab_title_writer.js.
func composeBrowserTabTitle(articleTitle string, tabTitle string, siteName string) string {
	readableTabTitle := strings.TrimSpace(tabTitle)
	readableSiteName := strings.TrimSpace(siteName)
	sitePart := readableSiteName
	if titleAlreadyOpensWithSiteName(readableTabTitle, readableSiteName) {
		sitePart = ""
	}

	parts := make([]string, 0, 3)
	for _, part := range []string{strings.TrimSpace(articleTitle), readableTabTitle, sitePart} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, browserTabTitleSeparator)
}

// titleAlreadyOpensWithSiteName tells whether a title already opens with the site's own
// name, so the tab title must not name the site a second time.
//
// The name counts as repeated only at the very start of the title, compared without case
// or surrounding whitespace, and only when the title either ends there or continues with
// something that is not a letter or a digit. That keeps a longer word such as
// "Serlogistics" a different word, and leaves a site name in the middle of a title alone.
//
// Its frontend twin is titleAlreadyOpensWithSiteName in
// app/frontend/core_components/state_stores/site_identity_reader.js. Both are checked
// against the same examples in
// app/testing/shared_contracts/site_name_in_title_examples.json, so the pair cannot
// drift apart silently.
func titleAlreadyOpensWithSiteName(title string, siteName string) bool {
	readableTitle := []rune(strings.TrimSpace(title))
	readableSiteName := []rune(strings.TrimSpace(siteName))
	if len(readableTitle) == 0 || len(readableSiteName) == 0 {
		return false
	}
	if len(readableTitle) < len(readableSiteName) {
		return false
	}
	if !strings.EqualFold(string(readableTitle[:len(readableSiteName)]), string(readableSiteName)) {
		return false
	}
	if len(readableTitle) == len(readableSiteName) {
		return true
	}
	characterAfterSiteName := readableTitle[len(readableSiteName)]
	return !unicode.IsLetter(characterAfterSiteName) && !unicode.IsDigit(characterAfterSiteName)
}

// resolvePageSiteName returns the browser-facing site name for SEO metadata.
// The administrator-owned First Run value wins over deployment and host fallbacks.
// Why: the chosen site identity must replace Filterest and legacy domain branding.
func resolvePageSiteName(r *http.Request) string {
	ctx := context.Background()
	if r != nil {
		ctx = r.Context()
	}
	if siteName := configuredSiteNameReader(ctx, backend.Db); siteName != "" {
		return siteName
	}
	if r != nil {
		if host := normalizePageDisplayHost(r.Header.Get("X-Forwarded-Host")); host != "" {
			return host
		}
		if host := normalizePageDisplayHost(r.Host); host != "" {
			return host
		}
	}

	return getSiteName()
}

// normalizePageDisplayHost formats a host header for page title and OG metadata.
// Between proxy/client host headers and template values it strips ports and commas.
// Why: titles should say filterest.com, not filterest.com:443 or stale env branding.
func normalizePageDisplayHost(rawHost string) string {
	host := strings.TrimSpace(rawHost)
	if host == "" {
		return ""
	}
	if firstHost, _, found := strings.Cut(host, ","); found {
		host = strings.TrimSpace(firstHost)
	}
	if splitHost, _, err := net.SplitHostPort(host); err == nil {
		host = splitHost
	}
	host = strings.Trim(host, "[]")
	host = strings.TrimSuffix(host, ".")
	return strings.ToLower(strings.TrimSpace(host))
}

// buildCanonicalDatasetPath preserves the accepted pool's preferred name and row suffix.
func buildCanonicalDatasetPath(publicName string, segments []string) string {
	if publicName == "" {
		return "/"
	}

	path := "/" + publicName
	if len(segments) >= 2 && segments[1] != "" {
		path += "/" + segments[1]
	}
	return path
}

// langToLocale maps canonical shell and legacy dataset codes to Open Graph locales.
func langToLocale(lang string) string {
	switch lang {
	case "fi":
		return "fi_FI"
	case "ch", "zh-CN":
		return "zh_CN"
	case "zh-TW":
		return "zh_TW"
	case "zh-HK":
		return "zh_HK"
	case "yue":
		return "yue_HK"
	case "ja":
		return "ja_JP"
	default:
		return "en_US"
	}
}

// resolveBaseURL builds the scheme+host for canonical URLs and preview links.
//
// BASE_URL decides when it is set, and a deployed site sets it. Without it the
// request decides, and then a forwarded header is only as trustworthy as
// whoever can send it: a request that reaches the application directly, or
// through a proxy that passes the header on unchanged, used to choose the host
// this page advertises to search engines and link previews. So the scheme must
// be one of the two it can be, and a forwarded host is honoured only when the
// installation names it in TRUSTED_FORWARDED_HOSTS. A proxy that rewrites the
// Host header needs BASE_URL, or that setting.
func resolveBaseURL(r *http.Request) string {
	// Allow override via environment variable (useful for canonical URLs)
	if base := os.Getenv("BASE_URL"); base != "" {
		return strings.TrimRight(base, "/")
	}

	scheme := "https"
	if r.TLS == nil {
		// Check X-Forwarded-Proto (behind reverse proxy like Traefik)
		scheme = "http"
		if forwardedScheme := forwardedRequestScheme(r.Header.Get("X-Forwarded-Proto")); forwardedScheme != "" {
			scheme = forwardedScheme
		}
	}

	host := r.Host
	if trustedHost := trustedForwardedHost(r.Header.Get("X-Forwarded-Host")); trustedHost != "" {
		host = trustedHost
	}
	if normalizedHost := normalizeCanonicalHost(host, scheme); normalizedHost != "" {
		host = normalizedHost
	}

	return scheme + "://" + host
}

// forwardedRequestScheme returns http or https from a forwarded scheme header,
// and an empty string for anything else, so a crafted value cannot be pasted
// into the address this page publishes. A proxy chain sends a list, whose first
// entry is the client's own.
func forwardedRequestScheme(rawScheme string) string {
	candidate := rawScheme
	if firstScheme, _, found := strings.Cut(candidate, ","); found {
		candidate = firstScheme
	}
	switch strings.ToLower(strings.TrimSpace(candidate)) {
	case "http":
		return "http"
	case "https":
		return "https"
	}
	return ""
}

// trustedForwardedHost returns the forwarded host only when the installation
// has named it in TRUSTED_FORWARDED_HOSTS, a comma-separated list written
// exactly as the proxy forwards it, port included. An unset or empty setting
// trusts no forwarded host, which is the safe default: the request's own Host
// header is used instead.
func trustedForwardedHost(rawHost string) string {
	candidate := rawHost
	if firstHost, _, found := strings.Cut(candidate, ","); found {
		candidate = firstHost
	}
	candidate = strings.TrimSpace(candidate)
	if candidate == "" {
		return ""
	}
	for _, trustedHost := range strings.Split(os.Getenv("TRUSTED_FORWARDED_HOSTS"), ",") {
		trustedHost = strings.TrimSpace(trustedHost)
		if trustedHost != "" && strings.EqualFold(trustedHost, candidate) {
			return candidate
		}
	}
	return ""
}

// normalizeCanonicalHost formats host headers for canonical URLs and OG links.
// Between proxy host metadata and SEO URL output it removes only default ports.
// Why: production URLs should avoid :443/:80 while local dev ports stay intact.
func normalizeCanonicalHost(rawHost string, scheme string) string {
	host := strings.TrimSpace(rawHost)
	if host == "" {
		return ""
	}
	if firstHost, _, found := strings.Cut(host, ","); found {
		host = strings.TrimSpace(firstHost)
	}

	splitHost, port, err := net.SplitHostPort(host)
	if err != nil {
		return normalizePageDisplayHost(host)
	}

	displayHost := normalizePageDisplayHost(splitHost)
	if displayHost == "" {
		return ""
	}
	if port == "" || isDefaultSchemePort(scheme, port) {
		return displayHost
	}
	if strings.Contains(displayHost, ":") && !strings.HasPrefix(displayHost, "[") {
		displayHost = "[" + displayHost + "]"
	}
	return displayHost + ":" + port
}

// isDefaultSchemePort reports whether a port is implicit for a URL scheme.
// Between canonical host normalization and request-derived schemes it keeps URL output tidy.
// Why: canonical links should not include default HTTP/HTTPS ports.
func isDefaultSchemePort(scheme string, port string) bool {
	switch strings.ToLower(strings.TrimSpace(scheme)) {
	case "https":
		return port == "443"
	case "http":
		return port == "80"
	default:
		return false
	}
}

// fetchTranslation retrieves the copy one language is served for one key, from
// the site's language registry (its own column or the normalized translations).
func fetchTranslation(langKey string, language string) string {
	return lang.ReadDisplayTranslation(language, langKey)
}

// fetchDatasetDisplayName retrieves the administrator-given display name from
// system_db_tables, the same value the frontend reads from its table_specs cache.
func fetchDatasetDisplayName(tableUID int) string {
	if backend.Db == nil || tableUID <= 0 {
		return ""
	}
	var displayName sql.NullString
	err := backend.Db.QueryRow(`SELECT display_name FROM system_db_tables WHERE table_uid = $1`, tableUID).Scan(&displayName)
	if err != nil || !displayName.Valid {
		return ""
	}
	return strings.TrimSpace(displayName.String)
}

// fetchDatasetDescription retrieves the description column from system_db_tables.
func fetchDatasetDescription(tableUID int) string {
	if backend.Db == nil || tableUID <= 0 {
		return ""
	}
	var desc sql.NullString
	err := backend.Db.QueryRow(`SELECT description FROM system_db_tables WHERE table_uid = $1`, tableUID).Scan(&desc)
	if err != nil {
		return ""
	}
	if desc.Valid {
		return strings.TrimSpace(desc.String)
	}
	return ""
}

// shareImageStored reports whether storage can deliver a share image's crop: it opens
// the file the same contained way storage delivery does and needs a regular file. The
// original is never a fallback.
func shareImageStored(variantKey string) bool {
	if localStorageDir == "" {
		return false
	}
	file, err := openContainedStorageFile(localStorageDir, filepath.Clean(filepath.FromSlash(variantKey)))
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	return err == nil && info.Mode().IsRegular()
}
