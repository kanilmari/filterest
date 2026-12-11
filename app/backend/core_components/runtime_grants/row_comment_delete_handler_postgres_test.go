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
 (%d,2,'k124_handler_notes','remove'),(%d,1,'k124_handler_notes','keep row'),(%d,2,'k124_handler_sibling','keep dataset')`, uid, uid, siblingUID))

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
	f.privilege("public.system_comments", "", "DELETE", false)
}
