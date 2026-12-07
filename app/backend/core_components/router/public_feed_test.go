// public_feed_test.go
// Pins the RSS feed (/rss.xml): its items, order, languages, addresses, conditional answers and refusals.
// The visitor reads are stubbed; their rights are proven against PostgreSQL in system_table_tools.
package router

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dataset_routes"
	"easelect/backend/core_components/lang"
	"easelect/backend/core_components/system_table_tools"
)

var publicFeedTestNow = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

var (
	publicFeedTestInfo  = system_table_tools.PublicArticleDataset{TableUID: 7, Name: "app_travel_info", PreferredName: "travel_info"}
	publicFeedTestDeals = system_table_tools.PublicArticleDataset{TableUID: 8, Name: "app_travel_deals", PreferredName: "travel_deals"}
	publicFeedTestAbout = system_table_tools.PublicArticleDataset{TableUID: 9, Name: "system_about", PreferredName: "about"}
	publicFeedTestNotes = system_table_tools.PublicArticleDataset{TableUID: 10, Name: "app_travel_notes", PreferredName: "travel_notes"}
)

// publicFeedTestSite answers the visitor reads from lists, newest first, 20 rows a page as the reader does.
type publicFeedTestSite struct {
	articles map[string][]system_table_tools.PublicArticle
	undated  map[string]bool
	reads    map[string][]int
	language string
	fails    map[string]error
	before   func(dataset string, offset int)
}

func setupPublicFeed(t *testing.T) *publicFeedTestSite {
	t.Helper()
	setupSitemapSite(t, false)
	site := &publicFeedTestSite{articles: map[string][]system_table_tools.PublicArticle{}, undated: map[string]bool{"system_about": true, "app_travel_notes": true},
		reads: map[string][]int{}, fails: map[string]error{}}
	originalPage, originalNow, originalLanguages := publicFeedPageReader, publicFeedNow, publicFeedLanguagesReader
	t.Cleanup(func() {
		publicFeedNamePoolsReader = readPublicFeedNamePools
		publicFeedPageReader, publicFeedNow, publicFeedLanguagesReader = originalPage, originalNow, originalLanguages
	})
	publicFeedNow = func() time.Time { return publicFeedTestNow }
	publicFeedLanguagesReader = func(context.Context) (lang.PageLanguages, error) {
		return lang.PageLanguages{Enabled: []string{"en", "fi", "sv"}, Published: []string{"en", "fi"}, Default: "en"}, nil
	}
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) {
		return []system_table_tools.PublicArticleDataset{publicFeedTestAbout, publicFeedTestDeals, publicFeedTestInfo, publicFeedTestNotes}, nil
	}
	publicFeedPageReader = func(_ context.Context, dataset system_table_tools.PublicArticleDataset, offset, size int, language string) (system_table_tools.PublicArticlesPage, error) {
		site.reads[dataset.Name] = append(site.reads[dataset.Name], offset)
		site.language = language
		if site.before != nil {
			site.before(dataset.Name, offset)
		}
		if err := site.fails[dataset.Name]; err != nil {
			return system_table_tools.PublicArticlesPage{}, err
		}
		list := site.articles[dataset.Name]
		start, end := min(offset, len(list)), min(offset+size, len(list))
		articles := slices.Clone(list[start:end])
		for index, article := range articles {
			// The reader says which language the title it answers is in; a test may say otherwise.
			if article.TitleLanguage == "" && len(article.TitleVersions) > 0 {
				articles[index].TitleLanguage = article.TitleVersions[0]
				if slices.Contains(article.TitleVersions, language) {
					articles[index].TitleLanguage = language
				}
			}
		}
		page := system_table_tools.PublicArticlesPage{Articles: articles, Rows: end - start, More: end-start == size, DateColumn: "created"}
		if site.undated[dataset.Name] {
			page.DateColumn = ""
		}
		return page, nil
	}
	return site
}

// feedArticle is a dated article with a title in English and Finnish.
func feedArticle(id int, created time.Time) system_table_tools.PublicArticle {
	return system_table_tools.PublicArticle{ID: strconv.Itoa(id), Title: "Title " + strconv.Itoa(id), TitleVersions: []string{"en", "fi"},
		Slugs:       map[string]string{"en": "title-" + strconv.Itoa(id), "fi": "otsikko-" + strconv.Itoa(id)},
		Description: "About " + strconv.Itoa(id) + ".", Created: created}
}

// withBlockedIndexing and withUnreadableIndexing change the site's search engine setting.
func withBlockedIndexing(t *testing.T) {
	t.Helper()
	setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{instanceRole: backend.EaselectInstanceRoleApplication, indexingOff: true})
}

func withUnreadableIndexing(t *testing.T) {
	t.Helper()
	setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{instanceRole: backend.EaselectInstanceRoleApplication, indexingUnreadable: true})
}

func minutesAgo(minutes int) time.Time {
	return publicFeedTestNow.Add(-time.Duration(minutes) * time.Minute)
}

