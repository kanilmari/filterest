// site_article_buttons_read.go
// Serves the site's article buttons to every page when the administrator chose
// the all-pages top row, also on sites that have no separate Home page.
// Reuses the Home resolver, so each viewer receives only targets they may open.
package system_table_tools

import (
	"net/http"

	"easelect/backend/core_components/httpresponse"
	e_sessions "easelect/backend/core_components/sessions"
	config "easelect/backend/core_components/system_config_checks"
)

// GetSiteArticleButtonsHandler returns article_buttons [{href,label}] for the
// dataset top bar and the side menu. GET /api/site-article-buttons?lang=xx.
// LoginOnlyProfile establishes the viewer, guests included, as for Home. The
// list is empty unless the placement is top_row_all_pages: the Home-only
// placements are never resolved here. Each target passes the same article
// grant, dataset visibility and canonical row read as a Home button.
func GetSiteArticleButtonsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Vary", "Cookie")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		httpresponse.RespondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	userID, err := e_sessions.GetUserIDFromSession(r)
	if err != nil || userID < 1 {
		httpresponse.RespondWithError(w, http.StatusUnauthorized, "viewer required")
		return
	}
	buttons, _ := resolveArticleButtonsFor(r, userID, func(value config.FrontPageArticleButtons) bool {
		return value.Placement == config.ArticleButtonsPlacementAllPages
	})
	httpresponse.RespondWithJSON(w, http.StatusOK, map[string]any{"article_buttons": buttons})
}
