// personal_selection_postgres_test.go
// Saves a personal article selection over the real route as a limited database role.
// Connects the required startup's grants with the handler and its article functions.
// Proves a leftover broader grant is removed without breaking that save.
package application_runtime

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/middlewares"
	esessions "easelect/backend/core_components/sessions"
	"easelect/backend/core_components/system_table_tools"
	"github.com/lib/pq"
)

func TestPersonalArticleSelectionSavesAsBasicPostgres(t *testing.T) {
	owner, config := bootstrapStartupFixture(t)
	for _, statement := range []string{
		`INSERT INTO system_users(id,username,enabled,main_group_id) VALUES(501,'selection_reader',true,2)`,
		`INSERT INTO system_user_group_memberships(user_id,group_id) VALUES(501,2)`,
		"GRANT UPDATE ON public.system_column_field_set_members TO " + pq.QuoteIdentifier(config.Names["basic"]),
	} {
		if _, err := owner.Exec(statement); err != nil {
			t.Fatal(statement, err)
		}
	}
	runBootstrapStartup(t)
	save := func(name string, columns string) *httptest.ResponseRecorder {
		t.Helper()
		body := fmt.Sprintf(`{"dataset":"palvelukatalogi","view_key":"article_view","name":%q,"visible_columns":[%s]}`, name, columns)
		req := httptest.NewRequest("POST", "/api/view-field-sets/personal/save", strings.NewReader(body))
		req = req.WithContext(dbutils.SetRequestActorContext(req.Context(), dbutils.NewRequestActorContext(501, "basic")))
		session, err := esessions.Load(req)
		if err != nil {
			t.Fatal(err)
		}
		session.Values["user_id"] = 501
		session.Values["user_role"] = "basic"
		response := httptest.NewRecorder()
		middlewares.WithStartupRequestBarrier(middlewares.WithLazyTransaction(http.HandlerFunc(system_table_tools.SavePersonalViewFieldSetHandler))).ServeHTTP(response, req)
		return response
	}
	var columns []string
	rows, err := owner.Query(`SELECT c.column_name FROM system_column_details c JOIN system_db_tables d USING(table_uid) WHERE d.table_name='palvelukatalogi' AND NOT COALESCE(c.hide_everywhere,false) AND COALESCE(c.client_delivery_mode,'include')='include' ORDER BY c.column_uid LIMIT 3`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, fmt.Sprintf("%q", name))
	}
	rows.Close()
	if len(columns) < 2 {
		t.Fatal("starter dataset lacks selectable columns")
	}
	// The second save reorders existing members, which is the in-place update.
	for _, choice := range [][]string{columns, {columns[1], columns[0]}} {
		if response := save("Own choice", strings.Join(choice, ",")); response.Code != http.StatusOK {
			t.Fatal("personal save failed", response.Code, response.Body.String())
		}
	}
	var visible int
	if err := owner.QueryRow(`SELECT count(*) FROM system_view_field_set_assignments a JOIN system_table_views v ON v.id=a.view_id JOIN system_column_field_set_members m ON m.field_set_id=a.field_set_id
 WHERE a.user_id=501 AND v.view_key='article_view' AND (m.presentation_values->'article_view'->>'visible')::boolean`).Scan(&visible); err != nil || visible != 2 {
		t.Fatal("personal selection was not stored", visible, err)
	}
	for column, want := range map[string]bool{"sort_order": true, "presentation_values": true, "field_set_id": false, "table_uid": false, "column_uid": false, "column_width_px": false} {
		for label, role := range config.Names {
			var allowed bool
			if err := owner.QueryRow(`SELECT has_column_privilege($1,'public.system_column_field_set_members',$2,'UPDATE')`, role, column).Scan(&allowed); err != nil || allowed != (want && label == "basic") {
				t.Fatal("member update privilege", label, column, allowed, err)
			}
		}
	}
}
