// routing_builder.go
// Shared helper functions for route registration and URL pattern building. Used by both
// router.go and router_for_apps.go to reduce repetition in route setup.
// Exists to centralize pipeline wrapping, template serving, and route registration mechanics.
package router

import (
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dataset_routes"
	frontendassets "easelect/backend/core_components/frontend_assets"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/middlewares"
	productidentity "easelect/backend/core_components/product_identity"
	"easelect/backend/core_components/session_expiry"
	"easelect/backend/pipeline"
	"easelect/backend/pipeline/access_control"
)

var (
	configuredSiteNameReader            = backend.ConfiguredSiteName
	configuredFaviconReader             = backend.ConfiguredFaviconFile
	rootAuthenticationGenerationMatches = backend.AuthenticatedSessionMatches
)

type indexTemplateData struct {
	pageMeta
	CSPNonce                string
	UseMinifiedAssets       bool
	IsDev                   bool
	InstallationEnvironment string
	ProductName             string
	RobotsNoIndex           bool            // true → emit <meta name="robots" content="noindex, nofollow">
	ServerFallback          *serverFallback // readable content outside the application shell (WL175)
	ImportsCSSPath          string
	MainBundlePath          string
	// PlainArticlesPage marks the article index (/articles), which keeps the plain
	// page's head and readable list inside the application document (K66).
	PlainArticlesPage bool
	FeedTitle         string // the RSS link's title; "" names the site
}

// getSiteName returns the administrator-owned site name before deployment fallbacks.
func getSiteName() string {
	if siteName := configuredSiteNameReader(context.Background(), backend.Db); siteName != "" {
		return siteName
	}
	if s := strings.TrimSpace(os.Getenv("SITE_NAME")); s != "" {
		return s
	}

	identity := productidentity.DetectFromWorkingDirectory()
	if identity.Kind != productidentity.KindUnknown && strings.TrimSpace(identity.Name) != "" {
		return identity.Name
	}

	return "Easelect"
}

// getInstallationEnvironment returns the user-facing purpose selected during First Run.
// The process capability still comes from ENVIRONMENT_TYPE/buildEnv and is never downgraded here.
func getInstallationEnvironment() string {
	runtimeEnvironment := os.Getenv("ENVIRONMENT_TYPE")
	if backend.Db == nil {
		return resolveInstallationEnvironment("", runtimeEnvironment)
	}
	var environment string
	err := backend.Db.QueryRow(`
		SELECT COALESCE(NULLIF(text_value, ''), json_value->>'value', '')
		FROM system_config
		WHERE key = 'installation_environment'
    `).Scan(&environment)
	if err != nil {
		return resolveInstallationEnvironment("", runtimeEnvironment)
	}
	return resolveInstallationEnvironment(environment, runtimeEnvironment)
}

func resolveInstallationEnvironment(storedEnvironment, runtimeEnvironment string) string {
	switch strings.ToLower(strings.TrimSpace(storedEnvironment)) {
	case "dev", "test", "qa", "prod":
		return strings.ToLower(strings.TrimSpace(storedEnvironment))
	}
	if strings.EqualFold(strings.TrimSpace(runtimeEnvironment), "dev") {
		return "dev"
	}
	return "prod"
}

