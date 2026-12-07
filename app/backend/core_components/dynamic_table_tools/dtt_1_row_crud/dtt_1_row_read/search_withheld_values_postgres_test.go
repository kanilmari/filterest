// search_withheld_values_postgres_test.go
// Proves that a search answers the same whatever the fields a reader does not receive contain.
// Connects the real result handlers, roles and sessions to a disposable PostgreSQL cluster.
// Compares whole responses of two states that differ only in withheld values; no installation data.
package dtt_1_row_read

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	e_sessions "easelect/backend/core_components/sessions"
	"easelect/backend/core_components/system_config_cache"
	"github.com/gorilla/sessions"
)

const searchScopeTable = "search_scope_rows"

type searchScopeReader struct {
	name, role string
	userID     int
}

// The former administrator still holds an administrator session; 2 is the current one.
var searchScopeOrdinaryReaders = []searchScopeReader{
	{"visitor", "guest", 1}, {"signed-in", "basic", 12}, {"row owner", "basic", 4}, {"former administrator", "admin", 12},
}
var searchScopeAdministrator = searchScopeReader{"administrator", "admin", 2}

// Every withheld column has one value in each state, of equal length.
var searchScopeWithheld = []struct{ column, kind, first, second string }{
	{"backstage_text", "text", "Kangasala", "Somerniem"},
	{"backstage_code", "character varying", "FI20764", "SE53918"},
	{"backstage_int", "integer", "48213", "59746"},
	{"backstage_flag", "boolean", "true", "false"},
	{"backstage_num", "numeric", "731.25", "862.50"},
	{"backstage_date", "date", "2019-04-23", "2021-08-17"},
	{"backstage_doc", "jsonb", `{"k":"Virtanen"}`, `{"k":"Nieminen"}`},
	{"server_note", "text", "Hopeatie", "Kultatie"},
	{"odd_mode", "text", "Marjapolku", "Ratsupolku"},
	{"loose_note", "text", "Kuusikuja", "Koivukuja"},
	{"ungranted_note", "text", "Lehtikuja", "Saarikuja"},
}

