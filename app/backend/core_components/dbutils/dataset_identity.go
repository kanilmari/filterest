// dataset_identity.go
// Resolves a public dataset name to its permanent identity (system_db_tables.table_uid) inside SQL.
// Bridges records that name a dataset as text (comments, AI chats) and the registry that names it by number.
// Exists because a deleted dataset's name can be reused: text alone would hand the old dataset's
// comments and chats to the new one, while the number is never reused and survives a rename.
package dbutils

import (
	"context"
	"database/sql"
	"fmt"
	"sync/atomic"
)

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
//
// In a maintenance reader whose standby database predates migration
// 20261207011145 the records carry no number yet, so the match is the name
// alone, as it was before that migration (see MatchRecordIdentity).
func DatasetRecordMatchSQL(uidColumn, nameColumn, placeholder string) string {
	if recordIdentityAbsent.Load() {
		return fmt.Sprintf(`(%s = %s)`, nameColumn, placeholder)
	}
	uid := PublicDatasetUIDSQL(placeholder)
	return fmt.Sprintf(`(%[1]s = %[3]s OR (%[3]s IS NULL AND %[1]s IS NULL AND %[2]s = %[4]s))`,
		uidColumn, nameColumn, uid, placeholder)
}

// recordIdentityAbsent is true only in a maintenance reader whose standby
// database predates migration 20261207011145 (see MatchRecordIdentity).
var recordIdentityAbsent atomic.Bool

// MatchRecordIdentity makes DatasetRecordMatchSQL fit the database a
// maintenance reader serves. The reader is the new release reading a standby of
// the database it is updating, which may still be older than migration
// 20261207011145: there system_comments has no table_uid column, and a match
// that names it would turn every comment read into a server error. On such a
// database comments are matched by dataset name, as before the migration.
// Called once at startup, before the reader serves a request.
func MatchRecordIdentity(ctx context.Context, db *sql.DB) error {
	var present bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_catalog.pg_attribute
		WHERE attrelid = to_regclass('public.system_comments') AND attname = 'table_uid' AND NOT attisdropped)`).Scan(&present); err != nil {
		return err
	}
	recordIdentityAbsent.Store(!present)
	return nil
}

// RecordIdentityInDatabase reports whether comments are matched by dataset
// number, for the maintenance reader's startup log.
func RecordIdentityInDatabase() bool { return !recordIdentityAbsent.Load() }
