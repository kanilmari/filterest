// public_article_document.go
// Decides what an article address (/{dataset}/{id}-{words}) answers before the page is printed.
// Between rootHandler's dataset authorisation and the visitor reader in system_table_tools.
// Exists so each article has its own title, description, picture and one canonical address (WL175, K428).
package router

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"easelect/backend/core_components/dataset_routes"
	"easelect/backend/core_components/lang"
	e_sessions "easelect/backend/core_components/sessions"
	"easelect/backend/core_components/system_table_tools"
)

// articleDocumentOutcome is what an address answers once its article was looked up.
type articleDocumentOutcome int

const (
	// articleDocumentNone: the dataset's own address, a site behind sign-in, a
	// method other than GET or HEAD, or a read that could not finish. The page
	// keeps the dataset's own head, as before articles were read.
	articleDocumentNone articleDocumentOutcome = iota
	// articleDocumentFound: the page carries the article's own head.
	articleDocumentFound
	// articleDocumentRedirect: the address names a readable article but not by
	// its canonical words; the answer is a permanent redirect to them.
	articleDocumentRedirect
	// articleDocumentNotFound: no row the signed-out visitor may read has this id,
	// or the address under the dataset is not a row address at all.
	articleDocumentNotFound
)

// articleDocument is the decision for one article address.
type articleDocument struct {
	outcome    articleDocumentOutcome
	article    system_table_tools.PublicArticle
	openedPath string              // the article's path (and ?lang=) in the language the opener asked for
	location   string              // redirect target, with the request's own query kept
	languages  *lang.PageLanguages // the site's languages, when the lookup read them
}

// pageLanguagesOf answers the site's languages, reusing the article lookup's read.
func (document articleDocument) pageLanguagesOf(r *http.Request) lang.PageLanguages {
	if document.languages != nil {
		return *document.languages
	}
	return pageLanguagesReader(r.Context())
}

// The reads an article address makes, named so tests can answer them without a database.
var (
	publicArticleReader    = system_table_tools.ReadPublicArticle
	pageLanguagesReader    = lang.ReadPageLanguages
	requestIsSignedInCheck = requestIsSignedIn
)

// resolveArticleDocument reads the article an address names, always as the
// signed-out visitor and only on a site visitors may browse without signing in.
// The page shows public content only, so the requester's own rights never widen
// it (WL140); a signed-in person sees the rest in the application itself.
//
// The expected words are the title's in the address language: an explicit
// enabled ?lang= value, otherwise the site's default language. Words built from
// the title in any enabled language are accepted without a redirect, because
// the application writes the reader's own language into the address; anything
// else, or no words, is redirected permanently to the expected words. Which
// address the page then declares canonical is applyLanguageAddresses' answer.
// Any other address under the dataset, except its list, answers "not found"
// without a read.
func resolveArticleDocument(r *http.Request, dataset *dataset_routes.DatasetNamePool, loginToBrowse bool, pageLanguage string) articleDocument {
	if dataset == nil || loginToBrowse || r.Method != http.MethodGet && r.Method != http.MethodHead {
		return articleDocument{}
	}
	_, rowSegment, isAddress := datasetAddressRowSegment(r.URL.Path)
	if !isAddress {
		// /travel_info/abc or /travel_info/12-words/more names nothing. It answers
		// like a missing row, so a made-up address is neither a copy of the list
		// nor a page search engines index as its own canonical one.
		return articleDocument{outcome: articleDocumentNotFound}
	}
	if rowSegment == "" {
		return articleDocument{} // the dataset's own address: its list
	}
	rowID, incomingWords, _ := dataset_routes.ParseArticleRowSegment(rowSegment)
	languages := pageLanguagesReader(r.Context())
	addressLanguage := explicitAddressLanguage(r, languages)
	slugLanguage := addressLanguage
	if slugLanguage == "" {
		slugLanguage = languages.Default
	}
	article, status := publicArticleReader(r.Context(), system_table_tools.PublicArticleDataset{
		TableUID: dataset.TableUID, Name: dataset.DatasetName, PreferredName: dataset.PreferredName,
	}, rowID, pageLanguage)
	switch status {
	case system_table_tools.PublicArticleNotFound:
		return articleDocument{outcome: articleDocumentNotFound, languages: &languages}
	case system_table_tools.PublicArticleFound:
	default:
		return articleDocument{}
	}

	expectedWords, titled := article.Slugs[slugLanguage]
	if !titled {
		expectedWords = article.Slugs[pageLanguage]
	}
	openedPath := "/" + url.PathEscape(dataset.PreferredName) + "/" + rowID
	if expectedWords != "" {
		openedPath += "-" + expectedWords
	}
	if addressLanguage != "" {
		openedPath += "?lang=" + url.QueryEscape(addressLanguage)
	}
	document := articleDocument{outcome: articleDocumentFound, article: article, openedPath: openedPath, languages: &languages}

	if len(article.Slugs) == 0 {
		// No title the server can read: the words cannot be judged, so none is
		// redirected and the canonical address is the bare row id.
		return document
	}
	// Equal words, including no words for a title with no Latin letters, need no redirect.
	if incomingWords == expectedWords {
		return document
	}
	if incomingWords != "" {
		for _, words := range article.Slugs {
			if incomingWords == words {
				return document
			}
		}
	}
	// The redirect names the dataset by its preferred name too, so an alias with
	// stale words reaches the canonical address in one step.
	location := "/" + url.PathEscape(dataset.PreferredName) + "/" + rowID
	if expectedWords != "" {
		location += "-" + expectedWords
	}
	if r.URL.RawQuery != "" {
		location += "?" + r.URL.RawQuery
	}
	if location == r.URL.RequestURI() {
		// Never redirect an address to itself, whatever the words turned out to be.
		return document
	}
	document.outcome = articleDocumentRedirect
	document.location = location
	return document
}