func openFeed(t *testing.T, target string, change ...func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, target, nil)
	for _, apply := range change {
		apply(request)
	}
	response := httptest.NewRecorder()
	publicFeedHandler(response, request)
	return response
}

type readFeed struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel struct {
		Title       string   `xml:"title"`
		Links       []string `xml:"link"`
		Description string   `xml:"description"`
		Language    string   `xml:"language"`
		Built       string   `xml:"lastBuildDate"`
		Items       []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Description string `xml:"description"`
			PubDate     string `xml:"pubDate"`
			GUID        struct {
				IsPermaLink string `xml:"isPermaLink,attr"`
				Value       string `xml:",chardata"`
			} `xml:"guid"`
		} `xml:"item"`
	} `xml:"channel"`
}

func parseFeed(t *testing.T, response *httptest.ResponseRecorder) readFeed {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body.String())
	}
	var feed readFeed
	decoder := xml.NewDecoder(bytes.NewReader(response.Body.Bytes()))
	if err := decoder.Decode(&feed); err != nil {
		t.Fatalf("feed is not readable XML: %v\n%s", err, response.Body.String())
	}
	if _, err := decoder.Token(); err != io.EOF {
		t.Fatalf("feed carries more than its document: %v", err)
	}
	return feed
}

func feedIDs(feed readFeed) []string {
	var ids []string
	for _, item := range feed.Channel.Items {
		ids = append(ids, item.GUID.Value[strings.LastIndex(item.GUID.Value, ":")+1:])
	}
	return ids
}

func TestPublicFeedMergesDatedDatasetsNewestFirst(t *testing.T) {
	site := setupPublicFeed(t)
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(401, minutesAgo(10)), feedArticle(400, minutesAgo(30))}
	site.articles["app_travel_deals"] = []system_table_tools.PublicArticle{feedArticle(386, minutesAgo(20)), feedArticle(385, minutesAgo(40))}
	site.articles["app_travel_notes"] = []system_table_tools.PublicArticle{feedArticle(1, minutesAgo(1))}

	response := openFeed(t, "/rss.xml")
	feed := parseFeed(t, response)
	if got := response.Header().Get("Content-Type"); got != "application/rss+xml; charset=utf-8" {
		t.Errorf("content type = %q", got)
	}
	if feed.Version != "2.0" || feed.Channel.Language != "en" || site.language != "en" {
		t.Errorf("version %q language %q read in %q", feed.Version, feed.Channel.Language, site.language)
	}
	if got := feedIDs(feed); !reflect.DeepEqual(got, []string{"7/401", "8/386", "7/400", "8/385"}) {
		t.Fatalf("items = %v (a dataset without a date never joins)", got)
	}
	item := feed.Channel.Items[0]
	if item.Title != "Title 401" || item.Description != "About 401." ||
		item.Link != sitemapTestBaseURL+"/travel_info/401-title-401?lang=en" ||
		item.PubDate != "Tue, 01 Dec 2026 11:50:00 +0000" ||
		item.GUID.Value != "tag:visitor.example,2026:7/401" || item.GUID.IsPermaLink != "false" {
		t.Errorf("first item = %+v", item)
	}
	if feed.Channel.Built != item.PubDate {
		t.Errorf("lastBuildDate = %q, want the newest item's %q", feed.Channel.Built, item.PubDate)
	}
	body := response.Body.String()
	if !strings.Contains(body, `<atom:link href="`+sitemapTestBaseURL+`/rss.xml" rel="self" type="application/rss+xml"></atom:link>`) ||
		!strings.Contains(body, `xmlns:atom="http://www.w3.org/2005/Atom"`) {
		t.Errorf("self link missing:\n%s", body)
	}
}

// The site's feed carries its articles, not its information pages (About: the
// site, contact, cookies, the privacy notice), even when they are dated and newest
// (owner decision K73). They keep their own feed, like every dated dataset.
func TestPublicFeedLeavesOutTheSitesInformationPages(t *testing.T) {
	site := setupPublicFeed(t)
	site.undated["system_about"] = false
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(401, minutesAgo(10))}
	site.articles["system_about"] = []system_table_tools.PublicArticle{feedArticle(3, minutesAgo(1)), feedArticle(2, minutesAgo(20))}

	for _, target := range []string{"/rss.xml", "/rss.xml?lang=fi"} {
		if got := feedIDs(parseFeed(t, openFeed(t, target))); len(got) != 1 || !strings.HasPrefix(got[0], "7/401") {
			t.Errorf("%s items = %v, want only the article", target, got)
		}
	}
	if reads := site.reads["system_about"]; len(reads) != 0 {
		t.Errorf("the site's feed read the information pages at %v", reads)
	}
	if got := feedIDs(parseFeed(t, openFeed(t, "/rss.xml?dataset=about"))); !reflect.DeepEqual(got, []string{"9/3", "9/2"}) {
		t.Errorf("the information pages' own feed = %v", got)
	}
}

