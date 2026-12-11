// related_count_only_metadata_test.go
// Proves that a relation answered with its count alone reads no column metadata.
// Uses the scripted database of get_child_items_handler_test.go and the routed handler.
// Guards an article with many incoming relations against unused catalogue reads.
package dtt_1_row_read

import (
	"database/sql/driver"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// parentWithTwoRelations scripts row 7 of parent_rows: visible, with no row policy, no
// gallery and no relation of its own, and referred to by two ordinary datasets. Each
// related dataset has three rows that refer to the parent.
func parentWithTwoRelations() []scriptedRule {
	return []scriptedRule{
		{fragment: "must_be_true_unless_own", columns: []string{"column_name"}},
		{fragment: `SELECT EXISTS (SELECT 1 FROM "parent_rows"`, columns: []string{"exists"}, rows: [][]driver.Value{{true}}},
		{
			fragment: "AS referencing_table",
			columns:  []string{"constraint_name", "referencing_table", "referencing_column", "referenced_table", "referenced_column"},
			rows: [][]driver.Value{
				{"parent_rows_notes_parent_rows_id_fkey", "parent_rows_notes", "parent_rows_id", "parent_rows", "id"},
				{"parent_rows_tasks_created_by_fkey", "parent_rows_tasks", "created_by", "parent_rows", "id"},
			},
		},
		// The related tabs carry no appearance in this fixture: the results route is refused.
		{fragment: "system_group_table_func_rights", columns: []string{"granted"}, matches: func(args []driver.Value) bool {
			for _, arg := range args {
				if arg == "/api/get-results" {
					return true
				}
			}
			return false
		}},
		{fragment: "system_group_table_func_rights", columns: []string{"granted"}, rows: [][]driver.Value{{int64(1)}}},
		{fragment: "SELECT table_uid FROM public.system_db_tables WHERE table_name=$1", columns: []string{"table_uid"}, rows: [][]driver.Value{{int64(501)}}},
		{fragment: "target_insert_specs", columns: []string{"child_table", "parent_table", "source_column_name", "target_insert_specs"}},
		{fragment: "information_schema.tables", columns: []string{"exists"}, rows: [][]driver.Value{{false}}},
		{fragment: "system_foreign_key_relations_1_m", columns: []string{"table_name", "source_column_name"}},
		{fragment: "c.data_type IN", columns: []string{"column_name", "image_role", "hides_false"}},
		{fragment: "tc.table_name = $1", columns: []string{"referencing_column", "referenced_table", "referenced_column"}},
		{
			fragment: "SELECT c.column_name",
			columns:  []string{"column_name"},
			rows:     [][]driver.Value{{"id"}, {"parent_rows_id"}, {"created_by"}, {"title"}},
		},
		{fragment: "COUNT(", columns: []string{"count"}, rows: [][]driver.Value{{int64(3)}}},
	}
}

// An article shows count-only relations as tabs. Their rows and column
// metadata are loaded when the respective tab opens.
func TestCountOnlyRelationsReadNoColumnMetadata(t *testing.T) {
	reads := useScriptedDatabase(t, parentWithTwoRelations())

	response := requestRelatedRows()

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	var body struct {
		ChildTables []map[string]json.RawMessage `json:"child_tables"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("the answer is not JSON: %v; body=%s", err, response.Body.String())
	}
	if len(body.ChildTables) != 2 {
		t.Fatalf("child_tables = %s, want both relations", response.Body.String())
	}
	for _, child := range body.ChildTables {
		if got := string(child["row_count"]); got != "3" {
			t.Fatalf("row_count = %s, want 3 for %s", got, child["dataset"])
		}
		if rows := string(child["rows"]); rows != "[]" {
			t.Fatalf("a count-only relation sent rows %s", rows)
		}
		if types, sent := child["types"]; sent {
			t.Fatalf("a count-only relation sent column metadata %s", types)
		}
	}

	steps, _ := reads.recorded()
	related := map[string]bool{"parent_rows_notes": true, "parent_rows_tasks": true}
	for _, step := range steps {
		metadata := strings.Contains(step.statement, "related_foreign_keys") ||
			strings.Contains(step.statement, "card_detail_icon_svg") ||
			strings.Contains(step.statement, "kcu.column_name AS referencing_column") ||
			strings.Contains(step.statement, "title_sources")
		if !metadata {
			continue
		}
		for _, arg := range step.args {
			if name, ok := arg.(string); ok && related[name] {
				t.Fatalf("column metadata was read for the count-only relation %s: %s", name, step.statement)
			}
		}
		if strings.Contains(step.statement, "card_detail_icon_svg") || strings.Contains(step.statement, "related_foreign_keys") {
			t.Fatalf("column metadata was read for a count-only relation: %s", step.statement)
		}
	}
}
