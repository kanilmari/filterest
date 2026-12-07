// root_handler_fixture_test.go
// Builds the fake database, session store, frontend and browser a root-page test needs.
// Between the root page's tests and the configuration, session and metadata sources it reads.
// Exists so the several test files that exercise the root page describe one installation
// rather than each inventing its own, and so a test can say what that installation's
// datasets are called and what their rows say without reaching a real database.
// Uses no network and no database.
package router

import (
	"cmp"
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/auth_generation"
	"easelect/backend/core_components/dataset_routes"
	"easelect/backend/core_components/lang"
	e_sessions "easelect/backend/core_components/sessions"
	"easelect/backend/core_components/system_table_tools"

	gorillaSessions "github.com/gorilla/sessions"
)

var rootHandlerDriverCounter int64
var rootHandlerTestKey = []byte("root-handler-test-secret-32-bytes")

// The one browser every root-handler fixture speaks for. See
// attachRootHandlerSessionUser for why a test session carries a binding at all.
const (
	rootHandlerTestDeviceID    = "root-handler-test-device"
	rootHandlerTestFingerprint = "root-handler-test-fingerprint"
)

// The dataset column this fixture's rows are titled by, the way an installation
// marks one column as a card's header.
const rootHandlerTestRowTitleColumn = "otsikko"

// A public file of the frontend's own, and what it contains.
const (
	rootHandlerTestStylesheet     = "root_handler_fixture.css"
	rootHandlerTestStylesheetBody = ":root{--fixture:1}"
)

// rootHandlerMockConfig is everything one test's installation says about itself:
// whether it lets a visitor browse without signing in, which role it runs in,
// whether it is still waiting for its first administrator, and what its one
// dataset and that dataset's row are called. The last two exist because the root
// page writes a dataset's description into the page it returns, and once wrote a
// row's title there too (removed in WL140), so a test that asks whether those
// reached a browser needs them to have been worth reading in the first place.
type rootHandlerMockConfig struct {
	loginToBrowse      bool
	displayIndexHTML   bool
	instanceRole       string
	firstRun           bool
	datasetDescription string
	rowTitle           string
	secondaryAlias     string
	translations       map[string]map[string]string
	metadataQueries    *[]string
	enabledLanguages   []string
	defaultLanguage    string // "" is English
	indexingOff        bool
	indexingUnreadable bool
}

type rootHandlerMockDriver struct {
	config rootHandlerMockConfig
}

type rootHandlerMockConn struct {
	config rootHandlerMockConfig
}

type rootHandlerMockTx struct{}

type rootHandlerMockRows struct {
	cols  []string
	vals  []driver.Value
	done  bool
	empty bool
}

func (d *rootHandlerMockDriver) Open(_ string) (driver.Conn, error) {
	return &rootHandlerMockConn{config: d.config}, nil
}

func (c *rootHandlerMockConn) Prepare(_ string) (driver.Stmt, error) {
	return nil, fmt.Errorf("prepare not supported")
}

func (c *rootHandlerMockConn) Close() error              { return nil }
func (c *rootHandlerMockConn) Begin() (driver.Tx, error) { return &rootHandlerMockTx{}, nil }
func (t *rootHandlerMockTx) Commit() error               { return nil }
func (t *rootHandlerMockTx) Rollback() error             { return nil }
func (r *rootHandlerMockRows) Columns() []string         { return r.cols }
func (r *rootHandlerMockRows) Close() error              { return nil }

func (r *rootHandlerMockRows) Next(dest []driver.Value) error {
	if r.done || r.empty {
		return io.EOF
	}
	r.done = true
	copy(dest, r.vals)
	return nil
}

func (c *rootHandlerMockConn) Query(query string, args []driver.Value) (driver.Rows, error) {
	namedArgs := make([]driver.NamedValue, len(args))
	for i, arg := range args {
		namedArgs[i] = driver.NamedValue{Ordinal: i + 1, Value: arg}
	}
	return c.QueryContext(context.Background(), query, namedArgs)
}

