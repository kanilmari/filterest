// dataset_identity_records_postgres_test.go
// Proves on the shipped bootstrap that comments and AI chats follow a dataset's permanent number.
// Uses the existing opt-in disposable PostgreSQL fixture; never an operator's database.
// Exists because a reused dataset name showed a deleted dataset's comments on the new rows.
package system_table_tools

import (
	"testing"
	"time"

	"easelect/backend/core_components/dbutils"
)

func TestReusedDatasetNameInheritsNoCommentsOrChatsPostgres(t *testing.T) {
	db := frontPageDisposableDB(t)
	var name string
	var uid, userID int
	if err := db.QueryRow(`SELECT table_name, table_uid FROM system_db_tables
		WHERE COALESCE(NULLIF(schema_name, ''), 'public') = 'public' ORDER BY table_uid LIMIT 1`).Scan(&name, &uid); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM system_users ORDER BY id DESC LIMIT 1`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	// An earlier dataset of the same name had another number; its comment and
	// chat must not reach the current dataset. A name no dataset has keeps the
	// old name-only behaviour.
	if _, err := db.Exec(`INSERT INTO system_comments (table_name, table_uid, row_id, comment_text) VALUES
	 ($1, $2, 1, 'old dataset'), ('k124_unregistered', NULL, 1, 'unregistered')`, name, uid+900000); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO system_comments (table_name, table_uid, row_id, comment_text)
		VALUES ($1, `+dbutils.PublicDatasetUIDSQL("$1")+`, 1, 'current dataset')`, name); err != nil {
		t.Fatal(err)
	}
	comments := func(dataset string) []string {
		rows, err := db.Query(`SELECT comment_text FROM system_comments WHERE `+
			dbutils.DatasetRecordMatchSQL("table_uid", "table_name", "$1")+` AND row_id = 1 ORDER BY id`, dataset)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var texts []string
		for rows.Next() {
			var text string
			if err := rows.Scan(&text); err != nil {
				t.Fatal(err)
			}
			texts = append(texts, text)
		}
		return texts
	}
	if got := comments(name); len(got) != 1 || got[0] != "current dataset" {
		t.Fatal("a reused name inherited another dataset's comment", got)
	}
	if got := comments("k124_unregistered"); len(got) != 1 {
		t.Fatal("a name no dataset has lost its comments", got)
	}
	// A rename keeps the comments: they follow the number, not the text.
	frontPageExec(t, db, `UPDATE system_comments SET table_name = 'k124_old_name' WHERE comment_text = 'current dataset'`)
	if got := comments(name); len(got) != 1 {
		t.Fatal("a comment written under the dataset's earlier name was lost", got)
	}

	if _, err := db.Exec(`INSERT INTO ai_chat_conversations (user_id, dataset, table_uid, messages)
		VALUES ($1, $2, $3, '[{"role":"user","content":"old"}]'::jsonb)`, userID, name, uid+900000); err != nil {
		t.Fatal(err)
	}
	var chats int
	if err := db.QueryRow(`SELECT count(*) FROM ai_chat_conversations WHERE user_id = $1 AND dataset = $2
		AND table_uid IS NOT DISTINCT FROM `+dbutils.PublicDatasetUIDSQL("$2"), userID, name).Scan(&chats); err != nil {
		t.Fatal(err)
	}
	if chats != 0 {
		t.Fatal("a reused name inherited another dataset's chat")
	}
}

// Ticket retention removes a removed ticket's comments by the ticket dataset's
// number, so a comment with the same row number in another dataset that once
// had the name dev_agent_tasks stays (Codex follow-up review round 2, P1).
func TestTicketRetentionRemovesOnlyTheTicketDatasetsCommentsPostgres(t *testing.T) {
	db := frontPageDisposableDB(t)
	var uid int
	if err := db.QueryRow(`SELECT table_uid FROM system_db_tables WHERE table_name = 'dev_agent_tasks'`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	var ticket int64
	if err := db.QueryRow(`INSERT INTO dev_agent_tasks (title, content, status, created) VALUES ('k124 ticket', 'k124', 'done', '2000-01-01')
		RETURNING id`).Scan(&ticket); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO system_comments (table_name, table_uid, row_id, comment_text) VALUES
	 ('dev_agent_tasks', $1, $2, 'ticket comment'), ('dev_agent_tasks', $3, $2, 'renamed dataset comment')`,
		uid, ticket, uid+900000); err != nil {
		t.Fatal(err)
	}
	policy := dataRetentionPolicy{Name: "k124", Enabled: true, TableName: "dev_agent_tasks", TimestampColumn: "created"}
	if _, err := deleteTicketRowsForDataRetention(db, policy, time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	var texts []string
	rows, err := db.Query(`SELECT comment_text FROM system_comments WHERE row_id = $1 ORDER BY id`, ticket)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			t.Fatal(err)
		}
		texts = append(texts, text)
	}
	if len(texts) != 1 || texts[0] != "renamed dataset comment" {
		t.Fatal("ticket retention removed the wrong comments", texts)
	}
}
