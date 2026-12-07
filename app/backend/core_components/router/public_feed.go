// public_feed.go
// Serves the site's RSS feeds (/rss.xml, /rss-all.xml): the newest articles a signed-out visitor may read.
// Between the visitor reader (system_table_tools) and feed readers, next to the sitemap and the plain article pages.
// Exists so a reader can follow a site's new articles without opening the application.
package router

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dataset_routes"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/lang"
	"easelect/backend/core_components/system_table_tools"
)

// The site's two feeds: its articles (publicFeedPath), and the same with its
// information pages (publicFeedAllPath, owner decisions K73 and K109). A
// dataset's own feed is one address, publicFeedPath with ?dataset=.
const (
	publicFeedPath    = "/rss.xml"
	publicFeedAllPath = "/rss-all.xml"
)

// publicFeedItemLimit is how many articles one feed carries.
const publicFeedItemLimit = 40

// publicFeedPagesPerDataset bounds one dataset's share of a feed to its 200
// newest rows. A feed usually needs one or two pages; more are read only while
// rows are left out, and a dataset without one article in the feed's language
// must not cost a read of all its rows on every poll.
const publicFeedPagesPerDataset = 10

// publicFeedSummaryLength is the longest summary of an article in characters, its ellipsis included.
const publicFeedSummaryLength = 500

// publicFeedBudget bounds one feed answer as a whole; a feed that cannot finish answers 503.
var publicFeedBudget = 10 * time.Second

// publicFeedBuilds limits how many feeds are read at the same time. Feed readers
// poll, and an answer is read again every time, so a burst waits outside the database.
var publicFeedBuilds = make(chan struct{}, 4)

// The reads and the clock a feed uses, named so tests can answer them.
var (
	publicFeedPageReader = system_table_tools.ListPublicArticlesPage
	publicFeedNow        = time.Now
	// Unlike the pages, a feed never stands in English and Finnish for languages it
	// could not read: a subscriber would get every article again in another language.
	publicFeedLanguagesReader = lang.ReadConfiguredPageLanguages
	publicFeedTextsReader     = readPublicFeedTexts
	publicFeedNamePoolsReader = readPublicFeedNamePools
)

// rssDocument is the root <rss> of an RSS 2.0 feed.
type rssDocument struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Atom    string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	Self          rssSelf   `xml:"atom:link"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	TTL           int       `xml:"ttl"`
	Items         []rssItem `xml:"item"`
}

// rssSelf names the feed's own address, so a copy of the feed still leads to it.
type rssSelf struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssItem struct {
	Title       string  `xml:"title"`
	Link        string  `xml:"link"`
	GUID        rssGUID `xml:"guid"`
	PubDate     string  `xml:"pubDate"`
	Description string  `xml:"description,omitempty"`
}

// rssGUID identifies an article across title, address word and alias changes.
type rssGUID struct {
	IsPermaLink bool   `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

// publicFeedAddress is a feed's own address: one of the site's two (path), or
// one dataset's, in the site's default language or in an explicit published one.
func publicFeedAddress(path, datasetName, addressLanguage string) string {
	query := url.Values{}
	if datasetName != "" {
		path = publicFeedPath
		query.Set("dataset", datasetName)
	}
	return withAddressLanguage(path, addressLanguage, query)
}

// publicFeedAddressFor is the feed a page names in its head: the one in the page's own language.
func publicFeedAddressFor(datasetName, pageLanguage string, languages lang.PageLanguages) string {
	if !languages.Publishes(pageLanguage) {
		pageLanguage = ""
	}
	return publicFeedAddress(publicFeedPath, datasetName, pageLanguage)
}

