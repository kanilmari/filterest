// permissions_patch_scope_postgres_test.go
// Proves the row-by-row rights route (PATCH /api/dataset_permissions) applies the
// same dataset-scope rule as the full replacement, against the shipped bootstrap.
// Site-wide rights such as ui.view.article_view are added and removed without a
// dataset; wrong combinations are refused with their own message and save nothing.
package runtime_grants_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	backend "easelect/backend/core_components"
	. "easelect/backend/core_components/runtime_grants"
)

func TestPermissionPatchFollowsTheDatasetScopeRulePostgres(t *testing.T) {
	f := newMutationHooksFixture(t)
	const dataset = "wl_patch_scope"
	uid := int(f.create(dataset, ""))
	id := func(query string, args ...any) int {
		t.Helper()
		var value int
		if err := f.owner.QueryRow(query, args...).Scan(&value); err != nil {
			t.Fatalf("%s %v: %v", query, args, err)
		}
		return value
	}
	guests := id(`SELECT id FROM system_user_groups WHERE name='guests'`)
	siteWide := id(`SELECT id FROM system_functions WHERE name='ui.view.article_view' AND specific_table_related=false`)
	datasetSpecific := id(`SELECT id FROM system_functions WHERE url_route_endpoint='/api/get-results' AND specific_table_related=true`)
	// Start from no guest rows for either function, whatever the seed granted.
	FixtureExec(t, f.owner, `DELETE FROM system_group_table_func_rights WHERE user_group_id=$1 AND function_id IN ($2,$3)`,
		guests, siteWide, datasetSpecific)

	// rows lists the guests' rows for one function as their dataset uid (0 = none).
	rows := func(function int) []int {
		t.Helper()
		result, err := f.owner.Query(`SELECT COALESCE(target_table_uid,0) FROM system_group_table_func_rights
		 WHERE user_group_id=$1 AND function_id=$2 ORDER BY 1`, guests, function)
		if err != nil {
			t.Fatal(err)
		}
		defer result.Close()
		var targets []int
		for result.Next() {
			var target int
			if err := result.Scan(&target); err != nil {
				t.Fatal(err)
			}
			targets = append(targets, target)
		}
		if err := result.Err(); err != nil {
			t.Fatal(err)
		}
		return targets
	}
	expectRows := func(function int, want ...int) {
		t.Helper()
		if got := rows(function); !slices.Equal(got, want) {
			t.Fatalf("function %d rows = %v, want %v", function, got, want)
		}
	}
	type row map[string]any
	patch := func(add, remove []row, want int, message string) {
		t.Helper()
		body, err := json.Marshal(map[string][]row{"add": add, "remove": remove})
		if err != nil {
			t.Fatal(err)
		}
		rec := f.request(func(w http.ResponseWriter, r *http.Request) {
			r.Method = http.MethodPatch
			r.URL.Path = "/api/dataset_permissions"
			backend.PermissionsHandler(w, r)
		}, string(body), want)
		if message != "" && !strings.Contains(rec.Body.String(), message) {
			t.Fatalf("response %s lacks %q", rec.Body, message)
		}
	}
	grant := func(function int, target row) row {
		value := row{"user_group_id": guests, "function_id": function, "target_schema_name": "public"}
		for key, v := range target {
			value[key] = v
		}
		return value
	}
	byUID, byName := row{"target_table_uid": uid}, row{"target_dataset_name": dataset}

	// The guests' article right on kotirobotti.fi, 3.12.: site-wide, so no dataset.
	patch([]row{grant(siteWide, nil)}, nil, http.StatusOK, "")
	expectRows(siteWide, 0)
	// Adding it again is a no-op, not a second row.
	patch([]row{grant(siteWide, nil)}, nil, http.StatusOK, "")
	expectRows(siteWide, 0)

	// A site-wide right never names a dataset, by uid or by name.
	for _, target := range []row{byUID, byName} {
		patch([]row{grant(siteWide, target)}, nil, http.StatusBadRequest, "applies to the whole site and cannot name a target dataset")
		patch(nil, []row{grant(siteWide, target)}, http.StatusBadRequest, "applies to the whole site and cannot name a target dataset")
	}
	expectRows(siteWide, 0)

	// A dataset-specific right names its dataset, by uid or by name.
	patch([]row{grant(datasetSpecific, nil)}, nil, http.StatusBadRequest, "is dataset-specific and needs a target dataset")
	patch([]row{grant(datasetSpecific, row{"target_dataset_name": "wl_no_such_dataset"})}, nil, http.StatusBadRequest, `target dataset \"wl_no_such_dataset\" does not exist`)
	patch([]row{{"user_group_id": guests, "function_id": 987654}}, nil, http.StatusBadRequest, "function 987654 does not exist")
	expectRows(datasetSpecific)
	patch([]row{grant(datasetSpecific, byName)}, nil, http.StatusOK, "")
	expectRows(datasetSpecific, uid)

	// One refused row refuses the whole request: the valid removal is not saved.
	patch(nil, []row{grant(siteWide, nil), grant(datasetSpecific, nil)}, http.StatusBadRequest, "is dataset-specific")
	expectRows(siteWide, 0)
	expectRows(datasetSpecific, uid)

	// Removal follows the same rule as addition.
	patch(nil, []row{grant(siteWide, nil), grant(datasetSpecific, byUID)}, http.StatusOK, "")
	expectRows(siteWide)
	expectRows(datasetSpecific)

	// The full replacement still refuses a site-wide right with a dataset, with the same message.
	body, err := json.Marshal(map[string][]row{"permissions": {grant(siteWide, byUID)}})
	if err != nil {
		t.Fatal(err)
	}
	rec := f.request(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = "/api/dataset_permissions"
		backend.PermissionsHandler(w, r)
	}, string(body), http.StatusBadRequest)
	if !strings.Contains(rec.Body.String(), "applies to the whole site and cannot name a target dataset") {
		t.Fatalf("replacement response %s", rec.Body)
	}
	if leftovers := id(`SELECT count(*) FROM system_group_table_func_rights WHERE function_id=$1 AND target_table_uid IS NOT NULL`, siteWide); leftovers != 0 {
		t.Fatalf("site-wide function has %d dataset rows", leftovers)
	}
}
