// user_filterbar_preference_handler_test.go
// Exercises explicit copying, site permission and strict account preference validation.
// Connects signed session requests to a small transaction-aware SQL fixture.
// Keeps account order site-wide and prevents arbitrary configuration from entering it.
package system_table_tools

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/dbutils/queryfixture"
)

type filterbarPreferenceFixture struct {
	allow, admin, saved bool
	noRow, checkError   bool
	adminChecks         int
	mode, order, memory string
	owner               int64
	configJSON          string
}
type filterbarPreferenceConn struct{ fixture *filterbarPreferenceFixture }
type filterbarPreferenceTx struct{}

func (f *filterbarPreferenceFixture) Connect(context.Context) (driver.Conn, error) {
	return &filterbarPreferenceConn{f}, nil
}
func (f *filterbarPreferenceFixture) Driver() driver.Driver { return f }
func (f *filterbarPreferenceFixture) Open(string) (driver.Conn, error) {
	return &filterbarPreferenceConn{f}, nil
}
func (c *filterbarPreferenceConn) Prepare(string) (driver.Stmt, error) {
	return nil, fmt.Errorf("unexpected prepare")
}
func (c *filterbarPreferenceConn) Close() error              { return nil }
func (c *filterbarPreferenceConn) Begin() (driver.Tx, error) { return filterbarPreferenceTx{}, nil }
func (filterbarPreferenceTx) Commit() error                  { return nil }
func (filterbarPreferenceTx) Rollback() error                { return nil }
func (c *filterbarPreferenceConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	f := c.fixture
	switch {
	case strings.Contains(query, "FROM system_config"):
		if f.noRow {
			return queryfixture.Rows([]string{"json"}), nil
		}
		if f.configJSON != "" {
			return queryfixture.Rows([]string{"json"}, []driver.Value{[]byte(f.configJSON)}), nil
		}
		return queryfixture.Rows([]string{"json"}, []driver.Value{[]byte(fmt.Sprintf(`{"section_order":["style","views"],"allow_own_order":%t}`, f.allow))}), nil
	case strings.Contains(query, "SELECT public.app_is_administrator_account("):
		f.adminChecks++
		f.owner = args[0].Value.(int64)
		if f.checkError {
			return nil, fmt.Errorf("administrator unavailable")
		}
		return queryfixture.Rows([]string{"admin"}, []driver.Value{f.admin}), nil
	case strings.Contains(query, "filterbar_order_mode"):
		if f.mode == "" {
			return queryfixture.Rows([]string{"mode", "order", "memory"}), nil
		}
		return queryfixture.Rows([]string{"mode", "order", "memory"}, []driver.Value{f.mode, []byte(f.order), f.memory}), nil
	}
	return nil, fmt.Errorf("unexpected query: %s", query)
}
func (c *filterbarPreferenceConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if strings.Contains(query, "pg_advisory_xact_lock") {
		return driver.RowsAffected(1), nil
	}
	if strings.Contains(query, "INSERT INTO system_config") {
		c.fixture.configJSON = args[1].Value.(string)
		return driver.RowsAffected(1), nil
	}
	if !strings.Contains(query, "INSERT INTO public.system_user_visual_preferences") {
		return nil, fmt.Errorf("unexpected write: %s", query)
	}
	f := c.fixture
	f.owner = args[0].Value.(int64)
	f.mode = args[1].Value.(string)
	f.order = args[2].Value.(string)
	f.memory = args[3].Value.(string)
	f.saved = true
	return driver.RowsAffected(1), nil
}

func callUserFilterbarPreference(t *testing.T, fixture *filterbarPreferenceFixture, method, body string, userID int) *httptest.ResponseRecorder {
	t.Helper()
	db := sql.OpenDB(fixture)
	defer db.Close()
	oldReader := backend.DbReaderOnly
	backend.DbReaderOnly = db
	defer func() { backend.DbReaderOnly = oldReader }()
	request := queryfixture.Request(t, method, "/api/user-filterbar-preference?user_id=99&dataset=other", body, userID, "user")
	lazy := dbutils.NewLazyTx(db)
	defer lazy.Rollback()
	request = request.WithContext(dbutils.SetLazyTx(request.Context(), lazy))
	response := httptest.NewRecorder()
	UserFilterbarPreferenceHandler(response, request)
	return response
}

