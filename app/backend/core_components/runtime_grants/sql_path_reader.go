// sql_path_reader.go
// Refuses unreviewed SQL code before deriving grants for SQL side effects.
// Uses exact reviewed source/catalogue body fingerprints and identifiers only.
// Never returns definitions; unknown bodies require review, never guessed grants.
package runtime_grants

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"

	"easelect/backend/core_components/row_updated"
)

// These invoker bodies come from the public bootstrap/migrations, runtime dataset
// timestamp builder, or the cited legacy Easelect catalogue. Changed bodies need
// fresh review; legacy additions below change only their own row's timestamps.
// Namespace entry points also require every nested invoker helper's review;
// their only writes advance the internal witness or update the current row.
// SECURITY DEFINER paths remain subject to the audit's separate blocker pass.
var reviewedTriggerBodies = map[string]bool{
	"f0b86012ff4a527eac8b145a4dcd87e0": true, // public.app_article_field_restricted; K376 owner-only attachment/helper review.
	"84ba253a9d3472362997d5d98125ad4f": true, // public.app_article_field_created; K376 owner-only attachment/helper review.
	"60964d839f7c7e60223ff569add899f5": true, // public.app_article_dataset_created; K376 owner-only attachment/helper review.
	"dcffaa3dbefb8a8181cc3f349d2d5229": true, // public.app_lock_article_dataset; K376 mutation guard and owner-only attachment/helper review.
	"96d076565b9beb4b08fd3e6fdf551114": true, // public.app_enforce_article_bundles; K376 owner-only attachment/helper review.
	"2fb260bf1bca73592266b0dc868d1d88": true, // public.app_lock_dataset_namespace_statement; WL159 namespace, invoker only.
	"79a8d4589a4cd7588989353296079211": true, // public.app_guard_dataset_name; WL159 namespace, invoker only.
	"036425309af5f5a87d3ad803c3a88bc6": true, // public.app_guard_dataset_alias; WL159 namespace, invoker only.
	"d0f029ee82498d06b60d4440816e1507": true, // public.set_system_db_table_aliases_updated_timestamp; WL159 namespace, invoker only.
	"409928f3255bf170b5ba71aea250a293": true, // public.set_dev_agent_publication_revision; NEW revision and timestamp only.
	"044a14f89b990b7028633526552b3b96": true, // public.protect_dev_agent_workline_report_history
	"06bcf30ac3d0a7f279a54cbf228a7bec": true, // Easelect db-7.0.21:3974, set_transaction_log_updated_at_timestamp; NEW.updated_at only.
	"0d84d8457df6fe58001e6cdbe8f803ff": true, // public.protect_dev_agent_release_goal_contracts
	"12c33d570d627277da6dbcbf75c15f94": true, // public.protect_dev_agent_handover_report_history
	"1a55728c1558ee7a641163442e85b778": true, // Easelect db-7.0.21:244, compact legacy timestamp body; NEW.updated only.
	"208bee89df640e17b668dd57770c7ab4": true, // public.set_dev_agent_worklines_updated_timestamp
	"28fc983f648f71b12afcfa1e472b318b": true, // public.app_owner_only_writes
	"2a7543d6368d1c702ece3cf81945a45b": true, // public.protect_row_owner_setting
	"3d8115c610a9f36994460b0fa2ea9452": true, // public.set_dev_agent_task_todos_timestamps
	"37c0cc2d0e0371408f4d1d00b21513a9": true, // Easelect db-7.0.21:4223, update_updated_column (20260323 bee_messages migration); NEW.updated only.
	"6e074e2bfb1447e098d87a6582f3fc8e": true, // public.protect_row_owner_setting
	"91571b19859da1a84444d75ceb9d8423": true, // public.protect_dev_agent_release_goal_lock
	"aa05ff614a5b400f35158a3386e154d3": true, // set_system_comments_updated_timestamp
	"412283b160772a44baf3b7db071e7230": true, // app_attach_new_dataset_comment_cleanup (invoker DDL only).
	"28b94053b9d52ea8aa383acd66c16b47": true, // app_lock_row_for_comment (invoker lock only).
	"b4a59323ba3f187f7568362d1677ddf0": true, // public.protect_dev_agent_release_goal_lock
	"b4df7df511a068397e6c82026386c5c8": true, // public.protect_dev_agent_workline_report_history
	"bd0a0b3593213d52cad42ba53ae32e5c": true, // runtime dataset timestamp
	"c7b9f9abddbfc58e3ea93767648b5819": true, // public.protect_row_creator
	"d4e282848e8376bc7e93ef8eebb04b6b": true, // public.protect_dev_agent_handover_report_history
	row_updated.BodyMD5:                true, // public.app_touch_row_updated (#1041); NEW.updated of its own row only.
	"f16592e7081f6c48fb819b9c68338d62": true, // public.validate_dev_agent_task_todo_parent
	"f41702490e4a6d4ed93da9aeeaaaaf3f": true, // public.protect_dev_agent_release_goal_contracts
}

