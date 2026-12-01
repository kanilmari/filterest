// delivered_column_lists_postgres_test.go
// Proves which columns result rows, filters, sorting, options and the AI planner are given.
// Connects the real handlers and column readers to registered datasets in disposable PostgreSQL.
// Covers a registered language embedding table and an ordinary dataset with the same column names.
package dtt_1_row_read

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dynamic_table_tools/dtt_card_picture"
	dtt_utils "easelect/backend/core_components/dynamic_table_tools/dtt_utils"
	e_sessions "easelect/backend/core_components/sessions"
)

// deliveredListsPostgres adds a dataset, its registered language embeddings, an ordinary
// dataset whose own fields have every name a language embedding table has, and one that
// refers to both by their checksums.
func deliveredListsPostgres(t *testing.T) *sql.DB {
	t.Helper()
	owner, _, _ := queryColumnsPostgres(t)
	baselineExec(t, owner, `
CREATE EXTENSION vector;
ALTER TABLE system_db_tables ADD IF NOT EXISTS fk_display_column text, ADD multi_lang_embeddings boolean DEFAULT false, ADD new_columns_multilingual boolean DEFAULT false;
CREATE TABLE delivered_notes(id integer PRIMARY KEY, title text, backstage text, stored text);
CREATE TABLE delivered_notes_lang_embeddings(id integer PRIMARY KEY, host_row_id integer, language_code text, embedding vector, content_md5 text);
CREATE TABLE delivered_files(id integer PRIMARY KEY, title text, host_row_id integer, language_code text, embedding text, content_md5 text);
CREATE TABLE delivered_references(id integer PRIMARY KEY, helper_id integer REFERENCES delivered_notes_lang_embeddings(id), file_id integer REFERENCES delivered_files(id));
INSERT INTO system_db_tables(table_uid,table_name,schema_name,fk_display_column) VALUES (501,'delivered_notes','public',NULL),
 (502,'delivered_notes_lang_embeddings','public','content_md5'),(503,'delivered_files','public','content_md5'),(504,'delivered_references','public',NULL);
INSERT INTO system_column_details(table_uid,column_uid,column_name,co_number,hide_everywhere,client_delivery_mode)
 SELECT d.table_uid, d.table_uid*100+a.attnum, a.attname, a.attnum, a.attname='backstage', CASE a.attname WHEN 'stored' THEN 'server_only' ELSE 'include' END
 FROM system_db_tables d JOIN pg_attribute a ON a.attrelid=to_regclass(d.table_name) AND a.attnum>0 WHERE d.table_uid BETWEEN 501 AND 504;
INSERT INTO delivered_notes VALUES (1,'one','b','s');
INSERT INTO delivered_notes_lang_embeddings VALUES (1,1,'en','[1,0]','aaaa'),(2,1,'fi','[0,1]','bbbb');
INSERT INTO delivered_files VALUES (1,'file',1,'en','first','cccc'),(2,'file',2,'fi','second','dddd');
INSERT INTO delivered_references VALUES (1,1,1),(2,2,2);
CREATE TABLE system_functions(id bigint PRIMARY KEY,url_route_endpoint text,disabled boolean);
CREATE TABLE system_group_table_func_rights(user_group_id bigint,function_id bigint,target_table_uid bigint);
INSERT INTO system_functions VALUES(1,'/api/get-results',false);
INSERT INTO system_user_group_memberships VALUES (1,2),(2,2),(4,2);
INSERT INTO system_group_table_func_rights SELECT 2, 1, t FROM (VALUES (501),(502),(503),(504)) d(t);
GRANT SELECT ON system_functions,system_group_table_func_rights,system_user_group_memberships TO wl58_reader;
GRANT SELECT ON delivered_notes,delivered_notes_lang_embeddings,delivered_files,delivered_references TO wl58_reader;`)
	for table, columns := range map[string][]string{
		"delivered_notes": {"id", "title", "backstage", "stored"}, "delivered_references": {"id", "helper_id", "file_id"},
		"delivered_files":                 {"id", "title", "host_row_id", "language_code", "embedding", "content_md5"},
		"delivered_notes_lang_embeddings": {"id", "host_row_id", "language_code", "embedding", "content_md5"},
	} {
		uid := map[string]string{"delivered_notes": "501", "delivered_notes_lang_embeddings": "502", "delivered_files": "503", "delivered_references": "504"}[table]
		setCachedJoinMetadata(table, joinMetadataCacheEntry{tableUID: uid})
		settings := []UserColumnSetting{}
		for _, column := range columns {
			settings = append(settings, UserColumnSetting{ColumnName: column})
		}
		for _, user := range []int{1, 2, 4} {
			setCachedUserColumnSettings(user, table, "table", &ucsCacheEntry{settings: settings, cachedAt: time.Now()})
		}
		t.Cleanup(func() {
			InvalidateSchemaCache(table)
			InvalidatePermissionsCache(table)
			InvalidateUserColumnSettingsCache(table, "table")
			InvalidateDatasetExistsCache(table)
		})
	}
	return owner
}