// publicFeedHandler answers the site's two feeds. /rss.xml carries the newest
// articles of every dated dataset in the visitor's menu except the site's
// information pages (About, owner decision K73); /rss-all.xml carries those too
// (K109). ?dataset= names one dataset's feed instead, which has one address:
// /rss-all.xml leads to the /rss.xml one. A feed is in the language ?lang=
// names or else the site's default language. Cookies and the browser's language
// never change an answer. Everything is read as the signed-out visitor on every
// request and nothing is stored, so an article whose rights change is gone from
// the next answer; the sitemap has the same reason. The feed exists exactly
// where search engines are let in: a site that requires signing in or keeps
// them out has none (404), and settings that cannot be read answer 503.
// A dataset is dated when the visitor sees the creation instant its newest-first
// order uses. No date is guessed, so any other dataset has no feed. Rows without
// that date, dated in the future or without a title in the feed's language are left out.
// Like /sitemap.xml, the addresses always belong to the feeds: no alias carries a dot.
func publicFeedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), publicFeedBudget)
	defer cancel()
	allowed, known := readIndexingPolicyContext(ctx)
	if !known {
		publicFeedUnavailable(w, 300)
		return
	}
	if !allowed {
		http.NotFound(w, r)
		return
	}
	languages, err := publicFeedLanguagesReader(ctx)
	if err != nil {
		log.Printf("\033[31m[publicFeedHandler] languages unavailable: %v\033[0m", err)
		publicFeedUnavailable(w, 300)
		return
	}
	query := r.URL.Query()
	addressLanguage := strings.TrimSpace(query.Get("lang"))
	if query.Has("lang") && !languages.Publishes(addressLanguage) {
		http.NotFound(w, r)
		return
	}
	sitePath := publicFeedPath
	if r.URL.Path == publicFeedAllPath {
		sitePath = publicFeedAllPath
		if query.Has("dataset") {
			// One dataset has one feed, under /rss.xml, which also refuses an empty or unknown name.
			target := withAddressLanguage(publicFeedPath, addressLanguage, url.Values{"dataset": {query.Get("dataset")}})
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
	}

	select {
	case publicFeedBuilds <- struct{}{}:
		defer func() { <-publicFeedBuilds }()
	default:
		publicFeedUnavailable(w, 30)
		return
	}
	datasets, err := publicArticlesDatasetsReader(ctx)
	if err != nil {
		log.Printf("\033[31m[publicFeedHandler] published datasets unavailable: %v\033[0m", err)
		publicFeedUnavailable(w, 300)
		return
	}
	var only *system_table_tools.PublicArticleDataset
	if query.Has("dataset") {
		name := query.Get("dataset")
		dataset, found, err := publicFeedDatasetNamed(ctx, datasets, name)
		if err != nil {
			log.Printf("\033[31m[publicFeedHandler] dataset names unavailable: %v\033[0m", err)
			publicFeedUnavailable(w, 300)
			return
		}
		if !found {
			http.NotFound(w, r)
			return
		}
		if name != dataset.PreferredName {
			http.Redirect(w, r, publicFeedAddress(publicFeedPath, dataset.PreferredName, addressLanguage), http.StatusMovedPermanently)
			return
		}
		only, datasets = &dataset, []system_table_tools.PublicArticleDataset{dataset}
	} else if sitePath == publicFeedPath {
		// The site's feed is its news: the information pages stay out of it (K73).
		datasets = slices.DeleteFunc(slices.Clone(datasets), system_table_tools.PublicArticleDataset.InformationPages)
	}

	feedLanguage := addressLanguage
	if feedLanguage == "" {
		feedLanguage = languages.Default
	}
	entries, dated, err := collectPublicFeed(ctx, datasets, feedLanguage)
	var texts publicFeedTexts
	if err == nil && (only == nil || dated) {
		texts, err = publicFeedTextsReader(ctx, only, feedLanguage)
	}
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		log.Printf("\033[31m[publicFeedHandler] feed unavailable: %v\033[0m", err)
		publicFeedUnavailable(w, 300)
		return
	}
	if only != nil && !dated {
		http.NotFound(w, r)
		return
	}
	document, err := xml.MarshalIndent(buildPublicFeed(r.WithContext(ctx), sitePath, only, texts, entries, languages, feedLanguage, addressLanguage), "", "  ")
	if err != nil {
		log.Printf("\033[31m[publicFeedHandler] encode: %v\033[0m", err)
		publicFeedUnavailable(w, 300)
		return
	}
	body := append([]byte(xml.Header), document...)

	// The tag saves the transfer, never the read above: an unchanged feed is only
	// known to be unchanged after it was read with today's rights.
	digest := sha256.Sum256(body)
	tag := hex.EncodeToString(digest[:16])
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", `W/"`+tag+`"`)
	if entityTagListed(r.Header.Values("If-None-Match"), tag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	_, _ = w.Write(body) // a reader that hangs up, or asks with HEAD, is no fault
}