func TestUserFilterbarPreferenceCopiesOnlyOnExplicitChoice(t *testing.T) {
	f := &filterbarPreferenceFixture{allow: true}
	response := callUserFilterbarPreference(t, f, "GET", "", 42)
	if response.Code != 200 || f.saved || f.owner != 42 || strings.Contains(response.Body.String(), `"style"`) {
		t.Fatalf("GET must not copy or accept an owner selector: %d %s %+v", response.Code, response.Body, f)
	}
	response = callUserFilterbarPreference(t, f, "PATCH", `{"order_mode":"own"}`, 42)
	if response.Code != 200 || !f.saved || f.owner != 42 || !strings.HasPrefix(f.order, `["style","views"`) {
		t.Fatalf("explicit copy: %d %s %+v", response.Code, response.Body, f)
	}
	f.saved = false
	response = callUserFilterbarPreference(t, f, "PATCH", `{"visibility_memory":"dataset"}`, 42)
	if response.Code != 200 || f.memory != "dataset" || !strings.HasPrefix(f.order, `["style","views"`) {
		t.Fatalf("visibility must preserve own order: %d %s", response.Code, response.Body)
	}
}

func TestUserFilterbarPreferenceEnforcesSitePolicy(t *testing.T) {
	for _, admin := range []bool{false, true} {
		f := &filterbarPreferenceFixture{admin: admin}
		response := callUserFilterbarPreference(t, f, "PATCH", `{"order_mode":"own"}`, 42)
		want := 403
		if admin {
			want = 200
		}
		if response.Code != want || f.saved != admin {
			t.Fatalf("admin=%t status=%d saved=%t", admin, response.Code, f.saved)
		}
	}
	f := &filterbarPreferenceFixture{mode: "own", order: `["style"]`, memory: "shared"}
	response := callUserFilterbarPreference(t, f, "GET", "", 42)
	var got userFilterbarPreference
	json.Unmarshal(response.Body.Bytes(), &got)
	if got.OrderMode != "shared" || len(got.SectionOrder) != 0 || f.mode != "own" {
		t.Fatalf("disabled policy must hide, preserve own order: %s", response.Body)
	}
	if callUserFilterbarPreference(t, f, "GET", "", 1).Code != 401 {
		t.Fatal("guest must not have an account preference")
	}
}

func TestUserFilterbarPreferenceRejectsInvalidSettings(t *testing.T) {
	for _, body := range []string{`{"order_mode":"dataset"}`, `{"visibility_memory":"always"}`, `{"section_order":["unknown"]}`, `{"section_order":["style","style"]}`, `{"section_order":[]}`, `{"user_id":99}`, `{"dataset":"other"}`, `{} {}`} {
		f := &filterbarPreferenceFixture{allow: true}
		response := callUserFilterbarPreference(t, f, "PATCH", body, 42)
		if response.Code != 400 || f.saved {
			t.Fatalf("%s accepted: %d", body, response.Code)
		}
	}
	f := &filterbarPreferenceFixture{allow: true}
	if callUserFilterbarPreference(t, f, "PATCH", `{"section_order":["style"]}`, 42).Code != 400 {
		t.Fatal("reordering must not silently choose own mode")
	}
}

func TestSharedFilterbarLayoutRejectsInvalidSettings(t *testing.T) {
	for _, body := range []string{
		`{"display_settings_audience":"everyone "}`, `{"display_settings_audience":true}`,
		`{"display_settings_audience":null}`, `{"display_settings_audience":"signed_in"}`,
		`{"display_settings_visible":true}`, `{"display_settings_editable":false}`,
		`null`, `{"section_order":["unknown"]}`, `{"section_order":["style","style"]}`, `{"section_order":[]}`, `{"section_collapsed":{"other":true}}`, `{"section_collapsed":{"filters":true}}`, `{"section_collapsed":{"filters":null}}`, `{"allow_own_order":"yes"}`, `{"field_selector_admin_only":"true"}`, `{"arbitrary":"value"}`, `{} {}`} {
		request := queryfixture.Request(t, "POST", "/api/filterbar-section-layout/save", body, 42, "user")
		response := httptest.NewRecorder()
		SaveFilterbarSectionLayoutHandler(response, request)
		if response.Code != 400 {
			t.Fatalf("%s status=%d", body, response.Code)
		}
	}
}