// /rss-all.xml is what /rss.xml was before K73: the articles and the information
// pages, newest first (owner decision K109). An item keeps its identity in both,
// and one dataset's feed keeps one address.
func TestPublicFeedWithInformationPagesHasAnAddressOfItsOwn(t *testing.T) {
	site := setupPublicFeed(t)
	site.undated["system_about"] = false
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(401, minutesAgo(10))}
	site.articles["system_about"] = []system_table_tools.PublicArticle{feedArticle(3, minutesAgo(1)), feedArticle(2, minutesAgo(20))}

	for target, want := range map[string][]string{
		"/rss-all.xml":         {"9/3", "7/401", "9/2"},
		"/rss-all.xml?lang=fi": {"9/3/fi", "7/401/fi", "9/2/fi"},
		"/rss.xml":             {"7/401"},
	} {
		response := openFeed(t, target)
		if got := feedIDs(parseFeed(t, response)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s items = %v, want %v", target, got, want)
		}
		self := `<atom:link href="` + sitemapTestBaseURL + strings.ReplaceAll(target, "&", "&amp;") + `" rel="self"`
		if !strings.Contains(response.Body.String(), self) {
			t.Errorf("%s does not name itself:\n%s", target, response.Body.String())
		}
	}
	for target, want := range map[string]string{
		"/rss-all.xml?dataset=travel_deals&lang=fi": "/rss.xml?dataset=travel_deals&lang=fi",
		"/rss-all.xml?dataset=about":                "/rss.xml?dataset=about",
		"/rss-all.xml?dataset=":                     "/rss.xml?dataset=",
	} {
		if response := openFeed(t, target); response.Code != http.StatusMovedPermanently || response.Header().Get("Location") != want {
			t.Errorf("%s = %d %q, want %s", target, response.Code, response.Header().Get("Location"), want)
		}
	}
	if response := openFeed(t, "/rss-all.xml?lang=sv"); response.Code != http.StatusNotFound {
		t.Errorf("an unpublished language = %d, want 404", response.Code)
	}
}

func TestPublicFeedEqualTimesKeepOneOrder(t *testing.T) {
	site := setupPublicFeed(t)
	same := minutesAgo(5)
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(10, same), feedArticle(9, same)}
	site.articles["app_travel_deals"] = []system_table_tools.PublicArticle{feedArticle(30, same)}
	if got := feedIDs(parseFeed(t, openFeed(t, "/rss.xml"))); !reflect.DeepEqual(got, []string{"7/10", "7/9", "8/30"}) {
		t.Fatalf("items = %v", got)
	}
}

func TestPublicFeedLimitsItemsAndReadsOnlyThePagesItNeeds(t *testing.T) {
	site := setupPublicFeed(t)
	for index := range 100 {
		site.articles["app_travel_info"] = append(site.articles["app_travel_info"], feedArticle(1000-index, minutesAgo(index)))
		site.articles["app_travel_deals"] = append(site.articles["app_travel_deals"], feedArticle(5000-index, minutesAgo(10000+index)))
	}
	ids := feedIDs(parseFeed(t, openFeed(t, "/rss.xml")))
	if len(ids) != publicFeedItemLimit || ids[0] != "7/1000" || ids[39] != "7/961" {
		t.Fatalf("%d items, first %v last %v", len(ids), ids[0], ids[len(ids)-1])
	}
	if !reflect.DeepEqual(site.reads["app_travel_info"], []int{0, 20}) || !reflect.DeepEqual(site.reads["app_travel_deals"], []int{0}) ||
		!reflect.DeepEqual(site.reads["app_travel_notes"], []int{0}) || len(site.reads["system_about"]) != 0 {
		t.Fatalf("reads = %v", site.reads)
	}
}

func TestPublicFeedPagesByRowsWhenArticlesAreLeftOut(t *testing.T) {
	site := setupPublicFeed(t)
	for index := range 80 {
		article := feedArticle(1000-index, minutesAgo(index))
		if index%20 != 19 {
			article.Title = ""
		}
		site.articles["app_travel_info"] = append(site.articles["app_travel_info"], article)
	}
	ids := feedIDs(parseFeed(t, openFeed(t, "/rss.xml?dataset=travel_info")))
	if !reflect.DeepEqual(ids, []string{"7/981", "7/961", "7/941", "7/921"}) {
		t.Fatalf("items = %v", ids)
	}
	if !reflect.DeepEqual(site.reads["app_travel_info"], []int{0, 20, 40, 60, 80}) {
		t.Fatalf("reads = %v", site.reads["app_travel_info"])
	}
}

func TestPublicFeedLooksThroughABoundedShareOfADataset(t *testing.T) {
	site := setupPublicFeed(t)
	for index := range 400 {
		article := feedArticle(1000-index, minutesAgo(index))
		if index != 199 && index != 200 {
			article.TitleVersions = []string{"en"}
		}
		site.articles["app_travel_info"] = append(site.articles["app_travel_info"], article)
	}
	ids := feedIDs(parseFeed(t, openFeed(t, "/rss.xml?dataset=travel_info&lang=fi")))
	if !reflect.DeepEqual(ids, []string{"7/801/fi"}) || len(site.reads["app_travel_info"]) != publicFeedPagesPerDataset {
		t.Fatalf("items = %v after %d pages", ids, len(site.reads["app_travel_info"]))
	}
}

