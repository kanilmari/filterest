// standby_browser_probe_test.go
// Optional real-browser exercise of the synthetic physical-standby fixture.
// Supplies ordinary fixture sessions to Chromium; never uses real site data.
package application_runtime

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"easelect/backend/core_components/auth"
	"easelect/backend/core_components/browsing_mode"
	frontendassets "easelect/backend/core_components/frontend_assets"
	"easelect/backend/core_components/middlewares"
	"easelect/backend/core_components/middlewares/firewall"
	productidentity "easelect/backend/core_components/product_identity"
	"easelect/backend/core_components/router"
	"easelect/backend/core_components/runtimepaths"
	"easelect/backend/core_components/startup"
)

func standbyBrowserScript(t *testing.T) string {
	t.Helper()
	if override := os.Getenv("FILTEREST_TEST_BROWSER_SCRIPT"); override != "" {
		return override
	}
	if os.Getenv("FILTEREST_TEST_STANDBY_BROWSER") != "1" {
		return ""
	}
	script, err := filepath.Abs("../../../testing/browser/standby_browsing_probe.cjs")
	if err != nil {
		t.Fatal(err)
	}
	return script
}

func prepareStandbyBrowserFixture(t *testing.T, owner *sql.DB) {
	t.Helper()
	if standbyBrowserScript(t) == "" {
		return
	}
	app, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	previous := runtimepaths.Current()
	installation := t.TempDir()
	fixtureApp := filepath.Join(installation, "app")
	fixtures := "server_tools/public_bootstrap/source/fixtures"
	if err := os.CopyFS(filepath.Join(fixtureApp, fixtures), os.DirFS(filepath.Join(app, fixtures))); err != nil {
		t.Fatal(err)
	}
	paths, err := runtimepaths.Resolve(fixtureApp, installation, true)
	if err != nil {
		t.Fatal(err)
	}
	if err = runtimepaths.Configure(paths); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtimepaths.Configure(previous) })
	if _, err = startup.MaterializePublicBootstrapMedia(paths); err != nil {
		t.Fatal(err)
	}
	if err = productidentity.ConfigureApplicationRoot(app); err != nil {
		t.Fatal(err)
	}
	frontend := filepath.Join(app, "frontend")
	auth.InitAuth(frontend)
	router.RegisterRoutes(frontend, paths.StorageRoot)
	// Configure the synthetic site's explicit article audience before freeze.
	// Public starter data does not grant this independent UI presentation to all groups.
	if _, err = owner.Exec(`INSERT INTO system_group_table_func_rights(user_group_id,function_id,creation_spec)
        SELECT audience.id,f.id,'synthetic standby browser fixture article audience'
        FROM system_functions f CROSS JOIN (VALUES(2),(3)) audience(id)
        WHERE f.url_route_endpoint IN ('/ui/view/article_view','/ui/article/section/details')
        AND NOT EXISTS (SELECT 1 FROM system_group_table_func_rights rights WHERE rights.user_group_id=audience.id AND rights.function_id=f.id)
        ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	if _, err = owner.Exec(`UPDATE system_config SET boolean_value=false,json_value='{"value":false}'::jsonb,text_value='false' WHERE key IN ('first_run','login_to_browse')`); err != nil {
		t.Fatal(err)
	}
}

func standbyBrowserHandler() http.Handler {
	h := frontendassets.WithComponentAssetPathGuard(http.DefaultServeMux)
	h = firewall.FirewallHandler(h)
	h = middlewares.WithSecurityHeaders(h)
	h = middlewares.WithCSP(h)
	return middlewares.WithStartupRequestBarrier(h)
}

func runStandbyBrowserProbe(t *testing.T, handler http.Handler, basic, admin []*http.Cookie) {
	t.Helper()
	script := standbyBrowserScript(t)
	if script == "" {
		return
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	fixture := struct {
		URL          string `json:"url"`
		Schema       string `json:"schema"`
		Basic, Admin []*http.Cookie
	}{server.URL, browsing_mode.Schema(), basic, admin}
	data, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "browser-fixture.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", script, path)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("isolated browser probe: %v\n%s", err, output)
	} else {
		t.Log(string(output))
	}
}