func tablesHandler(w http.ResponseWriter, r *http.Request, loginToBrowse bool, dataset *dataset_routes.DatasetNamePool) {
	log.Printf("tablesHandler: user requested URL: %s", middlewares.AppLogRequestURL(r))
	setAuthShellNoStoreHeaders(w, loginToBrowse)

	// 1) Haetaan nonce, jonka CSP-middleware on laittanut contextiin
	nonce := middlewares.GetCSPNonce(r)

	useMinified, err := middlewares.ShouldUseMinifiedAssetsInDev()
	if err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
		useMinified = true
	}

	// 2) Parsitaan index.html Go-templaatiksi
	tplPath := filepath.Join(localFrontendDir, "index.html")
	tpl, err := template.ParseFiles(tplPath)
	if err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
		frontendassets.RenderShellTemplateFailure(w, r)
		return
	}

	// 3) Ajetaan templaatti ja syötetään nonce + SEO-metatiedot
	isDev := os.Getenv("ENVIRONMENT_TYPE") == "dev"
	meta := resolvePageMetaForDataset(r, dataset)
	noIndex := !isIndexingAllowed() || isAuthShellEntryRequest(r)
	status := http.StatusOK
	// An article address answers for its own article, read as the signed-out
	// visitor (resolveArticleDocument): its own head, a permanent redirect to its
	// canonical words, or "not found" when the visitor may read no such row or the
	// address under the dataset names no row at all.
	document := resolveArticleDocument(r, dataset, loginToBrowse, meta.LangCode)
	datasetTitle := meta.OGTitle
	switch document.outcome {
	case articleDocumentRedirect:
		http.Redirect(w, r, document.location, http.StatusMovedPermanently)
		return
	case articleDocumentFound:
		applyArticleHead(&meta, document, resolveBaseURL(r))
	}
	if dataset != nil && !loginToBrowse && !isAuthShellEntryRequest(r) && document.outcome != articleDocumentNotFound {
		applyLanguageAddresses(&meta, r, document, document.pageLanguagesOf(r), resolveBaseURL(r))
	}
	switch document.outcome {
	case articleDocumentNotFound:
		// A person who signed in may have rights of their own to the row, so they
		// get the application as before, but the page is never indexed. Anyone
		// else is told plainly that there is nothing here.
		noIndex = true
		if !requestIsSignedInCheck(r) {
			status = http.StatusNotFound
		}
	}
	assetPaths := frontendassets.Resolve(localFrontendDir, useMinified)
	data := indexTemplateData{
		pageMeta: meta,
		CSPNonce: nonce, UseMinifiedAssets: useMinified, IsDev: isDev,
		InstallationEnvironment: getInstallationEnvironment(),
		ProductName:             getSiteName(),
		RobotsNoIndex:           noIndex,
		ServerFallback:          buildServerFallback(r.Context(), r, dataset, datasetTitle, document, loginToBrowse, meta.LangCode, meta.ShellBoot.Texts.PublicArticles),
		ImportsCSSPath:          assetPaths.ImportsCSSPath,
		MainBundlePath:          assetPaths.MainBundlePath,
	}
	if status != http.StatusOK {
		w.WriteHeader(status)
	}
	if err := tpl.Execute(w, data); err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
	}
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("adminHandler: user requested URL: %s", middlewares.AppLogRequestURL(r))
	setAuthShellNoStoreHeaders(w, true)

	nonce := middlewares.GetCSPNonce(r)

	useMinified, err := middlewares.ShouldUseMinifiedAssetsInDev()
	if err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
		useMinified = true
	}

	tplPath := filepath.Join(localFrontendDir, "index.html")
	tpl, err := template.ParseFiles(tplPath)
	if err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
		frontendassets.RenderShellTemplateFailure(w, r)
		return
	}

	meta := resolvePageMeta(r)
	assetPaths := frontendassets.Resolve(localFrontendDir, useMinified)
	data := indexTemplateData{
		pageMeta: meta,
		CSPNonce: nonce, UseMinifiedAssets: useMinified, IsDev: os.Getenv("ENVIRONMENT_TYPE") == "dev",
		InstallationEnvironment: getInstallationEnvironment(),
		ProductName:             getSiteName(),
		RobotsNoIndex:           true, // admin pages are always noindex
		ImportsCSSPath:          assetPaths.ImportsCSSPath,
		MainBundlePath:          assetPaths.MainBundlePath,
	}
	if err := tpl.Execute(w, data); err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
	}
}

// datasetsRedirectHandler leads an old /datasets/… address to the same path
// without its prefix, always on this site. The path arrives decoded, so leading
// slashes and backslashes are dropped and the rest is written encoded again: a
// browser reads an address that starts with two of them, with or without a tab
// or line break between, as another site's.
func datasetsRedirectHandler(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimLeft(strings.TrimPrefix(r.URL.Path, "/datasets"), "/\\")
	http.Redirect(w, r, (&url.URL{Path: "/" + rest}).EscapedPath(), http.StatusMovedPermanently)
}

// canReadDocumentDataset checks the accepted UID, never another schema's namesake.
// It shares row-read authorization, including explicit administrator recovery,
// with the readable catalogue. The sitemap and the plain article pages read
// through system_table_tools.PublicArticleDatasets instead (WL175).
func canReadDocumentDataset(dataset dataset_routes.DatasetNamePool, userID int) bool {
	if dataset.TableUID <= 0 || dataset.SchemaName != "public" || userID <= 0 {
		return false
	}
	return access_control.UserHasFunctionPermissionOnTableQuiet(
		userID, "/api/get-results", dataset.DatasetName, fmt.Sprint(dataset.TableUID),
	)
}