func TestPublicFeedPrintsNoTitleInAnotherLanguage(t *testing.T) {
	site := setupPublicFeed(t)
	publicFeedLanguagesReader = func(context.Context) (lang.PageLanguages, error) {
		return lang.PageLanguages{Enabled: []string{"en", "zh-CN"}, Published: []string{"en", "zh-CN"}, Default: "en"}, nil
	}
	// The row has Chinese under a code the title reader does not recognise, so the title fell back to English.
	fellBack := feedArticle(4, minutesAgo(1))
	fellBack.TitleVersions, fellBack.TitleLanguage = []string{"en", "zh_cn"}, "en"
	chinese := feedArticle(3, minutesAgo(2))
	chinese.TitleVersions, chinese.TitleLanguage, chinese.Slugs = []string{"en", "zh-cn"}, "zh-cn", map[string]string{"zh-CN": "biaoti"}
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{fellBack, chinese}
	feed := parseFeed(t, openFeed(t, "/rss.xml?lang=zh-CN"))
	if len(feed.Channel.Items) != 1 || feed.Channel.Items[0].Link != sitemapTestBaseURL+"/travel_info/3-biaoti?lang=zh-CN" {
		t.Fatalf("items = %+v", feed.Channel.Items)
	}
}

func TestPublicFeedDropsARowThatArrivesTwice(t *testing.T) {
	site := setupPublicFeed(t)
	for index := range 30 {
		site.articles["app_travel_info"] = append(site.articles["app_travel_info"], feedArticle(1000-index, minutesAgo(index+1)))
	}
	site.before = func(dataset string, offset int) {
		if dataset == "app_travel_info" && offset == 20 {
			site.articles[dataset] = append([]system_table_tools.PublicArticle{feedArticle(1001, minutesAgo(0))}, site.articles[dataset]...)
		}
	}
	ids := feedIDs(parseFeed(t, openFeed(t, "/rss.xml?dataset=travel_info")))
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("%s is listed twice: %v", id, ids)
		}
		seen[id] = true
	}
	if len(ids) != 30 {
		t.Fatalf("%d items: %v", len(ids), ids)
	}
}

func TestPublicFeedLeavesOutWhatItCannotDateOrName(t *testing.T) {
	site := setupPublicFeed(t)
	future, undated, untitled := feedArticle(4, publicFeedTestNow.Add(time.Second)), feedArticle(3, time.Time{}), feedArticle(2, minutesAgo(3))
	untitled.Title = ""
	exact := feedArticle(5, publicFeedTestNow)
	swedish := feedArticle(6, minutesAgo(1))
	swedish.TitleVersions = []string{"sv"}
	plain := feedArticle(1, minutesAgo(4))
	plain.TitleVersions, plain.Slugs = nil, map[string]string{"en": "plain", "fi": "plain"}
	missingTranslation := feedArticle(7, minutesAgo(1))
	missingTranslation.Title, missingTranslation.TitleLanguage, missingTranslation.TitleVersions = "sample_article_label", "", nil
	missingTranslation.UntranslatedTitleKey = true
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{future, exact, swedish, untitled, missingTranslation, plain, undated}
	feed := parseFeed(t, openFeed(t, "/rss.xml"))
	if got := feedIDs(feed); !reflect.DeepEqual(got, []string{"7/5", "7/1"}) {
		t.Fatalf("items = %v", got)
	}
	// A title that is not multilingual has one address, in no language of its own.
	if got := feed.Channel.Items[1].Link; got != sitemapTestBaseURL+"/travel_info/1-plain" {
		t.Fatalf("plain link = %q", got)
	}
}