func searchScopePostgres(t *testing.T) *sql.DB {
	t.Helper()
	owner, reader := ownerResolverPostgres(t)
	loadRowGroupSchema(t, owner)
	withheld := make([]string, 0, len(searchScopeWithheld))
	for _, field := range searchScopeWithheld {
		withheld = append(withheld, field.column+" "+field.kind)
	}
	baselineExec(t, owner, `
CREATE EXTENSION vector;
ALTER TABLE system_db_tables ADD ui_hidden boolean NOT NULL DEFAULT false, ADD multi_lang_embeddings boolean NOT NULL DEFAULT false;
ALTER TABLE system_column_details
 ADD column_uid integer, ADD co_number integer, ADD fco_number integer,
 ADD card_element text, ADD is_multilingual boolean, ADD hide_everywhere boolean,
 ADD client_delivery_mode text, ADD show_key_on_card boolean, ADD show_value_on_card boolean,
 ADD hide_in_filter_panel boolean, ADD hide_on_small_card boolean,
 ADD hide_false_null_on_sml_crd boolean, ADD hide_false_null_on_big_crd boolean,
 ADD hide_on_bg_crd_if_not_own boolean, ADD editable_in_ui boolean;
CREATE FUNCTION public.resolve_card_label_visibility(boolean,text) RETURNS boolean
 LANGUAGE sql IMMUTABLE AS 'SELECT COALESCE($1,false)';
CREATE TABLE system_config(key text PRIMARY KEY,int_value integer,json_value jsonb,boolean_value boolean,updated timestamptz);
INSERT INTO system_config(key,int_value) VALUES('results_load_amount',2);
CREATE TABLE system_dataset_media(table_uid bigint,media_role text,storage_key text,hidden boolean);
CREATE TABLE system_dataset_appearance(table_uid bigint,schema_version integer,tab_values jsonb,overrides jsonb,revision bigint);
INSERT INTO system_user_group_memberships VALUES (2, 1);
-- The administrator rule also needs administrator access on the account.
UPDATE system_users SET admin_access_allowed = true WHERE id = 2;
CREATE TABLE search_scope_rows(id integer PRIMARY KEY, label text, details varchar(80), amount integer,
 owner_id integer REFERENCES system_users(id), published boolean NOT NULL DEFAULT true,
 `+strings.Join(withheld, ", ")+`, search_vector_simple tsvector, embedding_vector vector);
INSERT INTO system_db_tables(table_uid,table_name,row_policy_owner_column) VALUES(405,'search_scope_rows','owner_id');
INSERT INTO system_column_details(table_uid,column_uid,column_name,co_number,hide_everywhere,client_delivery_mode,must_be_true_unless_own)
SELECT 405, 4050+a.attnum, a.attname, a.attnum, a.attname LIKE 'backstage%' OR a.attname='published',
 CASE a.attname WHEN 'server_note' THEN 'server_only' WHEN 'odd_mode' THEN 'later' ELSE 'include' END, a.attname='published'
FROM pg_attribute a WHERE a.attrelid='search_scope_rows'::regclass AND a.attnum>0 AND a.attname<>'loose_note';
INSERT INTO search_scope_rows(id,label,details,amount,owner_id,published,embedding_vector) VALUES
 (1,'alpha report','quarterly bravo',11,4,true,'[1,0]'),(2,'alpha alpha','delta',12,12,true,'[1,0.1]'),
 (3,'alpha notes','echo bravo',13,12,true,'[1,0.2]'),(4,'zulu','alpha',14,4,false,'[1,0.3]'),
 (5,'zulu','yankee',15,12,true,'[1,0.4]');
INSERT INTO system_row_groups(id,slug,title,sort_order,enabled) VALUES (71,'north','{"en":"North"}',0,true),(72,'south','{"en":"South"}',1,true);
INSERT INTO system_row_group_memberships(group_id,table_uid,row_id) VALUES (71,405,1),(71,405,3),(72,405,2),(72,405,5);
GRANT SELECT ON ALL TABLES IN SCHEMA public TO wl58_reader;
REVOKE SELECT ON search_scope_rows FROM wl58_reader;
`)
	var granted string
	if err := owner.QueryRow(`SELECT string_agg(quote_ident(attname), ',') FROM pg_attribute
		WHERE attrelid='search_scope_rows'::regclass AND attnum>0 AND attname<>'ungranted_note'`).Scan(&granted); err != nil {
		t.Fatal(err)
	}
	baselineExec(t, owner, `GRANT SELECT(`+granted+`) ON search_scope_rows TO wl58_reader`)
	oldDB, oldBasic, oldGuest, oldAdmin := backend.Db, backend.DbBasic, backend.DbGuest, backend.DbAdmin
	backend.Db, backend.DbBasic, backend.DbGuest, backend.DbAdmin = owner, reader, reader, owner
	oldStore, oldName := e_sessions.Store, e_sessions.SessionName
	e_sessions.Store, e_sessions.SessionName = sessions.NewCookieStore([]byte("search-scope-disposable-session-32")), "search-scope"
	oldConfig, oldLog := getCachedConfig("results_load_amount"), log.Writer()
	log.SetOutput(io.Discard)
	searchScopeClearCaches()
	system_config_cache.Delete("results_load_amount")
	t.Cleanup(func() {
		searchScopeClearCaches()
		system_config_cache.Delete("results_load_amount")
		if oldConfig != nil {
			setCachedConfig("results_load_amount", oldConfig)
		}
		log.SetOutput(oldLog)
		backend.Db, backend.DbBasic, backend.DbGuest, backend.DbAdmin = oldDB, oldBasic, oldGuest, oldAdmin
		e_sessions.Store, e_sessions.SessionName = oldStore, oldName
		resetJoinMetadataCacheForTests()
	})
	return owner
}

