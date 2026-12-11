// public_articles_shell.go
// Serves the plain article pages inside the application document (K66, owner 2026-12-04).
// Between publicArticlesHandler's page data and index.html's head fields and readable fallback.
// Exists so /articles opens in the application without a reload while a search engine reads the same list as before.
package router

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	frontendassets "easelect/backend/core_components/frontend_assets"
	"easelect/backend/core_components/middlewares"
)

// renderPublicArticlesShell answers a plain article page with the application
// document. Its head keeps exactly the plain page's search fields: title,
// description, canonical, robots and the RSS link with its title, and no
// language links, as the plain page had none. The body prints the same list,
// headings, excerpts, paging and links as the readable fallback, which stays in
// sight until the application has taken it over (data-shell-boot-article="held",
// shell_boot_recovery.js). Status codes, redirects and cache headers are decided
// by publicArticlesHandler before this is reached.
func renderPublicArticlesShell(w http.ResponseWriter, r *http.Request, page publicArticlesPageData) {
	tpl, err := template.ParseFiles(filepath.Join(localFrontendDir, "index.html"))
	if err != nil {
		// The plain page answered a template failure as temporarily unavailable; so does this one.
		log.Printf("\033[31m[publicArticlesHandler] template: %v\033[0m", err)
		http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	useMinified, err := middlewares.ShouldUseMinifiedAssetsInDev()
	if err != nil {
		log.Printf("\033[31m[publicArticlesHandler] asset mode: %v\033[0m", err)
		useMinified = true
	}
	meta := resolvePageMeta(r)
	meta.LangCode = page.LangCode
	meta.PageTitle, meta.MetaDescription, meta.CanonicalURL = page.PageTitle, page.MetaDescription, page.CanonicalURL
	meta.Alternates, meta.OGLocaleAlternates = nil, nil
	meta.FeedURL = page.FeedURL
	assetPaths := frontendassets.Resolve(localFrontendDir, useMinified)
	data := indexTemplateData{
		pageMeta: meta,
		CSPNonce: page.CSPNonce, UseMinifiedAssets: useMinified, IsDev: os.Getenv("ENVIRONMENT_TYPE") == "dev",
		InstallationEnvironment: getInstallationEnvironment(),
		ProductName:             getSiteName(),
		RobotsNoIndex:           page.RobotsNoIndex,
		ServerFallback:          &serverFallback{Articles: &page, Links: page.Links},
		ImportsCSSPath:          assetPaths.ImportsCSSPath,
		MainBundlePath:          assetPaths.MainBundlePath,
		PlainArticlesPage:       true,
		FeedTitle:               page.FeedTitle,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpl.Execute(w, data); err != nil {
		log.Printf("\033[31m[publicArticlesHandler] render: %v\033[0m", err)
	}
}
