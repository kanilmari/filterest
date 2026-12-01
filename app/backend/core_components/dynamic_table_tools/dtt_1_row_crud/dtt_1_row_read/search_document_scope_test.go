// search_document_scope_test.go
// Checks whose search reads what: the reader decision, the SQL it leads to and the code that may build it.
// Connects search_document_scope.go with recorded statements, disposable PostgreSQL and this package's sources.
// Exists so a later shortcut cannot quietly give an ordinary reader's search a wider document.
package dtt_1_row_read

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"easelect/backend/core_components/dbutils"
	dtt_models "easelect/backend/core_components/dynamic_table_tools/dtt_models"
)

// recordingQuerier keeps the statements that read rows; catalogue reads are left out.
type recordingQuerier struct {
	dbutils.Querier
	statements []string
}

func (q *recordingQuerier) record(query string) {
	for _, catalogue := range []string{"pg_catalog.pg_attribute", "information_schema.", "pg_catalog.pg_index"} {
		if strings.Contains(query, catalogue) {
			return
		}
	}
	q.statements = append(q.statements, query)
}

func (q *recordingQuerier) Query(query string, args ...interface{}) (*sql.Rows, error) {
	q.record(query)
	return q.Querier.Query(query, args...)
}

func (q *recordingQuerier) QueryRow(query string, args ...interface{}) *sql.Row {
	q.record(query)
	return q.Querier.QueryRow(query, args...)
}

func TestOnlyACurrentAdministratorSearchesTheStoredDocument(t *testing.T) {
	previous := resolveCurrentUserRole
	t.Cleanup(func() { resolveCurrentUserRole = previous })
	for _, tc := range []struct {
		session, current string
		err              error
		want             bool
	}{
		{"admin", "admin", nil, true}, {"admin", "basic", nil, false}, {"admin", "guest", nil, false},
		{"admin", "admin", errors.New("memberships unavailable"), false},
		{"basic", "admin", nil, false}, {"guest", "admin", nil, false}, {"", "admin", nil, false}, {"Admin", "admin", nil, false},
	} {
		resolveCurrentUserRole = func(int) (string, error) { return tc.current, tc.err }
		if got := (searchReader{userRole: tc.session, userID: 2}).isCurrentAdministrator(); got != tc.want {
			t.Errorf("session %q, now %q (%v): administrator=%t, want %t", tc.session, tc.current, tc.err, got, tc.want)
		}
	}
}

func TestAnOrdinarySearchNamesOnlyDeliveredColumnsPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	searchScopeState(t, owner, false, "filled")
	for _, reader := range searchScopeOrdinaryReaders[:3] {
		recorder := &recordingQuerier{Querier: searchScopeReaderPool(reader)}
		scope := searchReader{userRole: reader.role, userID: reader.userID}
		policy, err := getLegacyMustTrueReadPolicy(recorder, searchScopeTable)
		if err != nil || len(policy.FlagColumns) != 1 {
			t.Fatalf("the fixture needs its hidden row-visibility flag: %+v %v", policy, err)
		}
		authorization := intelligentSearchAuthorization{userRole: reader.role, userID: reader.userID, readPolicy: policy}
		recorder.statements = nil
		query, _, _, _, _, err := BuildSelectQuery(QueryBuilderContext{
			DB: recorder, TableName: searchScopeTable, UserRole: reader.role, UserID: reader.userID, ReadPolicy: policy,
			QueryParams: url.Values{"search": {"alpha"}}, ResultsPerLoad: 10, ClientRowCount: -1,
			AllowedColumns:  map[string]bool{"id": true, "label": true},
			ColumnsMap:      map[int]dtt_models.ColumnInfo{1: {ColumnName: "id", DataType: "integer"}},
			ColumnDataTypes: map[string]interface{}{"id": "integer"}, VisibleColUIDs: []int{1},
		})
		if err != nil {
			t.Fatal(err)
		}
		recorder.record(query)
		if _, err := fetchFullTextRows(recorder, searchScopeTable, "alpha", authorization); err != nil {
			t.Fatal(err)
		}
		if _, err := rowsOutsideDatasetTextSearch(recorder, searchScopeTable, scope, "alpha", []int{1, 5}); err != nil {
			t.Fatal(err)
		}
		searches := 0
		for _, statement := range recorder.statements {
			if strings.Contains(statement, "to_tsvector(") {
				searches++
			}
			forbidden := []string{storedSearchVectorColumn, "embedding_vector", `"published"::text`}
			for _, field := range searchScopeWithheld {
				forbidden = append(forbidden, field.column)
			}
			for _, name := range forbidden {
				if strings.Contains(statement, name) {
					t.Errorf("%s: a search statement names %s: %s", reader.name, name, statement)
				}
			}
		}
		// Count, facets, list, assisted and the AI group's exclusion each search.
		if searches < 5 {
			t.Errorf("%s: only %d recorded statements search, so the check above proves little", reader.name, searches)
		}
		if !strings.Contains(strings.Join(recorder.statements, "\n"), `"published"`) {
			t.Errorf("%s: the row-visibility predicate must keep naming its hidden flag", reader.name)
		}
	}
}

