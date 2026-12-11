// site_article_buttons_read_test.go
// Exercises the every-page article button read: placement gate, viewer, method and headers.
// Connects the shared Home resolver seams to the dedicated route without a separate Home.
// Proves Home-only placements resolve nothing and denied targets stay absent.
package system_table_tools

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	config "easelect/backend/core_components/system_config_checks"
)

func stubSiteArticleButtons(t *testing.T, placement string) *int {
	t.Helper()
	stubFrontPageArticleButtons(t)
	frontPageArticleButtonsReader = func(context.Context, *sql.DB) (config.FrontPageArticleButtons, string, error) {
		return config.FrontPageArticleButtons{SchemaVersion: 1, Placement: placement, Items: []config.FrontPageArticleItem{{TableUID: 201, RowID: "4", Enabled: true}}}, "private-revision", nil
	}
	// The every-page buttons never depend on a separate Home page.
	frontPageSettingsReader = func(context.Context, *sql.DB) (backend.FrontPageSettings, error) {
		return backend.FrontPageSettings{SeparateFrontPage: false}, nil
	}
	calls := 0
	frontPageResultsHandler = func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{"columns":["headline"],"types":{"headline":{"card_element":"header","is_multilingual":true}},"data":[{"id":4,"headline":{"fi":"Tietosuojaseloste","en":"Privacy notice"}}]}`)
	}
	return &calls
}

func siteArticleButtonsRequest(t *testing.T, userID int, role, method, target string) *http.Request {
	t.Helper()
	request := frontPageSessionRequest(t, userID, role, method, target)
	return request.WithContext(dbutils.SetLazyTx(request.Context(), dbutils.NewLazyTx(nil)))
}

func TestSiteArticleButtonsResolveOnlyForAllPagesPlacement(t *testing.T) {
	for _, viewer := range []struct {
		id   int
		role string
	}{{74, "admin"}, {42, "basic"}, {1, "guest"}} {
		t.Run(viewer.role, func(t *testing.T) {
			calls := stubSiteArticleButtons(t, config.ArticleButtonsPlacementAllPages)
			response := httptest.NewRecorder()
			GetSiteArticleButtonsHandler(response, siteArticleButtonsRequest(t, viewer.id, viewer.role, "GET", "/api/site-article-buttons?lang=en"))
			if response.Code != 200 || *calls != 1 || strings.TrimSpace(response.Body.String()) != `{"article_buttons":[{"href":"/contact/4","label":"Privacy notice"}]}` {
				t.Fatal(response.Code, *calls, response.Body.String())
			}
			if response.Header().Get("Cache-Control") != "private, no-store" || response.Header().Get("Vary") != "Cookie" {
				t.Fatal(response.Header())
			}
			for _, secret := range []string{"table_uid", "row_id", "placement", "private_dataset", "private-revision", "201"} {
				if strings.Contains(response.Body.String(), secret) {
					t.Fatal("configuration leaked", secret, response.Body.String())
				}
			}
		})
	}
}

func TestSiteArticleButtonsIgnoreHomeOnlyAndInvalidSettings(t *testing.T) {
	for _, placement := range []string{"below_text", "top_row", "invalid"} {
		t.Run(placement, func(t *testing.T) {
			calls := stubSiteArticleButtons(t, placement)
			if placement == "invalid" {
				frontPageArticleButtonsReader = func(context.Context, *sql.DB) (config.FrontPageArticleButtons, string, error) {
					return config.FrontPageArticleButtons{}, "", fmt.Errorf("malformed")
				}
			}
			targets := 0
			frontPageArticleTargetReader = func(*http.Request, int) (string, error) { targets++; return "private_dataset", nil }
			response := httptest.NewRecorder()
			GetSiteArticleButtonsHandler(response, siteArticleButtonsRequest(t, 42, "basic", "GET", "/api/site-article-buttons?lang=fi"))
			if response.Code != 200 || *calls != 0 || targets != 0 || strings.TrimSpace(response.Body.String()) != `{"article_buttons":[]}` {
				t.Fatal(response.Code, *calls, targets, response.Body.String())
			}
		})
	}
}

func TestSiteArticleButtonsOmitDeniedTargets(t *testing.T) {
	calls := stubSiteArticleButtons(t, config.ArticleButtonsPlacementAllPages)
	frontPageArticleReadGranted = func(int, string) bool { return false }
	response := httptest.NewRecorder()
	GetSiteArticleButtonsHandler(response, siteArticleButtonsRequest(t, 42, "basic", "GET", "/api/site-article-buttons?lang=fi"))
	if response.Code != 200 || *calls != 0 || strings.TrimSpace(response.Body.String()) != `{"article_buttons":[]}` {
		t.Fatal(response.Code, *calls, response.Body.String())
	}
}

func TestSiteArticleButtonsViewerAndMethod(t *testing.T) {
	calls := stubSiteArticleButtons(t, config.ArticleButtonsPlacementAllPages)
	// The session request installs the test cookie store that the anonymous request reads too.
	response := httptest.NewRecorder()
	GetSiteArticleButtonsHandler(response, siteArticleButtonsRequest(t, 42, "basic", "POST", "/api/site-article-buttons"))
	if response.Code != 405 || response.Header().Get("Allow") != "GET" || *calls != 0 {
		t.Fatal(response.Code, response.Header(), *calls)
	}
	response = httptest.NewRecorder()
	GetSiteArticleButtonsHandler(response, httptest.NewRequest("GET", "/api/site-article-buttons", nil))
	if response.Code != 401 || *calls != 0 || response.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal(response.Code, *calls, response.Body.String())
	}
}

// A row the viewer's row policy hides answers with no row: neither its address nor its title returns.
func TestSiteArticleButtonsOmitRowPolicyHiddenRows(t *testing.T) {
	stubSiteArticleButtons(t, config.ArticleButtonsPlacementAllPages)
	calls := 0
	frontPageResultsHandler = func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{"columns":["headline"],"types":{"headline":{"card_element":"header"}},"data":[]}`)
	}
	response := httptest.NewRecorder()
	GetSiteArticleButtonsHandler(response, siteArticleButtonsRequest(t, 1, "guest", "GET", "/api/site-article-buttons?lang=fi"))
	body := strings.TrimSpace(response.Body.String())
	if response.Code != 200 || calls != 1 || body != `{"article_buttons":[]}` {
		t.Fatal(response.Code, calls, body)
	}
}