func TestSharedFilterbarOrderEditPreservesPolicyAndDropsLegacyCollapse(t *testing.T) {
	f := &filterbarPreferenceFixture{configJSON: `{"section_order":["style"],"section_collapsed":{"filters":true,"style":false},"allow_own_order":true}`}
	db := sql.OpenDB(f)
	defer db.Close()
	for _, patch := range []struct {
		body, audience string
		admin          bool
	}{
		{`{"display_settings_audience":"admins"}`, "admins", true},
		{`{"display_settings_audience":"everyone"}`, "everyone", true},
		{`{"field_selector_admin_only":true}`, "everyone", false},
		{`{"section_order":["views","style"]}`, "everyone", false},
	} {
		f.admin = patch.admin
		request := queryfixture.Request(t, "POST", "/api/filterbar-section-layout/save", patch.body, 42, "user")
		lazy := dbutils.NewLazyTx(db)
		response := httptest.NewRecorder()
		SaveFilterbarSectionLayoutHandler(response, request.WithContext(dbutils.SetLazyTx(request.Context(), lazy)))
		lazy.Rollback()
		assertDisplaySettings(t, response, patch.audience, true, patch.admin)
	}
	var got filterbarSectionLayoutConfig
	json.Unmarshal([]byte(f.configJSON), &got)
	if got.DisplaySettingsAudience != "everyone" || !got.FieldSelectorAdminOnly || !got.AllowOwnOrder || got.SectionOrder[0] != "views" {
		t.Fatalf("unrelated defaults overwritten: %s", f.configJSON)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(f.configJSON), &raw); err != nil {
		t.Fatal(err)
	}
	if raw["display_settings_visible"] != nil || raw["display_settings_editable"] != nil {
		t.Fatalf("viewer flags persisted: %s", f.configJSON)
	}
	if _, found := raw["section_collapsed"]; found {
		t.Fatal("ordering writer retained an obsolete shared collapse owner")
	}
}

func assertDisplaySettings(t *testing.T, response *httptest.ResponseRecorder, audience string, visible, editable bool) {
	t.Helper()
	var got map[string]any
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &got) != nil ||
		got["display_settings_audience"] != audience || got["display_settings_visible"] != visible || got["display_settings_editable"] != editable {
		t.Fatalf("want %s visible=%t editable=%t, got %d %s", audience, visible, editable, response.Code, response.Body)
	}
}

func TestFilterbarLayoutDisplaySettingsDefaultsToAdmins(t *testing.T) {
	for _, raw := range []string{"", `{}`, `{"section_order":[],"section_collapsed":{},"allow_own_order":false}`,
		`{"display_settings_audience":"bogus"}`, `{"display_settings_audience":true}`, `{"display_settings_audience":null}`} {
		db := sql.OpenDB(&filterbarPreferenceFixture{noRow: raw == "", configJSON: raw})
		config, err := readFilterbarLayoutFrom(db)
		db.Close()
		if err != nil || config.DisplaySettingsAudience != "admins" {
			t.Fatalf("%q: %+v %v", raw, config, err)
		}
	}
}

func TestFilterbarLayoutDisplaySettingsVisibleFollowsAuthoritativeAdmin(t *testing.T) {
	old := backend.Db
	defer func() { backend.Db = old }()
	for _, audience := range []string{"admins", "everyone"} {
		for _, tc := range []struct {
			id                int
			role              string
			admin, checkError bool
		}{
			{0, "", false, false}, {1, "admin", false, false}, {42, "user", false, false},
			{42, "admin", false, false}, {74, "user", true, false}, {74, "admin", false, true},
		} {
			f := &filterbarPreferenceFixture{configJSON: fmt.Sprintf(`{"display_settings_audience":%q}`, audience), admin: tc.admin, checkError: tc.checkError}
			backend.Db = sql.OpenDB(f)
			response := httptest.NewRecorder()
			GetFilterbarSectionLayoutHandler(response, queryfixture.Request(t, "GET", "/api/filterbar-section-layout", "", tc.id, tc.role))
			backend.Db.Close()
			assertDisplaySettings(t, response, audience, tc.admin || audience == "everyone", tc.admin)
			if (tc.id <= 1 && f.adminChecks != 0) || (tc.id > 1 && (f.adminChecks != 1 || f.owner != int64(tc.id))) {
				t.Fatalf("actor %d checked %d", tc.id, f.owner)
			}
		}
	}
}

func TestSaveDisplaySettingsAudienceRequiresAdministrator(t *testing.T) {
	for _, body := range []string{`{"display_settings_audience":"everyone"}`, `{"section_order":["views"],"display_settings_audience":"admins"}`} {
		for _, failure := range []bool{false, true} {
			f := &filterbarPreferenceFixture{checkError: failure}
			db := sql.OpenDB(f)
			request := queryfixture.Request(t, "POST", "/api/filterbar-section-layout/save", body, 42, "admin")
			lazy := dbutils.NewLazyTx(db)
			response := httptest.NewRecorder()
			SaveFilterbarSectionLayoutHandler(response, request.WithContext(dbutils.SetLazyTx(request.Context(), lazy)))
			lazy.Rollback()
			db.Close()
			want := 403
			if failure {
				want = 500
			}
			if response.Code != want || f.configJSON != "" || f.owner != 42 {
				t.Fatalf("%s: %d %+v", body, response.Code, f)
			}
		}
	}
}