// datasetAddressRowSegment reads which address below a dataset a path names,
// ignoring slashes around it. The dataset's own address answers an empty row
// segment; a single valid row segment (dataset_routes.ParseArticleRowSegment)
// answers that segment; anything else is no address (isAddress false). The
// browsing-mode guard (BrowsingDocumentAllowed) and the article lookup share
// it, so both agree on which dataset addresses exist.
func datasetAddressRowSegment(path string) (datasetSegment, rowSegment string, isAddress bool) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	switch {
	case parts[0] == "":
		return "", "", false
	case len(parts) == 1:
		return parts[0], "", true
	case len(parts) == 2:
		if _, _, ok := dataset_routes.ParseArticleRowSegment(parts[1]); ok {
			return parts[0], parts[1], true
		}
	}
	return parts[0], "", false
}

// explicitAddressLanguage is the ?lang= value when it names a published
// language exactly; any other value leaves the address without a language of
// its own. The browser application applies the same rule.
func explicitAddressLanguage(r *http.Request, languages lang.PageLanguages) string {
	requested := strings.TrimSpace(r.URL.Query().Get("lang"))
	if requested != "" && languages.Publishes(requested) {
		return requested
	}
	return ""
}

// requestIsSignedIn reports whether the request belongs to a person who signed
// in, as opposed to the signed-out visitor identity rootHandler gives guests.
func requestIsSignedIn(r *http.Request) bool {
	userID, err := e_sessions.GetUserIDFromSession(r)
	return err == nil && userID > 1
}

// articleExcerpt shortens plain text for a description tag: whole words, at
// most limit characters, with an ellipsis when cut.
func articleExcerpt(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	cut := limit
	for cut > limit/2 && !unicode.IsSpace(runes[cut]) {
		cut--
	}
	if cut <= limit/2 {
		cut = limit
	}
	return strings.TrimRightFunc(string(runes[:cut]), func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) }) + "…"
}

// absoluteSiteURL turns a site path into an absolute address on the canonical
// origin; an absolute address stays as it is.
func absoluteSiteURL(baseURL, path string) string {
	switch {
	case path == "":
		return ""
	case strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://"):
		return path
	case strings.HasPrefix(path, "//"):
		return "https:" + path
	case strings.HasPrefix(path, "/"):
		return baseURL + path
	default:
		return baseURL + "/" + path
	}
}