type definerFunctionIdentity struct {
	Schema           string `json:"schema"`
	Name             string `json:"name"`
	ArgumentTypes    string `json:"argument_types"`
	AccountTrigger   bool   `json:"account_trigger,omitempty"`
	LegacyTrigger    bool   `json:"legacy_trigger,omitempty"`
	ArticleFunction  bool   `json:"article_function,omitempty"`
	RowCommentDelete bool   `json:"row_comment_delete,omitempty"`
	SearchPath       string `json:"search_path"` // Exact reviewed pg_proc.proconfig entry.
}

// Reviewed SECURITY DEFINER paths are read-only SQL or owner-only trigger functions
// on protected account tables. Exact bodies, identity and catalogue settings must
// also match; a changed body or identity requires a fresh review.
// The portable restore reads this same policy file. Keep one reviewed list.
//
//go:embed reviewed_definers.json
var reviewedDefinersJSON []byte

var reviewedDefinerBodies = func() map[string]definerFunctionIdentity {
	var bodies map[string]definerFunctionIdentity
	if err := json.Unmarshal(reviewedDefinersJSON, &bodies); err != nil {
		panic(err)
	}
	for digest, identity := range bodies {
		if identity.LegacyTrigger {
			delete(bodies, digest)
		}
	}
	return bodies
}()

func reviewedDefinerBodiesJSON() []byte {
	encoded, _ := json.Marshal(json.RawMessage(reviewedDefinersJSON))
	return encoded
}

// Both audit passes bind the reviewed list as reviewed_definer_bodies. SQL
// STABLE/IMMUTABLE excludes direct modifying statements, not nested volatile
// calls. Pin the reviewed lookup path too, so unqualified calls cannot be shadowed.
const reviewedDefinerFunctionsSQL = `SELECT p.oid
 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace JOIN pg_language l ON l.oid=p.prolang
 JOIN reviewed_definer_bodies b ON b.body_md5=md5(p.prosrc)
 WHERE p.prosecdef AND n.nspname=b.identity->>'schema' AND p.proname=b.identity->>'name'
 AND oidvectortypes(p.proargtypes)=b.identity->>'argument_types'
 AND ((COALESCE((b.identity->>'legacy_trigger')::boolean,false) AND ` + reviewedLegacyDefinerSQL + `)
 OR (COALESCE((b.identity->>'account_trigger')::boolean,false) AND ` + reviewedAccountTriggerSQL + `)
 OR (COALESCE((b.identity->>'article_function')::boolean,false) AND ` + reviewedArticleFunctionSQL + `)
 OR (COALESCE((b.identity->>'row_comment_delete')::boolean,false) AND ` + reviewedRowCommentDeleteSQL + `)
 OR (NOT COALESCE((b.identity->>'row_comment_delete')::boolean,false) AND NOT COALESCE((b.identity->>'legacy_trigger')::boolean,false) AND NOT COALESCE((b.identity->>'account_trigger')::boolean,false) AND NOT COALESCE((b.identity->>'article_function')::boolean,false) AND l.lanname='sql' AND p.provolatile IN ('s','i')
 AND (SELECT array_agg(setting) FROM unnest(p.proconfig) setting WHERE setting LIKE 'search_path=%')
     = ARRAY[b.identity->>'search_path']))`