func (c *rootHandlerMockConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if c.config.metadataQueries != nil {
		*c.config.metadataQueries = append(*c.config.metadataQueries, query)
	}
	switch {
	case strings.Contains(query, "WHERE key = $1") && len(args) > 0 && args[0].Value == backend.DisplayIndexHTMLAtStartupKey:
		return &rootHandlerMockRows{cols: []string{"boolean_value"}, vals: []driver.Value{c.config.displayIndexHTML}}, nil
	case strings.Contains(query, "FROM system_db_table_aliases"):
		if strings.Contains(query, "SELECT table_uid, alias_slug") {
			return &rootHandlerMockRows{cols: []string{"table_uid", "alias_slug", "is_primary"},
				vals: []driver.Value{int64(7), c.config.secondaryAlias, false}, empty: c.config.secondaryAlias == ""}, nil
		}
		if strings.Contains(query, "a.is_primary IS TRUE") || c.config.secondaryAlias == "" {
			return &rootHandlerMockRows{cols: []string{"table_name", "alias_slug"}, empty: true}, nil
		}
		return &rootHandlerMockRows{cols: []string{"table_name", "alias_slug"}, vals: []driver.Value{"app_service_catalog", c.config.secondaryAlias}}, nil
	case strings.Contains(query, "SELECT table_uid, table_name"):
		if strings.Contains(query, "schema_name") {
			return &sitemapMockRows{cols: []string{"table_uid", "table_name", "schema_name"}, vals: [][]driver.Value{
				{int64(7), "app_service_catalog", "public"}, {int64(8), "app_cloud_services", "public"},
			}}, nil
		}
		return &rootHandlerMockRows{cols: []string{"table_uid", "table_name"}, vals: []driver.Value{int64(7), "app_service_catalog"}}, nil
	case strings.Contains(query, "WHERE key = $1") &&
		len(args) > 0 &&
		args[0].Value == "first_run":
		return &rootHandlerMockRows{
			cols: []string{"boolean_value"},
			vals: []driver.Value{c.config.firstRun},
		}, nil
	case strings.Contains(query, "FROM system_config") &&
		len(args) > 0 &&
		args[0].Value == "easelect_instance_role":
		role := c.config.instanceRole
		if role == "" {
			role = backend.EaselectInstanceRoleApplication
		}
		return &rootHandlerMockRows{
			cols: []string{"text_value"},
			vals: []driver.Value{role},
		}, nil
	case strings.Contains(query, "allow_search_indexing"):
		if c.config.indexingUnreadable {
			return nil, fmt.Errorf("the indexing setting cannot be read")
		}
		return &rootHandlerMockRows{cols: []string{"boolean_value"}, vals: []driver.Value{false}, empty: !c.config.indexingOff}, nil
	case strings.Contains(query, "login_to_browse"):
		return &rootHandlerMockRows{
			cols: []string{"boolean_value"},
			vals: []driver.Value{c.config.loginToBrowse},
		}, nil
	// Public favicon pipeline fixtures carry an ordinary enabled browser account.
	case strings.Contains(query, "SELECT ur.api_only, ur.authentication_generation"):
		return &rootHandlerMockRows{cols: []string{"api_only", "authentication_generation", "enabled"}, vals: []driver.Value{false, int64(1), true}}, nil
	case strings.Contains(query, "SELECT rate_limit_amount, rate_limit_minutes"):
		// Exercise the normal non-zero limits, including for public routes.
		amount, minutes := defaultRateLimitForHandler(fmt.Sprint(args[0].Value))
		return &rootHandlerMockRows{cols: []string{"rate_limit_amount", "rate_limit_minutes"}, vals: []driver.Value{int64(amount), int64(minutes)}}, nil
	case strings.Contains(query, "dataset.ui_hidden"):
		return &rootHandlerMockRows{cols: []string{"hidden"}, vals: []driver.Value{false}}, nil
	case strings.Contains(query, "SELECT COALESCE(specific_table_related, true)"):
		return &rootHandlerMockRows{cols: []string{"specific_table_related"}, vals: []driver.Value{true}}, nil
	case strings.Contains(query, "FROM system_group_table_func_rights"):
		allowed := len(args) > 2 &&
			fmt.Sprint(args[0].Value) == "/api/get-results" &&
			fmt.Sprint(args[2].Value) == "7"
		return &rootHandlerMockRows{
			cols:  []string{"exists"},
			vals:  []driver.Value{1},
			empty: !allowed,
		}, nil
	case strings.Contains(query, "ORDER BY sort_order, language_code") && c.config.enabledLanguages != nil:
		rows := &sitemapMockRows{cols: []string{
			"language_code", "english_name", "native_name", "script_code", "region_code",
			"is_enabled", "is_default", "fallback_language_code", "coverage_status", "review_status",
			"public_selector_ready", "sort_order",
		}}
		for index, code := range c.config.enabledLanguages {
			rows.vals = append(rows.vals, []driver.Value{
				code, code, code, "", nil, true, code == cmp.Or(c.config.defaultLanguage, "en"), nil, "complete", "approved", true, int64(index),
			})
		}
		return rows, nil
	// A language without a column of its own is served along its fallback chain
	// (lang/language_chain_serving.go): the chain first, then its own rows.
	case strings.Contains(query, "WITH RECURSIVE chain"):
		rows := &sitemapMockRows{cols: []string{"language_code", "is_enabled", "coverage_status", "review_status"}}
		if len(args) > 0 {
			code := fmt.Sprint(args[0].Value)
			rows.vals = append(rows.vals, []driver.Value{code, slices.Contains(c.config.enabledLanguages, code), "complete", "approved"})
		}
		return rows, nil
	case strings.Contains(query, "FROM system_lang_key_translations AS translations"):
		rows := &sitemapMockRows{cols: []string{"lang_key", "translation"}}
		if len(args) > 0 {
			for key, value := range c.config.translations[fmt.Sprint(args[0].Value)] {
				if len(args) > 1 && fmt.Sprint(args[1].Value) != key {
					continue
				}
				if len(args) > 1 {
					rows.cols = []string{"translation"}
					rows.vals = append(rows.vals, []driver.Value{value})
					continue
				}
				rows.vals = append(rows.vals, []driver.Value{key, value})
			}
		}
		return rows, nil
	case strings.Contains(query, "WITH RECURSIVE locale_chain"):
		rows := &sitemapMockRows{cols: []string{"lang_key", "translation"}}
		if len(args) > 0 {
			for key, value := range c.config.translations[fmt.Sprint(args[0].Value)] {
				rows.vals = append(rows.vals, []driver.Value{key, value})
			}
		}
		return rows, nil
	case strings.Contains(query, "SELECT lang_key,") && strings.Contains(query, "FROM system_lang_keys"):
		rows := &sitemapMockRows{cols: []string{"lang_key", "translation"}}
		for code, translations := range c.config.translations {
			if !strings.Contains(query, `"`+code+`"`) {
				continue
			}
			for key, value := range translations {
				rows.vals = append(rows.vals, []driver.Value{key, value})
			}
		}
		return rows, nil
	case strings.Contains(query, "FROM system_lang_keys"):
		if len(args) > 0 {
			code := strings.Trim(strings.Fields(query)[1], `"`)
			if value, found := c.config.translations[code][fmt.Sprint(args[0].Value)]; found {
				return &rootHandlerMockRows{cols: []string{code}, vals: []driver.Value{value}}, nil
			}
		}
		return &rootHandlerMockRows{cols: []string{"en"}, empty: true}, nil
	case strings.Contains(query, "SELECT display_name FROM system_db_tables WHERE table_uid = $1"):
		return &rootHandlerMockRows{cols: []string{"display_name"}, empty: true}, nil
	case strings.Contains(query, "SELECT description FROM system_db_tables WHERE table_uid = $1"):
		return &rootHandlerMockRows{
			cols:  []string{"description"},
			vals:  []driver.Value{c.config.datasetDescription},
			empty: c.config.datasetDescription == "",
		}, nil
	// The two steps that once turned a row address into the row's own title: first
	// which column of the dataset is the card header, then that column's value in the
	// row. The page no longer asks (WL140). They stay answerable so that a page which
	// started asking again would put the title into its body and fail the tests.
	case strings.Contains(query, "FROM system_column_details"):
		return &rootHandlerMockRows{
			cols:  []string{"column_name"},
			vals:  []driver.Value{rootHandlerTestRowTitleColumn},
			empty: c.config.rowTitle == "",
		}, nil
	case strings.Contains(query, "WHERE id = $1 LIMIT 1"):
		return &rootHandlerMockRows{
			cols:  []string{rootHandlerTestRowTitleColumn},
			vals:  []driver.Value{c.config.rowTitle},
			empty: c.config.rowTitle == "",
		}, nil
	default:
		return nil, fmt.Errorf("unexpected query: %s", query)
	}
}

