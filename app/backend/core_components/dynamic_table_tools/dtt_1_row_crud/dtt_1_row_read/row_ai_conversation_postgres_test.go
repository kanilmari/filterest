// row_ai_conversation_postgres_test.go
// Proves request authorization, private storage and deletion using the shipped migrations.
package dtt_1_row_read

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"github.com/google/uuid"
)

func TestRowAIConversationLifecyclePostgres(t *testing.T) {
	owner, reader := ownerResolverPostgres(t)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE TABLE system_functions(id integer PRIMARY KEY,url_route_endpoint text,disabled boolean,specific_table_related boolean);
CREATE TABLE system_group_table_func_rights(user_group_id bigint,function_id integer,target_table_uid bigint);
CREATE TABLE system_comments(id integer PRIMARY KEY,table_uid integer,row_id integer,table_name text);
CREATE TABLE system_data_repair_records(migration text,action text,detail jsonb);
CREATE TABLE ai_chat_conversations(table_uid bigint, dataset text, user_id integer, messages jsonb);
INSERT INTO ai_chat_conversations VALUES (10,'owned_notes',4,'["dataset history"]');
INSERT INTO system_functions VALUES(1,'/api/get-results',false,true),(2,'/api/app/ai-chat/query',false,true);
INSERT INTO system_group_table_func_rights VALUES(2,1,10),(2,1,12),(2,2,10),(3,1,10);
INSERT INTO system_user_group_memberships VALUES(4,2),(12,2),(40,3);
INSERT INTO plain_notes VALUES (1,'other row',NULL,true);
GRANT SELECT ON system_functions,system_group_table_func_rights TO wl58_reader;`)
	for _, name := range []string{"20261211012400_delete_comments_with_parent_rows.sql", "20261211012500_add_row_ai_conversations.sql"} {
		raw, err := os.ReadFile("../../../../../server_tools/migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		exec(string(raw))
	}
	oldDB, oldBasic, oldAnswer := backend.Db, backend.DbBasic, rowAIAnswerer
	backend.Db, backend.DbBasic = owner, reader
	t.Cleanup(func() { backend.Db, backend.DbBasic, rowAIAnswerer = oldDB, oldBasic, oldAnswer })
	calls := 0
	rowAIAnswerer = func(_ context.Context, payload filterbarAIQueryRequest, _ filterbarAIPlannerResponse, result filterbarAIResultContext) (filterbarAIAnswerResponse, error) {
		calls++
		if payload.Dataset != "" || result.Dataset != "" || len(result.Rows) != 0 ||
			strings.Contains(payload.Query, "secret") {
			t.Fatal("unexpected provider context")
		}
		return filterbarAIAnswerResponse{Answer: "synthetic reply"}, nil
	}
	invoke := func(user, status int, req rowAIRequest) (out rowAIConversation) {
		t.Helper()
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		RowAIConversationHandler(response, commentTestRequest(t, http.MethodPost, "/api/app/ai-chat/row-conversation", string(raw), user, "basic"))
		if response.Code != status || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("status %d not %d: %s", response.Code, status, response.Body)
		}
		if status == 200 {
			if err := json.Unmarshal(response.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	open := func(dataset, id string, who, status int) rowAIConversation {
		t.Helper()
		return invoke(who, status, rowAIRequest{Action: "open", Dataset: dataset, RowID: id, OwnerID: who})
	}
	ask := func(dataset, id string, who, status int, c rowAIConversation) rowAIConversation {
		t.Helper()
		return invoke(who, status, rowAIRequest{Action: "ask", Dataset: dataset, RowID: id, OwnerID: who, Token: c.Token, Revision: c.Revision, Question: "test question"})
	}

	open("owned_notes", "1", 1, 401)
	open("owned_notes", "1", 40, 403)
	open("owned_notes", "3", 4, 404)
	open("owned_notes", "999", 4, 404)
	invoke(4, 409, rowAIRequest{Action: "open", Dataset: "owned_notes", RowID: "1", OwnerID: 12})
	if calls != 0 {
		t.Fatal("an unauthenticated or denied request asked AI")
	}
	a := open("owned_notes", "1", 4, 200)
	bob := open("owned_notes", "1", 12, 200)
	open("plain_notes", "1", 4, 403) // a row grant does not give AI access to other datasets.
	exec(`INSERT INTO system_group_table_func_rights VALUES(2,2,12)`)
	other := ask("plain_notes", "1", 4, 200, open("plain_notes", "1", 4, 200))
	otherRow := ask("owned_notes", "2", 4, 200, open("owned_notes", "2", 4, 200))
	if a.Token != bob.Token || len(a.Messages) != 0 || a.Revision != uuid.Nil ||
		a.Token == other.Token || a.Token == otherRow.Token {
		t.Fatal("wrong row or viewer isolation before first turn")
	}
	saved := ask("owned_notes", "1", 4, 200, a)
	ask("owned_notes", "1", 4, 409, a)
	if len(saved.Messages) != 2 || saved.Revision == uuid.Nil ||
		len(open("owned_notes", "1", 12, 200).Messages) != 0 || calls != 3 {
		t.Fatal("wrong transcript, ownership, or duplicate provider call")
	}
	_ = ask("owned_notes", "1", 12, 200, bob)

	exec(`INSERT INTO public.system_comments VALUES(1,10,1,'owned_notes');`)
	tx, err := owner.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM owned_notes WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	var n int
	count := func(query string, want int) {
		t.Helper()
		if err := owner.QueryRow(query).Scan(&n); err != nil || n != want {
			t.Fatalf("%s = %d, want %d: %v", query, n, want, err)
		}
	}
	// A real DELETE in a rolled-back transaction leaves both the chat and comments.
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	count(`SELECT count(*) FROM system_row_ai_conversations`, 4)
	count(`SELECT count(*) FROM system_comments`, 1)

	// Delete while the model is working: no storage transaction may keep the row
	// locked, and even a late successful answer must not bind to a reused number.
	rowAIAnswerer = func(ctx context.Context, _ filterbarAIQueryRequest, _ filterbarAIPlannerResponse, _ filterbarAIResultContext) (filterbarAIAnswerResponse, error) {
		calls++
		deadline, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if _, err := owner.ExecContext(deadline, `DELETE FROM owned_notes WHERE id=1;
INSERT INTO owned_notes(id,title,created_by,published) VALUES(1,'Replacement',4,true)`); err != nil {
			t.Fatal(err)
		}
		return filterbarAIAnswerResponse{Answer: "late synthetic reply"}, nil
	}
	ask("owned_notes", "1", 4, 409, saved)
	ask("owned_notes", "1", 4, 409, saved)
	replaced := open("owned_notes", "1", 4, 200)
	if replaced.Token == a.Token || len(replaced.Messages) != 0 || calls != 5 {
		t.Fatal("late answer or previous chat survived number reuse")
	}
	count(`SELECT count(*) FROM system_comments`, 0)
	count(`SELECT count(*) FROM system_row_ai_conversations`, 2)
	count(`SELECT count(*) FROM ai_chat_conversations`, 1)
	if open("plain_notes", "1", 4, 200).Revision != other.Revision {
		t.Fatal("other dataset chat was changed")
	}
	exec(`UPDATE owned_notes SET id=11 WHERE id=2`)
	count(`SELECT count(*) FROM system_row_ai_conversations`, 1)
	// A site can also mark the existing AI route as tableless.
	exec(`UPDATE system_functions SET specific_table_related=false WHERE id=2;
          DELETE FROM system_group_table_func_rights WHERE function_id=2;
          INSERT INTO system_group_table_func_rights VALUES(2,2,NULL)`)
	if open("owned_notes", "11", 4, 200).Token == otherRow.Token {
		t.Fatal("rekeyed row kept old anchor")
	}
	for _, table := range []string{"system_row_ai_chat_anchors", "system_row_ai_conversations"} {
		var granted bool
		if err := reader.QueryRow(`SELECT has_table_privilege(current_user,$1,'SELECT,INSERT,UPDATE,DELETE')`, table).Scan(&granted); err != nil || granted {
			t.Fatalf("private storage exposed via %s: %v", table, err)
		}
	}
}
