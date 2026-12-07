// dataset_identity.go
// Resolves a public dataset name to its permanent identity (system_db_tables.table_uid) inside SQL.
// Bridges records that name a dataset as text (comments, AI chats) and the registry that names it by number.
// Exists because a deleted dataset's name can be reused: text alone would hand the old dataset's
// comments and chats to the new one, while the number is never reused and survives a rename.
package dbutils

import "fmt"

// PublicDatasetUIDSQL returns a scalar subquery giving the table_uid of the
// public dataset whose current name is the given placeholder, or NULL when no
// registered dataset has that name.
func PublicDatasetUIDSQL(placeholder string) string {
	return fmt.Sprintf(`(SELECT registry.table_uid FROM public.system_db_tables AS registry
		WHERE registry.table_name = %s AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public')`, placeholder)
}

// DatasetRecordMatchSQL returns the condition a comment-like record must meet to
// belong to the current dataset named by the placeholder. A registered dataset
// owns only records carrying its number, so a reused name inherits nothing and a
// renamed dataset keeps its records. A name no registered dataset has falls back
// to records without a number that carry that name.
//
// Both branches are plain equalities, so an index on (uid, row) or (name, row)
// can serve the match; IS NOT DISTINCT FROM could not.
func DatasetRecordMatchSQL(uidColumn, nameColumn, placeholder string) string {
	uid := PublicDatasetUIDSQL(placeholder)
	return fmt.Sprintf(`(%[1]s = %[3]s OR (%[3]s IS NULL AND %[1]s IS NULL AND %[2]s = %[4]s))`,
		uidColumn, nameColumn, uid, placeholder)
}
