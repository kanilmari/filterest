// Reproduces real key/translation lock interactions on the public PG fixture.
// Connects normal admin edits and canonical-first FK inserts with startup repair.
package startup

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/lang"
)

func sortCopyWaitForLock(t *testing.T, db *sql.DB, queryFragment string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var waiting bool
		err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database()
   AND pid<>pg_backend_pid() AND wait_event_type='Lock' AND position($1 in query)>0)`, queryFragment).Scan(&waiting)
		if err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("owned creator did not reach the expected database lock")
}

func sortCopyStartConcurrent(t *testing.T, db *sql.DB) <-chan error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	done := make(chan error, 1)
	go func() { done <- ensureDatasetSortDefaultLangKeys(ctx, db) }()
	t.Cleanup(cancel)
	return done
}

func TestDatasetSortDefaultConcurrentPostgres(t *testing.T) {
	t.Run("normal-admin-key-first", func(t *testing.T) {
		db := translationBootstrapDB(t)
		seed := datasetSortDefaultCopy[0]
		sortCopyExec(t, db, `INSERT INTO system_lang_keys(lang_key) VALUES($1)`, seed.key)
		requestTx := dbutils.NewLazyTx(db)
		defer requestTx.Rollback()
		payload, _ := json.Marshal(map[string]string{"lang_key": seed.key, "en": "Administrator concurrent copy"})
		req := httptest.NewRequest("POST", "/api/admin/lang-key", strings.NewReader(string(payload)))
		req = req.WithContext(dbutils.SetLazyTx(req.Context(), requestTx))
		response := httptest.NewRecorder()
		lang.AdminLangKeyHandler(response, req)
		if response.Code != 200 {
			t.Fatalf("normal admin writer status %d", response.Code)
		}
		done := sortCopyStartConcurrent(t, db)
		sortCopyWaitForLock(t, db, "SELECT id, fi, en, ch, yue")
		if err := requestTx.Commit(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		sortCopyAssertLegacy(t, db, seed.key, [4]string{seed.fi, "Administrator concurrent copy", seed.ch, seed.yue})
		sortCopyCanonical(t, db, seed.key, "en", "Administrator concurrent copy")
	})
	t.Run("canonical-first-fk-share", func(t *testing.T) {
		db := translationBootstrapDB(t)
		seed := datasetSortDefaultCopy[0]
		sortCopyExec(t, db, `INSERT INTO system_lang_keys(lang_key) VALUES($1)`, seed.key)
		sortCopyExec(t, db, `INSERT INTO system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
   SELECT id,'en','Previous canonical','import','unreviewed' FROM system_lang_keys WHERE lang_key=$1`, seed.key)
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err := tx.Exec(`UPDATE system_lang_key_translations SET translation='Concurrent canonical'
   WHERE lang_key_id=(SELECT id FROM system_lang_keys WHERE lang_key=$1) AND language_code='en'`, seed.key); err != nil {
			t.Fatal(err)
		}
		done := sortCopyStartConcurrent(t, db)
		sortCopyWaitForLock(t, db, "SELECT id, language_code, translation")
		// This real FK insert requests KEY SHARE on the key while startup holds its
		// non-key text lock and waits for our canonical row. FOR UPDATE deadlocks;
		// NO KEY UPDATE permits the insert and commit without changing any guard.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := tx.ExecContext(ctx, `INSERT INTO system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
   SELECT id,'ja','Owned extra locale','import','unreviewed' FROM system_lang_keys WHERE lang_key=$1`, seed.key); err != nil {
			t.Fatalf("canonical FK writer blocked by startup key lock: %v", err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		sortCopyAssertLegacy(t, db, seed.key, [4]string{seed.fi, "Concurrent canonical", seed.ch, seed.yue})
		sortCopyCanonical(t, db, seed.key, "en", "Concurrent canonical")
		sortCopyCanonical(t, db, seed.key, "ja", "Owned extra locale")
	})
	t.Run("canonical-target-phantom", func(t *testing.T) {
		db := translationBootstrapDB(t)
		seed := datasetSortDefaultCopy[0]
		sortCopyExec(t, db, `INSERT INTO system_lang_keys(lang_key) VALUES($1)`, seed.key)
		sortCopyExec(t, db, `INSERT INTO system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
   SELECT id,'en','Previous canonical','import','unreviewed' FROM system_lang_keys WHERE lang_key=$1`, seed.key)
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err := tx.Exec(`UPDATE system_lang_key_translations SET translation='Concurrent batch EN'
   WHERE lang_key_id=(SELECT id FROM system_lang_keys WHERE lang_key=$1) AND language_code='en'`, seed.key); err != nil {
			t.Fatal(err)
		}
		done := sortCopyStartConcurrent(t, db)
		sortCopyWaitForLock(t, db, "SELECT id, language_code, translation")
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := tx.ExecContext(ctx, `INSERT INTO system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
   SELECT id,'fi','Concurrent batch FI','import','unreviewed' FROM system_lang_keys WHERE lang_key=$1`, seed.key); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		// Startup observed this transaction's new EN after waiting for its row lock.
		// Its newly inserted FI must therefore also win over a reviewed default;
		// this is not a later independent edit ordered after creator completion.
		sortCopyCanonical(t, db, seed.key, "en", "Concurrent batch EN")
		sortCopyCanonical(t, db, seed.key, "fi", "Concurrent batch FI")
		sortCopyAssertLegacy(t, db, seed.key, [4]string{"Concurrent batch FI", "Concurrent batch EN", seed.ch, seed.yue})
	})

	for _, operation := range []string{"delete", "move"} {
		t.Run("canonical-"+operation+"-target-phantom", func(t *testing.T) {
			db := translationBootstrapDB(t)
			seed := datasetSortDefaultCopy[0]
			sortCopyExec(t, db, `INSERT INTO system_lang_keys(lang_key) VALUES($1)`, seed.key)
			sortCopyExec(t, db, `INSERT INTO system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
   SELECT id,'en','Moved or removed by writer','import','unreviewed' FROM system_lang_keys WHERE lang_key=$1`, seed.key)
			tx, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			command := `DELETE FROM system_lang_key_translations WHERE lang_key_id=(SELECT id FROM system_lang_keys WHERE lang_key=$1) AND language_code='en'`
			if operation == "move" {
				command = `UPDATE system_lang_key_translations SET language_code='ja' WHERE lang_key_id=(SELECT id FROM system_lang_keys WHERE lang_key=$1) AND language_code='en'`
			}
			if _, err := tx.Exec(command, seed.key); err != nil {
				t.Fatal(err)
			}
			done := sortCopyStartConcurrent(t, db)
			sortCopyWaitForLock(t, db, "SELECT id, language_code, translation")
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if _, err := tx.ExecContext(ctx, `INSERT INTO system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
   SELECT id,'fi','Writer FI after delete or move','import','unreviewed' FROM system_lang_keys WHERE lang_key=$1`, seed.key); err != nil {
				t.Fatal(err)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			sortCopyAssertLegacy(t, db, seed.key, [4]string{"Writer FI after delete or move", seed.en, seed.ch, seed.yue})
			sortCopyCanonical(t, db, seed.key, "fi", "Writer FI after delete or move")
			if operation == "move" {
				sortCopyCanonical(t, db, seed.key, "ja", "Moved or removed by writer")
			}
		})
	}

}
