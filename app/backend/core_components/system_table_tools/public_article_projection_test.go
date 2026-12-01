// public_article_projection_test.go
// Pins how one authorized Article response becomes a public page's title, description, picture and address words.
// Covers field roles, hidden and owner-only fields, multilingual values and the plain-text conversion.
package system_table_tools

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func projectionResult(columns []string, types map[string]string, row map[string]string) frontPageArticleResult {
	result := frontPageArticleResult{Columns: columns, Types: map[string]json.RawMessage{}, Data: []map[string]json.RawMessage{{}}}
	for column, description := range types {
		result.Types[column] = json.RawMessage(description)
	}
	for column, value := range row {
		result.Data[0][column] = json.RawMessage(value)
	}
	return result
}

func TestProjectPublicArticleReadsRolesInTheirArticleOrder(t *testing.T) {
	result := projectionResult(
		[]string{"id", "title", "teaser", "body", "cached_image", "updated"},
		map[string]string{
			"id":           `{"card_element":"details"}`,
			"title":        `{"card_element":"header","is_multilingual":true}`,
			"teaser":       `{"card_element":"description9","is_multilingual":true}`,
			"body":         `{"card_element":"description2","is_multilingual":true}`,
			"cached_image": `{"card_element":"image"}`,
			"updated":      `{"card_element":"details10"}`,
		},
		map[string]string{
			"id":           `"287"`,
			"title":        `"{\"en\":\"Helsinki to Vienna\",\"fi\":\"Helsingistä Wieniin\"}"`,
			"teaser":       `"{\"en\":\"Short teaser\"}"`,
			"body":         `{"en":"<p>First paragraph &amp; more.</p><p>Second <b>bold</b> one.</p><script>alert(1)</script>","fi":"<p>Suomeksi.</p>"}`,
			"cached_image": `"10007_159_177.jpg"`,
			"updated":      `"2026-10-08T12:30:00Z"`,
		},
	)
	article := projectPublicArticle(result, "en", []string{"en", "fi"}, noTranslations)
	if article.ID != "287" || article.Title != "Helsinki to Vienna" || article.TitleLanguage != "en" {
		t.Fatalf("title: %+v", article)
	}
	if !reflect.DeepEqual(article.Slugs, map[string]string{"en": "helsinki-to-vienna", "fi": "helsingista-wieniin"}) {
		t.Fatalf("slugs = %v", article.Slugs)
	}
	if !reflect.DeepEqual(article.Paragraphs, []string{"First paragraph & more.", "Second bold one."}) {
		t.Fatalf("paragraphs = %q (description2 comes before description9; script content is dropped)", article.Paragraphs)
	}
	if article.ImagePath != "/storage/10007/159/original/10007_159_177.jpg" {
		t.Fatalf("image = %q", article.ImagePath)
	}
	if article.Updated.IsZero() || article.Updated.Year() != 2026 {
		t.Fatalf("updated = %v", article.Updated)
	}
	finnish := projectPublicArticle(result, "fi", []string{"en", "fi"}, noTranslations)
	if finnish.Title != "Helsingistä Wieniin" || finnish.TitleLanguage != "fi" || finnish.Description != "Suomeksi." {
		t.Fatalf("Finnish: %+v", finnish)
	}
	// A language the row lacks falls back the way the application does, and says so.
	swedish := projectPublicArticle(result, "sv", []string{"en", "fi"}, noTranslations)
	if swedish.Title != "Helsinki to Vienna" || swedish.TitleLanguage != "en" {
		t.Fatalf("fallback: %+v", swedish)
	}
}

func TestProjectPublicArticleLeavesOutWhatAVisitorMayNotSee(t *testing.T) {
	for name, description := range map[string]string{
		"hidden everywhere": `{"card_element":"header","hide_everywhere":true}`,
		"owner only":        `{"card_element":"header","hide_on_bg_crd_if_not_own":true}`,
		"server only":       `{"card_element":"header","client_delivery_mode":"server_only"}`,
		"not authorized":    `{"card_element":"header","authorized":false}`,
		"hidden role":       `{"card_element":"header,hidden"}`,
		"is hidden":         `{"card_element":"header","is_hidden":true}`,
	} {
		result := projectionResult([]string{"id", "secret"},
			map[string]string{"id": `{}`, "secret": description},
			map[string]string{"id": `1`, "secret": `"The private title"`})
		article := projectPublicArticle(result, "en", []string{"en"}, noTranslations)
		if article.Title != "" || len(article.Slugs) != 0 {
			t.Errorf("%s: printed %+v", name, article)
		}
	}
}