// publicFeedUnavailable asks the feed reader to come back later, without saying why.
func publicFeedUnavailable(w http.ResponseWriter, retryAfterSeconds int) {
	w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
	http.Error(w, "feed temporarily unavailable", http.StatusServiceUnavailable)
}

// entityTagListed reports whether If-None-Match names the tag, compared weakly.
func entityTagListed(headers []string, tag string) bool {
	for _, header := range headers {
		for candidate := range strings.SplitSeq(header, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "*" || strings.TrimPrefix(candidate, "W/") == `"`+tag+`"` {
				return true
			}
		}
	}
	return false
}

// publicFeedEntry is one article of a feed with the dataset it belongs to.
type publicFeedEntry struct {
	dataset system_table_tools.PublicArticleDataset
	article system_table_tools.PublicArticle
}

// publicFeedStream reads one dataset's articles page by page, newest first.
type publicFeedStream struct {
	dataset  system_table_tools.PublicArticleDataset
	waiting  []system_table_tools.PublicArticle
	offset   int
	pages    int
	finished bool
	dated    bool
}

// fill loads pages until an article is waiting or the dataset's share is read.
func (stream *publicFeedStream) fill(ctx context.Context, language string, now time.Time) error {
	for len(stream.waiting) == 0 && !stream.finished {
		if err := ctx.Err(); err != nil {
			return err
		}
		page, err := publicFeedPageReader(ctx, stream.dataset, stream.offset, publicArticlesPageSize, language)
		if err != nil {
			return fmt.Errorf("articles of %s: %w", stream.dataset.Name, err)
		}
		if stream.pages > 0 && stream.dated && page.DateColumn == "" {
			return errors.New("the publication date of " + stream.dataset.Name + " changed during the read")
		}
		stream.dated = page.DateColumn != ""
		stream.pages++
		stream.offset += page.Rows
		stream.finished = !stream.dated || !page.More || page.Rows == 0 || stream.pages >= publicFeedPagesPerDataset
		for _, article := range page.Articles {
			if stream.dated && publicFeedTakes(article, language, now) {
				stream.waiting = append(stream.waiting, article)
			}
		}
	}
	return nil
}

// publicFeedTakes reports whether an article belongs in a feed of this language at this moment.
func publicFeedTakes(article system_table_tools.PublicArticle, language string, now time.Time) bool {
	if article.Title == "" || article.UntranslatedTitleKey || article.Created.IsZero() || article.Created.After(now) {
		return false
	}
	return article.TitleLanguage == "" || titleIsInFeedLanguage(article, language)
}

// titleIsInFeedLanguage asks what language the title the feed would print is in,
// not which languages the row has: a title that fell back to another language
// must not stand in this one's feed. Letter case does not tell languages apart
// ("zh-CN" is stored as "zh-cn" too).
func titleIsInFeedLanguage(article system_table_tools.PublicArticle, language string) bool {
	return strings.EqualFold(article.TitleLanguage, language)
}