func setupRootHandlerMockDB(t *testing.T, loginToBrowse bool) {
	setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{
		loginToBrowse: loginToBrowse,
		instanceRole:  backend.EaselectInstanceRoleApplication,
	})
}

func setupRootHandlerMockDBWithRole(t *testing.T, loginToBrowse bool, instanceRole string) {
	setupRootHandlerMockDBWithConfig(t, rootHandlerMockConfig{
		loginToBrowse: loginToBrowse,
		instanceRole:  instanceRole,
	})
}

func setupRootHandlerMockDBWithConfig(t *testing.T, config rootHandlerMockConfig) {
	t.Helper()

	orig := backend.Db
	origAdmin := backend.DbAdmin
	origConfidential := backend.DbConfidential
	name := fmt.Sprintf(
		"root_handler_%d_%d",
		time.Now().UnixNano(),
		atomic.AddInt64(&rootHandlerDriverCounter, 1),
	)
	sql.Register(name, &rootHandlerMockDriver{config: config})

	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	backend.Db = db
	backend.DbAdmin = nil
	backend.DbConfidential = db
	backend.ResetEaselectInstanceRoleCache()
	stubPublicArticleReads(t, nil)

	t.Cleanup(func() {
		_ = db.Close()
		backend.Db = orig
		backend.DbAdmin = origAdmin
		backend.DbConfidential = origConfidential
		backend.ResetEaselectInstanceRoleCache()
	})
}