func searchScopeReaderPool(reader searchScopeReader) dbutils.Querier {
	return searchScopePools()[reader.role]
}

func TestTheAdministratorsSearchIsUnchangedPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	searchScopeState(t, owner, false, "filled")
	administrator := searchReader{userRole: "admin", userID: 2}
	if !administrator.isCurrentAdministrator() {
		t.Fatal("the fixture's administrator must be a current one")
	}
	columns, err := dbutils.GetQueryableColumns(searchScopeTable, owner, false)
	if err != nil {
		t.Fatal(err)
	}
	everything := buildSimpleSearchVectorExpression(searchScopeTable, columns)
	for _, field := range searchScopeWithheld {
		if !strings.Contains(everything, `"`+field.column+`"`) {
			t.Fatalf("the administrator's document lost %s", field.column)
		}
	}
	got, hasID, err := datasetSearchVectorExpression(owner, searchScopeTable, administrator)
	if want := `COALESCE("search_scope_rows".search_vector_simple, ` + everything + `)`; err != nil || !hasID || got != want {
		t.Errorf("with a stored vector: %s %t %v", got, hasID, err)
	}
	searchScopeState(t, owner, false, "absent")
	if got, _, err = datasetSearchVectorExpression(owner, searchScopeTable, administrator); err != nil || got != everything {
		t.Errorf("without a stored vector: %s %v", got, err)
	}
	// The same account after its administrator membership ends.
	baselineExec(t, owner, `DELETE FROM system_user_group_memberships WHERE user_id=2`)
	if got, _, err = datasetSearchVectorExpression(owner, searchScopeTable, administrator); err != nil || strings.Contains(got, "backstage_text") {
		t.Errorf("a former administrator keeps the administrator's document: %s %v", got, err)
	}
}

// A reader who may not select the identifier is not found rows by it, and one who may
// select nothing has an empty document: no word matches, and a negated word matches alike.
func TestSearchOfAReaderWithoutIdentifierOrColumnsPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	searchScopeState(t, owner, false, "filled")
	reader, visitor := searchScopePools()["guest"], searchReader{userRole: "guest", userID: 1}
	matches := func(term string) (int, error) {
		where, args, search, err := appendDatasetTextSearchToWhereClause(reader, url.Values{"search": {term}}, searchScopeTable, visitor, "", nil)
		if err != nil {
			return 0, err
		}
		rows, err := reader.Query("SELECT owner_id FROM search_scope_rows"+where+search.OrderBy, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		count := 0
		for rows.Next() {
			count++
		}
		return count, rows.Err()
	}
	expect := func(state string, wants map[string]int) {
		t.Helper()
		for term, want := range wants {
			if got, err := matches(term); err != nil || got != want {
				t.Errorf("%s, %q: %d rows, %v, want %d", state, term, got, err, want)
			}
		}
		if _, err := matches("&"); err == nil {
			t.Errorf("%s: a malformed query must stay an error, whatever the document holds", state)
		}
		hits, err := fetchFullTextRows(reader, searchScopeTable, "#3", intelligentSearchAuthorization{userRole: "guest", userID: 1})
		if err != nil || len(hits) != 0 {
			t.Errorf("%s: assisted word hits without an identifier: %v %v", state, hits, err)
		}
	}
	baselineExec(t, owner, `REVOKE SELECT(id) ON search_scope_rows FROM wl58_reader`)
	expect("without the identifier", map[string]int{"3": 0, "#3": 0, "echo": 1, "alpha": 4, "!alpha": 1, "kangasala": 0})
	baselineExec(t, owner, `UPDATE system_column_details SET hide_everywhere=true`)
	expect("without any column", map[string]int{"3": 0, "#3": 0, "echo": 0, "kangasala": 0, "!echo": 5, "!kangasala": 5, "!zzz": 5})
}