// redirectProtectedDatasetRequestToLogin sends a page navigation to the login
// page with the explanation of why it appeared. The address and its markers are
// built by easelect/backend/core_components/session_expiry, which owns that one
// login address for the whole application.
func redirectProtectedDatasetRequestToLogin(w http.ResponseWriter, r *http.Request) {
	redirectTarget := r.URL.RequestURI()
	if redirectTarget == "" {
		redirectTarget = "/"
	}

	http.Redirect(w, r, session_expiry.LoginPathWithSessionEndedNotice(redirectTarget), http.StatusSeeOther)
}

func shouldRedirectGuestDeepLinkToLogin(r *http.Request, statErr error, guestUserID int) bool {
	if r == nil || guestUserID <= 0 || isAuthShellEntryRequest(r) {
		return false
	}

	return os.IsNotExist(statErr) && isSpaDeepLinkPath(r.URL.Path)
}

func isSpaDeepLinkPath(pathValue string) bool {
	trimmedPath := strings.TrimSpace(pathValue)
	if trimmedPath == "" || trimmedPath == "/" {
		return false
	}
	trimmedPath = strings.Trim(trimmedPath, "/")
	if trimmedPath == "" {
		return false
	}
	lastSegment := trimmedPath
	if idx := strings.LastIndex(lastSegment, "/"); idx >= 0 {
		lastSegment = lastSegment[idx+1:]
	}
	return filepath.Ext(lastSegment) == ""
}

func isGuestUserID(userIDVal interface{}) bool {
	userID, ok := userIDVal.(int)
	return ok && userID == 1
}

// robotsRenderingReads are the data requests the application makes while it
// draws a page for a signed-out visitor: a dataset list, an article and Home.
// Search engines fetch them to see the page as a visitor does, so robots.txt
// allows exactly these and keeps every other /api/ address out. The list was
// recorded from a visitor's page loads (WL175, 19.11.2026); the browser test
// app/testing/e2e/G_navigation/G22_robots_rendering_reads.spec.ts fails when the application
// starts to need a read that is missing here. Every response under /api/ also
// carries X-Robots-Tag: noindex (middlewares/search_indexing_header.go), so an
// allowed read is fetched for drawing but never listed as a result.
var robotsRenderingReads = []string{
	"/api/auth-modes",
	"/api/check-table-right",
	"/api/check-table-rights",
	"/api/csrf-token",
	"/api/dataset-sort-default",
	"/api/datasets",
	"/api/fetch-dynamic-children",
	"/api/filterbar-section-layout",
	"/api/front-page",
	"/api/get-results",
	"/api/product-identity",
	"/api/site-article-buttons",
	"/api/site-presentation-settings",
	"/api/translations",
	"/api/ui-languages",
	"/api/view-field-sets",
	"/api/view-field-settings/article-section-defaults",
}

// robotsHandler writes robots.txt from the site's own settings and address.
// An indexable site lets search engines fetch its pages, the files they need
// to draw them, its pictures and the rendering reads, and names the sitemap by
// its absolute address, as the protocol requires. A site that is not indexed,
// requires signing in, or whose settings cannot be read keeps everything out.
func robotsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if !isIndexingAllowed() {
		fmt.Fprint(w, "User-agent: *\nDisallow: /\n")
		return
	}
	fmt.Fprint(w, buildIndexableRobots(resolveBaseURL(r)))
}

func buildIndexableRobots(baseURL string) string {
	var document strings.Builder
	document.WriteString("User-agent: *\nAllow: /\nDisallow: /admin/\nDisallow: /api/\n")
	// Each read is allowed exactly: the address itself ("$" ends the match) and
	// the address with its query. A plain prefix would also open longer
	// neighbours such as /api/get-results-vector or /api/view-field-sets/….
	for _, read := range robotsRenderingReads {
		document.WriteString("Allow: " + read + "$\nAllow: " + read + "?\n")
	}
	document.WriteString("\nSitemap: " + baseURL + "/sitemap.xml\n")
	return document.String()
}