// publicFeedDatasetNamed finds a published dataset by any name its addresses
// accept, within the feed's deadline.
func publicFeedDatasetNamed(ctx context.Context, datasets []system_table_tools.PublicArticleDataset, name string) (system_table_tools.PublicArticleDataset, bool, error) {
	for _, dataset := range datasets {
		if dataset.PreferredName == name {
			return dataset, true, nil
		}
	}
	pools, err := publicFeedNamePoolsReader(ctx)
	if err != nil {
		return system_table_tools.PublicArticleDataset{}, false, err
	}
	if pool, err := dataset_routes.ResolveDatasetNamePool(pools, name); err == nil {
		for _, dataset := range datasets {
			if dataset.TableUID == pool.TableUID {
				return dataset, true, nil
			}
		}
	}
	return system_table_tools.PublicArticleDataset{}, false, nil
}

func readPublicFeedNamePools(ctx context.Context) (map[int]dataset_routes.DatasetNamePool, error) {
	if backend.Db == nil {
		return nil, errors.New("database unavailable")
	}
	q, finish, err := dbutils.BeginReadBudget(dbutils.WithReadBudget(ctx, ctx), backend.Db)
	if err != nil {
		return nil, err
	}
	defer finish()
	return dataset_routes.LoadDatasetNamePools(q)
}

// publicFeedTexts are the site's own words in a feed: what it is called and about.
type publicFeedTexts struct {
	newest      string // "Newest articles" in the feed's language
	title       string // the dataset's title, when the feed is one dataset's
	description string
}

// readPublicFeedTexts reads the feed's texts within its deadline, in the order
// the plain article pages use (publicArticlesSectionFor). A text that cannot be
// read makes the feed unavailable, so its bytes never change for that reason.
func readPublicFeedTexts(ctx context.Context, only *system_table_tools.PublicArticleDataset, language string) (texts publicFeedTexts, failure error) {
	translation := func(langKey, language string) string {
		text, err := lang.ReadDisplayTranslationContext(ctx, language, langKey)
		failure = errors.Join(failure, err)
		return text
	}
	registryText := func(column string) func(tableUID int) string {
		return func(tableUID int) string {
			if backend.Db == nil {
				return ""
			}
			var text sql.NullString
			err := backend.Db.QueryRowContext(ctx, `SELECT `+column+` FROM system_db_tables WHERE table_uid = $1`, tableUID).Scan(&text)
			if !errors.Is(err, sql.ErrNoRows) {
				failure = errors.Join(failure, err)
			}
			return strings.TrimSpace(text.String)
		}
	}
	if only == nil {
		if texts.newest = translation("public_articles_newest", language); texts.newest == "" {
			texts.newest = publicArticlesTextFallbacks["public_articles_newest"]
		}
		return texts, failure
	}
	texts.title = datasetTabTitleFrom(only.Name, only.TableUID, language, translation, registryText("display_name"))
	if texts.description = translation("search_slogan_"+only.Name, language); texts.description == "" {
		texts.description = registryText("description")(only.TableUID)
	}
	return texts, failure
}

// collectPublicFeed merges the datasets' newest articles by creation time. Each
// dataset is already in that order, so the next article is always the newest of
// the streams' first ones and a dataset's next page is read only when its turn
// comes. dated reports whether any dataset has a date a feed can use.
func collectPublicFeed(ctx context.Context, datasets []system_table_tools.PublicArticleDataset, language string) (entries []publicFeedEntry, dated bool, err error) {
	now := publicFeedNow()
	streams := make([]*publicFeedStream, 0, len(datasets))
	for _, dataset := range datasets {
		streams = append(streams, &publicFeedStream{dataset: dataset})
	}
	type identity struct {
		tableUID int
		id       string
	}
	taken := map[identity]bool{}
	for len(entries) < publicFeedItemLimit {
		var newest *publicFeedStream
		for _, stream := range streams {
			if err := stream.fill(ctx, language, now); err != nil {
				return nil, false, err
			}
			dated = dated || stream.dated
			if len(stream.waiting) > 0 && (newest == nil || publicFeedPrecedes(stream, newest)) {
				newest = stream
			}
		}
		if newest == nil {
			break
		}
		article := newest.waiting[0]
		newest.waiting = newest.waiting[1:]
		// A row added while the pages are read moves the next page by one, so the
		// same row can arrive twice.
		key := identity{newest.dataset.TableUID, article.ID}
		if !taken[key] {
			taken[key] = true
			entries = append(entries, publicFeedEntry{dataset: newest.dataset, article: article})
		}
	}
	return entries, dated, nil
}