func searchScopePools() map[string]*sql.DB {
	return map[string]*sql.DB{"guest": backend.DbGuest, "basic": backend.DbBasic, "admin": backend.DbAdmin}
}

func searchScopeClearCaches() {
	InvalidateSchemaCache(searchScopeTable)
	InvalidatePermissionsCache(searchScopeTable)
	InvalidateUserColumnSettingsCache(searchScopeTable, "table")
	InvalidateDatasetExistsCache(searchScopeTable)
	resetJoinMetadataCacheForTests()
	// Saved views and joins are immaterial here; what a field may be sent to is read live.
	setCachedJoinMetadata(searchScopeTable, joinMetadataCacheEntry{tableUID: "405"})
	settings := []UserColumnSetting{{ColumnName: "id"}, {ColumnName: "label"}, {ColumnName: "amount"}}
	for _, user := range []int{1, 2, 4, 12} {
		setCachedUserColumnSettings(user, searchScopeTable, "table", &ucsCacheEntry{settings: settings, cachedAt: time.Now()})
	}
}

// searchScopeState writes one state's withheld values to row 3 and restores the physical
// row order, so nothing but the values can differ between two states. An unchanged
// field keeps its first value.
func searchScopeState(t *testing.T, owner *sql.DB, second bool, stored string, unchanged ...string) {
	t.Helper()
	for _, field := range searchScopeWithheld {
		value := field.first
		if second && (len(unchanged) == 0 || unchanged[0] != field.column) {
			value = field.second
		}
		baselineExec(t, owner, fmt.Sprintf(`UPDATE search_scope_rows SET %s='%s' WHERE id=3`, field.column, value))
	}
	switch stored {
	case "filled":
		baselineExec(t, owner, `UPDATE search_scope_rows SET search_vector_simple=to_tsvector('simple', concat_ws(' ', id, label, details,
			amount, owner_id, published, backstage_text, backstage_code, backstage_int, backstage_flag, backstage_num, backstage_date, backstage_doc,
			server_note, odd_mode, loose_note, ungranted_note, 'staleword'||id))`)
	case "empty":
		baselineExec(t, owner, `UPDATE search_scope_rows SET search_vector_simple=NULL`)
	case "absent":
		baselineExec(t, owner, `ALTER TABLE search_scope_rows DROP COLUMN IF EXISTS search_vector_simple`)
	}
	baselineExec(t, owner, `CLUSTER search_scope_rows USING search_scope_rows_pkey`)
}

// searchScopeSurfaces are the ways a search reaches a reader.
var searchScopeSurfaces = []struct {
	name    string
	handler http.HandlerFunc
	params  url.Values
	search  string
}{
	{"listing", GetResultsHandlerWrapper, url.Values{}, "search"},
	{"listing page 2", GetResultsHandlerWrapper, url.Values{"offset": {"2"}}, "search"},
	{"listing with sort", GetResultsHandlerWrapper, url.Values{"sort_column": {"amount"}, "sort_order": {"ASC"}}, "search"},
	{"listing in group", GetResultsHandlerWrapper, url.Values{"row_group": {"north"}}, "search"},
	{"assisted", GetIntelligentResultsHandlerWrapper, url.Values{}, "query"},
	{"assisted stream", GetIntelligentResultsHandlerWrapper, url.Values{"stream": {"1"}}, "query"},
	{"vector", GetResultsVector, url.Values{}, "vector_query"},
}

// The vector surface answers by meaning only, so withheld text leaves it empty.
const searchScopeVectorSurface = 6