func readTriggerDependencies(ctx context.Context, tx *sql.Tx, snapshot *GrantSnapshot) (err error) {
	defer func() {
		if err != nil {
			err = metadataReaderError("readTriggerDependencies", err, snapshot.Roles)
		}
	}()
	type triggerRecord struct {
		oid, source int64
		digest      string
		definer     bool
	}
	var records []triggerRecord
	err = readRows(ctx, tx, `SELECT t.oid,t.tgrelid,md5(p.prosrc),p.prosecdef
  FROM pg_trigger t JOIN pg_proc p ON p.oid=t.tgfoid JOIN pg_class c ON c.oid=t.tgrelid JOIN pg_namespace n ON n.oid=c.relnamespace
  WHERE NOT t.tgisinternal AND t.tgenabled <> 'D' AND n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'
  AND NOT EXISTS(SELECT 1 FROM pg_depend d WHERE d.classid='pg_proc'::regclass AND d.objid=p.oid AND d.deptype='e')`, nil, func(rows *sql.Rows) error {
		var oid, source int64
		var digest string
		var definer bool
		if err := rows.Scan(&oid, &source, &digest, &definer); err != nil {
			return err
		}
		records = append(records, triggerRecord{oid, source, digest, definer})
		return nil
	})
	if err != nil {
		return err
	}
	for _, record := range records {
		oid, source, digest, definer := record.oid, record.source, record.digest, record.definer
		object, ok := snapshot.Objects[source]
		if !ok {
			snapshot.Blockers = append(snapshot.Blockers, Finding{Role: "policy", Kind: "trigger", ObjectOID: oid, Object: "pg_catalog.pg_trigger", Finding: "blocker", Reason: fmt.Sprintf("pg_trigger row OID %d: missing tgrelid=%d", oid, source)})
			continue
		}
		if !definer && reviewedTriggerBodies[digest] {
			accepted, err := readReviewedInvokerTrigger(ctx, tx, snapshot, oid, digest)
			if err != nil {
				return err
			}
			if accepted {
				continue
			}
		}
		accepted, err := readReviewedAccountTrigger(ctx, tx, snapshot, oid, digest)
		if err != nil {
			return err
		}
		if accepted {
			continue
		}
		accepted, err = readReviewedArticleTrigger(ctx, tx, snapshot, oid, digest)
		if err != nil {
			return err
		}
		if accepted {
			continue
		}
		accepted, err = readReviewedRowCommentDeleteTrigger(ctx, tx, snapshot, oid, digest)
		if err != nil {
			return err
		}
		if accepted {
			continue
		}
		accepted, err = readReviewedLegacyTrigger(ctx, tx, snapshot, oid, source, digest, definer)
		if err != nil {
			return err
		}
		if accepted {
			continue
		}
		snapshot.Blockers = append(snapshot.Blockers, Finding{Role: "policy", Kind: "trigger", ObjectOID: oid, Object: object.Identifier(), Finding: "blocker", Reason: "unreviewed trigger SQL side effects"})
	}
	return nil
}

// The request-actor default reads transaction context only (WL58); compare its
// exact shipped body before treating a default function as side-effect-free.
const reviewedActorDefaultBody = "98854647c6ff3a72f2e7eabfbdf7b379"

func readDefaultFunctionDependencies(ctx context.Context, tx *sql.Tx, snapshot *GrantSnapshot) (err error) {
	defer func() {
		if err != nil {
			err = metadataReaderError("readDefaultFunctionDependencies", err, snapshot.Roles)
		}
	}()
	return readRows(ctx, tx, `SELECT a.oid,a.adrelid,att.attname,p.oid,n.nspname,p.proname,
 p.prosecdef OR (p.proname IN('app_article_opener_defaults','app_article_section_defaults') AND
  (p.pronargs<>0 OR p.prolang<>(SELECT oid FROM pg_language WHERE lanname='sql') OR p.provolatile<>'i'
   OR p.prorettype<>'jsonb'::regtype OR p.proretset OR p.proconfig IS NOT NULL)),md5(p.prosrc)
 FROM pg_attrdef a JOIN pg_attribute att ON att.attrelid=a.adrelid AND att.attnum=a.adnum
 JOIN pg_depend d ON d.classid='pg_attrdef'::regclass AND d.objid=a.oid AND d.refclassid='pg_proc'::regclass
 JOIN pg_proc p ON p.oid=d.refobjid JOIN pg_namespace n ON n.oid=p.pronamespace
 WHERE n.nspname !~ '^pg_' AND n.nspname <> 'information_schema'
 AND EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace ns ON ns.oid=c.relnamespace WHERE c.oid=a.adrelid AND ns.nspname !~ '^pg_' AND ns.nspname<>'information_schema')
 AND NOT EXISTS(SELECT 1 FROM pg_depend extension WHERE extension.classid='pg_proc'::regclass AND extension.objid=p.oid AND extension.deptype='e')`, nil, func(rows *sql.Rows) error {
		var id, source, oid int64
		var column, schema, name, digest string
		var definer bool
		if err := rows.Scan(&id, &source, &column, &oid, &schema, &name, &definer, &digest); err != nil {
			return err
		}
		object, ok := snapshot.Objects[source]
		if !ok {
			snapshot.Blockers = append(snapshot.Blockers, Finding{Role: "policy", Kind: "column", ObjectOID: source, Object: "pg_catalog.pg_attrdef", Column: column, Finding: "blocker", Reason: fmt.Sprintf("pg_attrdef row OID %d: missing adrelid=%d", id, source)})
			return nil
		}
		if schema == "public" && name == "app_request_actor_id" && !definer && digest == reviewedActorDefaultBody {
			return nil
		}
		if schema == "public" && !definer && reviewedArticleDefault(name, digest) {
			return nil
		}
		snapshot.Blockers = append(snapshot.Blockers, Finding{Role: "policy", Kind: "column", ObjectOID: source, Object: object.Identifier(), Column: column, Finding: "blocker", Reason: fmt.Sprintf("unreviewed default SQL function OID %d", oid)})
		return nil
	})
}
