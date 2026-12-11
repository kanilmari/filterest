// public_articles_page_test.go
// Pins the plain article pages (/articles, /articles/{dataset}) and the language addresses of page heads.
// The visitor reads are stubbed; their rights are proven against PostgreSQL in system_table_tools.
package router

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"easelect/backend/core_components/dataset_routes"
	"easelect/backend/core_components/lang"
	"easelect/backend/core_components/system_table_tools"
)

func setupPlainArticlePages(t *testing.T, loginToBrowse bool, count int) {
	t.Helper()
	setupArticleSite(t, loginToBrowse)
	// The plain pages are printed inside the application document (K66).
	useRealIndexTemplate(t)
	original := publicArticlesLoginToBrowse
	publicArticlesLoginToBrowse = func() (bool, error) { return loginToBrowse, nil }
	t.Cleanup(func() { publicArticlesLoginToBrowse = original })
	stubPlainArticleLists(t, count)
}

// stubPlainArticleLists answers the visitor reads with one published dataset of `count` articles.
func stubPlainArticleLists(t *testing.T, count int) {
	t.Helper()
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) {
		return []system_table_tools.PublicArticleDataset{{TableUID: 7, Name: "app_service_catalog", PreferredName: "service_catalog"}}, nil
	}
	publicArticlesListReader = func(_ context.Context, _ system_table_tools.PublicArticleDataset, offset, size int, _ string) ([]system_table_tools.PublicArticle, bool, error) {
		var page []system_table_tools.PublicArticle
		for id := offset; id < count && len(page) < size; id++ {
			page = append(page, system_table_tools.PublicArticle{ID: strconv.Itoa(1000 - id), Title: "Article <" + strconv.Itoa(id) + ">",
				Description: "About it.", Slugs: map[string]string{"en": "article-" + strconv.Itoa(id), "fi": "artikkeli-" + strconv.Itoa(id)}})
		}
		return page, offset+len(page) < count, nil
	}
}

func openPlainPage(t *testing.T, target string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	publicArticlesHandler(response, httptest.NewRequest(http.MethodGet, target, nil))
	return response
}