// publicFeedPrecedes orders two streams by their first article: newer first, then the smaller dataset id.
func publicFeedPrecedes(first, second *publicFeedStream) bool {
	if difference := first.waiting[0].Created.Compare(second.waiting[0].Created); difference != 0 {
		return difference > 0
	}
	return first.dataset.TableUID < second.dataset.TableUID
}

// buildPublicFeed prints the entries as an RSS 2.0 document; sitePath names which
// of the site's two feeds it is. It depends only on the entries and the site's
// own texts, so an unchanged feed has unchanged bytes.
func buildPublicFeed(r *http.Request, sitePath string, only *system_table_tools.PublicArticleDataset, texts publicFeedTexts, entries []publicFeedEntry,
	languages lang.PageLanguages, feedLanguage, addressLanguage string) rssDocument {
	baseURL := resolveBaseURL(r)
	siteName := resolvePageSiteName(r)
	channel := rssChannel{
		Title: siteName, Link: baseURL + withAddressLanguage("/", addressLanguage, nil),
		Description: texts.newest + " — " + siteName,
		Language:    feedLanguage, TTL: 15,
		Self: rssSelf{Href: baseURL + publicFeedAddress(sitePath, "", addressLanguage), Rel: "self", Type: "application/rss+xml"},
	}
	if only != nil {
		channel.Title = composeBrowserTabTitle("", texts.title, siteName)
		channel.Link = baseURL + withAddressLanguage("/"+url.PathEscape(only.PreferredName), addressLanguage, nil)
		channel.Description = texts.description
		if channel.Description == "" {
			channel.Description = channel.Title
		}
		channel.Self.Href = baseURL + publicFeedAddress(publicFeedPath, only.PreferredName, addressLanguage)
	}
	channel.Title, channel.Description = feedText(channel.Title), feedHTML(channel.Description)
	host := baseURL
	if parsed, err := url.Parse(baseURL); err == nil && parsed.Host != "" {
		host = parsed.Host
	}
	for index, entry := range entries {
		article := entry.article
		// The link opens the article in the feed's language when the site gives that
		// language an address of its own and the article has it.
		linkLanguage := ""
		if slices.Contains(languages.AddressLanguages(), feedLanguage) && titleIsInFeedLanguage(article, feedLanguage) {
			linkLanguage = feedLanguage
		}
		identity := fmt.Sprintf("tag:%s,2026:%d/%s", host, entry.dataset.TableUID, article.ID)
		if addressLanguage != "" {
			identity += "/" + addressLanguage
		}
		date := article.Created.UTC().Format(time.RFC1123Z)
		if index == 0 {
			channel.LastBuildDate = date
		}
		channel.Items = append(channel.Items, rssItem{
			Title: articleExcerpt(feedText(article.Title), 299),
			Link:  baseURL + articleAddressFor(url.PathEscape(entry.dataset.PreferredName), article, linkLanguage, languages.Default),
			GUID:  rssGUID{Value: identity}, PubDate: date,
			Description: feedHTML(articleExcerpt(feedText(article.Description), publicFeedSummaryLength-1)),
		})
	}
	return rssDocument{Version: "2.0", Atom: "http://www.w3.org/2005/Atom", Channel: channel}
}

// feedText drops what XML cannot carry, so a stored control character never spoils a feed.
func feedText(text string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsControl(character) && character != '\t' && character != '\n' {
			return -1
		}
		return character
	}, strings.ToValidUTF8(text, ""))
}

// feedHTML prints plain text for an element feed readers draw as HTML: markup
// written in an article's text stays text and never becomes markup in a reader.
func feedHTML(text string) string {
	return html.EscapeString(feedText(text))
}