func openRootHandlerFirstRunDB(t *testing.T) *sql.DB {
	t.Helper()
	name := fmt.Sprintf(
		"root_handler_first_run_%d_%d",
		time.Now().UnixNano(),
		atomic.AddInt64(&rootHandlerDriverCounter, 1),
	)
	sql.Register(name, &rootHandlerMockDriver{config: rootHandlerMockConfig{firstRun: true}})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func setupRootHandlerSessionStore(t *testing.T) {
	t.Helper()

	origStore := e_sessions.Store
	origSessionName := e_sessions.SessionName

	store := gorillaSessions.NewCookieStore(rootHandlerTestKey)
	store.Options = &gorillaSessions.Options{
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   false,
	}
	e_sessions.Store = store
	e_sessions.SessionName = "session"

	t.Cleanup(func() {
		e_sessions.Store = origStore
		e_sessions.SessionName = origSessionName
	})
}

func setupRootHandlerFrontend(t *testing.T) {
	t.Helper()

	origFrontendDir := localFrontendDir
	frontendDir := t.TempDir()
	t.Setenv("SITE_NAME", "Test Product")

	// The head carries the same metadata the real app/frontend/index.html
	// fills from the server, because those are what a page returned to the wrong
	// browser would have disclosed. The rest of that file is irrelevant here.
	indexHTML := `<!DOCTYPE html><html><head>` +
		`<title>{{.PageTitle}}</title>` +
		`<link rel="canonical" href="{{.CanonicalURL}}">` +
		`<meta name="description" content="{{.MetaDescription}}">` +
		`<meta property="og:title" content="{{.OGTitle}}">` +
		`<meta property="og:url" content="{{.OGURL}}">` +
		`<meta property="og:description" content="{{.OGDescription}}">` +
		`{{if .RobotsNoIndex}}<meta name="robots" content="noindex, nofollow">{{end}}` +
		`</head><body>root-shell {{.SiteName}} product {{.ProductName}}</body></html>`
	if err := os.WriteFile(filepath.Join(frontendDir, "index.html"), []byte(indexHTML), 0o644); err != nil {
		t.Fatalf("WriteFile(index.html) error = %v", err)
	}
	// Public image fixtures follow the site's maintained icon, not the retired logo.
	iconDir := filepath.Join(frontendDir, "icons", "site_favicons")
	if err := os.MkdirAll(iconDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(iconDir, "site-initial-f-v1-16.png"), []byte("png"), 0o644); err != nil {
		t.Fatalf("WriteFile(site favicon) error = %v", err)
	}
	// One of the frontend's own files, so a test can ask whether the site still
	// hands out the stylesheet its login page needs in order to look like a page.
	if err := os.WriteFile(filepath.Join(frontendDir, rootHandlerTestStylesheet), []byte(rootHandlerTestStylesheetBody), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", rootHandlerTestStylesheet, err)
	}

	localFrontendDir = frontendDir
	t.Cleanup(func() {
		localFrontendDir = origFrontendDir
	})
}

// attachRootHandlerSessionUser gives the request the session of a real browser:
// an identity, and the device and fingerprint values that bind that identity to
// this one browser. A signed-in request always carries both, because they are
// written at sign-in and the pipeline stages compare every protected request
// against them; the root page refuses a sign-in that arrives without them. A
// fixture that supplied only the identity would therefore describe a browser
// that cannot exist. The values are the same for every test session, which is
// all a single-browser test needs.
func attachRootHandlerSessionUser(t *testing.T, req *http.Request, userID int) {
	t.Helper()

	session, err := e_sessions.Store.Get(req, e_sessions.SessionName)
	if err != nil {
		t.Fatalf("Store.Get() error = %v", err)
	}
	session.Values["user_id"] = userID
	session.Values["device_id"] = rootHandlerTestDeviceID
	session.Values["fingerprint_hash"] = rootHandlerTestFingerprint

	rr := httptest.NewRecorder()
	if err := session.Save(req, rr); err != nil {
		t.Fatalf("session.Save() error = %v", err)
	}
	for _, cookie := range rr.Result().Cookies() {
		req.AddCookie(cookie)
	}
	req.AddCookie(&http.Cookie{Name: e_sessions.DeviceIDCookieName(), Value: rootHandlerTestDeviceID})
	req.AddCookie(&http.Cookie{Name: e_sessions.FingerprintCookieName(), Value: rootHandlerTestFingerprint})
}

func withRootAuthenticationGenerationMatch(
	t *testing.T,
	matcher func(context.Context, auth_generation.Querier, *gorillaSessions.Session, int) (bool, error),
) {
	t.Helper()
	original := rootAuthenticationGenerationMatches
	rootAuthenticationGenerationMatches = matcher
	t.Cleanup(func() { rootAuthenticationGenerationMatches = original })
}

func assertAuthShellNoStoreHeaders(t *testing.T, rr *httptest.ResponseRecorder) {
	t.Helper()

	if got := rr.Header().Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Fatalf("Cache-Control = %q, want no-store directive", got)
	}
	if got := rr.Header().Get("Pragma"); got != "no-cache" {
		t.Fatalf("Pragma = %q, want no-cache", got)
	}
	if got := rr.Header().Get("Expires"); got != "0" {
		t.Fatalf("Expires = %q, want 0", got)
	}
	if got := rr.Header().Get("Vary"); !strings.Contains(got, "Cookie") {
		t.Fatalf("Vary = %q, want Cookie to be listed", got)
	}
}

