// row_submission_retry_postgres_test.go
// Proves that resending one new-row save creates one row and one picture (#194).
// Drives the real add-row handler, lazy transaction and storage writer on a disposable cluster.
// Covers lost replies, changed content, parallel resends, aborted first attempts and a second pool.
package dtt_crud_workflows_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	create "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_create"
	workflows "easelect/backend/core_components/dynamic_table_tools/dtt_crud_workflows"
	"easelect/backend/core_components/event_bus"
	"easelect/backend/core_components/middlewares"
	"easelect/backend/core_components/row_submission_receipts"
	"easelect/backend/core_components/runtime_grants"
	"easelect/backend/core_components/runtimepaths"
	e_sessions "easelect/backend/core_components/sessions"
	"github.com/gorilla/sessions"
)

// retrySubmission is one save as the add-row form sends it: the fields, one
// picture for the dataset's image relation and the browser's attempt id.
type retrySubmission struct {
	user    int
	attempt string
	title   string
	picture []byte
	// skipDescription leaves out a required field so the save is refused.
	skipDescription bool
}

type retryResult struct {
	Code         int
	RowID        int64  `json:"row_id"`
	Replayed     bool   `json:"replayed"`
	ErrorLangKey string `json:"error_lang_key"`
	Body         string
}

func TestRowSubmissionRetryPostgres(t *testing.T) {
	db, connect := workflows.RegistrationDisposableDBForTest(t)
	workflows.LoadPublicBootstrapForTest(t, db)
	oldDB, oldBasic, oldGuest := backend.Db, backend.DbBasic, backend.DbGuest
	backend.Db, backend.DbBasic, backend.DbGuest = db, db, db
	t.Cleanup(func() { backend.Db, backend.DbBasic, backend.DbGuest = oldDB, oldBasic, oldGuest })
	oldStore, oldName := e_sessions.Store, e_sessions.SessionName
	e_sessions.Store = sessions.NewCookieStore([]byte("submission-retry-test-32-byte-k!"))
	e_sessions.SessionName = "retry_test"
	t.Cleanup(func() { e_sessions.Store, e_sessions.SessionName = oldStore, oldName })
	root := t.TempDir()
	paths, err := runtimepaths.Resolve(root, root, false)
	if err != nil {
		t.Fatal(err)
	}
	oldPaths := runtimepaths.Current()
	if err := runtimepaths.Configure(paths); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtimepaths.Configure(oldPaths) })
	mustExec := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Two administrators: the picture's asset row needs the add-row right on its own table.
	mustExec(`INSERT INTO system_users(id,username,full_name,enabled,admin_access_allowed) VALUES
		(42101,'retry_one','Retry One',true,true),(42102,'retry_two','Retry Two',true,true)`)
	mustExec(`INSERT INTO system_user_group_memberships(user_id,group_id) VALUES (42101,1),(42102,1)`)
	// Application start registers the route; the bootstrap alone does not.
	mustExec(`INSERT INTO system_functions(id,name,disabled,"package",specific_table_related,creation_spec,
		rate_limit_amount,rate_limit_minutes,url_route_endpoint,ui_only)
		SELECT 4990,'dtt_1_row_create.AddRowMultipartHandlerWrapper',false,'dtt_1_row_create',true,'retry test',
		       200,20,'/api/add-row-multipart',false
		WHERE NOT EXISTS (SELECT 1 FROM system_functions WHERE url_route_endpoint='/api/add-row-multipart')`)
	mustExec(`INSERT INTO system_group_table_func_rights(user_group_id,function_id,target_table_uid)
		SELECT 1, f.id, uid FROM system_functions f, (VALUES (10),(303)) AS t(uid)
		WHERE f.url_route_endpoint='/api/add-row-multipart'
		  AND NOT EXISTS (SELECT 1 FROM system_group_table_func_rights r
		                  WHERE r.user_group_id=1 AND r.function_id=f.id AND r.target_table_uid=t.uid)`)
	// The example ticket dataset (tiketit, table_uid 10) ships with an image
	// relation from tiketit_assets, as a site's own datasets get one.
	var relationID int64
	if err := db.QueryRow(`SELECT id FROM system_foreign_key_relations_1_m
		WHERE source_table_uid=303 AND target_table_uid=10`).Scan(&relationID); err != nil {
		t.Fatal(err)
	}
	firstPicture, secondPicture := retryPNG(t, 200), retryPNG(t, 90)
	// Multilingual fields take a value in every active language, as the form sends them.
	var languages []string
	languageRows, err := db.Query(`SELECT language_code FROM system_languages
		WHERE is_enabled AND public_selector_ready AND coverage_status='complete' AND review_status='approved'
		ORDER BY is_default DESC, sort_order, language_code`)
	if err != nil {
		t.Fatal(err)
	}
	for languageRows.Next() {
		var code string
		if err := languageRows.Scan(&code); err != nil {
			t.Fatal(err)
		}
		languages = append(languages, code)
	}
	languageRows.Close()
	multilingual := map[string]bool{}
	columnRows, err := db.Query(`SELECT column_name FROM system_column_details WHERE table_uid=10 AND is_multilingual`)
	if err != nil {
		t.Fatal(err)
	}
	for columnRows.Next() {
		var column string
		if err := columnRows.Scan(&column); err != nil {
			t.Fatal(err)
		}
		multilingual[column] = true
	}
	columnRows.Close()
	if len(languages) == 0 {
		t.Fatal("fixture has no active language")
	}
	titleFilter := "otsikko = $1"
	if multilingual["otsikko"] {
		titleFilter = "otsikko::jsonb ->> '" + languages[0] + "' = $1"
	}

	events, unsubscribe := event_bus.Bus.Subscribe("tiketit")
	t.Cleanup(unsubscribe)
	createEvents := func() int {
		count := 0
		deadline := time.After(200 * time.Millisecond)
		for {
			select {
			case event := <-events:
				if event.Action == "create" {
					count++
				}
			case <-deadline:
				return count
			}
		}
	}

	send := func(s retrySubmission) retryResult {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		fields := map[string]interface{}{
			"otsikko": s.title, "vastuutiimi": "Tuki", "tila": "Uusi",
			"prioriteetti": "Normaali", "pyyntotyyppi": "Kysymys",
		}
		if !s.skipDescription {
			fields["kuvaus"] = "Kuvaus"
		}
		for name, value := range fields {
			if multilingual[name] {
				translated := map[string]interface{}{}
				for _, code := range languages {
					translated[code] = value
				}
				fields[name] = translated
			}
		}
		fields["_childRows"] = []map[string]interface{}{{"relationId": relationID, "data": map[string]interface{}{}}}
		payload, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		if err := form.WriteField("jsonPayload", string(payload)); err != nil {
			t.Fatal(err)
		}
		if s.attempt != "" {
			if err := form.WriteField(row_submission_receipts.FormField, s.attempt); err != nil {
				t.Fatal(err)
			}
		}
		part, err := form.CreateFormFile("file_child_0", "kuva.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(s.picture); err != nil {
			t.Fatal(err)
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/add-row-multipart?dataset=tiketit", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		session, err := e_sessions.Store.Get(req, e_sessions.SessionName)
		if err != nil {
			t.Fatal(err)
		}
		session.Values["user_id"] = s.user
		session.Values["user_role"] = "admin"
		req = req.WithContext(dbutils.SetRequestActorContext(req.Context(), dbutils.NewRequestActorContext(s.user, "admin")))
		rec := httptest.NewRecorder()
		middlewares.WithLazyTransaction(http.HandlerFunc(create.AddRowMultipartHandlerWrapper)).ServeHTTP(rec, req)
		result := retryResult{Code: rec.Code, Body: rec.Body.String()}
		_ = json.Unmarshal(rec.Body.Bytes(), &result)
		return result
	}
	rows := func(title string) (count int) {
		t.Helper()
		if err := db.QueryRow(`SELECT count(*) FROM tiketit WHERE `+titleFilter, title).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	pictures := func(title string) (count int) {
		t.Helper()
		if err := db.QueryRow(`SELECT count(*) FROM tiketit_assets a JOIN tiketit t ON t.id=a.tiketit_id
			WHERE t.id IN (SELECT id FROM tiketit WHERE `+titleFilter+`)`, title).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	storedFiles := func() (count int) {
		t.Helper()
		err := filepath.WalkDir(paths.StorageRoot, func(_ string, entry fs.DirEntry, err error) error {
			if err == nil && entry.Type().IsRegular() {
				count++
			}
			return err
		})
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return count
	}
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

	t.Run("without_an_attempt_id_a_resend_still_duplicates", func(t *testing.T) {
		// Callers that send no attempt id keep today's behaviour; the add-row form sends one.
		for range 2 {
			expectCreated(t, send(retrySubmission{user: 42101, title: "baseline", picture: firstPicture}), false)
		}
		if rows("baseline") != 2 || pictures("baseline") != 2 {
			t.Fatalf("baseline rows=%d pictures=%d", rows("baseline"), pictures("baseline"))
		}
		createEvents()
	})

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
}

// retryPNG returns a small real PNG; the blue channel makes two pictures differ.
func retryPNG(t *testing.T, blue uint8) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for x := 0; x < 4; x++ {
		for y := 0; y < 3; y++ {
			picture.Set(x, y, color.RGBA{R: uint8(60 * x), G: uint8(80 * y), B: blue, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}