func TestPlainIndexListsNewestArticlesWithOrdinaryLinks(t *testing.T) {
	setupPlainArticlePages(t, false, 25)
	response := openPlainPage(t, "/articles")
	body := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("status %d: %s", response.Code, body)
	}
	for _, want := range []string{
		`<h1>All articles</h1>`,
		`<a href="/service_catalog/1000-article-0?lang=en">Article &lt;0&gt;</a>`,
		`<a href="/articles/service_catalog?lang=en">More articles</a>`,
		`<link rel="canonical" href="` + sitemapTestBaseURL + `/articles?lang=en">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("index lacks %q", want)
		}
	}
	// The list is the readable page until the application has taken it over (K66).
	if strings.Count(body, `<li>`) != publicArticlesIndexPerDataset || !strings.Contains(body, `data-shell-boot-article="held"`) ||
		!strings.Contains(body, `data-public-articles`) {
		t.Errorf("index shows %d articles (want %d) or does not hold its list for the application", strings.Count(body, `<li>`), publicArticlesIndexPerDataset)
	}
}

func TestPlainDatasetListPagesThroughEveryArticle(t *testing.T) {
	setupPlainArticlePages(t, false, 25)
	first := openPlainPage(t, "/articles/service_catalog").Body.String()
	if strings.Count(first, `<li>`) != publicArticlesPageSize || !strings.Contains(first, `href="/articles/service_catalog?lang=en&amp;page=2" rel="next"`) ||
		strings.Contains(first, `rel="prev"`) {
		t.Fatalf("first page:\n%s", first)
	}
	second := openPlainPage(t, "/articles/service_catalog?page=2")
	body := second.Body.String()
	if second.Code != http.StatusOK || strings.Count(body, `<li>`) != 5 || !strings.Contains(body, `href="/articles/service_catalog?lang=en" rel="prev"`) ||
		strings.Contains(body, `rel="next"`) || !strings.Contains(body, `<link rel="canonical" href="`+sitemapTestBaseURL+`/articles/service_catalog?lang=en&amp;page=2">`) {
		t.Fatalf("second page %d:\n%s", second.Code, body)
	}
	finnish := openPlainPage(t, "/articles/service_catalog?lang=fi").Body.String()
	if !strings.Contains(finnish, `<a href="/service_catalog/1000-artikkeli-0?lang=fi">`) {
		t.Fatalf("Finnish address words missing:\n%s", finnish)
	}
	for _, target := range []string{"/articles/service_catalog?page=3", "/articles/service_catalog?page=0", "/articles/service_catalog?page=x",
		"/articles/unknown_dataset", "/articles/service_catalog/extra"} {
		if code := openPlainPage(t, target).Code; code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", target, code)
		}
	}
	if response := openPlainPage(t, "/articles/app_service_catalog?page=2"); response.Code != http.StatusMovedPermanently ||
		response.Header().Get("Location") != "/articles/service_catalog?page=2" {
		t.Errorf("alias: status %d Location %q", response.Code, response.Header().Get("Location"))
	}
}

func TestPlainPagesDoNotExistOnASignInOnlySite(t *testing.T) {
	setupPlainArticlePages(t, true, 3)
	for _, target := range []string{"/articles", "/articles/service_catalog"} {
		if code := openPlainPage(t, target).Code; code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", target, code)
		}
	}
}

func TestPageHeadsNameEveryLanguageVersion(t *testing.T) {
	languages := lang.PageLanguages{Enabled: []string{"en", "fi", "sv"}, Published: []string{"en", "fi"}, Default: "en"}
	article := system_table_tools.PublicArticle{ID: "125", TitleLanguage: "en", TitleVersions: []string{"en", "fi", "sv"},
		Slugs: map[string]string{"en": "the-newest-service", "fi": "uusin-palvelu", "sv": "den-nyaste"}}
	document := articleDocument{outcome: articleDocumentFound, article: article, openedPath: "/service_catalog/125-the-newest-service"}
	meta := pageMeta{CanonicalURL: sitemapTestBaseURL + "/service_catalog/125-the-newest-service", OGLocale: "en_US", LangCode: "en"}
	applyLanguageAddresses(&meta, httptest.NewRequest(http.MethodGet, "/service_catalog/125-the-newest-service", nil), document, languages, sitemapTestBaseURL)
	var got []string
	for _, alternate := range meta.Alternates {
		got = append(got, alternate.Lang+"="+strings.TrimPrefix(alternate.URL, sitemapTestBaseURL))
	}
	want := "en=/service_catalog/125-the-newest-service?lang=en fi=/service_catalog/125-uusin-palvelu?lang=fi x-default=/service_catalog/125-the-newest-service?lang=en"
	if strings.Join(got, " ") != want || strings.Join(meta.OGLocaleAlternates, ",") != "fi_FI" ||
		meta.CanonicalURL != sitemapTestBaseURL+"/service_catalog/125-the-newest-service?lang=en" {
		t.Fatalf("article alternates %q locales %v canonical %q", strings.Join(got, " "), meta.OGLocaleAlternates, meta.CanonicalURL)
	}

	single := document
	single.article.TitleVersions = []string{"fi"}
	meta = pageMeta{CanonicalURL: sitemapTestBaseURL + "/service_catalog/125-the-newest-service"}
	applyLanguageAddresses(&meta, httptest.NewRequest(http.MethodGet, "/service_catalog/125", nil), single, languages, sitemapTestBaseURL)
	if len(meta.Alternates) != 0 || meta.CanonicalURL != sitemapTestBaseURL+"/service_catalog/125-uusin-palvelu?lang=fi" {
		t.Fatalf("a single-language article got alternates %v or canonical %q", meta.Alternates, meta.CanonicalURL)
	}

	meta = pageMeta{CanonicalURL: sitemapTestBaseURL + "/service_catalog", OGURL: sitemapTestBaseURL + "/service_catalog", OGLocale: "fi_FI", LangCode: "fi"}
	applyLanguageAddresses(&meta, httptest.NewRequest(http.MethodGet, "/service_catalog?lang=fi", nil), articleDocument{}, languages, sitemapTestBaseURL)
	if meta.CanonicalURL != sitemapTestBaseURL+"/service_catalog?lang=fi" || meta.OGURL != meta.CanonicalURL || len(meta.Alternates) != 3 ||
		meta.Alternates[2].URL != sitemapTestBaseURL+"/service_catalog?lang=en" {
		t.Fatalf("dataset page: %+v", meta)
	}
}

func TestReadableFallbackCarriesTheArticleOutsideTheShell(t *testing.T) {
	setupArticleSite(t, false)
	stubPublicArticleReads(t, map[string]stubArticle{"app_service_catalog/125": {PublicArticle: system_table_tools.PublicArticle{
		ID: "125", Title: "Open <every> morning", Paragraphs: []string{"First & second.", "<script>alert(1)</script>"},
		ImagePath: "/storage/7/125/original/7_125_3.jpg", Slugs: map[string]string{"en": "open-every-morning"},
	}}})
	request := httptest.NewRequest(http.MethodGet, "/service_catalog/125-open-every-morning", nil)
	dataset := dataset_routes.DatasetNamePool{DatasetName: "app_service_catalog", PreferredName: "service_catalog", SchemaName: "public", TableUID: 7}
	document := resolveArticleDocument(request, &dataset, false, "en")
	fallback := buildServerFallback(request.Context(), request, &dataset, "Service catalog", document, false, "en", "All articles")
	if fallback == nil || fallback.Article == nil || fallback.Article.Title != "Open <every> morning" || len(fallback.Links) != 2 ||
		fallback.Links[0].URL != "/service_catalog?lang=en" || fallback.Links[1].URL != "/articles?lang=en" {
		t.Fatalf("fallback = %+v", fallback)
	}
	if buildServerFallback(request.Context(), request, &dataset, "Service catalog", document, true, "en", "All articles") != nil {
		t.Fatal("a sign-in-only site printed a fallback")
	}
}

func TestPlainIndexNeverTakesOverADatasetNamedArticles(t *testing.T) {
	setupPlainArticlePages(t, false, 3)
	original := articlesNameIsOwnedByADataset
	articlesNameIsOwnedByADataset = func() bool { return true }
	t.Cleanup(func() { articlesNameIsOwnedByADataset = original })
	response := openPlainPage(t, "/articles")
	if strings.Contains(response.Body.String(), "<h1>All articles</h1>") {
		t.Fatalf("the plain index answered an address an existing dataset owns: %d", response.Code)
	}
}

func TestPlainPagesAnswerTemporarilyUnavailableWhenTheyCannotBeRead(t *testing.T) {
	setupPlainArticlePages(t, false, 25)
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) {
		return nil, errors.New("database unavailable")
	}
	if code := openPlainPage(t, "/articles").Code; code != http.StatusServiceUnavailable {
		t.Errorf("datasets unreadable: status %d, want 503", code)
	}

	stubPlainArticleLists(t, 25)
	publicArticlesListReader = func(context.Context, system_table_tools.PublicArticleDataset, int, int, string) ([]system_table_tools.PublicArticle, bool, error) {
		return nil, false, errors.New("list unavailable")
	}
	for _, target := range []string{"/articles", "/articles/service_catalog"} {
		if code := openPlainPage(t, target).Code; code != http.StatusServiceUnavailable {
			t.Errorf("%s with the list unreadable: status %d, want 503", target, code)
		}
	}

	stubPlainArticleLists(t, 25)
	if err := os.Remove(filepath.Join(localFrontendDir, "index.html")); err != nil {
		t.Fatal(err)
	}
	response := openPlainPage(t, "/articles")
	if response.Code != http.StatusServiceUnavailable || strings.Contains(response.Body.String(), "<h1>") {
		t.Errorf("document unreadable: status %d body %q", response.Code, response.Body.String())
	}
}

func TestPlainPagesKeepTheirCacheAndLanguageHeaders(t *testing.T) {
	setupPlainArticlePages(t, false, 3)
	for _, target := range []string{"/articles", "/articles/service_catalog", "/articles/unknown_dataset"} {
		response := openPlainPage(t, target)
		if response.Header().Get("Cache-Control") != "no-cache" || !strings.Contains(response.Header().Get("Vary"), "Accept-Language") {
			t.Errorf("%s: Cache-Control %q Vary %q", target, response.Header().Get("Cache-Control"), response.Header().Get("Vary"))
		}
	}
	if contentType := openPlainPage(t, "/articles").Header().Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Errorf("Content-Type %q", contentType)
	}
}

// The head of the article index is the plain page's: its search fields and RSS link, and
// no social card or language links, which the plain page never had (K66).
func TestPlainPageHeadKeepsOnlyThePlainSearchFields(t *testing.T) {
	setupPlainArticlePages(t, false, 3)
	body := openPlainPage(t, "/articles").Body.String()
	head := body[:strings.Index(body, "</head>")]
	for _, want := range []string{
		`<html lang="en"`, `<title>All articles — `, `<meta name="description" content="All articles — `,
		`<link rel="canonical" href="` + sitemapTestBaseURL + `/articles?lang=en">`,
		`<link rel="alternate" type="application/rss+xml" title="`,
	} {
		if !strings.Contains(head, want) {
			t.Errorf("head lacks %q", want)
		}
	}
	for _, unwanted := range []string{`hreflang=`, `property="og:`, `name="twitter:`, `name="robots"`, `rel="manifest"`, `rel="apple-touch-icon"`} {
		if strings.Contains(head, unwanted) {
			t.Errorf("head has %q, which the plain page did not", unwanted)
		}
	}
	// One icon link, as the plain page had; the site name and large icon the application
	// needs without social card fields or a second icon link are on the root element.
	if strings.Count(head, `rel="icon"`) != 1 || !strings.Contains(head, `<link rel="icon" href="`) {
		t.Errorf("head icon links differ from the plain page's single link")
	}
	if !strings.Contains(body, `data-site-name="`) || !strings.Contains(body, `data-site-icon="`) {
		t.Error("the document does not name the site and its icon for the application")
	}
	// Without JavaScript the content region is hidden, so the skip link leads to the list itself.
	if !strings.Contains(body, `id="skipToContentLink" class="skip-to-content-link" href="#server-article"`) ||
		!strings.Contains(body, `<main id="server-article"`) {
		t.Error("the skip link does not lead to the article list")
	}
}

func TestPlainPagesStayOutOfSearchWhenIndexingIsOff(t *testing.T) {
	setupPlainArticlePages(t, false, 3)
	setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{indexingOff: true})
	stubPlainArticleLists(t, 3)
	for _, target := range []string{"/articles", "/articles/service_catalog"} {
		response := openPlainPage(t, target)
		body := response.Body.String()
		if response.Code != http.StatusOK || !strings.Contains(body, `<meta name="robots" content="noindex, nofollow">`) ||
			strings.Contains(body, "application/rss+xml") || strings.Contains(body, "(RSS)") {
			t.Errorf("%s: status %d, robots or feed wrong:\n%s", target, response.Code, body)
		}
	}
}

func TestPlainPagesAnswerHeadLikeGet(t *testing.T) {
	setupPlainArticlePages(t, false, 3)
	for target, want := range map[string]int{"/articles": http.StatusOK, "/articles/unknown_dataset": http.StatusNotFound} {
		response := httptest.NewRecorder()
		publicArticlesHandler(response, httptest.NewRequest(http.MethodHead, target, nil))
		if response.Code != want {
			t.Errorf("HEAD %s: status %d, want %d", target, response.Code, want)
		}
	}
}
