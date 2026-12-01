// public_address_contract_test.go
// Proves that a page's canonical address, its language versions, the sitemap, the plain lists and the feed name the same addresses.
// Opens every address the sitemap lists, and every other address of the same pages, through the root page and its real template.
// Exists because each of them alone looks right while search engines receive contradicting hints (K44, owner decision D3).
package router

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/lang"
	"easelect/backend/core_components/system_table_tools"
)

// addressPage is one page of a test site: its address without a language, the
// addresses search engines are told, and other addresses that lead to it.
type addressPage struct {
	unqualified string
	listed      []string          // the page's sitemap entries, without the site's address
	canonical   map[string]string // the canonical address by what the browser asks for, "" for nothing
	other       []string          // addresses with another language's words or another dataset name
}

type addressSite struct {
	name      string
	languages lang.PageLanguages
	articles  []stubArticle
	pages     []addressPage
}

func titled(id string, titles map[string]string) stubArticle {
	byLanguage := make(map[string]string, len(titles))
	for code, title := range titles {
		byLanguage[strings.ToLower(strings.ReplaceAll(code, "_", "-"))] = title
	}
	return stubArticle{PublicArticle: system_table_tools.PublicArticle{ID: id}, titles: byLanguage}
}

// open installs the site: its languages in the registry and its articles in one menu dataset.
func (site addressSite) open(t *testing.T) {
	t.Helper()
	t.Setenv("BASE_URL", sitemapTestBaseURL)
	setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{instanceRole: backend.EaselectInstanceRoleApplication,
		enabledLanguages: site.languages.Enabled, defaultLanguage: site.languages.Default})
	setupRootHandlerSessionStore(t)
	setupRootHandlerFrontend(t)
	useRealIndexTemplate(t)
	byID := map[string]stubArticle{}
	for _, article := range site.articles {
		byID["app_service_catalog/"+article.ID] = article
	}
	stubPublicArticleReads(t, byID)
	pageLanguagesReader = func(context.Context) lang.PageLanguages { return site.languages }
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) {
		return []system_table_tools.PublicArticleDataset{{TableUID: 7, Name: "app_service_catalog", PreferredName: "service_catalog"}}, nil
	}
	publicArticlesListReader = func(_ context.Context, _ system_table_tools.PublicArticleDataset, offset, _ int, language string) ([]system_table_tools.PublicArticle, bool, error) {
		var page []system_table_tools.PublicArticle
		for _, article := range site.articles[min(offset, len(site.articles)):] {
			page = append(page, article.in(language, site.languages.Enabled))
		}
		return page, false, nil
	}
}

var (
	canonicalLinkPattern = regexp.MustCompile(`<link rel="canonical" href="([^"]*)">`)
	alternateLinkPattern = regexp.MustCompile(`<link rel="alternate" hreflang="([^"]*)" href="([^"]*)">`)
	openGraphURLPattern  = regexp.MustCompile(`<meta property="og:url" content="([^"]*)">`)
	fallbackLinkPattern  = regexp.MustCompile(`<a href="([^"]*)"`)
)

// openedPage is what one address answered.
type openedPage struct {
	status     int
	location   string
	canonical  string
	alternates []string // "fi=address", in the page's order
	ogURL      string
	links      []string
}

func openPage(t *testing.T, address, accept string) openedPage {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, address, nil)
	if accept != "" {
		request.Header.Set("Accept-Language", accept)
	}
	response := httptest.NewRecorder()
	rootHandler(response, request)
	body := html.UnescapeString(response.Body.String())
	page := openedPage{status: response.Code, location: response.Header().Get("Location")}
	relative := func(address string) string { return strings.TrimPrefix(address, sitemapTestBaseURL) }
	if match := canonicalLinkPattern.FindStringSubmatch(body); match != nil {
		page.canonical = relative(match[1])
	}
	for _, match := range alternateLinkPattern.FindAllStringSubmatch(body, -1) {
		page.alternates = append(page.alternates, match[1]+"="+relative(match[2]))
	}
	if match := openGraphURLPattern.FindStringSubmatch(body); match != nil {
		page.ogURL = relative(match[1])
	}
	if _, shell, found := strings.Cut(body, "data-server-article"); found {
		for _, match := range fallbackLinkPattern.FindAllStringSubmatch(shell, -1) {
			page.links = append(page.links, match[1])
		}
	}
	return page
}