func searchScopeRequest(t *testing.T, surface int, reader searchScopeReader, term string) *httptest.ResponseRecorder {
	t.Helper()
	chosen := searchScopeSurfaces[surface]
	params := url.Values{"dataset": {searchScopeTable}, chosen.search: {term}}
	for key, values := range chosen.params {
		params[key] = values
	}
	request := httptest.NewRequest(http.MethodGet, "/api/search?"+params.Encode(), nil)
	session, err := e_sessions.Store.Get(request, e_sessions.SessionName)
	if err != nil {
		t.Fatal(err)
	}
	session.Values["user_id"], session.Values["user_role"] = reader.userID, reader.role
	cookies := httptest.NewRecorder()
	if err := session.Save(request, cookies); err != nil {
		t.Fatal(err)
	}
	for _, cookie := range cookies.Result().Cookies() {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	chosen.handler(response, request)
	return response
}

// searchScopeRows decodes the ids a response delivers, in order, from all its packets.
func searchScopeRows(t *testing.T, response *httptest.ResponseRecorder) []int {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body)
	}
	ids, decoder := []int{}, json.NewDecoder(bytes.NewReader(response.Body.Bytes()))
	for decoder.More() {
		var packet struct {
			Data []map[string]interface{} `json:"data"`
		}
		if err := decoder.Decode(&packet); err != nil {
			t.Fatal(err)
		}
		for _, row := range packet.Data {
			ids = append(ids, int(row["id"].(float64)))
		}
	}
	return ids
}

type searchScopeProvider struct{ calls int }

// RoundTrip answers every embedding request offline with the query direction [1, 0].
func (provider *searchScopeProvider) RoundTrip(request *http.Request) (*http.Response, error) {
	provider.calls++
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Request: request,
		Body: io.NopCloser(strings.NewReader(`{"embedding":{"values":[1,0]}}`))}, nil
}

func searchScopeOfflineProvider(t *testing.T) *searchScopeProvider {
	t.Helper()
	provider, previous := &searchScopeProvider{}, http.DefaultTransport
	http.DefaultTransport = provider
	t.Cleanup(func() { http.DefaultTransport = previous })
	t.Setenv("EMBEDDING_PROVIDER", "google")
	t.Setenv("GOOGLE_API_KEY", "offline-fixture")
	return provider
}

// searchScopeTerms are the forms a search for a value can take.
func searchScopeTerms(value string) []string {
	word := strings.ToLower(strings.Trim(strings.TrimPrefix(value, `{"k":"`), `"}`))
	terms := []string{word, word[:1], word[:(len(word)+1)/2], "alpha " + word, word + " " + word, "!" + word, "alpha<->" + word}
	if strings.ContainsAny(word, ".-") { // A date or decimal joins several lexemes; operators around it only add syntax.
		return terms[:5]
	}
	return terms
}

// searchScopeAnswer is a whole response. The blocking assisted answer lists rows of equal
// standing in no fixed order, so its rows are put in one order before the comparison.
func searchScopeAnswer(t *testing.T, surface int, response *httptest.ResponseRecorder) string {
	t.Helper()
	body := response.Body.String()
	if searchScopeSurfaces[surface].name == "assisted" && response.Code == http.StatusOK {
		var packet map[string]json.RawMessage
		var rows []json.RawMessage
		if err := json.Unmarshal([]byte(body), &packet); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(packet["data"], &rows); err != nil {
			t.Fatal(err)
		}
		sort.Slice(rows, func(a, b int) bool { return string(rows[a]) < string(rows[b]) })
		packet["data"], _ = json.Marshal(rows)
		sorted, _ := json.Marshal(packet)
		body = string(sorted)
	}
	return fmt.Sprintf("%d %s", response.Code, body)
}

