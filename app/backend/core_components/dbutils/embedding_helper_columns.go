// embedding_helper_columns.go
// Names the columns of a language embedding table that never leave the server.
// Bridges the field delivery queries with the tables made for embeddings.
// Exists because such a table can be registered as a dataset, and its columns then look like any others.
package dbutils

// A condition that a column is neither the vector nor the source checksum of a language
// embedding table is, with the column's name and its dataset's registered number in place:
//
//	NOT (<column> IN EmbeddingHelperColumns AND EmbeddingHelperDataset <table_uid>))
//
// Such a table is known by the three columns its search reads, the vector's type
// included, so another dataset may have fields of these names. Its name does not tell,
// because PostgreSQL may have cut it. The parts are constants so that constant queries
// can hold the condition.
const (
	EmbeddingHelperColumns = `('embedding', 'content_md5')`
	EmbeddingHelperDataset = `EXISTS (
              SELECT 1 FROM system_db_tables embedding_table
              WHERE (SELECT count(*) FROM pg_catalog.pg_attribute part
                     JOIN pg_catalog.pg_type kind ON kind.oid = part.atttypid
                     WHERE part.attrelid = pg_catalog.to_regclass('public.' || pg_catalog.quote_ident(embedding_table.table_name))
                       AND part.attnum > 0 AND NOT part.attisdropped
                       AND (part.attname IN ('host_row_id', 'language_code')
                            OR (part.attname = 'embedding' AND kind.typname = 'vector'))) = 3
                AND embedding_table.table_uid = `
)

// NotEmbeddingHelperColumn is that condition for a query built at run time.
func NotEmbeddingHelperColumn(column, tableUID string) string {
	return `NOT (` + column + ` IN ` + EmbeddingHelperColumns + ` AND ` + EmbeddingHelperDataset + tableUID + `))`
}
