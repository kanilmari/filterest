// signed_out_reader_columns.go
// Keeps who created or owns a row out of what a signed-out visitor receives or can search.
// Between GetResults' column grants and settings, the reader's search document and the
// dataset's creator/owner marks.
// Exists because those marks, not presentation metadata, identify the columns: a dataset
// without a field set (system_about, a new app_* dataset) delivered them to every visitor.
package dtt_1_row_read

import (
	"fmt"

	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/row_mutation_policy"
)

// A signed-out session reads as user 1, the guest identity; see
// personalFieldSetAssignmentUser, which draws the same line for field sets.
const signedOutReaderMaxUserID = 1

func isSignedOutReader(userID int) bool {
	return userID <= signedOutReaderMaxUserID
}

// readRowActorMarks reads the dataset's creator and owner columns. A database without
// the marking function (a schema from before row actors, or a minimal test schema)
// can hold no marks, so it has none to withhold. The function is looked up first,
// because a failed call would abort the reader's transaction.
func readRowActorMarks(q dbutils.Querier, tableName string) (row_mutation_policy.RowActorColumns, error) {
	var marked bool
	if err := q.QueryRow(
		`SELECT to_regprocedure('public.app_row_actor_column(regclass,text)') IS NOT NULL`,
	).Scan(&marked); err != nil {
		return nil, fmt.Errorf("look up actor marking for %s: %w", tableName, err)
	}
	if !marked {
		return row_mutation_policy.RowActorColumns{}, nil
	}
	return row_mutation_policy.ReadRowActorColumns(q, tableName)
}

// omitRowActorColumnsForSignedOutReader withdraws the creator and owner columns
// from a signed-out reader's per-request grants, so they are neither selected nor
// usable as a filter or sort, and drops them from the column settings it receives.
// The grant map is the caller's own per-request copy; the settings slice may be
// cached, so a new slice is returned instead of changing it.
func omitRowActorColumnsForSignedOutReader(
	userID int,
	actorColumns row_mutation_policy.RowActorColumns,
	allowedColumns map[string]bool,
	settings []UserColumnSetting,
) []UserColumnSetting {
	if !isSignedOutReader(userID) || len(actorColumns) == 0 {
		return settings
	}
	for column := range actorColumns {
		delete(allowedColumns, column)
	}
	filtered := make([]UserColumnSetting, 0, len(settings))
	for _, setting := range settings {
		if actorColumns[setting.ColumnName] != "" {
			continue
		}
		filtered = append(filtered, setting)
	}
	return filtered
}

// withoutRowActorSearchColumns drops the creator and owner columns from a signed-out
// reader's search document, so a search term cannot probe a row's creator or owner.
// They hold account numbers, never text, so withheldText is unchanged.
func withoutRowActorSearchColumns(document searchDocument, actorColumns row_mutation_policy.RowActorColumns) searchDocument {
	if len(actorColumns) == 0 {
		return document
	}
	kept := make([]string, 0, len(document.columns))
	for _, column := range document.columns {
		if actorColumns[column] == "" {
			kept = append(kept, column)
		}
	}
	document.columns = kept
	return document
}