// listedAddress is one sitemap entry read back by namespace, as a search engine does.
type listedAddress struct {
	Loc        string `xml:"loc"`
	Alternates []struct {
		Hreflang string `xml:"hreflang,attr"`
		Href     string `xml:"href,attr"`
	} `xml:"http://www.w3.org/1999/xhtml link"`
}

func readListedAddresses(t *testing.T) (order []string, alternates map[string][]string) {
	t.Helper()
	response := httptest.NewRecorder()
	sitemapHandler(response, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	var sitemap struct {
		URLs []listedAddress `xml:"url"`
	}
	if err := xml.Unmarshal(response.Body.Bytes(), &sitemap); response.Code != http.StatusOK || err != nil {
		t.Fatalf("sitemap: status %d, %v", response.Code, err)
	}
	alternates = map[string][]string{}
	for _, entry := range sitemap.URLs {
		loc := strings.TrimPrefix(entry.Loc, sitemapTestBaseURL)
		order = append(order, loc)
		for _, alternate := range entry.Alternates {
			alternates[loc] = append(alternates[loc], alternate.Hreflang+"="+strings.TrimPrefix(alternate.Href, sitemapTestBaseURL))
		}
	}
	return order, alternates
}

// both is a page with an English and a Finnish version, seen by every kind of browser.
func both(unqualified, english, finnish string, other ...string) addressPage {
	return addressPage{unqualified: unqualified, listed: []string{english, finnish}, other: other, canonical: map[string]string{
		"": english, "en": english, "en-GB": english, "fi": finnish, "fi-FI,en;q=0.5": finnish, "de": english, "sv": english}}
}

// one is a page with a single canonical address, whatever the browser asks for.
func one(unqualified, address string, other ...string) addressPage {
	return addressPage{unqualified: unqualified, listed: []string{address}, other: other, canonical: map[string]string{
		"": address, "en": address, "fi": address, "de": address, "sv": address}}
}

func addressSites() []addressSite {
	news := titled("1", map[string]string{"en": "Daily news", "fi": "Päivän uutiset", "sv": "Dagens nyheter"})
	finnishOnly := titled("2", map[string]string{"fi": "Vain suomeksi"})
	plain := stubArticle{PublicArticle: system_table_tools.PublicArticle{ID: "3", Title: "Plain words",
		Slugs: map[string]string{"en": "plain-words", "fi": "plain-words", "sv": "plain-words", "zh-CN": "plain-words"}}}
	emptyEnglish := titled("4", map[string]string{"en": "", "fi": "Otsikko"})
	cyrillic := titled("5", map[string]string{"en": "Weather", "fi": "Погода"})
	return []addressSite{
		{
			name:      "two published languages, English by default, and Swedish enabled without a place in the selector",
			languages: lang.PageLanguages{Enabled: []string{"en", "fi", "sv"}, Published: []string{"en", "fi"}, Default: "en"},
			articles:  []stubArticle{news, finnishOnly, plain, emptyEnglish, cyrillic},
			pages: []addressPage{
				both("/", "/?lang=en", "/?lang=fi"),
				both("/service_catalog", "/service_catalog?lang=en", "/service_catalog?lang=fi", "/app_service_catalog", "/service_catalog/"),
				both("/service_catalog/1-daily-news", "/service_catalog/1-daily-news?lang=en", "/service_catalog/1-paivan-uutiset?lang=fi",
					"/service_catalog/1-paivan-uutiset", "/service_catalog/1-dagens-nyheter", "/app_service_catalog/1-daily-news"),
				one("/service_catalog/2-vain-suomeksi", "/service_catalog/2-vain-suomeksi?lang=fi", "/app_service_catalog/2-vain-suomeksi"),
				one("/service_catalog/3-plain-words", "/service_catalog/3-plain-words"),
				one("/service_catalog/4-otsikko", "/service_catalog/4-otsikko?lang=fi"),
				both("/service_catalog/5-weather", "/service_catalog/5-weather?lang=en", "/service_catalog/5?lang=fi"),
			},
		},
		{
			name:      "two published languages, Finnish by default",
			languages: lang.PageLanguages{Enabled: []string{"en", "fi"}, Published: []string{"en", "fi"}, Default: "fi"},
			articles:  []stubArticle{news, finnishOnly},
			pages: []addressPage{
				{unqualified: "/", listed: []string{"/?lang=en", "/?lang=fi"}, canonical: map[string]string{"": "/?lang=fi", "en": "/?lang=en", "de": "/?lang=fi"}},
				{unqualified: "/service_catalog", listed: []string{"/service_catalog?lang=en", "/service_catalog?lang=fi"},
					canonical: map[string]string{"": "/service_catalog?lang=fi", "en": "/service_catalog?lang=en"}},
				{unqualified: "/service_catalog/1-paivan-uutiset", other: []string{"/service_catalog/1-daily-news"},
					listed:    []string{"/service_catalog/1-daily-news?lang=en", "/service_catalog/1-paivan-uutiset?lang=fi"},
					canonical: map[string]string{"": "/service_catalog/1-paivan-uutiset?lang=fi", "en": "/service_catalog/1-daily-news?lang=en", "de": "/service_catalog/1-paivan-uutiset?lang=fi"}},
				one("/service_catalog/2-vain-suomeksi", "/service_catalog/2-vain-suomeksi?lang=fi"),
			},
		},
		{
			// A Finnish reader sees the English title, as the language map falls back to
			// it, so that version is canonical rather than the site's first other one.
			name:      "three published languages and an article without the default one",
			languages: lang.PageLanguages{Enabled: []string{"fi", "sv", "en"}, Published: []string{"fi", "sv", "en"}, Default: "fi"},
			articles:  []stubArticle{titled("10", map[string]string{"sv": "Dagens nyheter", "en": "Daily news"})},
			pages: []addressPage{
				{unqualified: "/", listed: []string{"/?lang=fi", "/?lang=sv", "/?lang=en"}, canonical: map[string]string{"": "/?lang=fi", "sv": "/?lang=sv"}},
				{unqualified: "/service_catalog", listed: []string{"/service_catalog?lang=fi", "/service_catalog?lang=sv", "/service_catalog?lang=en"},
					canonical: map[string]string{"": "/service_catalog?lang=fi", "en": "/service_catalog?lang=en"}},
				{unqualified: "/service_catalog/10-daily-news", other: []string{"/service_catalog/10-dagens-nyheter", "/service_catalog/10-daily-news?lang=de"},
					listed: []string{"/service_catalog/10-dagens-nyheter?lang=sv", "/service_catalog/10-daily-news?lang=en"},
					canonical: map[string]string{"": "/service_catalog/10-daily-news?lang=en", "fi": "/service_catalog/10-daily-news?lang=en",
						"sv": "/service_catalog/10-dagens-nyheter?lang=sv", "en": "/service_catalog/10-daily-news?lang=en"}},
			},
		},
		{
			name:      "one published language",
			languages: lang.PageLanguages{Enabled: []string{"en", "fi"}, Published: []string{"en"}, Default: "en"},
			articles:  []stubArticle{news, finnishOnly, plain},
			pages: []addressPage{
				one("/", "/"), one("/service_catalog", "/service_catalog"),
				one("/service_catalog/1-daily-news", "/service_catalog/1-daily-news", "/service_catalog/1-paivan-uutiset",
					"/service_catalog/1-daily-news?lang=en", "/service_catalog/1-daily-news?lang=fi"),
				one("/service_catalog/2-vain-suomeksi", "/service_catalog/2-vain-suomeksi"),
				one("/service_catalog/3-plain-words", "/service_catalog/3-plain-words", "/service_catalog/3-plain-words?lang=en"),
			},
		},
		{
			// A Chinese title gives the article a Chinese version even with empty English.
			// Article 7 still accepts its English address words in the Chinese variant.
			name:      "a regional language",
			languages: lang.PageLanguages{Enabled: []string{"en", "zh-CN"}, Published: []string{"en", "zh-CN"}, Default: "en"},
			articles: []stubArticle{titled("6", map[string]string{"en": "Weather", "zh-cn": "天气"}),
				titled("7", map[string]string{"en": "Trains", "zh-CN": "火车"}), titled("8", map[string]string{"zh-CN": "公交"}),
				titled("9", map[string]string{"en": "", "zh_CN": "火车"})},
			pages: []addressPage{
				{unqualified: "/", listed: []string{"/?lang=en", "/?lang=zh-CN"}, canonical: map[string]string{"": "/?lang=en", "zh-CN": "/?lang=zh-CN", "zh": "/?lang=zh-CN"}},
				{unqualified: "/service_catalog", listed: []string{"/service_catalog?lang=en", "/service_catalog?lang=zh-CN"},
					canonical: map[string]string{"": "/service_catalog?lang=en", "zh-CN": "/service_catalog?lang=zh-CN"}},
				{unqualified: "/service_catalog/6-weather", listed: []string{"/service_catalog/6-weather?lang=en", "/service_catalog/6?lang=zh-CN"},
					canonical: map[string]string{"": "/service_catalog/6-weather?lang=en", "zh-CN": "/service_catalog/6?lang=zh-CN"}},
				{unqualified: "/service_catalog/7-trains", listed: []string{"/service_catalog/7-trains?lang=en", "/service_catalog/7?lang=zh-CN"},
					canonical: map[string]string{"": "/service_catalog/7-trains?lang=en", "zh-CN": "/service_catalog/7?lang=zh-CN"}},
				{unqualified: "/service_catalog/8", listed: []string{"/service_catalog/8?lang=zh-CN"},
					canonical: map[string]string{"": "/service_catalog/8?lang=zh-CN", "zh-CN": "/service_catalog/8?lang=zh-CN"}},
				one("/service_catalog/9", "/service_catalog/9?lang=zh-CN"),
			},
		},
	}
}

func TestEveryAddressOfAPageDeclaresOneTheSitemapLists(t *testing.T) {
	for _, site := range addressSites() {
		t.Run(site.name, func(t *testing.T) {
			site.open(t)
			listed, listedAlternates := readListedAddresses(t)
			var want []string
			for _, page := range site.pages {
				want = append(want, page.listed...)
			}
			if !slices.Equal(listed, want) {
				t.Fatalf("sitemap lists\n  %s\nwant\n  %s", strings.Join(listed, "\n  "), strings.Join(want, "\n  "))
			}
			for _, address := range listed {
				// Crawlers that ask for a language get the same head at a listed address.
				for _, accept := range []string{"", "fi", "en"} {
					opened := openPage(t, address, accept)
					if opened.status != http.StatusOK || opened.canonical != address || !slices.Equal(opened.alternates, listedAlternates[address]) {
						t.Errorf("%s (Accept-Language %q): status %d canonical %q alternates %v, the sitemap says %v",
							address, accept, opened.status, opened.canonical, opened.alternates, listedAlternates[address])
					}
				}
				if opened := openPage(t, address, "fi"); opened.ogURL != address {
					t.Errorf("%s: og:url %q", address, opened.ogURL)
				}
			}
			for _, page := range site.pages {
				for accept, canonical := range page.canonical {
					for _, address := range append([]string{page.unqualified}, page.other...) {
						opened := openPage(t, address, accept)
						if opened.status != http.StatusOK || opened.canonical != canonical || !slices.Contains(page.listed, opened.canonical) ||
							!slices.Equal(opened.alternates, listedAlternates[canonical]) {
							t.Errorf("%s (Accept-Language %q): status %d canonical %q alternates %v, want %q with %v", address, accept,
								opened.status, opened.canonical, opened.alternates, canonical, listedAlternates[canonical])
						}
					}
				}
			}
		})
	}
}

func TestRegionalArticleAddressAcceptsOldTitleWords(t *testing.T) {
	sites := addressSites()
	sites[len(sites)-1].open(t)
	page := openPage(t, "/service_catalog/7-trains?lang=zh-CN", "en")
	if page.status != http.StatusOK || page.canonical != "/service_catalog/7?lang=zh-CN" {
		t.Fatalf("old address: status %d, location %q, canonical %q", page.status, page.location, page.canonical)
	}
}

func TestXDefaultIsTheSiteDefaultLanguagesVersion(t *testing.T) {
	sites := addressSites()
	for index, want := range map[int]string{
		0: "en=/service_catalog/1-daily-news?lang=en fi=/service_catalog/1-paivan-uutiset?lang=fi x-default=/service_catalog/1-daily-news?lang=en",
		1: "en=/service_catalog/1-daily-news?lang=en fi=/service_catalog/1-paivan-uutiset?lang=fi x-default=/service_catalog/1-paivan-uutiset?lang=fi",
	} {
		sites[index].open(t)
		_, listed := readListedAddresses(t)
		if got := strings.Join(listed["/service_catalog/1-daily-news?lang=en"], " "); got != want {
			t.Errorf("%s: alternates %q, want %q", sites[index].name, got, want)
		}
	}
	// A page the default language has no version of names its first one.
	if got := canonicalAddressLanguage([]string{"fi", "yue"}, "en"); got != "fi" {
		t.Errorf("x-default without the default language = %q", got)
	}
	// A title's language is named by its stored key, whose letter case can differ from the site's code.
	if got := canonicalAddressLanguage([]string{"sv", "zh-CN"}, "en", "zh-cn", "sv"); got != "zh-CN" {
		t.Errorf("version of a title stored as zh-cn = %q", got)
	}
}

// What the reader shares is the address it asked for, as before: a link preview
// opened without a language keeps its neutral address.
func TestOpenGraphAddressStaysTheOneTheOpenerAskedFor(t *testing.T) {
	addressSites()[0].open(t)
	for _, c := range []struct{ address, accept, ogURL, canonical string }{
		{"/", "fi", "/", "/?lang=fi"},
		{"/?lang=fi", "en", "/?lang=fi", "/?lang=fi"},
		{"/service_catalog", "fi", "/service_catalog", "/service_catalog?lang=fi"},
		{"/service_catalog?lang=de", "fi", "/service_catalog", "/service_catalog?lang=fi"},
		{"/service_catalog?lang=en-GB", "fi", "/service_catalog", "/service_catalog?lang=en"},
		{"/service_catalog?lang=", "fi", "/service_catalog", "/service_catalog?lang=fi"},
		{"/service_catalog/1-daily-news", "fi", "/service_catalog/1-daily-news", "/service_catalog/1-paivan-uutiset?lang=fi"},
		{"/service_catalog/1-paivan-uutiset", "", "/service_catalog/1-daily-news", "/service_catalog/1-daily-news?lang=en"},
		{"/service_catalog/1-daily-news?lang=fi", "", "/service_catalog/1-paivan-uutiset?lang=fi", "/service_catalog/1-paivan-uutiset?lang=fi"},
		{"/service_catalog/1-daily-news?lang=en-GB", "fi", "/service_catalog/1-daily-news", "/service_catalog/1-daily-news?lang=en"},
		{"/service_catalog/2-vain-suomeksi?lang=en", "", "/service_catalog/2-vain-suomeksi?lang=en", "/service_catalog/2-vain-suomeksi?lang=fi"},
		{"/service_catalog/3-plain-words?lang=fi", "", "/service_catalog/3-plain-words?lang=fi", "/service_catalog/3-plain-words"},
	} {
		opened := openPage(t, c.address, c.accept)
		if opened.status != http.StatusOK || opened.ogURL != c.ogURL || opened.canonical != c.canonical {
			t.Errorf("%s (Accept-Language %q): status %d og:url %q canonical %q, want %q and %q",
				c.address, c.accept, opened.status, opened.ogURL, opened.canonical, c.ogURL, c.canonical)
		}
	}
}

// Missing or stale words still lead to the words of the address's own language,
// never to another language's and never with a language added (K428).
func TestWordRedirectsDoNotDependOnTheBrowsersLanguage(t *testing.T) {
	addressSites()[0].open(t)
	for _, accept := range []string{"", "fi", "de"} {
		for target, location := range map[string]string{
			"/service_catalog/1":                "/service_catalog/1-daily-news",
			"/service_catalog/1-old?x=1":        "/service_catalog/1-daily-news?x=1",
			"/service_catalog/1-old?lang=fi":    "/service_catalog/1-paivan-uutiset?lang=fi",
			"/app_service_catalog/1-old":        "/service_catalog/1-daily-news",
			"/service_catalog/5-old?lang=fi":    "/service_catalog/5?lang=fi",
			"/service_catalog/2-old?lang=en-GB": "/service_catalog/2-vain-suomeksi?lang=en-GB",
		} {
			if opened := openPage(t, target, accept); opened.status != http.StatusMovedPermanently || opened.location != location {
				t.Errorf("%s (Accept-Language %q): status %d Location %q, want 301 to %q", target, accept, opened.status, opened.location, location)
			}
		}
	}
}

// Three pages declare an address the sitemap does not list, by design: one whose
// article could not be read just now, a readable dataset outside the visitor's menu,
// and an article with no title in the default language and no version, whose words
// follow the reader as its redirect does (K428), so the canonical never redirects.
func TestPagesOutsideTheSitemapStillDeclareTheLanguageTheyShow(t *testing.T) {
	site := addressSites()[0]
	site.articles = append(site.articles, titled("9", map[string]string{"en": "", "sv": "Nyheter"}))
	site.open(t)
	for accept, address := range map[string]string{"": "/service_catalog/9", "sv": "/service_catalog/9-nyheter"} {
		if opened := openPage(t, address, accept); opened.status != http.StatusOK || opened.canonical != address || len(opened.alternates) != 0 {
			t.Errorf("article without a title in the default language (Accept-Language %q): %+v, want %s", accept, opened, address)
		}
	}
	articleReader := publicArticleReader
	publicArticleReader = func(context.Context, system_table_tools.PublicArticleDataset, string, string) (system_table_tools.PublicArticle, system_table_tools.PublicArticleStatus) {
		return system_table_tools.PublicArticle{}, system_table_tools.PublicArticleUnavailable
	}
	opened := openPage(t, "/service_catalog/2-vain-suomeksi", "en")
	if opened.status != http.StatusOK || opened.canonical != "/service_catalog/2-vain-suomeksi?lang=en" || len(opened.alternates) != 3 {
		t.Errorf("unreadable article: %+v", opened)
	}
	publicArticleReader = articleReader
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) { return nil, nil }
	opened = openPage(t, "/service_catalog", "fi")
	if listed, _ := readListedAddresses(t); opened.canonical != "/service_catalog?lang=fi" || slices.Contains(listed, opened.canonical) {
		t.Errorf("dataset outside the menu: canonical %q, sitemap %v", opened.canonical, listed)
	}
}

