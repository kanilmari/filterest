// search_document_scope.go
// Decides which columns of a dataset one reader's search may use.
// Bridges field delivery metadata and the reader's column grants with every text and AI search.
// Exists so a search finds, counts, orders and suggests rows only by values it could also send that reader.
package dtt_1_row_read

import (
	"fmt"
	"log"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"

	"github.com/lib/pq"
)

const storedSearchVectorColumn = "search_vector_simple"

// emptySearchVector is the search document of a reader with no searchable column:
// it holds no word, while the search's own placeholder stays in use.
const emptySearchVector = "''::tsvector"

// derivedPictureColumn holds the row's card picture, copied from its gallery. Every row
// response decides after reading it whether the reader may see that picture, so a search
// must not find a row by the picture's name.
const derivedPictureColumn = "cached_image"

// resolveCurrentUserRole reads the role the account has now, not when it signed in.
var resolveCurrentUserRole = backend.ResolveUserRole

// searchReader is the viewer a search answers.
type searchReader struct {
	userRole string
	userID   int
}

func (authorization intelligentSearchAuthorization) searchReader() searchReader {
	return searchReader{userRole: authorization.userRole, userID: authorization.userID}
}

// isCurrentAdministrator requires both the session's role and today's membership.
// An unreadable membership gives the ordinary reader's search, never the wider one.
func (reader searchReader) isCurrentAdministrator() bool {
	if reader.userRole != "admin" {
		return false
	}
	role, err := resolveCurrentUserRole(reader.userID)
	if err != nil {
		log.Printf("\033[31merror: search reader role: %v\033[0m\n", err)
		return false
	}
	return role == "admin"
}

// searchDocument is what one reader's search may match in one dataset.
type searchDocument struct {
	// columns are the values the search reads from the row itself.
	columns []string
	// hasID reports that the row's identifier is among them.
	hasID bool
	// usesStoredVector permits reading the dataset's stored search vector. It was built
	// from every column the dataset had, so only an administrator's search reads it: as
	// a condition, as a rank and as a pre-filter, whose operators would apply to it too.
	usesStoredVector bool
	// withheldText reports a text column the reader does not receive. Embeddings are
	// made of text columns, and a stored embedding does not tell which ones.
	withheldText bool
}

// resolveSearchDocument reads the reader's search document through the reader's own
// connection. It is never cached: hiding a field applies to the next search.
func resolveSearchDocument(db dbutils.Querier, tableName string, reader searchReader) (searchDocument, error) {
	if !reader.isCurrentAdministrator() {
		document, err := resolveDeliveredSearchDocument(db, tableName)
		if err != nil || !isSignedOutReader(reader.userID) {
			return document, err
		}
		// A signed-out visitor receives no creator or owner, so a search must not
		// find, count or order rows by them either (signed_out_reader_columns.go).
		actorColumns, err := readRowActorMarks(db, tableName)
		if err != nil {
			return searchDocument{}, fmt.Errorf("search document actor columns: %w", err)
		}
		return withoutRowActorSearchColumns(document, actorColumns), nil
	}
	columns, err := dbutils.GetQueryableColumns(tableName, db, false)
	document := searchDocument{columns: columns, usesStoredVector: true}
	for _, column := range columns {
		document.hasID = document.hasID || column == "id"
	}
	return document, err
}

// resolveDeliveredSearchDocument holds the registered columns that may be sent to the
// reader and that the reader's database role may select: the set filters and sorting
// already allow. pg_attribute lists every column, whereas information_schema would
// leave out the ones the role holds no grant on, and with them a withheld text.
func resolveDeliveredSearchDocument(db dbutils.Querier, tableName string) (searchDocument, error) {
	selectable, err := fetchUserSelectableColumns(db, tableName)
	if err != nil {
		return searchDocument{}, fmt.Errorf("search document grants: %w", err)
	}
	granted := selectableColumnSet(selectable)

	const query = `
		SELECT c.column_name,
		       COALESCE(base.typname, kind.typname)::text,
		       kind.typcategory = 'S',
		       (SELECT COALESCE(bool_and(` + clientVisibleColumnPredicate + `), false)
		        FROM system_column_details scd
		        JOIN system_db_tables dataset ON dataset.table_uid = scd.table_uid
		        WHERE dataset.table_name = $2 AND scd.column_name = c.column_name)
		FROM pg_catalog.pg_attribute AS attribute
		CROSS JOIN LATERAL (SELECT attribute.attname::text AS column_name) AS c
		JOIN pg_catalog.pg_type AS kind ON kind.oid = attribute.atttypid
		LEFT JOIN pg_catalog.pg_type AS base ON kind.typtype = 'd' AND base.oid = kind.typbasetype
		WHERE attribute.attrelid = pg_catalog.to_regclass($1)
		  AND attribute.attnum > 0 AND NOT attribute.attisdropped
		ORDER BY attribute.attnum`
	rows, err := db.Query(query, pq.QuoteIdentifier(tableName), tableName)
	if err != nil {
		return searchDocument{}, fmt.Errorf("search document columns: %w", err)
	}
	defer func() { _ = rows.Close() }()

	// A dataset whose columns cannot be listed is treated as one that withholds text.
	document, listed := searchDocument{}, false
	for rows.Next() {
		listed = true
		var column, udtName string
		var isText, deliverable bool
		if err := rows.Scan(&column, &udtName, &isText, &deliverable); err != nil {
			return searchDocument{}, fmt.Errorf("search document column: %w", err)
		}
		received := deliverable && granted[column]
		if isText && !received {
			document.withheldText = true
		}
		if received && column != derivedPictureColumn && dbutils.QueryableColumn(column, udtName) {
			document.columns = append(document.columns, column)
			document.hasID = document.hasID || column == "id"
		}
	}
	if err := rows.Err(); err != nil {
		return searchDocument{}, err
	}
	document.withheldText = document.withheldText || !listed
	return document, nil
}

// resolveReaderSemanticSources leaves AI matches out where the dataset has a text the
// reader does not receive: its embeddings may contain that text. It answers before the
// query vector is made, so the search words are not sent to a provider either.
func resolveReaderSemanticSources(db dbutils.Querier, tableName string, reader searchReader) (semanticSources, error) {
	sources, err := resolveSemanticSources(db, tableName)
	if err != nil || !sources.any() || reader.isCurrentAdministrator() {
		return sources, err
	}
	document, err := resolveDeliveredSearchDocument(db, tableName)
	if err != nil || document.withheldText {
		return semanticSources{}, err
	}
	return sources, nil
}
