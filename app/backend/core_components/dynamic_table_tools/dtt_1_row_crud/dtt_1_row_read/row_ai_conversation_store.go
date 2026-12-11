// row_ai_conversation_store.go
// Serializes anchor creation and chat persistence with the actual dataset row's removal.
// A server-generated lifetime token and revision prevent resurrection or lost updates.
package dtt_1_row_read

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	backend "easelect/backend/core_components"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Only relations whose exact delete and rekey cleanup is installed may issue a
// token. The row lock is required before touching anchors, in the same order as
// the delete transaction. The per-row anchor then serializes chat revisions.
const rowAIDatasetSQL = `SELECT dataset.table_uid, c.oid
 FROM public.system_db_tables dataset
 JOIN pg_catalog.pg_class c ON c.oid=pg_catalog.to_regclass(
     pg_catalog.format('public.%I',dataset.table_name))
 JOIN pg_catalog.pg_attribute a ON a.attrelid=c.oid AND a.attname='id' AND NOT a.attisdropped
 JOIN pg_catalog.pg_constraint pk ON pk.conrelid=c.oid AND pk.contype='p' AND pk.conkey=ARRAY[a.attnum]
 WHERE dataset.table_name=$1 AND dataset.table_uid>0
 AND COALESCE(NULLIF(dataset.schema_name,''),'public')='public'
 AND c.relkind='r' AND NOT c.relispartition
 AND a.atttypid IN ('smallint'::regtype,'integer'::regtype,'bigint'::regtype)
 AND (SELECT count(*) FROM pg_catalog.pg_trigger t
      WHERE t.tgrelid=c.oid AND t.tgfoid='public.app_remove_deleted_row_comments()'::regprocedure
        AND t.tgenabled IN ('O','A') AND NOT t.tgisinternal AND t.tgqual IS NULL
        AND NOT t.tgdeferrable AND t.tgnargs=0
        AND ((t.tgname='remove_deleted_row_comments' AND t.tgtype=9)
          OR (t.tgname='remove_rekeyed_row_chat' AND t.tgtype=17 AND t.tgattr[0]=a.attnum AND cardinality(t.tgattr::smallint[])=1)))=2`

func accessRowAIConversation(ctx context.Context, dataset string, row, owner int, token, revision uuid.UUID, messages []aiChatConversationMessage) (rowAIConversation, error) {
	result := rowAIConversation{Messages: []aiChatConversationMessage{}}
	tx, err := backend.Db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	var uid, rel int64
	if err := tx.QueryRowContext(ctx, rowAIDatasetSQL, dataset).Scan(&uid, &rel); err != nil {
		return result, err
	}
	var locked int64
	err = tx.QueryRowContext(ctx, `SELECT tableoid::bigint FROM ONLY public.`+pq.QuoteIdentifier(dataset)+` WHERE id=$1 FOR KEY SHARE`, row).Scan(&locked)
	if err != nil {
		return result, err
	}
	// If a concurrent rename or drop replaced this name, never mix the old
	// registry number with the new physical relation.
	if locked != rel {
		return result, sql.ErrNoRows
	}
	var lockedUID, lockedRel int64
	if err := tx.QueryRowContext(ctx, rowAIDatasetSQL, dataset).Scan(&lockedUID, &lockedRel); err != nil {
		return result, err
	}
	if lockedUID != uid || lockedRel != rel {
		return result, sql.ErrNoRows
	}

	if token == uuid.Nil {
		if _, err := tx.ExecContext(ctx, `INSERT INTO public.system_row_ai_chat_anchors(table_uid,row_id)
            VALUES($1,$2) ON CONFLICT(table_uid,row_id) DO NOTHING`, uid, row); err != nil {
			return result, err
		}
	}
	err = tx.QueryRowContext(ctx, `SELECT row_token FROM public.system_row_ai_chat_anchors
        WHERE table_uid=$1 AND row_id=$2 FOR UPDATE`, uid, row).Scan(&result.Token)
	if errors.Is(err, sql.ErrNoRows) && token != uuid.Nil {
		return result, errRowAIStale
	}
	if err != nil {
		return result, err
	}
	if token != uuid.Nil && token != result.Token {
		return result, errRowAIStale
	}
	var stored []byte
	err = tx.QueryRowContext(ctx, `SELECT messages,revision FROM public.system_row_ai_conversations
        WHERE row_token=$1 AND user_id=$2`, result.Token, owner).Scan(&stored, &result.Revision)
	if err == nil {
		if err := json.Unmarshal(stored, &result.Messages); err != nil {
			return result, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	if token != uuid.Nil && result.Revision != revision {
		return result, errRowAIStale
	}
	if messages != nil {
		raw, err := json.Marshal(messages)
		if err != nil {
			return result, err
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO public.system_row_ai_conversations(row_token,user_id,messages)
            VALUES($1,$2,$3::jsonb) ON CONFLICT(row_token,user_id)
            DO UPDATE SET messages=EXCLUDED.messages, revision=EXCLUDED.revision RETURNING revision`,
			token, owner, string(raw)).Scan(&result.Revision)
		if err != nil {
			return result, err
		}
		result.Messages = messages
	}
	return result, tx.Commit()
}
