// get_results_text_search.go
// Turns a dataset's free-text search into an ordinary condition of its listing.
// Bridges the browser's search field with the same paged read that serves
// filtering, sorting, counting and endless scrolling.
// Exists so searching a dataset stays browsing it: with the search as a
// condition, the row count is the real number of matches and further batches
// load exactly as they do without a search, instead of a separate top-N answer.
package dtt_1_row_read

import (
	"fmt"
	"net/url"
	"strings"

	"easelect/backend/core_components/dbutils"
	dtt_search_vectors "easelect/backend/core_components/dynamic_table_tools/search_vectors"

	"github.com/lib/pq"
)

// datasetSearchQueryKey is the query parameter the browser sends for the
// dataset's own free-text search.
const datasetSearchQueryKey = "search"

// appendDatasetTextSearchToWhereClause adds the free-text condition when the
// request carries a search. Without one the listing is unchanged.
//
// What the search may match depends on the reader (search_document_scope.go): an
// ordinary reader's search reads the values it could also send that reader, from the
// row itself; an administrator's reads the stored search vector, and for rows whose
// vector has not been built yet the same on-the-fly expression. The
// condition and its relevance order come from the one search every list shares
// (dtt_search_vectors.TextSearchCondition): word beginnings, any of the words,
// and an integer term that also matches that row's identifier and comes first.
//
// The caller composes the returned search with its active sort through
// OrderByWithSort, keeping identifier priority under every sort.
func appendDatasetTextSearchToWhereClause(
	db dbutils.Querier,
	queryParams url.Values,
	tableName string,
	reader searchReader,
	whereClause string,
	queryArgs []interface{},
) (string, []interface{}, dtt_search_vectors.TextSearch, error) {
	rawSearch := strings.TrimSpace(queryParams.Get(datasetSearchQueryKey))
	if dtt_search_vectors.OrPrefixTsQuery(rawSearch) == "" {
		return whereClause, queryArgs, dtt_search_vectors.TextSearch{}, nil
	}

	searchVectorExpr, hasID, err := datasetSearchVectorExpression(db, tableName, reader)
	if err != nil {
		return "", nil, dtt_search_vectors.TextSearch{}, err
	}
	idSearch, err := dtt_search_vectors.DatasetIDSearch(db, tableName, rawSearch)
	if err != nil {
		return "", nil, dtt_search_vectors.TextSearch{}, err
	}

	idExpr := ""
	if !hasID {
		// An identifier the search may not read is neither matched nor ordered by.
		idSearch = dtt_search_vectors.IDSearch{}
	} else {
		idExpr = pq.QuoteIdentifier(tableName) + "." + pq.QuoteIdentifier("id")
	}
	search, _ := dtt_search_vectors.TextSearchCondition(rawSearch, searchVectorExpr, idExpr, len(queryArgs)+1, idSearch)
	queryArgs = append(queryArgs, search.Args...)

	if strings.TrimSpace(whereClause) == "" {
		whereClause = " WHERE " + search.Predicate
	} else {
		whereClause += " AND " + search.Predicate
	}

	return whereClause, queryArgs, search, nil
}

// rowsOutsideDatasetTextSearch keeps, in their given order, only the rows the
// dataset's listing would not return for the same search.
//
// The AI group holds only what the text search did not return, so a row it
// suggests is never met again further down the listing while the reader
// scrolls. The test is the listing's own condition, built by the same function,
// rather than the handful of rows a separate top-N text answer happened to hold.
// A search that adds no condition leaves the listing showing every row, so then
// no row remains for the AI group either.
func rowsOutsideDatasetTextSearch(
	db dbutils.Querier,
	tableName string,
	reader searchReader,
	search string,
	rowIDs []int,
) ([]int, error) {
	if len(rowIDs) == 0 {
		return rowIDs, nil
	}

	quotedTable := pq.QuoteIdentifier(tableName)
	quotedID := pq.QuoteIdentifier("id")
	candidates := make(pq.Int64Array, len(rowIDs))
	for index, rowID := range rowIDs {
		candidates[index] = int64(rowID)
	}

	whereClause, args, _, err := appendDatasetTextSearchToWhereClause(
		db,
		url.Values{datasetSearchQueryKey: {search}},
		tableName,
		reader,
		fmt.Sprintf(" WHERE %s.%s = ANY($1)", quotedTable, quotedID),
		[]interface{}{candidates},
	)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(
		fmt.Sprintf("SELECT %s.%s FROM %s%s", quotedTable, quotedID, quotedTable, whereClause),
		args...,
	)
	if err != nil {
		return nil, fmt.Errorf("rows the search lists: %w", err)
	}
	defer func() { _ = rows.Close() }()

	listed := make(map[int]bool, len(rowIDs))
	for rows.Next() {
		var rowID int
		if err := rows.Scan(&rowID); err != nil {
			return nil, err
		}
		listed[rowID] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	outside := make([]int, 0, len(rowIDs))
	for _, rowID := range rowIDs {
		if !listed[rowID] {
			outside = append(outside, rowID)
		}
	}
	return outside, nil
}

// datasetSearchVectorExpression builds the search document from the row for an
// ordinary reader. For an administrator it prefers the dataset's stored search vector
// and falls back to building one from the row, so a dataset whose vectors are not
// built yet is still searchable. The boolean reports whether id is available
// as an ordering tie-break; datasets without that column must not reference it.
func datasetSearchVectorExpression(db dbutils.Querier, tableName string, reader searchReader) (string, bool, error) {
	quotedTable := pq.QuoteIdentifier(tableName)

	document, err := resolveSearchDocument(db, tableName, reader)
	if err != nil {
		return "", false, err
	}
	rowExpr := buildSimpleSearchVectorExpression(tableName, document.columns)
	if !document.usesStoredVector {
		if rowExpr == "" {
			rowExpr = emptySearchVector
		}
		return rowExpr, document.hasID, nil
	}
	hasVector, err := tableHasColumn(db, tableName, storedSearchVectorColumn)
	if err != nil {
		return "", false, err
	}
	switch {
	case hasVector && rowExpr != "":
		return fmt.Sprintf("COALESCE(%s.search_vector_simple, %s)", quotedTable, rowExpr), document.hasID, nil
	case hasVector:
		return fmt.Sprintf("%s.search_vector_simple", quotedTable), document.hasID, nil
	case rowExpr != "":
		return rowExpr, document.hasID, nil
	default:
		return "", false, fmt.Errorf("dataset %q has no searchable columns", tableName)
	}
}