// canonicalAddressLanguage chooses which of a page's language versions is its
// canonical address: the first preference that is a version, otherwise the first
// version in the site's order. "" means the page has no language versions and
// its unqualified address is canonical. The preferences are the language the
// page is shown in, for an article the language its title fell back to, and the
// site's default; the default alone names the x-default version.
func canonicalAddressLanguage(versions []string, preferences ...string) string {
	for _, preference := range preferences {
		for _, version := range versions {
			if strings.EqualFold(version, preference) {
				return version
			}
		}
	}
	if len(versions) > 0 {
		return versions[0]
	}
	return ""
}

// articleVersions are the languages an article has an address of its own in, in
// the site's order: the address languages whose page shows a title written in them.
func articleVersions(article system_table_tools.PublicArticle, languages lang.PageLanguages) []string {
	var versions []string
	for _, code := range languages.AddressLanguages() {
		if slices.Contains(article.TitleVersions, code) {
			versions = append(versions, code)
		}
	}
	return versions
}

// applyLanguageAddresses gives a page its language addresses (owner decisions D3
// and K44): every published language has its own address (?lang=xx, and for an
// article that language's words) when there are at least two, and a page is
// canonical at the version it shows, also when the address it was opened at
// names no language and keeps the visitor's negotiated one. x-default is the
// default language's version, so every hint names the same addresses. An article
// has only the versions its title exists in; a page with fewer than two versions
// gets no alternates. og:url stays the address in the language the opener asked for.
func applyLanguageAddresses(meta *pageMeta, r *http.Request, document articleDocument, languages lang.PageLanguages, baseURL string) {
	meta.FeedURL = publicFeedAddressFor("", meta.LangCode, languages)
	path := strings.SplitN(meta.CanonicalURL, "?", 2)[0]
	versions := languages.AddressLanguages()
	preferences := []string{meta.LangCode, languages.Default}
	addressIn := func(code string) string { return withAddressLanguage(path, code, nil) }
	if document.outcome == articleDocumentFound {
		openedPath := strings.SplitN(document.openedPath, "/", 3)
		if len(openedPath) < 3 {
			return
		}
		article := document.article
		versions = articleVersions(article, languages)
		preferences = []string{meta.LangCode, article.TitleLanguage, languages.Default}
		// Without versions the unqualified address carries the words
		// resolveArticleDocument expects there, so it answers without a redirect.
		wordsLanguage := languages.Default
		if _, titled := article.Slugs[wordsLanguage]; !titled {
			wordsLanguage = meta.LangCode
		}
		addressIn = func(code string) string {
			return baseURL + articleAddressFor(openedPath[1], article, code, wordsLanguage)
		}
	} else if addressLanguage := explicitAddressLanguage(r, languages); addressLanguage != "" {
		meta.OGURL = addressIn(addressLanguage)
	}
	meta.CanonicalURL = addressIn(canonicalAddressLanguage(versions, preferences...))
	if len(versions) < 2 {
		return
	}
	for _, code := range versions {
		meta.Alternates = append(meta.Alternates, pageAlternate{Lang: code, URL: addressIn(code)})
	}
	meta.Alternates = append(meta.Alternates, pageAlternate{Lang: "x-default",
		URL: addressIn(canonicalAddressLanguage(versions, languages.Default))})
	applyLocaleAlternates(meta, versions)
}

// articleAddressFor is an article's address in one language, given the escaped
// dataset segment: that language's words and ?lang=, or with "" the unqualified
// address with the words of the site's default language (K428, D3). Lists, the
// sitemap and language alternates all build article links here.
func articleAddressFor(datasetSegment string, article system_table_tools.PublicArticle, addressLanguage, defaultLanguage string) string {
	language := addressLanguage
	if language == "" {
		language = defaultLanguage
	}
	path := "/" + datasetSegment + "/" + article.ID
	if words := article.Slugs[language]; words != "" {
		path += "-" + words
	}
	if addressLanguage != "" {
		path += "?lang=" + url.QueryEscape(addressLanguage)
	}
	return path
}

func applyLocaleAlternates(meta *pageMeta, versions []string) {
	for _, code := range versions {
		if locale := langToLocale(code); locale != meta.OGLocale {
			meta.OGLocaleAlternates = append(meta.OGLocaleAlternates, locale)
		}
	}
}