func TestSearchAnswersDoNotDependOnWithheldValuesPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	searchScopeOfflineProvider(t)
	type question struct {
		surface int
		reader  searchScopeReader
		term    string
	}
	for _, stored := range []string{"filled", "empty", "absent"} {
		for _, pass := range []struct {
			name    string
			readers []searchScopeReader
			changed string
		}{
			{"reader role", searchScopeOrdinaryReaders[:3], "every withheld field"},
			// The administrator pool may read, and so receives, the field only the reader role lacks.
			{"administrator role", searchScopeOrdinaryReaders[3:], "ungranted_note unchanged"},
		} {
			t.Run(stored+"/"+pass.name, func(t *testing.T) {
				keep := ""
				if strings.HasPrefix(pass.changed, "ungranted_note") {
					keep = "ungranted_note"
				}
				questions := []question{}
				for readerIndex, reader := range pass.readers {
					for surface := range searchScopeSurfaces {
						for _, term := range []string{"staleword3", "!staleword3", "alpha", "zzz", "3"} {
							questions = append(questions, question{surface, reader, term})
						}
						for index, field := range searchScopeWithheld {
							if field.column == keep {
								continue
							}
							asked := append(searchScopeTerms(field.first), searchScopeTerms(field.second)[0])
							// The stored vector's other states repeat the plain and the negated word only.
							if stored != "filled" {
								asked = []string{asked[0], "!" + asked[0]}
								if strings.ContainsAny(asked[0], ".-") {
									asked = asked[:1]
								}
							} else if readerIndex != index%len(pass.readers) {
								asked = []string{asked[0], asked[2]}
							}
							for _, term := range asked {
								questions = append(questions, question{surface, reader, term})
							}
						}
					}
				}
				answers := make([]string, len(questions))
				for _, second := range []bool{false, true} {
					searchScopeState(t, owner, second, stored, keep)
					searchScopeClearCaches()
					differing := map[string]int{}
					for index, asked := range questions {
						response := searchScopeRequest(t, asked.surface, asked.reader, asked.term)
						if response.Code != http.StatusOK {
							t.Fatalf("%s, %s, %q: status %d %s", searchScopeSurfaces[asked.surface].name, asked.reader.name, asked.term, response.Code, response.Body)
						}
						answer := searchScopeAnswer(t, asked.surface, response)
						// A delivered word must be found, or two empty answers would compare equal.
						if asked.term == "alpha" && asked.surface != searchScopeVectorSurface {
							if ids := searchScopeRows(t, response); len(ids) == 0 {
								t.Fatalf("%s, %s: a delivered word is not found", searchScopeSurfaces[asked.surface].name, asked.reader.name)
							}
						}
						if !second {
							answers[index] = answer
						} else if answers[index] != answer {
							differing[searchScopeSurfaces[asked.surface].name+"/"+asked.reader.name]++
						}
					}
					if len(differing) > 0 {
						t.Fatalf("answers depend on values the reader does not receive (questions per surface and reader): %v", differing)
					}
				}
				t.Logf("%d questions answered alike in both states", len(questions))
			})
		}
	}
}

// A prefix of a withheld value is an ordinary word that the reader's document does not hold.
func TestPrefixesMatchOnlyTheReadersDocumentPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	searchScopeOfflineProvider(t)
	searchScopeState(t, owner, false, "filled")
	// Without embeddings an assisted answer holds word matches only.
	baselineExec(t, owner, `UPDATE search_scope_rows SET embedding_vector=NULL`)
	for _, reader := range searchScopeOrdinaryReaders {
		for surface, chosen := range searchScopeSurfaces {
			if chosen.name == "listing page 2" || surface == searchScopeVectorSurface {
				continue // A page past the only hit and a meaning-based list have no row to recognise.
			}
			for _, field := range searchScopeWithheld[:2] {
				value, matched := strings.ToLower(field.first), ""
				found := func(term string) bool {
					for _, id := range searchScopeRows(t, searchScopeRequest(t, surface, reader, term)) {
						if id == 3 {
							return true
						}
					}
					return false
				}
				for length := 1; length <= len(value); length++ {
					if !found(value[:length]) || found(value[:length-1]+"q") {
						break
					}
					matched = value[:length]
				}
				if matched != "" {
					t.Errorf("%s: %q of the withheld %s matches through %s", reader.name, matched, field.column, chosen.name)
				}
			}
		}
	}
	for _, field := range searchScopeWithheld {
		term := searchScopeTerms(field.first)[0]
		if ids := searchScopeRows(t, searchScopeRequest(t, 0, searchScopeAdministrator, term)); fmt.Sprint(ids) != "[3]" && field.kind != "boolean" {
			t.Errorf("the administrator no longer finds row 3 by %s: %v", field.column, ids)
		}
	}
}