func TestPublicFeedLanguageComesFromTheAddressOnly(t *testing.T) {
	site := setupPublicFeed(t)
	onlyEnglish := feedArticle(2, minutesAgo(2))
	onlyEnglish.TitleVersions = []string{"en"}
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(3, minutesAgo(1)), onlyEnglish}
	feed := parseFeed(t, openFeed(t, "/rss.xml?lang=fi"))
	if feed.Channel.Language != "fi" || site.language != "fi" || len(feed.Channel.Items) != 1 {
		t.Fatalf("language %q read in %q items %v", feed.Channel.Language, site.language, feedIDs(feed))
	}
	item := feed.Channel.Items[0]
	if item.Link != sitemapTestBaseURL+"/travel_info/3-otsikko-3?lang=fi" || item.GUID.Value != "tag:visitor.example,2026:7/3/fi" {
		t.Fatalf("Finnish item = %+v", item)
	}
	if !strings.Contains(openFeed(t, "/rss.xml?lang=fi").Body.String(), `href="`+sitemapTestBaseURL+`/rss.xml?lang=fi" rel="self"`) {
		t.Fatal("the Finnish feed does not name its own address")
	}
	// Neither the browser's language nor a cookie changes an answer.
	plain := openFeed(t, "/rss.xml").Body.String()
	other := openFeed(t, "/rss.xml", func(r *http.Request) {
		r.Header.Set("Accept-Language", "fi")
		r.AddCookie(&http.Cookie{Name: "lang", Value: "fi"})
	}).Body.String()
	if plain != other {
		t.Fatal("the request's own language changed the feed")
	}
	// A default language without an address of its own gives unqualified links.
	publicFeedLanguagesReader = func(context.Context) (lang.PageLanguages, error) {
		return lang.PageLanguages{Enabled: []string{"fi", "en", "sv"}, Published: []string{"en", "fi"}, Default: "sv"}, nil
	}
	swedish := feedArticle(4, minutesAgo(1))
	swedish.TitleVersions, swedish.Slugs = []string{"sv"}, map[string]string{"sv": "rubrik"}
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{swedish}
	if item := parseFeed(t, openFeed(t, "/rss.xml")).Channel.Items[0]; item.Link != sitemapTestBaseURL+"/travel_info/4-rubrik" {
		t.Fatalf("Swedish link = %q", item.Link)
	}
	for _, target := range []string{"/rss.xml?lang=sv", "/rss.xml?lang=xx", "/rss.xml?lang="} {
		if response := openFeed(t, target); response.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", target, response.Code)
		}
	}
}

func TestPublicFeedIdentitySurvivesTitleAndNameChanges(t *testing.T) {
	site := setupPublicFeed(t)
	article := feedArticle(3, minutesAgo(1))
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{article}
	before := parseFeed(t, openFeed(t, "/rss.xml")).Channel.Items[0]
	article.Title, article.Slugs = "Renamed", map[string]string{"en": "renamed", "fi": "uusi"}
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{article}
	renamed := publicFeedTestInfo
	renamed.PreferredName = "news"
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) {
		return []system_table_tools.PublicArticleDataset{renamed}, nil
	}
	after := parseFeed(t, openFeed(t, "/rss.xml")).Channel.Items[0]
	if before.GUID.Value != after.GUID.Value || after.Link != sitemapTestBaseURL+"/news/3-renamed?lang=en" {
		t.Fatalf("before %+v after %+v", before, after)
	}
}

func TestPublicFeedTextCannotBecomeMarkup(t *testing.T) {
	site := setupPublicFeed(t)
	article := feedArticle(3, minutesAgo(1))
	article.Title = "Bed & <b>breakfast</b>\x0b\xff ]]> \"cheap\""
	article.Description = `Safe <script>alert(1)</script> & "quoted"` + "\x01"
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{article}
	item := parseFeed(t, openFeed(t, "/rss.xml")).Channel.Items[0]
	if item.Title != `Bed & <b>breakfast</b> ]]> "cheap"` {
		t.Errorf("title = %q", item.Title)
	}
	// Feed readers draw a description as HTML, so its text is escaped once more.
	if item.Description != `Safe &lt;script&gt;alert(1)&lt;/script&gt; &amp; &#34;quoted&#34;` {
		t.Errorf("description = %q", item.Description)
	}
}

func TestPublicFeedSummaryIsShort(t *testing.T) {
	site := setupPublicFeed(t)
	article := feedArticle(3, minutesAgo(1))
	article.Title, article.Description = strings.Repeat("Long title ", 60), strings.Repeat("A sentence about it. ", 60)
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{article}
	item := parseFeed(t, openFeed(t, "/rss.xml")).Channel.Items[0]
	if length := len([]rune(item.Description)); length > publicFeedSummaryLength || length < 400 || !strings.HasSuffix(item.Description, "…") {
		t.Errorf("summary of %d characters: %q", length, item.Description)
	}
	if length := len([]rune(item.Title)); length > 300 {
		t.Errorf("title of %d characters", length)
	}
	// A text without spaces is cut to the same length; one that fits is whole.
	for count, want := range map[int]int{501: 500, 499: 499} {
		article.Description = strings.Repeat("ä", count)
		site.articles["app_travel_info"] = []system_table_tools.PublicArticle{article}
		if got := len([]rune(parseFeed(t, openFeed(t, "/rss.xml")).Channel.Items[0].Description)); got != want {
			t.Errorf("%d characters became %d, want %d", count, got, want)
		}
	}
	article.Title = strings.Repeat("ä", 301)
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{article}
	if got := len([]rune(parseFeed(t, openFeed(t, "/rss.xml")).Channel.Items[0].Title)); got != 300 {
		t.Errorf("a title of 301 characters became %d, want 300", got)
	}
}

