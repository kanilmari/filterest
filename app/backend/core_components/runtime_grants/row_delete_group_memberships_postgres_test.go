// row_delete_group_memberships_postgres_test.go
// Proves that deleting a row through the real delete handler removes its row-group memberships.
// Uses the disposable bootstrap fixture with real runtime grants and lazy request transactions.
// Exists because a membership points to its row by number only (bug fix, 7.12.2026).
package runtime_grants_test

import (
	deletes "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_delete"
	. "easelect/backend/core_components/runtime_grants"
	"fmt"
	"net/http"
	"testing"
)

func TestRowDeleteRemovesItsRowGroupMembershipsPostgres(t *testing.T) {
	f := newMutationHooksFixture(t)
	const dataset = "membership_delete_rows"
	uid := f.create(dataset, "")
	FixtureExec(t, f.owner, `INSERT INTO membership_delete_rows(id,title) VALUES(1,'keep'),(2,'delete');
	 INSERT INTO system_row_groups(id,slug,title) VALUES(9201,'membership-delete','{"en":"Delete"}'),(9202,'membership-other','{"en":"Other"}');
	 INSERT INTO system_config(key,boolean_value,value_type) VALUES('membership_restored',true,2),('membership_other',true,2)`)
	FixtureExec(t, f.owner, fmt.Sprintf(`INSERT INTO system_row_group_memberships(group_id,table_uid,row_id,created_by) VALUES
	 (9201,%[1]d,1,2),(9201,%[1]d,2,2)`, uid))
	var settingsUID, restoredID, otherID int64
	if err := f.owner.QueryRow(`SELECT (SELECT table_uid FROM system_db_tables WHERE table_name='system_config'),
	 (SELECT id FROM system_config WHERE key='membership_restored'),(SELECT id FROM system_config WHERE key='membership_other')`).Scan(&settingsUID, &restoredID, &otherID); err != nil {
		t.Fatal(err)
	}
	// The restored setting's membership kept a stale row number that another setting now has.
	FixtureExec(t, f.owner, fmt.Sprintf(`INSERT INTO system_row_group_memberships(group_id,table_uid,row_id,target_stable_key) VALUES
	 (9201,%[1]d,%[2]d,'membership_restored'),(9202,%[1]d,%[2]d,'membership_other')`, settingsUID, otherID))

	f.request(func(w http.ResponseWriter, r *http.Request) { deletes.DeleteRowsHandler(w, r, dataset) }, `{"ids":[2]}`, http.StatusOK)
	var count int
	if err := f.owner.QueryRow(fmt.Sprintf(`SELECT count(*) FROM system_row_group_memberships WHERE table_uid=%d AND row_id=2`, uid)).Scan(&count); err != nil || count != 0 {
		t.Fatalf("deleted row kept %d membership(s): %v", count, err)
	}
	if err := f.owner.QueryRow(fmt.Sprintf(`SELECT count(*) FROM system_row_group_memberships WHERE table_uid=%d AND row_id=1`, uid)).Scan(&count); err != nil || count != 1 {
		t.Fatalf("a remaining row lost its membership: %d %v", count, err)
	}

	f.request(func(w http.ResponseWriter, r *http.Request) { deletes.DeleteRowsHandler(w, r, "system_config") },
		fmt.Sprintf(`{"ids":[%d]}`, otherID), http.StatusOK)
	var keys string
	if err := f.owner.QueryRow(fmt.Sprintf(`SELECT COALESCE(string_agg(target_stable_key, ','), '') FROM system_row_group_memberships WHERE table_uid=%d AND group_id IN (9201,9202)`, settingsUID)).Scan(&keys); err != nil || keys != "membership_restored" {
		t.Fatalf("settings memberships after deleting another setting = %q, want only the restored one: %v", keys, err)
	}

	// Deleting the restored setting removes its membership even though another
	// setting now occupies the membership's stale row number.
	FixtureExec(t, f.owner, `INSERT INTO system_config(key,boolean_value,value_type) VALUES('membership_occupier',true,2)`)
	FixtureExec(t, f.owner, fmt.Sprintf(`UPDATE system_row_group_memberships SET row_id=(SELECT id FROM system_config WHERE key='membership_occupier')
	 WHERE table_uid=%d AND group_id=9201`, settingsUID))
	f.request(func(w http.ResponseWriter, r *http.Request) { deletes.DeleteRowsHandler(w, r, "system_config") },
		fmt.Sprintf(`{"ids":[%d]}`, restoredID), http.StatusOK)
	if err := f.owner.QueryRow(fmt.Sprintf(`SELECT count(*) FROM system_row_group_memberships WHERE table_uid=%d AND group_id IN (9201,9202)`, settingsUID)).Scan(&count); err != nil || count != 0 {
		t.Fatalf("deleted restored setting kept %d membership(s): %v", count, err)
	}

	// No new database right: the basic pool still cannot delete memberships;
	// the daily retention round removes those its deletes leave behind.
	f.privilege("public.system_row_group_memberships", "", "DELETE", false)
}
