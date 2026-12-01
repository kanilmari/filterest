// search_reader_fixture_test.go
// Gives search tests a reader: a current administrator, or registered columns an ordinary reader receives.
// Connects query doubles and disposable PostgreSQL fixtures with search_document_scope.go.
// Exists so each test states whose search it checks instead of depending on missing metadata.
package dtt_1_row_read

import (
	"database/sql"
	"database/sql/driver"
	"testing"
)

// administratorSearch answers the live role lookup without a membership table.
func administratorSearch(t *testing.T) searchReader {
	t.Helper()
	previous := resolveCurrentUserRole
	resolveCurrentUserRole = func(int) (string, error) { return "admin", nil }
	t.Cleanup(func() { resolveCurrentUserRole = previous })
	return searchReader{userRole: "admin", userID: 2}
}

// registerDeliveredColumns registers every column of the tables as delivered, the state
// a dataset made through the application starts from.
func registerDeliveredColumns(t *testing.T, owner *sql.DB, tables ...string) {
	t.Helper()
	if _, err := owner.Exec(`ALTER TABLE system_column_details
		ADD COLUMN IF NOT EXISTS hide_everywhere boolean, ADD COLUMN IF NOT EXISTS client_delivery_mode text`); err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if _, err := owner.Exec(`
			INSERT INTO system_column_details (table_uid, column_name)
			SELECT dataset.table_uid, attribute.attname
			FROM system_db_tables dataset
			JOIN pg_attribute attribute ON attribute.attrelid = to_regclass(dataset.table_name)
			 AND attribute.attnum > 0 AND NOT attribute.attisdropped
			WHERE dataset.table_name = $1 AND NOT EXISTS (
				SELECT 1 FROM system_column_details known
				WHERE known.table_uid = dataset.table_uid AND known.column_name = attribute.attname)`, table); err != nil {
			t.Fatal(err)
		}
	}
}

// deliveredColumnDoubles answers the two reads of an ordinary reader's search document
// for the given text columns and id.
func deliveredColumnDoubles(columns ...string) (grants, attributes [][]driver.Value) {
	seen := map[string]bool{}
	for _, column := range append([]string{"id"}, columns...) {
		if !seen[column] {
			seen[column] = true
			grants = append(grants, []driver.Value{column})
			attributes = append(attributes, []driver.Value{column, "text", true, true})
		}
	}
	return grants, attributes
}