func TestPublicFeedOfOneDataset(t *testing.T) {
	site := setupPublicFeed(t)
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(401, minutesAgo(10))}
	site.articles["app_travel_deals"] = []system_table_tools.PublicArticle{feedArticle(386, minutesAgo(20))}
	feed := parseFeed(t, openFeed(t, "/rss.xml?dataset=travel_deals&lang=fi"))
	if got := feedIDs(feed); !reflect.DeepEqual(got, []string{"8/386/fi"}) {
		t.Fatalf("items = %v", got)
	}
	if len(site.reads["app_travel_info"]) != 0 {
		t.Fatal("another dataset was read")
	}
	if !slices.Contains(feed.Channel.Links, sitemapTestBaseURL+"/travel_deals?lang=fi") || !strings.Contains(feed.Channel.Title, " — ") {
		t.Fatalf("channel = %+v", feed.Channel)
	}
	if !strings.Contains(openFeed(t, "/rss.xml?dataset=travel_deals&lang=fi").Body.String(),
		`href="`+sitemapTestBaseURL+`/rss.xml?dataset=travel_deals&amp;lang=fi" rel="self"`) {
		t.Fatal("the dataset feed does not name its own address")
	}
	// Unknown, unpublished and undated datasets are one and the same answer.
	for _, target := range []string{"/rss.xml?dataset=private_notes", "/rss.xml?dataset=", "/rss.xml?dataset=about", "/rss.xml?dataset=../admin"} {
		response := openFeed(t, target)
		if response.Code != http.StatusNotFound || response.Body.String() != "404 page not found\n" || response.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s = %d %q", target, response.Code, response.Body.String())
		}
	}
}

func TestPublicFeedOfADatedDatasetWithoutRowsIsEmptyNotMissing(t *testing.T) {
	setupPublicFeed(t)
	for _, target := range []string{"/rss.xml?dataset=travel_info", "/rss.xml"} {
		feed := parseFeed(t, openFeed(t, target))
		if len(feed.Channel.Items) != 0 || feed.Channel.Built != "" {
			t.Errorf("%s = %+v", target, feed.Channel)
		}
	}
}

func TestPublicFeedLeadsOtherNamesToThePreferredOne(t *testing.T) {
	setupPublicFeed(t)
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) {
		return []system_table_tools.PublicArticleDataset{{TableUID: 7, Name: "app_service_catalog", PreferredName: "service_catalog"}}, nil
	}
	response := openFeed(t, "/rss.xml?dataset=app_service_catalog&lang=fi&utm_source=x")
	if response.Code != http.StatusMovedPermanently || response.Header().Get("Location") != "/rss.xml?dataset=service_catalog&lang=fi" {
		t.Fatalf("status %d location %q", response.Code, response.Header().Get("Location"))
	}
	publicFeedNamePoolsReader = func(context.Context) (map[int]dataset_routes.DatasetNamePool, error) {
		return nil, errors.New("relation secret_names missing")
	}
	if response := openFeed(t, "/rss.xml?dataset=app_service_catalog"); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unreadable names = %d, want 503", response.Code)
	}
	publicFeedNamePoolsReader = readPublicFeedNamePools
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) { return nil, nil }
	if response := openFeed(t, "/rss.xml?dataset=app_service_catalog"); response.Code != http.StatusNotFound {
		t.Fatalf("an unpublished dataset's other name = %d, want 404", response.Code)
	}
}

func TestPublicFeedAnswersAnUnchangedFeedShortly(t *testing.T) {
	site := setupPublicFeed(t)
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(401, minutesAgo(10))}
	first := openFeed(t, "/rss.xml")
	tag := first.Header().Get("ETag")
	if !strings.HasPrefix(tag, `W/"`) || first.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("headers = %v", first.Header())
	}
	// Later, with nothing new, the bytes and the tag are the same.
	publicFeedNow = func() time.Time { return publicFeedTestNow.Add(time.Hour) }
	for _, header := range []string{tag, strings.TrimPrefix(tag, "W/"), `"other", ` + tag, "*"} {
		response := openFeed(t, "/rss.xml", func(r *http.Request) { r.Header.Set("If-None-Match", header) })
		if response.Code != http.StatusNotModified || response.Body.Len() != 0 || response.Header().Get("ETag") != tag {
			t.Errorf("If-None-Match %q = %d with %d bytes", header, response.Code, response.Body.Len())
		}
	}
	for _, header := range []string{"", `"other"`, strings.Trim(strings.TrimPrefix(tag, "W/"), `"`)} {
		response := openFeed(t, "/rss.xml", func(r *http.Request) { r.Header.Set("If-None-Match", header) })
		if response.Code != http.StatusOK || response.Body.String() != first.Body.String() {
			t.Errorf("If-None-Match %q = %d", header, response.Code)
		}
	}
	// A withdrawn article changes the answer even for a reader that holds the tag.
	site.articles["app_travel_info"] = nil
	response := openFeed(t, "/rss.xml", func(r *http.Request) { r.Header.Set("If-None-Match", tag) })
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "Title 401") {
		t.Fatalf("after withdrawal: %d %s", response.Code, response.Body.String())
	}
}