// setAuthShellNoStoreHeaders protects every rendered shell, including public pages.
func setAuthShellNoStoreHeaders(w http.ResponseWriter, _ bool) {
	frontendassets.SetShellNoStoreHeaders(w)
}

// isAuthShellEntryRequest detects the SPA shell handoff queries that must be
// allowed to load the public root page even when anonymous browsing is blocked.
func isAuthShellEntryRequest(r *http.Request) bool {
	if r == nil {
		return false
	}

	query := r.URL.Query()
	return query.Get("login-entry") == "1" || query.Get("register-entry") == "1"
}

// --- LISÄYS: handleFrontend-funktio, joka palvelee /frontend/... -polut
func handleFrontend(w http.ResponseWriter, r *http.Request) {
	// Varmistetaan, ettei pyydetty /frontend/-juurta suoraan
	if r.URL.Path == "/frontend/" {
		httpresponse.RespondWithError(w, http.StatusNotFound, "missing file name")
		return
	}
	// Palvelen tiedostot poistamalla "/frontend/"-prefiksin
	strip := http.StripPrefix("/frontend/", frontendassets.FileServer(localFrontendDir))
	strip.ServeHTTP(w, r)
}

// handleApps is the fail-closed boundary for application-owned static assets.
// Private apps must register each intentionally public asset as an exact route,
// so no source, configuration, credential, or directory listing is served here.
func handleApps(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	httpresponse.RespondWithError(w, http.StatusNotFound, "application asset not found")
}

// getPackageNameFromHandler pilkkoo esim. "tree_data.GetTreeDataHandler" -> "tree_data"
func getPackageNameFromHandler(handlerName string) string {
	parts := strings.Split(handlerName, ".")
	if len(parts) > 1 {
		return parts[0]
	}
	return "default"
}

// tablelessReconciliationHandlers are routes whose stored dataset-scoped flag
// must be corrected on an existing installation, not only on a fresh one. A
// route that takes no dataset can never satisfy a dataset-scoped permission
// check, so leaving the stored value would keep refusing every request.
var tablelessReconciliationHandlers = map[string]bool{
	"system_table_tools.AdminFrontPageArticleButtonsHandler": true,
	"dtt_crud_workflows.SimpleQueryTableHandler":             true,
	"dtt_1_row_read.ChatAttachmentHandler":                   true,
}

func defaultSpecificTableRelated(handlerName string) bool {
	packageName := getPackageNameFromHandler(handlerName)
	specificTableRelated := defaultTableSpecificPackages[packageName]

	switch handlerName {
	case "dtt_system_table_folders.HandleUpdateTableFolder":
		// Folder-management handlers are usually tableless, but moving a table
		// between folders must be bound to the specific dataset permission.
		return true
	case "dtt_foreign_keys.GetTableNamesHandler",
		"dtt_crud_workflows.SimpleQueryTableHandler",
		"system_table_tools.AdminRowGroupsHandler",
		"system_table_tools.AdminRowGroupMembershipsHandler",
		"system_table_tools.GetTaskTodoProgressHandler",
		"dtt_1_row_read.CommentListHandler",
		"dtt_1_row_read.CommentCreateHandler",
		"dtt_1_row_read.CommentDeleteHandler",
		"dtt_1_row_read.CommentCountHandler",
		"dtt_1_row_read.RowAIConversationHandler",
		// An attached image belongs to the administrator who uploaded it, not to
		// any one dataset, so its permission is not dataset-scoped either.
		"dtt_1_row_read.ChatAttachmentHandler":
		return false
	default:
		return specificTableRelated
	}
}

// registerHTTPRoutes builds the unchanged security pipeline without changing metadata.
func registerHTTPRoutes(db *sql.DB) {
	// Apply dev-mode profile overrides (makes certain admin routes public in dev)
	pipeline.ApplyDevOverrides()

	// --- 1. Wire middleware chains via Pipeline Mediator and register with net/http ---
	for _, rd := range routeDefinitions {
		ctx := pipeline.RouteContext{
			URLPattern:  rd.UrlPattern,
			HandlerName: rd.HandlerName,
			DB:          db,
		}
		profile := pipeline.GetProfile(rd.HandlerName)
		finalHandler := pipeline.BuildHandler(rd.HandlerFunc, ctx, profile)

		pipeline.LogPipeline(ctx, profile)
		http.HandleFunc(rd.UrlPattern, finalHandler)
		registeredFunctions[rd.HandlerName] = true
	}

}