// A sign-in entry is never listed by search engines and keeps the head it had.
func TestSignInEntryKeepsItsOwnAddress(t *testing.T) {
	addressSites()[0].open(t)
	for entry, canonical := range map[string]string{
		"/?login-entry=1":                                           "/",
		"/service_catalog?login-entry=1":                            "/service_catalog",
		"/service_catalog/1-daily-news?register-entry=1":            "/service_catalog/1-daily-news",
		"/service_catalog/1-paivan-uutiset?login-entry=1&lang=fi":   "/service_catalog/1-paivan-uutiset?lang=fi",
		"/service_catalog/2-vain-suomeksi?login-entry=1&lang=en-GB": "/service_catalog/2-vain-suomeksi",
	} {
		if opened := openPage(t, entry, "fi"); opened.canonical != canonical || opened.ogURL != canonical || len(opened.alternates) != 0 {
			t.Errorf("%s: %+v, want %s", entry, opened, canonical)
		}
	}
}

func TestTheReadableCopyLinksInTheLanguageItIsShownIn(t *testing.T) {
	addressSites()[0].open(t)
	for _, c := range []struct {
		address, accept string
		want            []string
	}{
		{"/service_catalog/1-daily-news", "fi", []string{"/service_catalog?lang=fi", "/articles?lang=fi"}},
		{"/service_catalog/1-daily-news?lang=en", "fi", []string{"/service_catalog?lang=en", "/articles?lang=en"}},
		{"/service_catalog/1-daily-news", "sv", []string{"/service_catalog", "/articles"}},
		{"/service_catalog/1-daily-news", "de", []string{"/service_catalog?lang=en", "/articles?lang=en"}},
		{"/service_catalog", "fi", []string{"/service_catalog/1-paivan-uutiset?lang=fi", "/articles?lang=fi"}},
		{"/", "fi", []string{"/articles?lang=fi"}},
	} {
		links := openPage(t, c.address, c.accept).links
		for _, want := range c.want {
			if !slices.Contains(links, want) {
				t.Errorf("%s (Accept-Language %q) links %q, want %q among them", c.address, c.accept, links, want)
			}
		}
	}
}