func TestPublicFeedDoesNotExistWhereSearchEnginesAreKeptOut(t *testing.T) {
	for name, change := range map[string]func(*testing.T){
		"sign-in required": func(t *testing.T) { setupSitemapSite(t, true) },
		"indexing off":     withBlockedIndexing,
	} {
		t.Run(name, func(t *testing.T) {
			site := setupPublicFeed(t)
			change(t)
			for _, target := range []string{"/rss.xml", "/rss-all.xml", "/rss-all.xml?dataset=travel_deals"} {
				if response := openFeed(t, target); response.Code != http.StatusNotFound || len(site.reads) != 0 {
					t.Fatalf("%s: status %d reads %v", target, response.Code, site.reads)
				}
			}
		})
	}
}

func TestPublicFeedFailureIsTemporaryAndSaysNothing(t *testing.T) {
	failures := map[string]func(*testing.T, *publicFeedTestSite){
		"settings": func(t *testing.T, _ *publicFeedTestSite) { withUnreadableIndexing(t) },
		"languages": func(*testing.T, *publicFeedTestSite) {
			publicFeedLanguagesReader = func(context.Context) (lang.PageLanguages, error) {
				return lang.PageLanguages{}, errors.New("relation secret_languages missing")
			}
		},
		"catalogue": func(*testing.T, *publicFeedTestSite) {
			publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) {
				return nil, errors.New("relation secret_catalogue missing")
			}
		},
		"texts": func(t *testing.T, _ *publicFeedTestSite) {
			original := publicFeedTextsReader
			t.Cleanup(func() { publicFeedTextsReader = original })
			publicFeedTextsReader = func(context.Context, *system_table_tools.PublicArticleDataset, string) (publicFeedTexts, error) {
				return publicFeedTexts{}, errors.New("relation secret_texts missing")
			}
		},
		"one dataset": func(_ *testing.T, site *publicFeedTestSite) {
			site.fails["app_travel_deals"] = errors.New("relation secret_rows missing")
		},
		"a date that disappears during the read": func(_ *testing.T, site *publicFeedTestSite) {
			for index := range 30 {
				site.articles["app_travel_info"] = append(site.articles["app_travel_info"], feedArticle(1000-index, minutesAgo(index)))
			}
			site.before = func(dataset string, offset int) { site.undated[dataset] = site.undated[dataset] || offset > 0 }
		},
	}
	for name, fail := range failures {
		t.Run(name, func(t *testing.T) {
			site := setupPublicFeed(t)
			site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(401, minutesAgo(10))}
			fail(t, site)
			response := openFeed(t, "/rss.xml")
			if response.Code != http.StatusServiceUnavailable || response.Header().Get("Retry-After") != "300" ||
				response.Header().Get("Cache-Control") != "no-store" || response.Header().Get("ETag") != "" ||
				response.Body.String() != "feed temporarily unavailable\n" {
				t.Fatalf("status %d headers %v body %q", response.Code, response.Header(), response.Body.String())
			}
		})
	}
}

func TestPublicFeedEndsWithinItsBudget(t *testing.T) {
	site := setupPublicFeed(t)
	original := publicFeedBudget
	publicFeedBudget = 20 * time.Millisecond
	t.Cleanup(func() { publicFeedBudget = original })
	site.before = func(string, int) { time.Sleep(40 * time.Millisecond) }
	texts := publicFeedTextsReader
	publicFeedTextsReader = func(ctx context.Context, only *system_table_tools.PublicArticleDataset, language string) (publicFeedTexts, error) {
		if _, limited := ctx.Deadline(); !limited {
			t.Error("the feed's texts are read without its deadline")
		}
		return texts(ctx, only, language)
	}
	defer func() { publicFeedTextsReader = texts }()
	started := time.Now()
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(401, minutesAgo(10))}
	// Also when the last read is the one that took too long.
	for _, target := range []string{"/rss.xml", "/rss.xml?dataset=travel_info"} {
		if response := openFeed(t, target); response.Code != http.StatusServiceUnavailable {
			t.Errorf("%s = %d, want 503", target, response.Code)
		}
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Errorf("two answers took %v", elapsed)
	}
	// A read that outlasts the deadline without noticing it does not become an answer.
	site.before = nil
	publicFeedTextsReader = func(context.Context, *system_table_tools.PublicArticleDataset, string) (publicFeedTexts, error) {
		time.Sleep(40 * time.Millisecond)
		return publicFeedTexts{newest: "Newest"}, nil
	}
	if response := openFeed(t, "/rss.xml"); response.Code != http.StatusServiceUnavailable {
		t.Errorf("a late answer = %d, want 503", response.Code)
	}
	// Each read of a feed's own is bounded by the deadline it is given.
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := readPublicFeedNamePools(ended); err == nil {
		t.Error("dataset names were read after the deadline")
	}
	for _, only := range []*system_table_tools.PublicArticleDataset{nil, &publicFeedTestInfo} {
		if _, err := readPublicFeedTexts(ended, only, "fi"); err == nil {
			t.Errorf("texts of %v were read after the deadline", only)
		}
	}
}

