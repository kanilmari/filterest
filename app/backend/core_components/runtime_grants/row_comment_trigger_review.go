// row_comment_trigger_review.go
// Reviews the transactional cleanup of comments with an exact parent identity.
// A limited role can delete its authorized parent row, not call storage cleanup.
package runtime_grants

import (
	"context"
	"database/sql"
)

const reviewedRowCommentDeleteSQL = `p.prorettype='trigger'::regtype AND l.lanname='plpgsql'
 AND p.provolatile='v' AND p.pronargs=0 AND NOT p.proretset
 AND p.proconfig=ARRAY['search_path=pg_catalog, pg_temp']::text[]
 AND pg_has_role(p.proowner,(SELECT c.relowner FROM pg_class c JOIN pg_namespace ns ON ns.oid=c.relnamespace WHERE ns.nspname='public' AND c.relname='system_comments'),'MEMBER')
 AND (md5(p.prosrc)<>'a6de57326e1384c7bd6c0a7bc6efd3b3' OR (
   SELECT count(*)=2 AND COALESCE(bool_and(pg_has_role(p.proowner,c.relowner,'MEMBER')),false)
   FROM pg_class c JOIN pg_namespace ns ON ns.oid=c.relnamespace
   WHERE ns.nspname='public' AND c.relname IN ('system_row_ai_chat_anchors','system_row_ai_conversations')))
 AND NOT EXISTS(SELECT 1 FROM aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) acl
   WHERE acl.grantee<>p.proowner OR acl.privilege_type<>'EXECUTE')
 AND NOT EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid JOIN pg_namespace ns ON ns.oid=c.relnamespace
   WHERE t.tgfoid=p.oid AND NOT (ns.nspname='public' AND c.relkind='r' AND NOT c.relispartition
     AND pg_has_role(p.proowner,c.relowner,'MEMBER') AND c.relname NOT IN ('system_comments','system_users','system_user_group_memberships','system_row_ai_chat_anchors','system_row_ai_conversations')
     AND ((t.tgname='remove_deleted_row_comments' AND t.tgtype=9)
       OR (md5(p.prosrc)='a6de57326e1384c7bd6c0a7bc6efd3b3'
         AND t.tgname='remove_rekeyed_row_chat' AND t.tgtype=17
         AND t.tgattr[0]=(SELECT attnum FROM pg_attribute WHERE attrelid=c.oid AND attname='id' AND NOT attisdropped)
         AND cardinality(t.tgattr::smallint[])=1))
     AND NOT t.tgisinternal AND t.tgenabled IN ('O','A')
     AND t.tgnargs=0 AND t.tgqual IS NULL AND NOT t.tgdeferrable AND NOT t.tginitdeferred
     AND t.tgoldtable IS NULL AND t.tgnewtable IS NULL
     AND EXISTS(SELECT 1 FROM pg_constraint k JOIN pg_attribute a ON a.attrelid=c.oid AND k.conkey=ARRAY[a.attnum]
       WHERE k.conrelid=c.oid AND k.contype='p' AND a.attname='id' AND NOT a.attisdropped
         AND a.atttypid IN ('smallint'::regtype,'integer'::regtype,'bigint'::regtype))))`

func readReviewedRowCommentDeleteTrigger(ctx context.Context, tx *sql.Tx, snapshot *GrantSnapshot, oid int64, digest string) (bool, error) {
	identity, ok := reviewedDefinerBodies[digest]
	if !ok || !identity.RowCommentDelete {
		return false, nil
	}
	var accepted bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(WITH runtime_roles AS
 (SELECT role_oid FROM jsonb_to_recordset($4::jsonb) AS r(role_oid oid))
 SELECT 1 FROM pg_trigger t JOIN pg_proc p ON p.oid=t.tgfoid
 JOIN pg_namespace n ON n.oid=p.pronamespace JOIN pg_language l ON l.oid=p.prolang
 WHERE t.oid=$1 AND md5(p.prosrc)=$2 AND n.nspname='public' AND p.proname=$3 AND p.prosecdef
 AND NOT EXISTS(SELECT 1 FROM runtime_roles r WHERE pg_has_role(r.role_oid,p.proowner,'MEMBER'))
 AND `+reviewedRowCommentDeleteSQL+`)`, oid, digest, identity.Name, string(roleJSON(snapshot.Roles))).Scan(&accepted)
	return accepted, err
}
