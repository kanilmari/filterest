// row_access_rule_orphans_postgres_test.go
// Proves the daily round removes row-access rules whose row is gone and keeps the others.
// Uses the existing opt-in disposable PostgreSQL fixture; never an operator's database.
// Exists because a rule points to its row by number only, so a row delete left its rule for good.
package system_table_tools

import (
	"testing"
	"time"
)

func TestDailyRetentionRemovesAccessRulesOfDeletedRowsPostgres(t *testing.T) {
	db, run := privacyRetentionDB(t)
	stubDeletedStorageSweep(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	var uid, userID, actionID, liveRow int
	if err := db.QueryRow(`SELECT table_uid FROM system_db_tables WHERE table_name = 'ai_chat_conversations'`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM system_users ORDER BY id DESC LIMIT 1`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM system_permission_actions WHERE scope_type = 'row' ORDER BY id LIMIT 1`).Scan(&actionID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`INSERT INTO ai_chat_conversations (user_id, dataset) VALUES ($1, 'u2_live') RETURNING id`, userID).Scan(&liveRow); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO system_row_access_rules (table_uid, row_id, user_id, action_id, effect, reason) VALUES
	 ($1, $2, $3, $4, 'allow', 'u2 live row'), ($1, $2 + 100000, $3, $4, 'allow', 'u2 deleted row')`,
		uid, liveRow, userID, actionID); err != nil {
		t.Fatal(err)
	}
	reasons := func() map[string]bool {
		rows, err := db.Query(`SELECT reason FROM system_row_access_rules WHERE reason LIKE 'u2 %'`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		got := map[string]bool{}
		for rows.Next() {
			var reason string
			if err := rows.Scan(&reason); err != nil {
				t.Fatal(err)
			}
			got[reason] = true
		}
		return got
	}
	frontPageExec(t, db, `UPDATE system_config SET boolean_value=false WHERE key='automatic_data_retention_enabled'`)
	run(now)
	if len(reasons()) != 2 {
		t.Fatal("rules removed while automatic retention was off", reasons())
	}
	frontPageExec(t, db, `UPDATE system_config SET boolean_value=true WHERE key='automatic_data_retention_enabled'`)
	run(now)
	if got := reasons(); got["u2 deleted row"] || !got["u2 live row"] {
		t.Fatal("a deleted row's rule was kept or a live row's rule removed", got)
	}
}