func TestPublicFeedBuildsFewFeedsAtATime(t *testing.T) {
	site := setupPublicFeed(t)
	held := cap(publicFeedBuilds)
	for range held {
		publicFeedBuilds <- struct{}{}
	}
	response := openFeed(t, "/rss.xml")
	for range held {
		<-publicFeedBuilds
	}
	if response.Code != http.StatusServiceUnavailable || response.Header().Get("Retry-After") != "30" || len(site.reads) != 0 {
		t.Fatalf("status %d headers %v reads %v", response.Code, response.Header(), site.reads)
	}
	// Every answer gives its place back, also a refused one.
	for _, target := range []string{"/rss.xml", "/rss.xml?dataset=about", "/rss.xml?dataset=private_notes"} {
		openFeed(t, target)
	}
	if len(publicFeedBuilds) != 0 {
		t.Fatalf("%d places are still held", len(publicFeedBuilds))
	}
}

func TestPublicFeedForgedHostStaysInItsOwnAnswer(t *testing.T) {
	site := setupPublicFeed(t)
	t.Setenv("BASE_URL", "")
	site.articles["app_travel_info"] = []system_table_tools.PublicArticle{feedArticle(401, minutesAgo(10))}
	forged := openFeed(t, "https://visitor.example/rss.xml", func(r *http.Request) { r.Header.Set("X-Forwarded-Host", "evil.example") })
	honest := openFeed(t, "https://visitor.example/rss.xml")
	if !strings.Contains(forged.Body.String(), "evil.example") || strings.Contains(honest.Body.String(), "evil.example") {
		t.Fatalf("forged %s\nhonest %s", forged.Body.String(), honest.Body.String())
	}
}

// useRealIndexTemplate prints pages with the application's own index.html.
func useRealIndexTemplate(t *testing.T) {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "frontend", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(localFrontendDir, "index.html"), source, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPagesNameTheFeedOnlyWhereItExists(t *testing.T) {
	for _, page := range []string{"/", "/service_catalog"} {
		setupArticleSite(t, false)
		useRealIndexTemplate(t)
		body := openAsVisitor(t, page+"?lang=fi").Body.String()
		if !strings.Contains(body, `<link rel="alternate" type="application/rss+xml"`) || !strings.Contains(body, `href="/rss.xml?lang=fi"`) {
			t.Errorf("%s does not name the feed:\n%s", page, body)
		}
	}
	for name, change := range map[string]func(){
		"indexing off": func() { setupArticleSite(t, false); withBlockedIndexing(t) },
		"sign-in":      func() { setupArticleSite(t, true) },
	} {
		change()
		useRealIndexTemplate(t)
		for _, page := range []string{"/", "/service_catalog"} {
			if response := openAsVisitor(t, page); strings.Contains(response.Body.String(), "rss.xml") ||
				name == "indexing off" && !strings.Contains(response.Body.String(), `<link rel="canonical"`) {
				t.Errorf("%s: %s names a feed that does not exist, or is no page: %d %s", name, page, response.Code, response.Body.String())
			}
		}
	}
}

func TestPlainArticlePagesLinkTheFeedOfWhatTheyList(t *testing.T) {
	setupPlainArticlePages(t, false, 2)
	index := openPlainPage(t, "/articles?lang=fi").Body.String()
	if !strings.Contains(index, `href="/rss.xml?lang=fi"`) || !strings.Contains(index, " (RSS)</a>") {
		t.Fatalf("the index does not link the site feed:\n%s", index)
	}
	// Rows without a date have no feed of their own, so the list leads to the site's.
	if list := openPlainPage(t, "/articles/service_catalog").Body.String(); strings.Contains(list, "rss.xml?dataset=") || !strings.Contains(list, "/rss.xml?lang=en") {
		t.Fatalf("undated list:\n%s", list)
	}
	reader := publicArticlesListReader
	publicArticlesListReader = func(ctx context.Context, dataset system_table_tools.PublicArticleDataset, offset, size int, language string) ([]system_table_tools.PublicArticle, bool, error) {
		articles, more, err := reader(ctx, dataset, offset, size, language)
		for index := range articles {
			articles[index].Created = minutesAgo(index)
		}
		return articles, more, err
	}
	list := openPlainPage(t, "/articles/service_catalog?lang=fi").Body.String()
	if strings.Count(list, `href="/rss.xml?dataset=service_catalog&amp;lang=fi"`) != 2 {
		t.Fatalf("dated list does not name its own feed in the head and the foot:\n%s", list)
	}
	datasets, articles := publicArticlesDatasetsReader, publicArticlesListReader
	withBlockedIndexing(t)
	publicArticlesDatasetsReader, publicArticlesListReader = datasets, articles
	for _, page := range []string{"/articles", "/articles/service_catalog"} {
		response := openPlainPage(t, page)
		if body := response.Body.String(); response.Code != http.StatusOK || !strings.Contains(body, "<li>") ||
			strings.Contains(body, "rss.xml") || strings.Contains(body, "(RSS)") {
			t.Errorf("%s links a feed that does not exist, or is no page: %d %s", page, response.Code, body)
		}
	}
}
