// Exercise add-row metadata against an isolated public bootstrap.
// A matching pair of column names alone must not change serialization.
package dtt_crud_workflows_test

import (
	create "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_create"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestDraftImportFormMetadata(t *testing.T) {
	f := newRetryFixture(t)
	f.mustExec(`CREATE TABLE app_example(id serial primary key,owner_id bigint,external_id text UNIQUE,published boolean NOT NULL);
    INSERT INTO system_db_tables(table_name,schema_name,table_uid,cached_oid,row_policy_owner_column,created,updated)
    VALUES('app_example','public',7100,'app_example'::regclass::oid::int,'owner_id',now(),now());
    INSERT INTO system_column_details(table_uid,column_name,co_number,data_type,editable_in_ui,must_be_true_unless_own,creation_spec)
    SELECT 7100,attname,attnum,format_type(atttypid,atttypmod),true,attname='published','Example #3304'
    FROM pg_attribute WHERE attrelid='app_example'::regclass AND attname IN ('external_id','published')`)
	check := func(stage string, present, omit bool) {
		t.Helper()
		w := httptest.NewRecorder()
		create.GetAddRowColumnsHandler(w, httptest.NewRequest("GET", "/", nil), "7100")
		var columns []map[string]any
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &columns) != nil {
			t.Fatalf("%s: %d %s", stage, w.Code, w.Body.String())
		}
		found := false
		for _, c := range columns {
			if c["column_name"] == "external_id" {
				found = true
			}
			if (c["omit_empty_import_key"] == true) != (c["column_name"] == "external_id" && omit) {
				t.Fatalf("%s: %v", stage, c)
			}
		}
		if found != present {
			t.Fatalf("%s: unexpected key visibility %v", stage, columns)
		}
		t.Log(stage, "key present", found, "omit blank", omit)
	}
	check("same names without trigger", true, false)
	f.mustExec(`CREATE FUNCTION example_draft_insert_3304() RETURNS trigger LANGUAGE plpgsql AS $$
    BEGIN IF NEW.external_id IS NOT NULL AND NEW.published THEN RAISE EXCEPTION 'hidden only'; END IF; RETURN NEW; END $$;
    CREATE TRIGGER example_draft_insert_3304 BEFORE INSERT OR UPDATE OF external_id ON app_example FOR EACH ROW EXECUTE FUNCTION example_draft_insert_3304()`)
	check("draft contract", true, true)
	f.mustExec("ALTER TABLE app_example DISABLE TRIGGER example_draft_insert_3304")
	check("disabled guard", true, false)
	f.mustExec("ALTER TABLE app_example ENABLE TRIGGER example_draft_insert_3304; ALTER TABLE app_example ALTER COLUMN external_id SET DEFAULT 'other'")
	check("default owned by database", false, false)
}