func deliveredListsRequest(t *testing.T, handler http.HandlerFunc, role string, params url.Values) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/api/read?"+params.Encode(), nil)
	session, err := e_sessions.Store.Get(request, e_sessions.SessionName)
	if err != nil {
		t.Fatal(err)
	}
	session.Values["user_id"], session.Values["user_role"] = map[string]int{"guest": 1, "admin": 2, "basic": 4}[role], role
	cookies := httptest.NewRecorder()
	if err := session.Save(request, cookies); err != nil {
		t.Fatal(err)
	}
	for _, cookie := range cookies.Result().Cookies() {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	handler(response, request)
	return response
}

func TestLanguageEmbeddingColumnsStayOnTheServerPostgres(t *testing.T) {
	owner := deliveredListsPostgres(t)
	ids := func(role, dataset string, params url.Values) string {
		t.Helper()
		params.Set("dataset", dataset)
		response := deliveredListsRequest(t, GetResults, role, params)
		if response.Code != http.StatusOK {
			t.Fatalf("%s %v: %d %s", dataset, params, response.Code, response.Body)
		}
		var result struct {
			Columns []string                          `json:"columns"`
			Data    []map[string]interface{}          `json:"data"`
			Types   map[string]map[string]interface{} `json:"types"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		rows := []string{}
		for _, row := range result.Data {
			rows = append(rows, fmt.Sprint(row["id"]))
		}
		for _, name := range []string{"embedding", "content_md5"} {
			_, typed := result.Types[name]
			_, sent := result.Data[0][name]
			wanted := dataset == "delivered_files"
			if typed != wanted || sent != wanted {
				t.Errorf("%s, %s: %s described=%t sent=%t, want %t", role, dataset, name, typed, sent, wanted)
			}
		}
		return strings.Join(rows, ",")
	}
	for _, role := range []string{"guest", "basic", "admin"} {
		for _, dataset := range []string{"delivered_notes_lang_embeddings", "delivered_files"} {
			own := dataset == "delivered_files"
			checksums := map[bool][2]string{true: {"cccc", "dddd"}, false: {"aaaa", "bbbb"}}[own]
			swap := func() {
				baselineExec(t, owner, fmt.Sprintf(`UPDATE %s SET content_md5=CASE content_md5 WHEN '%s' THEN '%s' ELSE '%[2]s' END`, dataset, checksums[0], checksums[1]))
			}
			plain := ids(role, dataset, url.Values{"sort_column": {"id"}, "sort_order": {"ASC"}})
			filtered := ids(role, dataset, url.Values{"sort_column": {"id"}, "sort_order": {"ASC"}, "content_md5": {checksums[1]}})
			descending := ids(role, dataset, url.Values{"sort_column": {"content_md5"}, "sort_order": {"DESC"}})
			swap()
			swapped := ids(role, dataset, url.Values{"sort_column": {"content_md5"}, "sort_order": {"DESC"}})
			swap()
			if plain != "1,2" || filtered != map[bool]string{true: "2", false: "1,2"}[own] || own != (descending != swapped) || own && descending != "2,1" {
				t.Errorf("%s, %s: plain=%s filtered=%s by checksum=%s, by swapped checksums=%s", role, dataset, plain, filtered, descending, swapped)
			}
		}
		options := deliveredListsRequest(t, GetFilterOptionsHandler, role, url.Values{"dataset": {"delivered_notes_lang_embeddings"}, "value_column": {"content_md5"}})
		if options.Code != http.StatusForbidden || strings.Contains(options.Body.String(), "aaaa") {
			t.Errorf("%s: filter options gave the checksum: %d %s", role, options.Code, options.Body)
		}
	}
	visible, err := getVisibleColumnNames(backend.DbGuest, "delivered_notes_lang_embeddings")
	if err != nil || strings.Join(visible, ",") != "id,host_row_id,language_code" {
		t.Errorf("plain column list: %v %v", visible, err)
	}
}

// A reference shows its target's display field, which must be a field that is delivered.
func TestAReferenceDoesNotShowALanguageEmbeddingsChecksumPostgres(t *testing.T) {
	owner := deliveredListsPostgres(t)
	keys := map[string]dtt_utils.ForeignKey{
		"helper_id": {ReferencedTable: "delivered_notes_lang_embeddings", ReferencedColumn: "id", NameColumn: "content_md5"},
		"file_id":   {ReferencedTable: "delivered_files", ReferencedColumn: "id", NameColumn: "content_md5"},
	}
	targets, err := fetchRecordTitleAliasTargets(owner, keys)
	if err != nil || len(targets) != 2 {
		t.Fatal("the fixture needs both display fields:", targets, err)
	}
	setCachedJoinMetadata("delivered_references", joinMetadataCacheEntry{tableUID: "504", foreignKeys: keys, titleTargets: targets})
	for _, role := range []string{"guest", "basic", "admin"} {
		answer := deliveredListsRequest(t, GetResults, role, url.Values{"dataset": {"delivered_references"}})
		body := answer.Body.String()
		if answer.Code != http.StatusOK || !strings.Contains(body, "cccc") || !strings.Contains(body, "dddd") {
			t.Fatalf("%s: an ordinary dataset's display field is missing: %d %s", role, answer.Code, body)
		}
		if strings.Contains(body, "aaaa") || strings.Contains(body, "bbbb") {
			t.Errorf("%s: the listing shows the checksum: %s", role, body)
		}
	}
}

// A field's picture role is another way to send its value.
func TestALanguageEmbeddingsChecksumIsNoPicturePostgres(t *testing.T) {
	owner := deliveredListsPostgres(t)
	baselineExec(t, owner, `UPDATE system_column_details SET card_element='image', show_value_on_card=true WHERE column_name='content_md5'`)
	for dataset, want := range map[string]bool{"delivered_notes_lang_embeddings": false, "delivered_files": true} {
		support, err := fetchCardSupportColumnsFromMetadata(dataset, nil, owner)
		if err != nil || slices.Contains(support, "content_md5") != want {
			t.Errorf("%s: card support %v %v", dataset, support, err)
		}
		fields, err := dtt_card_picture.ReadOwnPictureFields(owner, dataset)
		if err != nil || slices.Contains(fields.Columns(), "content_md5") != want {
			t.Errorf("%s: picture fields %v %v", dataset, fields, err)
		}
	}
}

// A column without metadata is treated like its registered neighbours.
func TestUnregisteredLanguageEmbeddingColumnsStayOnTheServerPostgres(t *testing.T) {
	owner := deliveredListsPostgres(t)
	baselineExec(t, owner, `DELETE FROM system_column_details WHERE table_uid IN (502,503) AND column_name IN ('embedding','content_md5')`)
	visible, err := getVisibleColumnNames(backend.DbGuest, "delivered_notes_lang_embeddings")
	if err != nil || strings.Join(visible, ",") != "id,host_row_id,language_code" {
		t.Errorf("language embeddings: %v %v", visible, err)
	}
	if visible, err = getVisibleColumnNames(backend.DbGuest, "delivered_files"); err != nil || strings.Join(visible, ",") != "id,title,host_row_id,language_code,embedding,content_md5" {
		t.Errorf("an ordinary dataset: %v %v", visible, err)
	}
	types, err := getColumnDataTypesWithFK("delivered_notes_lang_embeddings", backend.DbGuest)
	if err != nil || types["content_md5"] != nil || types["embedding"] != nil || types["language_code"] == nil {
		t.Errorf("column descriptions: %v %v", types, err)
	}
}

func TestTheAIPlannerIsToldOnlyDeliveredColumnsPostgres(t *testing.T) {
	deliveredListsPostgres(t)
	names := func(dataset string) (described, filterable string) {
		t.Helper()
		columns, err := readFilterbarAIDeliveredColumns(dataset)
		if err != nil {
			t.Fatal(err)
		}
		list := extractFilterbarAIColumnNames(columns)
		sort.Strings(list)
		filterableNames, err := readFilterbarAIFilterableColumnNames(dataset)
		if err != nil {
			t.Fatal(err)
		}
		sort.Strings(filterableNames)
		return strings.Join(list, ","), strings.Join(filterableNames, ",")
	}
	workspace, err := readFilterbarAIWorkspaceCapabilities(t.Context(), "delivered_notes")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]string{}
	for _, dataset := range workspace {
		sort.Strings(dataset.Columns)
		listed[dataset.Dataset] = strings.Join(dataset.Columns, ",")
	}
	for dataset, want := range map[string]string{
		"delivered_notes": "id,title", "delivered_notes_lang_embeddings": "host_row_id,id,language_code", "delivered_files": "content_md5,embedding,host_row_id,id,language_code,title",
	} {
		described, filterable := names(dataset)
		if described != want || filterable != want || listed[dataset] != want {
			t.Errorf("%s: described %s, filterable %s, workspace %s, want %s", dataset, described, filterable, listed[dataset], want)
		}
	}
}