func TestProjectPublicArticleToleratesUnexpectedMetadataTypes(t *testing.T) {
	result := projectionResult([]string{"id", "title"},
		map[string]string{"id": `{}`, "title": `{"card_element":"header","co_number":"5","authorized":"yes","data_type":7}`},
		map[string]string{"id": `"9"`, "title": `"Plain title"`})
	if article := projectPublicArticle(result, "en", nil, noTranslations); article.Title != "Plain title" {
		t.Fatalf("an odd metadata value dropped the title: %+v", article)
	}
}

func TestProjectPublicArticleInfersAPlainTitleColumnLikeTheApplication(t *testing.T) {
	result := projectionResult([]string{"id", "description", "title"},
		map[string]string{
			"id":          `{"card_element":"details","data_type":"integer","co_number":1}`,
			"description": `{"card_element":"details","data_type":"text","co_number":2}`,
			"title":       `{"card_element":"details","data_type":"text","is_multilingual":true,"co_number":3}`,
		},
		map[string]string{"id": `1`, "description": `"Not a title"`, "title": `"{\"en\":\"Save up to 20 percent\",\"fi\":\"Säästä jopa 20 prosenttia\"}"`})
	article := projectPublicArticle(result, "fi", []string{"en", "fi"}, noTranslations)
	if article.Title != "Säästä jopa 20 prosenttia" || article.Slugs["en"] != "save-up-to-20-percent" {
		t.Fatalf("inferred title: %+v", article)
	}

	long := projectionResult([]string{"id", "name"},
		map[string]string{"id": `{}`, "name": `{"card_element":"details","data_type":"text"}`},
		map[string]string{"id": `1`, "name": `"` + strings.Repeat("x", 161) + `"`})
	if article := projectPublicArticle(long, "en", nil, noTranslations); article.Title != "" {
		t.Fatalf("a 161-character value became a title: %q", article.Title)
	}
	relation := projectionResult([]string{"id", "name"},
		map[string]string{"id": `{}`, "name": `{"card_element":"details","data_type":"text","foreign_table":"people"}`},
		map[string]string{"id": `1`, "name": `"42"`})
	if article := projectPublicArticle(relation, "en", nil, noTranslations); article.Title != "" {
		t.Fatalf("a relation id became a title: %q", article.Title)
	}
}

