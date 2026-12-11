// site_article_buttons_postgres_test.go
// Proves the every-page article read against real grants and row policy without a Home page.
// Connects the disposable Home article fixture to the dedicated route's three viewers.
// Never connects to an installation database; denied targets leave no identifiers.
package system_table_tools

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	config "easelect/backend/core_components/system_config_checks"
)

func siteArticleButtonsPostgresRead(t *testing.T, id int, role, language string) ([]frontPageArticleButton, string) {
	t.Helper()
	response := httptest.NewRecorder()
	GetSiteArticleButtonsHandler(response, frontPageSessionRequest(t, id, role, "GET", "/api/site-article-buttons?lang="+language))
	var result struct {
		Buttons []frontPageArticleButton `json:"article_buttons"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || response.Code != 200 || result.Buttons == nil {
		t.Fatal(response.Code, response.Body.String(), err)
	}
	return result.Buttons, response.Body.String()
}

func TestSiteArticleButtonsPostgresWithoutHomeRightsAndRowPolicy(t *testing.T) {
	db, uid := articleButtonsPostgresFixture(t)
	frontPageExec(t, db, `UPDATE system_config SET boolean_value=false WHERE key='separate_front_page'`)
	viewers := []struct {
		id   int
		role string
	}{{74, "admin"}, {42, "basic"}, {1, "guest"}}
	// The fixture saved the Home-only below_text placement: the every-page read resolves nothing.
	for _, viewer := range viewers {
		if buttons, body := siteArticleButtonsPostgresRead(t, viewer.id, viewer.role, "fi"); len(buttons) != 0 {
			t.Fatal("Home-only placement reached every page", viewer, body)
		}
	}
	raw, _ := json.Marshal(config.FrontPageArticleButtons{SchemaVersion: 1, Placement: config.ArticleButtonsPlacementAllPages,
		Items: []config.FrontPageArticleItem{{TableUID: uid, RowID: articleButtonsFixtureRow, Enabled: true}}})
	_, current, err := readFrontPageArticleButtons(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := articleButtonsTestSave(db, raw, current); err != nil {
		t.Fatal(err)
	}
	for _, viewer := range viewers {
		for language, label := range map[string]string{"fi": "Ota yhteyttä", "en": "Contact"} {
			buttons, body := siteArticleButtonsPostgresRead(t, viewer.id, viewer.role, language)
			if len(buttons) != 1 || buttons[0].Label != label || buttons[0].Href != "/wl128_article/87654321" {
				t.Fatal(viewer, language, body)
			}
		}
	}
	// An unpublished row stays the administrator's own; the others receive neither address nor title.
	frontPageExec(t, db, `UPDATE wl128_article SET published=false`)
	for _, viewer := range viewers {
		buttons, body := siteArticleButtonsPostgresRead(t, viewer.id, viewer.role, "en")
		want := 0
		if viewer.role == "admin" {
			want = 1
		}
		if len(buttons) != want {
			t.Fatal("row policy", viewer, body)
		}
		if want == 0 {
			for _, secret := range []string{articleButtonsFixtureDataset, articleButtonsFixtureRow, "Contact", "table_uid", "row_id"} {
				if strings.Contains(body, secret) {
					t.Fatal("denied identity or title leaked", secret, body)
				}
			}
		}
	}
}