func TestPlainListsAreCanonicalAndLinkedInTheLanguageTheyAreShownIn(t *testing.T) {
	setupPlainArticlePages(t, false, 45)
	datasets, articles := publicArticlesDatasetsReader, publicArticlesListReader
	setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{instanceRole: backend.EaselectInstanceRoleApplication, enabledLanguages: []string{"en", "fi", "sv"}})
	publicArticlesDatasetsReader, publicArticlesListReader = datasets, articles
	languages := lang.PageLanguages{Enabled: []string{"en", "fi", "sv"}, Published: []string{"en", "fi"}, Default: "en"}
	pageLanguagesReader = func(context.Context) lang.PageLanguages { return languages }
	open := func(method, address, accept string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, address, nil)
		request.Header.Set("Accept-Language", accept)
		response := httptest.NewRecorder()
		publicArticlesHandler(response, request)
		return response
	}
	for _, c := range []struct{ address, accept, canonical, article, next string }{
		{"/articles", "fi", "/articles?lang=fi", "/service_catalog/1000-artikkeli-0?lang=fi", ""},
		{"/articles", "de", "/articles?lang=en", "/service_catalog/1000-article-0?lang=en", ""},
		{"/articles", "sv", "/articles?lang=en", "/service_catalog/1000-article-0", ""},
		{"/articles?lang=fi", "en", "/articles?lang=fi", "/service_catalog/1000-artikkeli-0?lang=fi", ""},
		{"/articles/service_catalog", "fi", "/articles/service_catalog?lang=fi", "/service_catalog/1000-artikkeli-0?lang=fi", "/articles/service_catalog?lang=fi&amp;page=2"},
		{"/articles/service_catalog?page=2", "fi", "/articles/service_catalog?lang=fi&amp;page=2", "/service_catalog/980-artikkeli-20?lang=fi", "/articles/service_catalog?lang=fi&amp;page=3"},
		{"/articles/service_catalog?page=2", "sv", "/articles/service_catalog?lang=en&amp;page=2", "/service_catalog/980-article-20", "/articles/service_catalog?page=3"},
	} {
		response := open(http.MethodGet, c.address, c.accept)
		body := response.Body.String()
		for _, want := range []string{`<link rel="canonical" href="` + sitemapTestBaseURL + c.canonical + `">`, `<a href="` + c.article + `">`} {
			if response.Code != http.StatusOK || !strings.Contains(body, want) {
				t.Errorf("%s (Accept-Language %s): status %d lacks %s:\n%s", c.address, c.accept, response.Code, want, body)
			}
		}
		if c.next != "" && !strings.Contains(body, `href="`+c.next+`" rel="next"`) {
			t.Errorf("%s (Accept-Language %s) does not lead to %s:\n%s", c.address, c.accept, c.next, body)
		}
		// Two readers' lists differ at one address, so a shared cache must keep them apart.
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			if vary := open(method, c.address, c.accept).Header().Values("Vary"); !slices.Contains(vary, "Accept-Language") {
				t.Errorf("%s %s: Vary %q", method, c.address, vary)
			}
		}
	}
	languages.Published = []string{"en"}
	for address, canonical := range map[string]string{"/articles": "/articles", "/articles?lang=en": "/articles", "/articles/service_catalog?page=2": "/articles/service_catalog?page=2"} {
		if body := open(http.MethodGet, address, "fi").Body.String(); !strings.Contains(body, `<link rel="canonical" href="`+sitemapTestBaseURL+canonical+`">`) {
			t.Errorf("one published language, %s: canonical is not %s:\n%s", address, canonical, body)
		}
	}
	if body := open(http.MethodGet, "/articles", "en").Body.String(); !strings.Contains(body, `<a href="/service_catalog/1000-article-0">`) {
		t.Errorf("one published language: the list's links name a language:\n%s", body)
	}
}