// stubArticle is an article of a root-page fixture: what the reader answers in
// every language, and the title's text under each stored language. Without titles
// the article's title is plain text, the same whichever language is asked for.
type stubArticle struct {
	system_table_tools.PublicArticle
	titles map[string]string
}

// in answers the article as the reader does when it is asked in one language:
// the title and its language follow the request, the address words and the
// versions the site's languages. The real projection's own rules are proven in
// system_table_tools (public_article_projection_test.go).
func (stub stubArticle) in(language string, enabled []string) system_table_tools.PublicArticle {
	article := stub.PublicArticle
	if stub.titles == nil {
		return article
	}
	titleIn := func(language string) (title, storedLanguage string) {
		language = strings.ToLower(language)
		base, _, _ := strings.Cut(language, "-")
		for _, key := range []string{language, base, "en"} {
			if title, found := stub.titles[key]; found {
				return title, key
			}
		}
		for _, key := range slices.Sorted(maps.Keys(stub.titles)) {
			return stub.titles[key], key
		}
		return "", ""
	}
	if article.Title, article.TitleLanguage = titleIn(language); article.Title == "" {
		article.TitleLanguage = ""
	}
	article.Slugs, article.TitleVersions = map[string]string{}, nil
	for _, code := range enabled {
		title, _ := titleIn(code)
		if title == "" {
			continue
		}
		article.Slugs[code] = dataset_routes.ArticleSlug(title)
		for key, text := range stub.titles {
			if text != "" && strings.EqualFold(key, code) {
				article.TitleVersions = append(article.TitleVersions, code)
			}
		}
	}
	return article
}