// Hiding and showing apply to the next search: no rebuild, restart or cache flush between.
func TestSearchFollowsVisibilityChangesAtOncePostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	searchScopeState(t, owner, false, "filled")
	visitor := searchScopeOrdinaryReaders[0]
	for _, step := range []struct {
		statement, term, want string
	}{
		{`SELECT 1`, "echo", "[3]"},
		{`UPDATE system_column_details SET hide_everywhere=true WHERE column_name='details'`, "echo", "[]"},
		{`UPDATE system_column_details SET hide_everywhere=false WHERE column_name='details'`, "echo", "[3]"},
		{`UPDATE system_column_details SET client_delivery_mode='server_only' WHERE column_name='details'`, "echo", "[]"},
		{`UPDATE system_column_details SET client_delivery_mode=NULL WHERE column_name='details'`, "echo", "[3]"},
		{`UPDATE system_column_details SET hide_everywhere=false WHERE column_name='backstage_text'`, "kangasala", "[3]"},
		{`UPDATE system_column_details SET hide_everywhere=true WHERE column_name='backstage_text'`, "kangasala", "[]"},
		{`ALTER TABLE search_scope_rows RENAME details TO description`, "echo", "[]"}, // Metadata not renamed yet: closed.
		{`UPDATE system_column_details SET column_name='description' WHERE column_name='details'`, "echo", "[3]"},
		{`DELETE FROM system_column_details WHERE column_name='description'`, "echo", "[]"},
		{`INSERT INTO system_column_details(table_uid,column_uid,column_name,co_number,hide_everywhere)
			VALUES (405,9101,'description',91,false),(405,9102,'description',92,true)`, "echo", "[]"}, // Contradicting rows: closed.
	} {
		baselineExec(t, owner, step.statement)
		for _, surface := range []int{0, 4, 5} {
			// A listing's own column metadata follows its cache; the search must not.
			if surface == 0 && strings.Contains(step.statement, "RENAME") {
				searchScopeClearCaches()
			}
			got := searchScopeRows(t, searchScopeRequest(t, surface, visitor, step.term))
			if fmt.Sprint(got) != step.want {
				t.Errorf("%s: %q through %s found %v, want %s", step.statement, step.term, searchScopeSurfaces[surface].name, got, step.want)
			}
		}
	}
}

