// row_comment_delete_handler_postgres_test.go
// Proves exact row and comment deletion through the real request and commit hooks.
package runtime_grants_test

import (
	"fmt"
	"net/http"
	"testing"

	deletes "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_delete"
	. "easelect/backend/core_components/runtime_grants"
)

func TestRowCommentDeleteHandlerWithLifecyclePostgres(t *testing.T) {
	f := newMutationHooksFixture(t)
	const dataset, sibling = "k124_handler_notes", "k124_handler_sibling"
	uid, siblingUID := f.create(dataset, ""), f.create(sibling, "")
	FixtureExec(t, f.owner, fmt.Sprintf(`INSERT INTO public.k124_handler_notes (id,title) VALUES (1,'keep'),(2,'delete');
 INSERT INTO public.k124_handler_sibling (id,title) VALUES (2,'keep');
 INSERT INTO public.system_comments(table_uid,row_id,table_name,comment_text) VALUES
 (%d,2,'k124_handler_notes','remove'),(%d,1,'k124_handler_notes','keep row'),(%d,2,'k124_handler_sibling','keep dataset');
 INSERT INTO public.system_row_ai_chat_anchors(table_uid,row_id) VALUES (%d,2),(%d,1),(%d,2);
 INSERT INTO public.system_row_ai_conversations(row_token,user_id,messages)
 SELECT row_token,2,jsonb_build_array(jsonb_build_object('role','user','content',table_uid::text||':'||row_id::text))
 FROM public.system_row_ai_chat_anchors WHERE table_uid IN (%d,%d);
 INSERT INTO public.ai_chat_conversations(table_uid,dataset,user_id,preview,messages)
 VALUES (%d,'k124_handler_notes',2,'dataset-level history','[]');`, uid, uid, siblingUID,
		uid, uid, siblingUID, uid, siblingUID, uid))

	handler := func(w http.ResponseWriter, r *http.Request) { deletes.DeleteRowsHandler(w, r, dataset) }
	f.request(handler, `{"ids":[2]}`, http.StatusOK)
	var comments string
	if err := f.owner.QueryRow(`SELECT string_agg(comment_text,',' ORDER BY comment_text) FROM public.system_comments
 WHERE table_uid IN ($1,$2)`, uid, siblingUID).Scan(&comments); err != nil || comments != "keep dataset,keep row" {
		t.Fatalf("comment cleanup after the real request = %q: %v", comments, err)
	}
	var rows int
	if err := f.owner.QueryRow(`SELECT count(*) FROM public.k124_handler_notes`).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("expected the request to commit exactly one deletion, left %d: %v", rows, err)
	}
	var chats int
	if err := f.owner.QueryRow(`SELECT count(*) FROM public.system_row_ai_conversations`).Scan(&chats); err != nil || chats != 2 {
		t.Fatalf("real row deletion did not preserve the two unrelated row chats: count=%d %v", chats, err)
	}
	if err := f.owner.QueryRow(`SELECT count(*) FROM public.system_row_ai_chat_anchors WHERE (table_uid,row_id)=($1,2)`, uid).Scan(&chats); err != nil || chats != 0 {
		t.Fatalf("real row deletion left a conversation anchor: count=%d %v", chats, err)
	}
	if err := f.owner.QueryRow(`SELECT count(*) FROM public.ai_chat_conversations WHERE table_uid=$1 AND dataset='k124_handler_notes'`, uid).Scan(&chats); err != nil || chats != 1 {
		t.Fatalf("real row deletion changed dataset chat: count=%d %v", chats, err)
	}
	f.privilege("public.system_comments", "", "DELETE", false)
	f.privilege("public.system_row_ai_conversations", "", "SELECT", false)
	f.privilege("public.system_row_ai_conversations", "", "DELETE", false)
}
