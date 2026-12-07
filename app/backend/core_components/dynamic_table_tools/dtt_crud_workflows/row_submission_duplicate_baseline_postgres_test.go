// row_submission_duplicate_baseline_postgres_test.go
// Reproduces today's duplicate: a resent new-row save without an attempt id writes everything twice (#194).
// Covers a reply lost after the commit, parallel resends and a resend to a replaced application process.
// Uses no receipt code: the same file proves the duplicate on the unfixed 9.6.25 release.
package dtt_crud_workflows_test

import (
	"net/http"
	"sync"
	"testing"
)

func TestRowSubmissionDuplicatesWithoutAttemptIDPostgres(t *testing.T) {
	f := newRetryFixture(t)
	picture := retryPNG(t, 200)
	// expectNewSave checks one answer: a created row, never a replayed one.
	expectNewSave := func(t *testing.T, result retryResult) {
		t.Helper()
		if result.Code != http.StatusCreated || result.Replayed {
			t.Fatalf("want a new save: %d %s", result.Code, result.Body)
		}
	}
	// One ordinary save measures the files a single picture leaves: the original
	// and its display versions.
	filesBefore := f.storedFiles()
	expectNewSave(t, f.send(retrySubmission{user: 42101, title: "today one save", picture: picture}))
	family := f.storedFiles() - filesBefore
	if family <= 0 || f.rows("today one save") != 1 || f.pictures("today one save") != 1 {
		t.Fatalf("one save left rows=%d pictures=%d files=%d", f.rows("today one save"), f.pictures("today one save"), family)
	}
	f.createEvents()
	// expectDoubled checks that two saves of one form left two rows, two pictures
	// and two complete picture file families.
	expectDoubled := func(t *testing.T, title string, filesBefore int) {
		t.Helper()
		if f.rows(title) != 2 || f.pictures(title) != 2 || f.storedFiles()-filesBefore != 2*family {
			t.Fatalf("want two of everything: rows=%d pictures=%d files=%d (one family is %d)",
				f.rows(title), f.pictures(title), f.storedFiles()-filesBefore, family)
		}
		t.Logf("%s: rows=%d pictures=%d files=%d (one picture family is %d files)",
			title, f.rows(title), f.pictures(title), f.storedFiles()-filesBefore, family)
	}

	t.Run("a_resend_after_a_reply_lost_after_the_commit_duplicates", func(t *testing.T) {
		server := f.server(func(n int32) bool { return n == 1 })
		client := &http.Client{Transport: &http.Transport{}}
		filesBefore := f.storedFiles()
		save := retrySubmission{user: 42101, title: "today lost reply", picture: picture}
		if _, err := f.post(client, server.URL, save); err == nil {
			t.Fatal("the first answer reached the client")
		}
		if committed := <-server.Withheld; committed != http.StatusCreated {
			t.Fatalf("first save answered %d before its reply was lost", committed)
		}
		if f.rows("today lost reply") != 1 || f.storedFiles()-filesBefore != family {
			t.Fatal("the first save did not commit one row and one picture family")
		}
		// The person sees a failure and presses Add again.
		resend, err := f.post(client, server.URL, save)
		if err != nil {
			t.Fatal(err)
		}
		expectNewSave(t, resend)
		if posts := server.Posts.Load(); posts != 2 {
			t.Fatalf("the server received %d saves; the Go client must not resend by itself", posts)
		}
		expectDoubled(t, "today lost reply", filesBefore)
		f.createEvents()
	})

	t.Run("parallel_resends_duplicate", func(t *testing.T) {
		filesBefore := f.storedFiles()
		results := make([]retryResult, 2)
		var wait sync.WaitGroup
		for i := range results {
			wait.Add(1)
			go func() {
				defer wait.Done()
				results[i] = f.send(retrySubmission{user: 42101, title: "today parallel", picture: picture})
			}()
		}
		wait.Wait()
		for _, result := range results {
			expectNewSave(t, result)
		}
		// A release that names its row in the answer names two different rows.
		if results[0].RowID != 0 && results[0].RowID == results[1].RowID {
			t.Fatalf("both answers name row %d", results[0].RowID)
		}
		expectDoubled(t, "today parallel", filesBefore)
		f.createEvents()
	})

	t.Run("a_resend_to_a_replaced_application_process_duplicates", func(t *testing.T) {
		filesBefore := f.storedFiles()
		save := retrySubmission{user: 42101, title: "today replaced process", picture: picture}
		// The first application process commits the save and exits before it answers.
		first := f.startProcess(true)
		if _, err := f.post(&http.Client{}, first.URL, save); err == nil {
			t.Fatal("the first process answered")
		}
		if committed := <-first.committed; committed != http.StatusCreated {
			t.Fatalf("first process answered %d before it exited", committed)
		}
		<-first.exited
		if f.rows("today replaced process") != 1 || f.storedFiles()-filesBefore != family {
			t.Fatal("the first process did not commit one row and one picture family")
		}
		// Its replacement has none of its memory or connections.
		second := f.startProcess(false)
		resend, err := f.post(&http.Client{}, second.URL, save)
		if err != nil {
			t.Fatal(err)
		}
		expectNewSave(t, resend)
		expectDoubled(t, "today replaced process", filesBefore)
	})
}