// AI matches are left out, and no search words are sent to a provider, where the dataset
// has a text the reader does not receive. A dataset without one is unchanged.
func TestSemanticSearchLeavesOutDatasetsWithWithheldTextPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	provider := searchScopeOfflineProvider(t)
	searchScopeState(t, owner, false, "filled")
	dropped := []string{}
	for _, field := range searchScopeWithheld {
		if field.kind == "text" || field.kind == "character varying" {
			dropped = append(dropped, "DROP COLUMN "+field.column)
		}
	}
	asks := func(name string, reader searchScopeReader, searched bool) {
		t.Helper()
		searchScopeClearCaches()
		for _, surface := range []int{4, 5, 6} {
			before := provider.calls
			// "sierra" matches no word, so every row in an answer is an AI match.
			ids := searchScopeRows(t, searchScopeRequest(t, surface, reader, "sierra"))
			if (provider.calls > before) != searched || (len(ids) > 0) != searched {
				t.Errorf("%s, %s through %s: provider calls=%d rows=%v, searched should be %t",
					name, reader.name, searchScopeSurfaces[surface].name, provider.calls-before, ids, searched)
			}
		}
	}
	for _, reader := range searchScopeOrdinaryReaders {
		asks("withheld texts", reader, false)
	}
	asks("withheld texts", searchScopeAdministrator, true)
	baselineExec(t, owner, `ALTER TABLE search_scope_rows `+strings.Join(dropped, ", "))
	for _, reader := range searchScopeOrdinaryReaders {
		asks("every text delivered", reader, true)
	}
	// Withheld numbers are in no embedding, yet they must not decide which rows the AI group leaves out either.
	for _, reader := range searchScopeOrdinaryReaders {
		first, second := searchScopeRows(t, searchScopeRequest(t, 5, reader, "48213")), searchScopeRows(t, searchScopeRequest(t, 5, reader, "59746"))
		if len(first) == 0 || fmt.Sprint(first) != fmt.Sprint(second) {
			t.Errorf("%s: the streamed answer depends on a withheld number: %v, %v", reader.name, first, second)
		}
	}
	for _, step := range []struct{ name, add string }{
		{"a hidden text named position", `ADD COLUMN position text`},
		{"a hidden text of a domain type", `ADD COLUMN typed_note note_text`},
	} {
		baselineExec(t, owner, `DROP DOMAIN IF EXISTS note_text; CREATE DOMAIN note_text AS text`)
		baselineExec(t, owner, `ALTER TABLE search_scope_rows `+step.add)
		column := strings.Fields(step.add)[2]
		baselineExec(t, owner, `GRANT SELECT(`+column+`) ON search_scope_rows TO wl58_reader`)
		baselineExec(t, owner, `INSERT INTO system_column_details(table_uid,column_uid,column_name,co_number,hide_everywhere) VALUES (405,9000,'`+column+`',90,true)`)
		asks(step.name, searchScopeOrdinaryReaders[0], false)
		baselineExec(t, owner, `UPDATE system_column_details SET hide_everywhere=false WHERE column_name='`+column+`'`)
		asks(step.name+", shown", searchScopeOrdinaryReaders[0], true)
		baselineExec(t, owner, `DELETE FROM system_column_details WHERE column_uid=9000; ALTER TABLE search_scope_rows DROP COLUMN `+column)
	}
}

// A role that may not read the stored vector, and one whose only readable field is the
// identifier, still get their own searches answered.
func TestSearchWorksWithoutGrantsItDoesNotNeedPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	searchScopeState(t, owner, false, "filled")
	visitor := searchScopeOrdinaryReaders[0]
	baselineExec(t, owner, `REVOKE SELECT(search_vector_simple) ON search_scope_rows FROM wl58_reader`)
	searchScopeClearCaches()
	for _, surface := range []int{0, 4, 5} {
		if ids := searchScopeRows(t, searchScopeRequest(t, surface, visitor, "echo")); fmt.Sprint(ids) != "[3]" {
			t.Errorf("%s without the stored vector's grant: %v", searchScopeSurfaces[surface].name, ids)
		}
	}
	// Assisted search keeps matching inside a word for such a role, in delivered fields only.
	for term, want := range map[string]string{"cho bra": "[3]", "arterly": "[1]", "angasal": "[]", "opeati": "[]", "821": "[]"} {
		for _, surface := range []int{4, 5} {
			if ids := searchScopeRows(t, searchScopeRequest(t, surface, visitor, term)); fmt.Sprint(ids) != want {
				t.Errorf("%s inside a word, %q: %v, want %s", searchScopeSurfaces[surface].name, term, ids, want)
			}
		}
	}
	baselineExec(t, owner, `UPDATE system_column_details SET hide_everywhere=true WHERE column_name<>'id'`)
	searchScopeClearCaches()
	for term, want := range map[string]string{"echo": "[]", "alpha": "[]", "3": "[3]", "#3": "[3]"} {
		for _, surface := range []int{0, 4, 5} {
			if ids := searchScopeRows(t, searchScopeRequest(t, surface, visitor, term)); fmt.Sprint(ids) != want {
				t.Errorf("%s with only the identifier delivered, %q: %v, want %s", searchScopeSurfaces[surface].name, term, ids, want)
			}
		}
	}
}