func TestArticleImagePathFollowsTheApplicationsResolver(t *testing.T) {
	for value, want := range map[string]string{
		"117_12_3.jpg":                "/storage/117/12/original/117_12_3.jpg",
		"117_12_3.jpg?v=2":            "/storage/117/12/original/117_12_3.jpg?v=2",
		"/storage/media/7/1000/x.jpg": "/storage/media/7/1000/x.jpg",
		"https://example.com/a.png":   "https://example.com/a.png",
		"logo.svg":                    "/storage/logo.svg",
		"":                            "",
		"{\"file\":1}":                "",
	} {
		if got := articleImagePath(value); got != want {
			t.Errorf("articleImagePath(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestArticleParagraphsSplitPlainTextOnBlankLines(t *testing.T) {
	got := articleParagraphs("First line\ncontinues here.\n\nSecond paragraph.\r\n\r\nThird &lt;not a tag&gt;")
	want := []string{"First line continues here.", "Second paragraph.", "Third <not a tag>"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("paragraphs = %q, want %q", got, want)
	}
}

func noTranslations(language, key string) string { return "" }

func TestProjectPublicArticleTranslatesALanguageKeyHeader(t *testing.T) {
	result := projectionResult([]string{"id", "label"},
		map[string]string{"id": `{}`, "label": `{"card_element":"header+lang_key","is_multilingual":false}`},
		map[string]string{"id": `5`, "label": `"contact_page_title"`})
	translate := func(language, key string) string {
		if key != "contact_page_title" {
			return ""
		}
		return map[string]string{"fi": "Ota yhteyttä", "en": "Contact"}[language]
	}
	article := projectPublicArticle(result, "fi", []string{"en", "fi"}, translate)
	if article.Title != "Ota yhteyttä" || article.Slugs["en"] != "contact" || article.Slugs["fi"] != "ota-yhteytta" ||
		strings.Join(article.TitleVersions, ",") != "en,fi" || article.TitleLanguage != "fi" {
		t.Fatalf("language-key title: %+v", article)
	}
}

// A page may infer a plain title from a conventional column name. RSS must
// distinguish a key that reached that fallback from a real title with identical text.
func TestArticleFeedDistinguishesUntranslatedTitleKeys(t *testing.T) {
	const stored = "sample_article_label"
	for _, column := range publicArticleTitleNames {
		for _, tc := range []struct {
			name, role, translation, wantTitle string
			wantUntranslated                   bool
		}{
			{"missing", "header + lang_key", "", stored, true},
			{"blank", "header+lang-key", "  ", stored, true},
			{"translated", "header + lang_key", "Otsikko", "Otsikko", false},
			{"equal to key", "header+lang-key", stored, stored, false},
			{"ordinary", "header", "", stored, false},
			{"unmarked fallback", "details+lang_key", "", stored, false},
		} {
			t.Run(column+"/"+tc.name, func(t *testing.T) {
				meta, err := json.Marshal(map[string]string{"data_type": "text", "card_element": tc.role})
				if err != nil {
					t.Fatal(err)
				}
				result := projectionResult([]string{"id", column}, map[string]string{"id": "{}", column: string(meta)},
					map[string]string{"id": "5", column: `"sample_article_label"`})
				translate := func(language, key string) string {
					if language == "fi" && key == stored {
						return tc.translation
					}
					return ""
				}
				article := projectPublicArticle(result, "fi", []string{"en", "fi"}, translate)
				if article.Title != tc.wantTitle || article.UntranslatedTitleKey != tc.wantUntranslated {
					t.Fatalf("title %q, untranslated key %t", article.Title, article.UntranslatedTitleKey)
				}
			})
		}
	}
}

// A heading stored with markup, as fintravel.fi's "<h1>...</h1>" blog title, reads
// as its words in page heads and lists, and its address words are those words,
// never "h1…h1" from the markup. How markup reads is pinned by the examples in
// app/testing/shared_contracts/heading_text_examples.json.
func TestProjectPublicArticleReadsAMarkedUpHeadingAsText(t *testing.T) {
	result := projectionResult(
		[]string{"id", "title"},
		map[string]string{"id": `{"card_element":"details"}`, "title": `{"card_element":"header"}`},
		map[string]string{"id": `"3"`, "title": `"<h1>An unexpected payment request? Check &amp; pay</h1>"`},
	)
	article := projectPublicArticle(result, "en", []string{"en"}, noTranslations)
	if article.Title != "An unexpected payment request? Check & pay" {
		t.Fatalf("title = %q", article.Title)
	}
	if article.Slugs["en"] != "an-unexpected-payment-request-check-pay" {
		t.Fatalf("address words = %q, want the words of the title the reader sees", article.Slugs["en"])
	}
}

// The app passes over a heading whose markup has no words to show, or reads as
// a hidden false or null, and names the record by the next title. The address
// words are that title's words too; an older address is redirected to them.
func TestProjectPublicArticleSkipsAHeadingWithNoWordsAndAddressesTheShownTitle(t *testing.T) {
	types := map[string]string{
		"id":     `{"card_element":"details"}`,
		"kicker": `{"card_element":"header","hide_false_null_on_big_crd":true}`,
		"title":  `{"card_element":"header"}`,
		"name":   `{"card_element":"details","data_type":"text"}`,
	}
	for _, c := range []struct{ kicker, title, wantTitle, wantWords string }{
		{"<h2> </h2>", "<h1>Hotel <em>news</em></h1>", "Hotel news", "hotel-news"},
		{"<style>ignored</style>", "Plain title", "Plain title", "plain-title"},
		{"<b>False</b>", "Plain title", "Plain title", "plain-title"},
		{"<h2> </h2>", "<br>", "Inferred name", "inferred-name"},
		{"Vector<T>", "Plain title", "Vector<T>", "vectort"},
	} {
		kicker, _ := json.Marshal(c.kicker)
		title, _ := json.Marshal(c.title)
		result := projectionResult([]string{"id", "kicker", "title", "name"}, types,
			map[string]string{"id": `"4"`, "kicker": string(kicker), "title": string(title), "name": `"Inferred name"`})
		article := projectPublicArticle(result, "en", []string{"en"}, noTranslations)
		if article.Title != c.wantTitle || article.Slugs["en"] != c.wantWords {
			t.Errorf("headers %q, %q: title = %q, address words = %q; want %q, %q",
				c.kicker, c.title, article.Title, article.Slugs["en"], c.wantTitle, c.wantWords)
		}
	}
}

// Each language's address words stand on their own: a title with no words in
// the page's language must not take away the other languages' words, which the
// sitemap and the language links print.
func TestProjectPublicArticleKeepsOtherLanguagesWordsWhenThisLanguageHasNone(t *testing.T) {
	types := map[string]string{"id": `{"card_element":"details"}`, "title": `{"card_element":"header","data_type":"text"}`}
	stored, _ := json.Marshal(`{"en":"<h1> </h1>","fi":"<h1>Hotelliuutiset</h1>"}`)
	result := projectionResult([]string{"id", "title"}, types, map[string]string{"id": `"3"`, "title": string(stored)})
	article := projectPublicArticle(result, "en", []string{"en", "fi"}, noTranslations)
	if article.Slugs["fi"] != "hotelliuutiset" || article.Slugs["en"] != "" {
		t.Fatalf("address words = %v, want fi hotelliuutiset and no English words", article.Slugs)
	}
}

// A stored text can begin with a byte-order mark, as the first cell of an
// imported file does. The app's trim takes the mark away before it looks for a
// language map or for markup, so the server must not print the raw map as the
// title, nor read "<b" plus the mark as the start of a tag. The titles and
// address words are what the app's resolveRecordTitle and buildSlug return.
func TestProjectPublicArticleReadsATitleBehindAByteOrderMark(t *testing.T) {
	types := map[string]string{"id": `{"card_element":"details"}`, "title": `{"card_element":"header","data_type":"text"}`}
	for _, c := range []struct{ stored, language, wantTitle, wantWords string }{
		{"\ufeff{\"en\":\"Helsinki\",\"fi\":\"Helsingfors\"}", "en", "Helsinki", "helsinki"},
		{"\ufeff{\"en\":\"Helsinki\",\"fi\":\"Helsingfors\"}", "fi", "Helsingfors", "helsingfors"},
		{"{\"en\":\"Helsinki\",\"fi\":\"Helsingfors\"}\ufeff", "en", "Helsinki", "helsinki"},
		{"\ufeff<h1>Title</h1>", "en", "Title", "title"},
		{"Price <b\ufeff", "en", "Price <b", "price-b"},
	} {
		stored, _ := json.Marshal(c.stored)
		result := projectionResult([]string{"id", "title"}, types, map[string]string{"id": `"5"`, "title": string(stored)})
		article := projectPublicArticle(result, c.language, []string{"en", "fi"}, noTranslations)
		if article.Title != c.wantTitle || article.Slugs[c.language] != c.wantWords {
			t.Errorf("stored %q in %s: title = %q, address words = %q; want %q, %q",
				c.stored, c.language, article.Title, article.Slugs[c.language], c.wantTitle, c.wantWords)
		}
		if strings.Contains(c.stored, "Helsingfors") && !reflect.DeepEqual(article.TitleVersions, []string{"en", "fi"}) {
			t.Errorf("stored %q: title versions = %v, want the map's two languages", c.stored, article.TitleVersions)
		}
	}
}

// The app takes no title from a list or from an object that is not a language
// map: it names the record by the next title. Printed as it is stored, such a
// value would put JSON brackets into the page title and the address.
func TestProjectPublicArticlePassesOverAListOrObjectHeader(t *testing.T) {
	types := map[string]string{
		"id":     `{"card_element":"details"}`,
		"kicker": `{"card_element":"header","data_type":"text"}`,
		"title":  `{"card_element":"header","data_type":"text"}`,
	}
	for _, c := range []struct{ kicker, wantTitle, wantWords string }{
		{`["Title"]`, "Plain title", "plain-title"},
		{`["<b>x</b>"]`, "Plain title", "plain-title"},
		{`[]`, "Plain title", "plain-title"},
		{`{"a":1}`, "Plain title", "plain-title"},
		{`{"en":"Kicker","fi":"Kiilto"}`, "Kicker", "kicker"},
		{`5`, "5", "5"},
	} {
		result := projectionResult([]string{"id", "kicker", "title"}, types,
			map[string]string{"id": `"6"`, "kicker": c.kicker, "title": `"Plain title"`})
		article := projectPublicArticle(result, "en", []string{"en", "fi"}, noTranslations)
		if article.Title != c.wantTitle || article.Slugs["en"] != c.wantWords {
			t.Errorf("first header %s: title = %q, address words = %q; want %q, %q",
				c.kicker, article.Title, article.Slugs["en"], c.wantTitle, c.wantWords)
		}
	}
}

func TestPublicArticleInstantReadsOnlyPointsInTime(t *testing.T) {
	for raw, want := range map[string]string{
		`"2026-11-30T21:55:00Z"`:             "2026-11-30T21:55:00Z",
		`"2026-11-30T23:55:00.123456+02:00"`: "2026-11-30T21:55:00.123456Z",
		`"2026-11-30"`:                       "", // a date
		`"2026-06-14 09:30:45.123"`:          "", // a wall-clock time
		`1764539700`:                         "",
		`null`:                               "",
		``:                                   "",
	} {
		got := publicArticleInstant(json.RawMessage(raw))
		if want == "" && !got.IsZero() || want != "" && got.UTC().Format(time.RFC3339Nano) != want {
			t.Errorf("%s = %v, want %q", raw, got, want)
		}
	}
}

func TestPublicArticleDateColumnIsTheVisibleOrderInstant(t *testing.T) {
	const instant = `"data_type":"timestamp with time zone"`
	cases := []struct {
		name, order, column, description, want string
	}{
		{"created", "created", "created", `{` + instant + `,"card_element":"details"}`, "created"},
		{"created_at", "created_at", "created_at", `{"data_type":"TIMESTAMPTZ"}`, "created_at"},
		{"ordered by another column", "id", "created", `{` + instant + `}`, ""},
		{"ordered by a column that is not a creation time", "applied_at", "applied_at", `{` + instant + `}`, ""},
		{"not delivered", "created", "title", `{` + instant + `}`, ""},
		{"a date", "created", "created", `{"data_type":"date"}`, ""},
		{"a wall-clock time", "created", "created", `{"data_type":"timestamp without time zone"}`, ""},
		{"text that looks like a time", "created", "created", `{"data_type":"text"}`, ""},
		{"hidden everywhere", "created", "created", `{` + instant + `,"hide_everywhere":true}`, ""},
		{"hidden role", "created", "created", `{` + instant + `,"card_element":"hidden2"}`, ""},
		{"value not on the card, yet in the article", "created", "created", `{` + instant + `,"show_value_on_card":false}`, "created"},
		{"owner only", "created", "created", `{` + instant + `,"hide_on_bg_crd_if_not_own":true}`, ""},
		{"kept on the server", "created", "created", `{` + instant + `,"client_delivery_mode":"server_only"}`, ""},
		{"not authorized", "created", "created", `{` + instant + `,"authorized":false}`, ""},
		{"undescribed", "created", "created", ``, ""},
	}
	for _, c := range cases {
		result := frontPageArticleResult{Columns: []string{"id", c.column}, Types: map[string]json.RawMessage{c.column: json.RawMessage(c.description)}}
		if got := publicArticleDateColumn(result, c.order); got != c.want {
			t.Errorf("%s: date column = %q, want %q", c.name, got, c.want)
		}
	}
	// Only the column the list is ordered by counts, wherever it stands.
	both := frontPageArticleResult{Columns: []string{"created_at", "created"}, Types: map[string]json.RawMessage{
		"created_at": json.RawMessage(`{"data_type":"date"}`), "created": json.RawMessage(`{` + instant + `}`)}}
	if got := publicArticleDateColumn(both, "created"); got != "created" {
		t.Errorf("two creation columns: date column = %q", got)
	}
	if got := publicArticleDateColumn(both, "created_at"); got != "" {
		t.Errorf("ordered by a date: date column = %q", got)
	}
}

func TestProjectPublicArticleLeavesOutValuesTheCardDoesNotShow(t *testing.T) {
	result := projectionResult([]string{"id", "title", "name"},
		map[string]string{"id": `{}`, "title": `{"card_element":"header","show_value_on_card":false}`, "name": `{"data_type":"text"}`},
		map[string]string{"id": `"5"`, "title": `"Not on the card"`, "name": `"Shown"`})
	if article := projectPublicArticle(result, "en", []string{"en"}, noTranslations); article.Title != "Shown" {
		t.Fatalf("title = %q", article.Title)
	}
}

// The sitemap reads a row in the site's default language and a page in the
// reader's own. Both must name the same language versions, so a version is the
// language whose page really shows a title in it, never a language whose page
// falls back to another one's words, whichever language the row is read in.
func TestProjectPublicArticleVersionsDoNotDependOnTheLanguageRead(t *testing.T) {
	languages := []string{"en", "fi", "sv", "zh-CN"}
	translate := func(language, key string) string {
		return map[string]string{"en/label": "Contact", "fi/label": "Ota yhteyttä", "sv/other": "Annan"}[language+"/"+key]
	}
	header, headerKey := `{"card_element":"header","data_type":"text"}`, `{"card_element":"header+lang_key","data_type":"text"}`
	for _, c := range []struct {
		name, title, kicker, kickerRole string
		want                            []string
	}{
		{"two languages", `{"en":"Helsinki","fi":"Helsinki"}`, "", header, []string{"en", "fi"}},
		{"one language", `{"fi":"Otsikko"}`, "", header, []string{"fi"}},
		{"an empty text is no version and passes the title over", `{"en":"","fi":"Otsikko"}`, "", header, []string{"fi"}},
		{"a plain text is in no language", `Plain title`, "", header, nil},
		{"a map marked as plain text", `{"en":"Helsinki"}`, "", `{"card_element":"header","data_type":"text","is_multilingual":false}`, nil},
		{"a key in lower case", `{"en":"Weather","zh-cn":"天气"}`, "", header, []string{"en", "zh-CN"}},
		{"a key written as the site's code", `{"en":"Weather","zh-CN":"天气"}`, "", header, []string{"en", "zh-CN"}},
		{"a key with an underscore", `{"en":"Weather","zh_CN":"天气"}`, "", header, []string{"en", "zh-CN"}},
		{"a regional title with empty English", `{"en":"","zh-CN":"火车"}`, "", header, []string{"zh-CN"}},
		{"a regional title with invisible English", `{"en":"<h1> </h1>","zh_CN":"火车"}`, "", header, []string{"zh-CN"}},
		{"a key in capitals", `{"fi":"Otsikko","EN":"Title"}`, "", header, []string{"en", "fi"}},
		{"the base language's key is another language", `{"en":"Weather","zh":"天气"}`, "", header, []string{"en"}},
		{"the only text is shown everywhere and named by its key", `{"zh-CN":"天气"}`, "", header, []string{"zh-CN"}},
		{"a heading without words in one language", `{"en":"<h1> </h1>","fi":"Otsikko"}`, "", header, []string{"fi"}},
		{"another header shown where the first has nothing", `{"fi":"Toinen"}`, `{"en":"First","fi":""}`, header, []string{"en", "fi"}},
		{"a plain header shown first", `{"en":"Second","fi":"Toinen"}`, `First`, header, nil},
		{"a language key", `{"sv":"Andra"}`, `label`, headerKey, []string{"en", "fi", "sv"}},
		{"an untranslated language key", ``, `missing`, headerKey, nil},
	} {
		fields := map[string]string{"id": `{}`, "kicker": c.kickerRole, "title": header}
		if c.kicker == "" {
			fields["title"], fields["kicker"] = c.kickerRole, `{"card_element":"details","data_type":"text"}`
		}
		title, _ := json.Marshal(c.title)
		kicker, _ := json.Marshal(c.kicker)
		result := projectionResult([]string{"id", "kicker", "title"}, fields, map[string]string{"id": `"8"`, "kicker": string(kicker), "title": string(title)})
		for _, language := range append(languages, "de") {
			article := projectPublicArticle(result, language, languages, translate)
			if !reflect.DeepEqual(article.TitleVersions, c.want) {
				t.Errorf("%s, read in %s: versions %v, want %v", c.name, language, article.TitleVersions, c.want)
			}
			for _, version := range article.TitleVersions {
				if _, addressed := article.Slugs[version]; !addressed {
					t.Errorf("%s: version %s has no address words of its own: %v", c.name, version, article.Slugs)
				}
			}
		}
	}
}

// A heading with no words to show is passed over, so the title's language is that
// of the heading the page shows instead: it decides the canonical language of a
// page whose own language has no version, and which feed the article stands in.
func TestProjectPublicArticleTitleLanguageIsTheShownHeadings(t *testing.T) {
	types := map[string]string{"id": `{}`, "kicker": `{"card_element":"header"}`, "title": `{"card_element":"header"}`}
	for _, c := range []struct{ kicker, title, language, wantTitle, wantLanguage string }{
		{`{"sv":"<h1> </h1>"}`, `{"en":"News","fi":"Uutiset"}`, "sv", "News", "en"},
		{`{"sv":"<h1> </h1>"}`, `{"en":"News","fi":"Uutiset"}`, "fi", "Uutiset", "fi"},
		{`{"sv":"<h1> </h1>"}`, `News`, "sv", "News", ""},
		{`<h1> </h1>`, `{"en":"News"}`, "sv", "News", "en"},
		{`{"sv":"Nyheter"}`, `{"en":"News"}`, "sv", "Nyheter", "sv"},
		{`{"en":"","zh-CN":"火车"}`, `News`, "zh-CN", "火车", "zh-cn"},
		{`{"en":"<h1> </h1>","zh_CN":"火车"}`, `News`, "zh-CN", "火车", "zh-cn"},
		{`<h1> </h1>`, `<br>`, "sv", "", ""},
	} {
		kicker, _ := json.Marshal(c.kicker)
		title, _ := json.Marshal(c.title)
		result := projectionResult([]string{"id", "kicker", "title"}, types,
			map[string]string{"id": `"8"`, "kicker": string(kicker), "title": string(title)})
		article := projectPublicArticle(result, c.language, []string{"en", "fi", "sv", "zh-CN"}, noTranslations)
		if article.Title != c.wantTitle || article.TitleLanguage != c.wantLanguage {
			t.Errorf("%s, %s read in %s: title %q in %q, want %q in %q", c.kicker, c.title, c.language,
				article.Title, article.TitleLanguage, c.wantTitle, c.wantLanguage)
		}
	}
}

// A conventional title column that merely carries a language-key header whose key
// has no copy prints the stored key, which is in no language.
func TestProjectPublicArticleVersionsLeaveOutAnUntranslatedKey(t *testing.T) {
	result := projectionResult([]string{"id", "title"},
		map[string]string{"id": `{}`, "title": `{"card_element":"header+lang_key","data_type":"text"}`},
		map[string]string{"id": `"8"`, "title": `"sample_article_label"`})
	translate := func(language, key string) string {
		return map[string]string{"fi/sample_article_label": "Otsikko"}[language+"/"+key]
	}
	article := projectPublicArticle(result, "en", []string{"en", "fi"}, translate)
	if article.Title != "sample_article_label" || !reflect.DeepEqual(article.TitleVersions, []string{"fi"}) {
		t.Fatalf("title %q versions %v", article.Title, article.TitleVersions)
	}
}