// RegisterAllRoutesAndUpdateFunctions wires middleware chains around each
// registered route using the Pipeline Mediator (pipeline package) and
// upserts the corresponding rows in the system_functions table.
func RegisterAllRoutesAndUpdateFunctions(db *sql.DB) error {
	log.Printf("RegisterAllRoutesAndUpdateFunctions called with %d routes", len(routeDefinitions))
	registeredHandlerNames := make(map[string]bool, len(routeDefinitions))
	for _, rd := range routeDefinitions {
		registeredHandlerNames[rd.HandlerName] = true
	}

	registerHTTPRoutes(db)

	// --- 2. Upsert system_functions rows ------------------------------
	for _, rd := range routeDefinitions {
		handlerName := rd.HandlerName
		packageName := getPackageNameFromHandler(handlerName)
		newRateLimitAmount, newRateLimitMinutes := defaultRateLimitForHandler(handlerName)

		var (
			existingID               int
			existingSpecificTableRel bool
			existingRateLimitAmount  int
			existingRateLimitMinutes int
		)
		err := db.QueryRow(`
			SELECT id,
			       COALESCE(specific_table_related, true),
			       COALESCE(rate_limit_amount, $2),
			       COALESCE(rate_limit_minutes, $3)
			  FROM system_functions
			 WHERE name = $1
		`, handlerName, defaultRateLimitAmount, defaultRateLimitMinutes).
			Scan(
				&existingID,
				&existingSpecificTableRel,
				&existingRateLimitAmount,
				&existingRateLimitMinutes,
			)
		switch {
		case err == sql.ErrNoRows:
			existingID, err = registerMissingRouteFunction(
				db,
				rd,
				registeredHandlerNames,
				packageName,
				newRateLimitAmount,
				newRateLimitMinutes,
			)
			if err != nil {
				return fmt.Errorf("register function %s: %w", handlerName, err)
			}
		case err != nil:
			return fmt.Errorf("read function %s: %w", handlerName, err)
		default:
			existingRateLimitAmount, existingRateLimitMinutes = reconcileExistingRateLimit(
				handlerName,
				existingRateLimitAmount,
				existingRateLimitMinutes,
			)
			if tablelessReconciliationHandlers[handlerName] {
				_, err = db.Exec(`
					UPDATE system_functions
					SET disabled = false,
					    "package" = $2,
					    url_route_endpoint = $3,
					    ui_only = $4,
					    specific_table_related = false,
					    rate_limit_amount = $5,
					    rate_limit_minutes = $6
					WHERE id = $1
				`, existingID, packageName, rd.UrlPattern, false, existingRateLimitAmount, existingRateLimitMinutes)
			} else {
				_, err = db.Exec(`
					UPDATE system_functions
					SET disabled = false,
					    "package" = $2,
					    url_route_endpoint = $3,
					    ui_only = $4,
					    rate_limit_amount = $5,
					    rate_limit_minutes = $6
					WHERE id = $1
				`, existingID, packageName, rd.UrlPattern, false, existingRateLimitAmount, existingRateLimitMinutes)
			}
			if err != nil {
				return fmt.Errorf("update function %s: %w", handlerName, err)
			}
		}

		if err == nil {
			FunctionIDs[handlerName] = existingID
		}
	}

	return nil
}

// SyncFunctions merkitsee disabled=true niille funktioille, joita ei käytetty
func SyncFunctions(db *sql.DB) error {
	rows, err := db.Query(`SELECT name FROM system_functions WHERE disabled = false AND ui_only = false`)
	if err != nil {
		return fmt.Errorf("error reading system_functions table: %w", err)
	}
	defer rows.Close()

	var dbFuncs []string
	for rows.Next() {
		var fname string
		if err := rows.Scan(&fname); err != nil {
			return err
		}
		dbFuncs = append(dbFuncs, fname)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate function registry: %w", err)
	}

	for _, dbf := range dbFuncs {
		if !registeredFunctions[dbf] {
			_, err := db.Exec(`UPDATE system_functions SET disabled = true WHERE name = $1`, dbf)
			if err != nil {
				return fmt.Errorf("disable function %s: %w", dbf, err)
			} else {
				log.Printf("function %s marked as disabled=true", dbf)
			}
		}
	}

	return nil
}