// stubPublicArticleReads answers the visitor's article reads without a database.
// An article address reads its row through system_table_tools, whose rights and
// row rules the PostgreSQL proofs there cover; these root-page fixtures only
// decide what the reader answers. With no articles, every read is "unavailable",
// so an address keeps the dataset's own head exactly as before WL175.
func stubPublicArticleReads(t *testing.T, articles map[string]stubArticle) {
	t.Helper()
	originalReader, originalLanguages := publicArticleReader, pageLanguagesReader
	originalDatasets, originalList := publicArticlesDatasetsReader, publicArticlesListReader
	publicArticleReader = func(ctx context.Context, dataset system_table_tools.PublicArticleDataset, rowID string, language string) (system_table_tools.PublicArticle, system_table_tools.PublicArticleStatus) {
		if articles == nil {
			return system_table_tools.PublicArticle{}, system_table_tools.PublicArticleUnavailable
		}
		if article, found := articles[dataset.Name+"/"+rowID]; found {
			return article.in(language, pageLanguagesReader(ctx).Enabled), system_table_tools.PublicArticleFound
		}
		return system_table_tools.PublicArticle{}, system_table_tools.PublicArticleNotFound
	}
	pageLanguagesReader = func(context.Context) lang.PageLanguages {
		return lang.PageLanguages{Enabled: []string{"en", "fi"}, Published: []string{"en", "fi"}, Default: "en"}
	}
	publicArticlesDatasetsReader = func(context.Context) ([]system_table_tools.PublicArticleDataset, error) {
		return nil, fmt.Errorf("published datasets are not stubbed in this fixture")
	}
	publicArticlesListReader = func(context.Context, system_table_tools.PublicArticleDataset, int, int, string) ([]system_table_tools.PublicArticle, bool, error) {
		return nil, false, fmt.Errorf("published articles are not stubbed in this fixture")
	}
	t.Cleanup(func() {
		publicArticleReader, pageLanguagesReader = originalReader, originalLanguages
		publicArticlesDatasetsReader, publicArticlesListReader = originalDatasets, originalList
	})
}