func TestFeedLinksAreTheArticlesCanonicalAddresses(t *testing.T) {
	site := setupPublicFeed(t)
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(3, minutesAgo(1))}
	for _, c := range []struct {
		published   []string
		feed, links string
	}{
		{[]string{"en", "fi"}, "/rss.xml", "/travel_info/3-title-3?lang=en"},
		{[]string{"en", "fi"}, "/rss.xml?lang=fi", "/travel_info/3-otsikko-3?lang=fi"},
		{[]string{"en"}, "/rss.xml", "/travel_info/3-title-3"},
		{[]string{"en"}, "/rss.xml?lang=en", "/travel_info/3-title-3"},
		{nil, "/rss.xml", "/travel_info/3-title-3"},
	} {
		publicFeedLanguagesReader = func(context.Context) (lang.PageLanguages, error) {
			return lang.PageLanguages{Enabled: []string{"en", "fi"}, Published: c.published, Default: "en"}, nil
		}
		items := parseFeed(t, openFeed(t, c.feed)).Channel.Items
		if len(items) != 1 || items[0].Link != sitemapTestBaseURL+c.links {
			t.Errorf("published %v, %s: items %+v, want one linking %s", c.published, c.feed, items, c.links)
		}
	}
}

// The menu's link to the plain lists is written by the application and the lists'
// own links here; both answer the same examples.
func TestPageLinkLanguageAnswersTheSharedExamples(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "testing", "shared_contracts", "page_link_language_examples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var examples struct {
		PageLinkLanguage []struct {
			Why, Shown, Expected string
			Published            []string
		} `json:"pageLinkLanguage"`
	}
	if err := json.Unmarshal(source, &examples); err != nil || len(examples.PageLinkLanguage) == 0 {
		t.Fatalf("shared examples: %v", err)
	}
	for index, example := range examples.PageLinkLanguage {
		languages := lang.PageLanguages{Published: example.Published}
		if got := pageLinkLanguage("", example.Shown, languages); got != example.Expected {
			t.Errorf("example %d (%s): %q, want %q", index, example.Why, got, example.Expected)
		}
	}
	// A language the reader asked for by address is kept, as it always was.
	for _, published := range [][]string{{"en"}, {"en", "fi"}} {
		if got := pageLinkLanguage("en", "fi", lang.PageLanguages{Published: published}); got != "en" {
			t.Errorf("published %v: an explicit language became %q", published, got)
		}
	}
}
