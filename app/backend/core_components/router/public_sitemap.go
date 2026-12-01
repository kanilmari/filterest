// public_sitemap.go
// Lists every public page of the site for search engines (/sitemap.xml), one entry per language version.
// Between the visitor reader (system_table_tools), the language registry and the sitemap protocol.
// Exists so search engines find exactly the addresses the pages themselves declare canonical (WL175, D3).
package router

import (
	"context"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// urlEntry represents a single <url> element in sitemap XML.
type urlEntry struct {
	XMLName    xml.Name           `xml:"url"`
	Loc        string             `xml:"loc"`
	LastMod    string             `xml:"lastmod,omitempty"`
	ChangeFreq string             `xml:"changefreq,omitempty"`
	Priority   string             `xml:"priority,omitempty"`
	Alternates []sitemapAlternate `xml:"xhtml:link"`
}

// sitemapAlternate is one language version of an address (xhtml:link, D3).
type sitemapAlternate struct {
	Rel      string `xml:"rel,attr"`
	Hreflang string `xml:"hreflang,attr"`
	Href     string `xml:"href,attr"`
}

// urlSet represents the root <urlset> element in sitemap XML.
type urlSet struct {
	XMLName xml.Name   `xml:"urlset"`
	XMLNS   string     `xml:"xmlns,attr"`
	XHTML   string     `xml:"xmlns:xhtml,attr,omitempty"`
	URLs    []urlEntry `xml:"url"`
}

// sitemapLanguageVersions turns one page into its sitemap entries, which are the
// addresses the page's own head declares canonical (applyLanguageAddresses): its
// unqualified address when it has no language version, its only version, or one
// entry per version, each naming every version and the default language's as
// x-default. addressIn answers the page's address in a version, "" the unqualified one.
func sitemapLanguageVersions(entry urlEntry, versions []string, defaultLanguage string, addressIn func(code string) string) []urlEntry {
	if len(versions) < 2 {
		entry.Loc = addressIn(canonicalAddressLanguage(versions))
		return []urlEntry{entry}
	}
	alternates := make([]sitemapAlternate, 0, len(versions)+1)
	for _, code := range versions {
		alternates = append(alternates, sitemapAlternate{Rel: "alternate", Hreflang: code, Href: addressIn(code)})
	}
	alternates = append(alternates, sitemapAlternate{Rel: "alternate", Hreflang: "x-default",
		Href: addressIn(canonicalAddressLanguage(versions, defaultLanguage))})
	entries := make([]urlEntry, 0, len(versions))
	for _, code := range versions {
		version := entry
		version.Loc = addressIn(code)
		version.Alternates = alternates
		entries = append(entries, version)
	}
	return entries
}

// sitemapPartSize is how many addresses one sitemap document lists (the plan's
// threshold, well under the protocol's 50,000). A site with more is announced
// as a sitemap index whose parts are /sitemap.xml?part=1, ?part=2, ….
const sitemapPartSize = 10000

// sitemapBudget bounds one sitemap answer as a whole, however many datasets and
// pages it reads; a sitemap that cannot finish in time answers 503.
var sitemapBudget = 25 * time.Second

// sitemapListPageSize is the bounded page each list read asks for.
const sitemapListPageSize = 20

// sitemapIndex is the root <sitemapindex> of a sitemap split into parts.
type sitemapIndex struct {
	XMLName  xml.Name          `xml:"sitemapindex"`
	XMLNS    string            `xml:"xmlns,attr"`
	Sitemaps []sitemapIndexRef `xml:"sitemap"`
}

type sitemapIndexRef struct {
	Loc string `xml:"loc"`
}

// sitemapHandler lists what a signed-out visitor can open: Home, each dataset
// in the visitor's main menu (owner decision D2, WL175) and every article the
// visitor may read in those datasets, at the addresses their pages declare
// canonical (K44) with the words of the article's title (K428). Everything is read as the
// visitor through the canonical row reader, so the sitemap can never name a row
// or dataset a visitor may not read. A date is given only when the visitor may
// read the row's own modification time. The answer is not cached: a sitemap
// read later must not list a row whose rights have since changed. When the
// settings or the catalogue cannot be read, or the whole answer cannot finish
// within sitemapBudget, the answer is 503, so search engines retry instead of
// dropping the site's addresses.
func sitemapHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	ctx, cancel := context.WithTimeout(r.Context(), sitemapBudget)
	defer cancel()
	allowed, known := readIndexingPolicyContext(ctx)
	if !known {
		http.Error(w, "sitemap temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	if !allowed {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, xml.Header)
		fmt.Fprint(w, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"></urlset>`)
		return
	}

	baseURL := resolveBaseURL(r)
	urls, err := collectSitemapURLs(ctx, baseURL)
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		log.Printf("\033[31m[sitemapHandler] sitemap unavailable: %v\033[0m", err)
		http.Error(w, "sitemap temporarily unavailable", http.StatusServiceUnavailable)
		return
	}

	parts := (len(urls) + sitemapPartSize - 1) / sitemapPartSize
	var document any = newURLSet(urls)
	if rawPart := r.URL.Query().Get("part"); rawPart != "" {
		part, err := strconv.Atoi(rawPart)
		if err != nil || part < 1 || part > parts || parts < 2 {
			http.NotFound(w, r)
			return
		}
		end := part * sitemapPartSize
		if end > len(urls) {
			end = len(urls)
		}
		document = newURLSet(urls[(part-1)*sitemapPartSize : end])
	} else if parts > 1 {
		index := sitemapIndex{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
		for part := 1; part <= parts; part++ {
			index.Sitemaps = append(index.Sitemaps, sitemapIndexRef{Loc: baseURL + "/sitemap.xml?part=" + strconv.Itoa(part)})
		}
		document = index
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, xml.Header)
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(document); err != nil {
		log.Printf("\033[31m[sitemapHandler] encode error: %v\033[0m", err)
	}
}

// newURLSet wraps entries in a <urlset>, declaring the xhtml namespace only
// when some entry names its language versions.
func newURLSet(urls []urlEntry) urlSet {
	set := urlSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: urls}
	for _, entry := range urls {
		if len(entry.Alternates) > 0 {
			set.XHTML = "http://www.w3.org/1999/xhtml"
			break
		}
	}
	return set
}

// collectSitemapURLs reads every address the sitemap announces, in order: Home,
// then each published dataset followed by its articles, newest first.
func collectSitemapURLs(ctx context.Context, baseURL string) ([]urlEntry, error) {
	datasets, err := publicArticlesDatasetsReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("published datasets: %w", err)
	}
	languages := pageLanguagesReader(ctx)
	language := languages.Default
	pageEntries := func(entry urlEntry, path string) []urlEntry {
		return sitemapLanguageVersions(entry, languages.AddressLanguages(), language, func(code string) string {
			return withAddressLanguage(baseURL+path, code, nil)
		})
	}
	urls := pageEntries(urlEntry{ChangeFreq: "daily", Priority: "1.0"}, "/")
	for _, dataset := range datasets {
		datasetSegment := url.PathEscape(dataset.PreferredName)
		datasetStart := len(urls)
		urls = append(urls, pageEntries(urlEntry{ChangeFreq: "daily", Priority: "0.8"}, "/"+datasetSegment)...)
		datasetEnd := len(urls)
		var newest time.Time
		for offset := 0; ; {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			articles, more, err := publicArticlesListReader(ctx, dataset, offset, sitemapListPageSize, language)
			if err != nil {
				return nil, fmt.Errorf("articles of %s: %w", dataset.Name, err)
			}
			for _, article := range articles {
				entry := urlEntry{}
				if !article.Updated.IsZero() {
					entry.LastMod = article.Updated.UTC().Format(time.RFC3339)
					if article.Updated.After(newest) {
						newest = article.Updated
					}
				}
				urls = append(urls, sitemapLanguageVersions(entry, articleVersions(article, languages), language, func(code string) string {
					return baseURL + articleAddressFor(datasetSegment, article, code, language)
				})...)
			}
			if !more || len(articles) == 0 {
				break
			}
			offset += len(articles)
		}
		if !newest.IsZero() {
			for index := datasetStart; index < datasetEnd; index++ {
				urls[index].LastMod = newest.UTC().Format(time.RFC3339)
			}
		}
	}
	return urls, nil
}
