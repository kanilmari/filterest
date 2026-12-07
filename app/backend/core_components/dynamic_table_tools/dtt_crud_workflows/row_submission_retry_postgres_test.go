// row_submission_retry_postgres_test.go
// Proves that resending one new-row save creates one row and one picture (#194).
// Drives the real add-row handler, lazy transaction and storage writer on a disposable cluster.
// Covers lost replies over real HTTP and across a replaced application process, changed content,
// parallel resends, aborted first attempts and a second connection pool.
// Today's duplicate without an attempt id is reproduced in row_submission_duplicate_baseline_postgres_test.go.
package dtt_crud_workflows_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/row_submission_receipts"
	"easelect/backend/core_components/runtime_grants"
)

func TestRowSubmissionRetryPostgres(t *testing.T) {
	if row_submission_receipts.FormField != retryAttemptField {
		t.Fatalf("the fixture sends %q, the handler reads %q", retryAttemptField, row_submission_receipts.FormField)
	}
	f := newRetryFixture(t)
	db, connect := f.db, f.connect
	send, rows, pictures, storedFiles, createEvents := f.send, f.rows, f.pictures, f.storedFiles, f.createEvents
	firstPicture, secondPicture := retryPNG(t, 200), retryPNG(t, 90)
	expectCreated := func(t *testing.T, result retryResult, replayed bool) {
		t.Helper()
		if result.Code != http.StatusCreated || result.RowID <= 0 || result.Replayed != replayed {
			t.Fatalf("want 201 with a row id, replayed=%v: %d %s", replayed, result.Code, result.Body)
		}
	}
	expectRefused := func(t *testing.T, result retryResult, langKey string) {
		t.Helper()
		if result.Code != http.StatusConflict || result.ErrorLangKey != langKey {
			t.Fatalf("want 409 %s: %d %s", langKey, result.Code, result.Body)
		}
	}

	const lostReply = "6f0c1e52-6d0b-4d55-9a3e-2f3c5b8a7d11"
	var firstRow int64
	t.Run("a_resend_after_a_lost_reply_returns_the_first_result", func(t *testing.T) {
		first := send(retrySubmission{user: 42101, attempt: lostReply, title: "lost reply", picture: firstPicture})
		expectCreated(t, first, false)
		firstRow = first.RowID
		filesAfterFirst := storedFiles()
		if created := createEvents(); created != 1 {
			t.Fatalf("first save published %d create events", created)
		}
		resend := send(retrySubmission{user: 42101, attempt: lostReply, title: "lost reply", picture: firstPicture})
		expectCreated(t, resend, true)
		if resend.RowID != firstRow {
			t.Fatalf("resend answered row %d, first save created %d", resend.RowID, firstRow)
		}
		if rows("lost reply") != 1 || pictures("lost reply") != 1 || storedFiles() != filesAfterFirst {
			t.Fatalf("resend wrote again: rows=%d pictures=%d files %d→%d",
				rows("lost reply"), pictures("lost reply"), filesAfterFirst, storedFiles())
		}
		if created := createEvents(); created != 0 {
			t.Fatalf("resend published %d create events", created)
		}
	})

	t.Run("a_resend_through_a_new_connection_pool_returns_the_first_result", func(t *testing.T) {
		// A replaced application process has none of the first one's memory or connections.
		backend.Db = connect("test_owner")
		t.Cleanup(func() { backend.Db = db })
		resend := send(retrySubmission{user: 42101, attempt: lostReply, title: "lost reply", picture: firstPicture})
		expectCreated(t, resend, true)
		if resend.RowID != firstRow || rows("lost reply") != 1 || pictures("lost reply") != 1 {
			t.Fatalf("second pool: row %d (want %d), rows=%d pictures=%d", resend.RowID, firstRow, rows("lost reply"), pictures("lost reply"))
		}
	})

	t.Run("changed_content_under_the_same_attempt_id_is_refused", func(t *testing.T) {
		filesBefore := storedFiles()
		expectRefused(t, send(retrySubmission{user: 42101, attempt: lostReply, title: "changed title", picture: firstPicture}),
			"row_submission_attempt_conflict")
		expectRefused(t, send(retrySubmission{user: 42101, attempt: lostReply, title: "lost reply", picture: secondPicture}),
			"row_submission_attempt_conflict")
		if rows("changed title") != 0 || rows("lost reply") != 1 || pictures("lost reply") != 1 || storedFiles() != filesBefore {
			t.Fatal("a refused resend wrote rows, pictures or files")
		}
		createEvents()
	})

	t.Run("a_new_attempt_id_with_the_same_content_is_a_new_save", func(t *testing.T) {
		second := send(retrySubmission{user: 42101, attempt: "0b9f6a40-8d7e-4c2b-a1f3-5e6d7c8b9a01", title: "lost reply", picture: firstPicture})
		expectCreated(t, second, false)
		if second.RowID == firstRow || rows("lost reply") != 2 {
			t.Fatalf("intentional second save: row %d, rows=%d", second.RowID, rows("lost reply"))
		}
		createEvents()
	})

	t.Run("another_user_never_receives_the_first_users_result", func(t *testing.T) {
		other := send(retrySubmission{user: 42102, attempt: lostReply, title: "lost reply", picture: firstPicture})
		expectCreated(t, other, false)
		if other.RowID == firstRow || rows("lost reply") != 3 {
			t.Fatalf("other user: row %d, rows=%d", other.RowID, rows("lost reply"))
		}
		createEvents()
	})

	t.Run("a_refused_first_attempt_leaves_the_attempt_id_usable", func(t *testing.T) {
		const fixed = "3c2b1a09-8f7e-4d6c-b5a4-938271605f4e"
		refused := send(retrySubmission{user: 42101, attempt: fixed, title: "fixed later", picture: firstPicture, skipDescription: true})
		if refused.Code < 400 || rows("fixed later") != 0 {
			t.Fatalf("incomplete save was accepted: %d %s", refused.Code, refused.Body)
		}
		// The person adds the missing field and saves again from the same form.
		expectCreated(t, send(retrySubmission{user: 42101, attempt: fixed, title: "fixed later", picture: firstPicture}), false)
		if rows("fixed later") != 1 || pictures("fixed later") != 1 {
			t.Fatalf("fixed save rows=%d pictures=%d", rows("fixed later"), pictures("fixed later"))
		}
		createEvents()
	})

	t.Run("parallel_resends_create_one_row", func(t *testing.T) {
		const parallel = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d"
		results := make([]retryResult, 2)
		var wait sync.WaitGroup
		for i := range results {
			wait.Add(1)
			go func() {
				defer wait.Done()
				results[i] = send(retrySubmission{user: 42101, attempt: parallel, title: "parallel", picture: firstPicture})
			}()
		}
		wait.Wait()
		for _, result := range results {
			if result.Code != http.StatusCreated {
				t.Fatalf("parallel resend: %d %s", result.Code, result.Body)
			}
		}
		if results[0].RowID != results[1].RowID || results[0].Replayed == results[1].Replayed {
			t.Fatalf("parallel results differ: %+v", results)
		}
		if rows("parallel") != 1 || pictures("parallel") != 1 {
			t.Fatalf("parallel rows=%d pictures=%d", rows("parallel"), pictures("parallel"))
		}
		if created := createEvents(); created != 1 {
			t.Fatalf("parallel resends published %d create events", created)
		}
	})

	t.Run("a_resend_waits_for_the_first_attempt_and_continues_after_it_aborts", func(t *testing.T) {
		const held = "5d4c3b2a-1f0e-4d9c-8b7a-6f5e4d3c2b1a"
		holder, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer holder.Rollback()
		// The first attempt is still running: its reservation is not committed.
		if _, err := holder.Exec(`INSERT INTO system_row_submission_receipts
			(user_id, action, attempt_id, table_uid, content_digest)
			VALUES (42101, 'add_row', $1, 10, 'v1:' || repeat('0', 64))`, held); err != nil {
			t.Fatal(err)
		}
		restore := row_submission_receipts.SetWaitLimitForTest(300 * time.Millisecond)
		expectRefused(t, send(retrySubmission{user: 42101, attempt: held, title: "held", picture: firstPicture}),
			"row_submission_attempt_in_progress")
		restore()
		if rows("held") != 0 {
			t.Fatal("a resend that gave up waiting wrote a row")
		}
		restore = row_submission_receipts.SetWaitLimitForTest(20 * time.Second)
		defer restore()
		done := make(chan retryResult, 1)
		go func() {
			done <- send(retrySubmission{user: 42101, attempt: held, title: "held", picture: firstPicture})
		}()
		time.Sleep(300 * time.Millisecond)
		select {
		case result := <-done:
			t.Fatalf("resend did not wait for the first attempt: %d %s", result.Code, result.Body)
		default:
		}
		if err := holder.Rollback(); err != nil {
			t.Fatal(err)
		}
		expectCreated(t, <-done, false)
		if rows("held") != 1 || pictures("held") != 1 {
			t.Fatalf("after the abort rows=%d pictures=%d", rows("held"), pictures("held"))
		}
		createEvents()
	})

	t.Run("an_ordinary_users_pool_sees_and_writes_only_its_own_receipts", func(t *testing.T) {
		ctx := context.Background()
		// Apply the runtime grant policy to the receipt table alone: the shipped
		// bootstrap keeps unrelated blockers that a whole-catalogue pass refuses.
		roles := runtime_grants.ConfiguredRoles(os.Getenv)
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		before, err := runtime_grants.LoadMutationSnapshot(ctx, tx, roles)
		if err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		var receiptsOID int64
		if err := tx.QueryRow(`SELECT 'public.system_row_submission_receipts'::regclass::oid`).Scan(&receiptsOID); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		if _, err := runtime_grants.ReconcileRuntimeGrantsScoped(ctx, tx, roles, &before, []int64{receiptsOID}); err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		var privileges string
		if err := db.QueryRow(`SELECT concat_ws(',',
			CASE WHEN has_table_privilege($1, 'public.system_row_submission_receipts', 'SELECT') THEN 'basic:select' END,
			CASE WHEN has_table_privilege($1, 'public.system_row_submission_receipts', 'INSERT') THEN 'basic:insert' END,
			CASE WHEN has_table_privilege($1, 'public.system_row_submission_receipts', 'UPDATE') THEN 'basic:update' END,
			CASE WHEN has_table_privilege($1, 'public.system_row_submission_receipts', 'DELETE') THEN 'basic:delete' END,
			CASE WHEN has_table_privilege($2, 'public.system_row_submission_receipts', 'INSERT') THEN 'guest:insert' END)`,
			os.Getenv("DB_BASIC_USER"), os.Getenv("DB_GUEST_USER")).Scan(&privileges); err != nil {
			t.Fatal(err)
		}
		if privileges != "basic:select,basic:insert,basic:update" {
			t.Fatalf("receipt table privileges: %s", privileges)
		}
		var own int
		if err := db.QueryRow(`SELECT count(*) FROM system_row_submission_receipts WHERE user_id=42102`).Scan(&own); err != nil || own != 1 {
			t.Fatalf("fixture receipts of the second user=%d: %v", own, err)
		}
		basic := connect(os.Getenv("DB_BASIC_USER"))
		btx, err := basic.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer btx.Rollback()
		if _, err := btx.Exec(`SELECT set_config('app.user_id', '42102', true)`); err != nil {
			t.Fatal(err)
		}
		var visible int
		if err := btx.QueryRow(`SELECT count(*) FROM system_row_submission_receipts`).Scan(&visible); err != nil || visible != own {
			t.Fatalf("basic pool sees %d receipts, the user owns %d: %v", visible, own, err)
		}
		const ownAttempt = "7e6d5c4b-3a29-4180-9f8e-7d6c5b4a3928"
		reservation, err := row_submission_receipts.Reserve(ctx, btx, row_submission_receipts.Key{
			UserID: 42102, Action: row_submission_receipts.ActionAddRow, AttemptID: ownAttempt,
		}, 10, "v1:"+fmt.Sprintf("%064d", 7))
		if err != nil || reservation.Outcome != row_submission_receipts.Reserved {
			t.Fatalf("basic pool reservation: %+v %v", reservation, err)
		}
		if err := reservation.Complete(ctx, btx, firstRow); err != nil {
			t.Fatalf("basic pool completion: %v", err)
		}
		if _, err := btx.Exec(`SAVEPOINT foreign_write`); err != nil {
			t.Fatal(err)
		}
		if _, err := btx.Exec(`INSERT INTO system_row_submission_receipts
			(user_id, action, attempt_id, table_uid, content_digest)
			VALUES (42101, 'add_row', gen_random_uuid(), 10, 'v1:' || repeat('0', 64))`); err == nil {
			t.Fatal("basic pool wrote a receipt for another user")
		}
		if _, err := btx.Exec(`ROLLBACK TO SAVEPOINT foreign_write`); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("a_resend_to_a_replaced_application_process_returns_the_first_result", func(t *testing.T) {
		const attempt = "2b3c4d5e-6f70-4812-9a3b-4c5d6e7f8091"
		filesBefore := storedFiles()
		save := retrySubmission{user: 42101, attempt: attempt, title: "replaced process", picture: firstPicture}
		// The first application process commits the save and exits before it answers.
		first := f.startProcess(true)
		if _, err := f.post(&http.Client{}, first.URL, save); err == nil {
			t.Fatal("the first process answered")
		}
		if committed := <-first.committed; committed != http.StatusCreated {
			t.Fatalf("first process answered %d before it exited", committed)
		}
		<-first.exited
		filesAfterFirst := storedFiles()
		var savedRow int64
		if err := db.QueryRow(`SELECT id FROM tiketit WHERE `+f.titleFilter, "replaced process").Scan(&savedRow); err != nil {
			t.Fatal(err)
		}
		// Its replacement has none of its memory or connections; the receipt is in the database.
		second := f.startProcess(false)
		resend, err := f.post(&http.Client{}, second.URL, save)
		if err != nil {
			t.Fatal(err)
		}
		expectCreated(t, resend, true)
		if resend.RowID != savedRow || rows("replaced process") != 1 || pictures("replaced process") != 1 ||
			storedFiles() != filesAfterFirst || filesAfterFirst == filesBefore {
			t.Fatalf("replacement process: row %d (saved %d), rows=%d pictures=%d files %d→%d→%d", resend.RowID, savedRow,
				rows("replaced process"), pictures("replaced process"), filesBefore, filesAfterFirst, storedFiles())
		}
	})

	t.Run("a_reply_lost_after_the_commit_over_real_http_replays_on_new_and_reused_connections", func(t *testing.T) {
		const attempt = "9e8d7c6b-5a49-4382-a716-1f2e3d4c5b6a"
		server := f.server(func(n int32) bool { return n == 1 })
		client := &http.Client{Transport: &http.Transport{}}
		f.open(client, server.URL)
		filesBefore := storedFiles()
		save := retrySubmission{user: 42101, attempt: attempt, title: "real http", picture: firstPicture}
		lost, err := f.post(client, server.URL, save)
		if err == nil || !lost.ReusedConnection {
			t.Fatalf("want a lost answer on a kept-alive connection: err=%v reused=%v", err, lost.ReusedConnection)
		}
		if committed := <-server.Withheld; committed != http.StatusCreated {
			t.Fatalf("first save answered %d before its reply was lost", committed)
		}
		filesAfterFirst := storedFiles()
		if created := createEvents(); created != 1 {
			t.Fatalf("first save published %d create events", created)
		}
		// The kept-alive connection is gone, so the resend opens a new one; the
		// next resend reuses that connection.
		resend, err := f.post(client, server.URL, save)
		if err != nil || resend.ReusedConnection {
			t.Fatalf("want a resend on a new connection: err=%v reused=%v", err, resend.ReusedConnection)
		}
		expectCreated(t, resend, true)
		again, err := f.post(client, server.URL, save)
		if err != nil || !again.ReusedConnection {
			t.Fatalf("want a resend on a reused connection: err=%v reused=%v", err, again.ReusedConnection)
		}
		expectCreated(t, again, true)
		if again.RowID != resend.RowID || server.Posts.Load() != 3 {
			t.Fatalf("rows %d and %d after %d saves", resend.RowID, again.RowID, server.Posts.Load())
		}
		if rows("real http") != 1 || pictures("real http") != 1 || storedFiles() != filesAfterFirst || filesAfterFirst == filesBefore {
			t.Fatalf("real HTTP resends wrote again: rows=%d pictures=%d files %d→%d→%d",
				rows("real http"), pictures("real http"), filesBefore, filesAfterFirst, storedFiles())
		}
		if created := createEvents(); created != 0 {
			t.Fatalf("resends published %d create events", created)
		}
	})
}