// The pilot dataset is read inside its request transaction, under row security.
func TestThePilotDatasetSearchesDeliveredColumnsInItsTransactionPostgres(t *testing.T) {
	owner, reader := rowGroupPostgres(t)
	baselineExec(t, owner, `ALTER TABLE app_service_catalog ADD COLUMN backstage text;
		UPDATE app_service_catalog SET backstage='kangasala' WHERE id=1`)
	registerDeliveredColumns(t, owner, rlsPilotTableName)
	baselineExec(t, owner, `UPDATE system_column_details SET hide_everywhere=true WHERE column_name='backstage'`)
	transaction, err := reader.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = transaction.Rollback() }()
	found := func(term string) []int {
		t.Helper()
		where, args, search, err := appendDatasetTextSearchToWhereClause(transaction, url.Values{"search": {term}},
			rlsPilotTableName, searchReader{userRole: "guest", userID: 1}, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		return rowGroupQueryIDs(t, transaction, "SELECT id FROM app_service_catalog"+where+search.OrderBy, args)
	}
	if got := fmt.Sprint(found("alpha"), found("kangasala"), found("beta")); got != "[[1] [] []]" && got != "[1] [] []" {
		t.Fatalf("visible word, hidden word and hidden row: %s", got)
	}
}

// The document's own exclusions must stay those of the stored vector's columns.
func TestQueryableColumnAgreesWithTheStoredVectorsColumnsPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	baselineExec(t, owner, `CREATE DOMAIN short_text AS varchar(20); CREATE DOMAIN place AS point;
		CREATE TABLE every_kind(id integer PRIMARY KEY, a text, b varchar, c char(3), d integer[], e jsonb, f bytea, g uuid,
		 h point, i vector, j tsvector, k short_text, l place, m interval, n name, position text, embedding_vector text,
		 search_vector_simple tsvector);
		INSERT INTO system_db_tables(table_uid,table_name) VALUES(406,'every_kind');
		GRANT SELECT ON every_kind TO wl58_reader`)
	registerDeliveredColumns(t, owner, "every_kind")
	want, err := dbutils.GetQueryableColumns("every_kind", owner, false)
	if err != nil {
		t.Fatal(err)
	}
	document, err := resolveDeliveredSearchDocument(searchScopePools()["guest"], "every_kind")
	if err != nil || !reflect.DeepEqual(document.columns, want) || !document.hasID || document.withheldText {
		t.Fatalf("delivered document %+v, stored vector's columns %v, %v", document, want, err)
	}
	missing, err := resolveDeliveredSearchDocument(owner, "no_such_dataset")
	if err != nil || len(missing.columns) != 0 || !missing.withheldText {
		t.Fatalf("a dataset that cannot be listed must withhold: %+v %v", missing, err)
	}
}

// Only these files may read the stored vector or every column; a search elsewhere would
// not pass through the reader's document.
func TestSearchColumnsAreReadOnlyThroughTheReadersDocument(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	code := regexp.MustCompile(`(?m)^\s*//.*$`)
	users := map[string][]string{}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := code.ReplaceAllString(string(source), "")
		for _, marker := range []string{"GetQueryableColumns(", ".search_vector_simple", "resolveSemanticSources(", "to_tsvector", "buildSimpleSearchVectorExpression("} {
			if strings.Contains(text, marker) {
				users[marker] = append(users[marker], name)
			}
		}
	}
	for _, names := range users {
		sort.Strings(names)
	}
	want := map[string][]string{
		"GetQueryableColumns(":               {"search_document_scope.go"},
		".search_vector_simple":              {"get_results_text_search.go", "intelligent_result_fetcher.go"},
		"resolveSemanticSources(":            {"search_document_scope.go", "semantic_embedding_match.go"},
		"buildSimpleSearchVectorExpression(": {"get_results_text_search.go", "intelligent_result_fetcher.go"},
	}
	if !reflect.DeepEqual(users, want) {
		t.Fatalf("search columns are read in %v, want %v", users, want)
	}
}
