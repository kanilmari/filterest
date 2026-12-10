// media_library_test.go
// Exercises strict paths, rollback-safe copying, and the media API against disposable PostgreSQL.
// Between real filesystem boundaries, registered dataset permissions, and per-row usages.
// Exists to verify retention and revocation without touching an operator database.
package media_library

import (
	"context"
	"database/sql"
	"easelect/backend/core_components/dbutils"
	read "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_read"
	links "easelect/backend/core_components/dynamic_table_tools/dtt_asset_linking"
	"easelect/backend/core_components/runtimepaths"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"easelect/backend/core_components/administrator_rule/administratorruletest"
)

const testAssetID = "174668a1-2efa-45a6-aa6c-d8a4ee8ec069"

func seedImage(t *testing.T, root string) {
	t.Helper()
	p := filepath.Join(root, "101/1/original")
	if e := os.MkdirAll(p, 0750); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(p, "101_1_9.png"), []byte("test image contents"), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestCopyRetainsOriginalAndRollbackOnlyRemovesItsOwnFiles(t *testing.T) {
	root := t.TempDir()
	seedImage(t, root)
	rel := relation{ID: 17, ParentUID: 101}
	src := source{ID: 9, ParentID: 1, Reference: "101_1_9.png"}
	copy, e := copyAsset(root, rel, src, testAssetID)
	if e != nil {
		t.Fatal(e)
	}
	if copy.Hash == "" {
		t.Fatal("missing hash")
	}
	if _, e = os.Stat(filepath.Join(root, "101/1/original/101_1_9.png")); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(root, "media", testAssetID, "original", "image.png")); e != nil {
		t.Fatal(e)
	}
	copy.Cleanup()
	if _, e = os.Stat(filepath.Join(root, "media", testAssetID)); !os.IsNotExist(e) {
		t.Fatal("rollback folder retained")
	}
	if _, e = os.Stat(filepath.Join(root, "101/1/original/101_1_9.png")); e != nil {
		t.Fatal("original removed")
	}
}
func TestCopyRejectsSymlinkAndForeignParent(t *testing.T) {
	root := t.TempDir()
	seedImage(t, root)
	original := filepath.Join(root, "101/1/original/101_1_9.png")
	os.Remove(original)
	target := filepath.Join(t.TempDir(), "private.png")
	os.WriteFile(target, []byte("private"), 0600)
	if e := os.Symlink(target, original); e != nil {
		t.Fatal(e)
	}
	rel := relation{ID: 17, ParentUID: 101}
	src := source{ID: 9, ParentID: 1, Reference: "101_1_9.png"}
	if _, e := copyAsset(root, rel, src, testAssetID); e == nil {
		t.Fatal("followed symlink")
	}
	if _, _, e := legacyLocation(rel, source{ParentID: 1, Reference: "101/2/original/image.png"}); e == nil {
		t.Fatal("accepted foreign parent")
	}
	if _, _, e := legacyLocation(rel, source{ParentID: 1, Reference: "https://outside/image.png"}); e == nil {
		t.Fatal("accepted remote")
	}
}

// linkedStorageRoot returns a storage root that is a link to a real folder holding the seeded
// image, as a native installation can reach its storage, and that real folder.
func linkedStorageRoot(t *testing.T) (string, string) {
	t.Helper()
	realRoot := t.TempDir()
	seedImage(t, realRoot)
	root := filepath.Join(t.TempDir(), "storage")
	if e := os.Symlink(realRoot, root); e != nil {
		t.Fatal(e)
	}
	return root, realRoot
}

// Copying a picture into the library works when the configured storage root is a link.
func TestCopyWorksThroughALinkedStorageRoot(t *testing.T) {
	root, realRoot := linkedStorageRoot(t)
	rel := relation{ID: 17, ParentUID: 101}
	src := source{ID: 9, ParentID: 1, Reference: "101_1_9.png"}
	copied, e := copyAsset(root, rel, src, testAssetID)
	if e != nil {
		t.Fatalf("copy through a linked storage root: %v", e)
	}
	got, e := os.ReadFile(filepath.Join(realRoot, "media", testAssetID, "original", "image.png"))
	if e != nil || string(got) != "test image contents" {
		t.Fatalf("library copy = %q, %v", got, e)
	}
	copied.Cleanup()
	if _, e = os.Stat(filepath.Join(realRoot, "101/1/original/101_1_9.png")); e != nil {
		t.Fatal("original removed")
	}
}

// Only the configured root is resolved. A link to a file or a folder anywhere below it is
// still refused, and a path that climbs with .., is absolute or is not clean opens nothing,
// although every target here exists.
func TestContainedFileFollowsNoLinkBelowTheRoot(t *testing.T) {
	root, realRoot := linkedStorageRoot(t)
	outside := t.TempDir()
	private := filepath.Join(outside, "2", "original", "101_2_3.png")
	if e := os.MkdirAll(filepath.Dir(private), 0750); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(private, []byte("private"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(private, filepath.Join(realRoot, "101/1/original/linked.png")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(filepath.Join(outside, "2"), filepath.Join(realRoot, "101/2")); e != nil {
		t.Fatal(e)
	}
	file, e := containedFile(root, "101/1/original/101_1_9.png")
	if e != nil {
		t.Fatalf("a plain file below a linked root: %v", e)
	}
	file.Close()
	for _, relative := range []string{
		"101/1/original/linked.png",
		"101/2/original/101_2_3.png",
		"../" + filepath.Base(outside) + "/2/original/101_2_3.png",
		"101/../../" + filepath.Base(outside) + "/2/original/101_2_3.png",
		private,
		"./101/1/original/101_1_9.png",
		"101//1/original/101_1_9.png",
		"",
	} {
		if file, e := containedFile(root, relative); e == nil {
			file.Close()
			t.Errorf("opened %q", relative)
		}
	}
}
func TestSelectionsAreRemovedBeforeOrdinaryRowInsert(t *testing.T) {
	payload := map[string]interface{}{"title": "Keep", "_existingImages": []map[string]interface{}{{"relation_id": 17, "source_row_id": 9}}}
	got, e := TakeSelections(payload)
	if e != nil || len(got) != 1 || got[0].SourceRowID != 9 {
		t.Fatal(got, e)
	}
	if _, ok := payload["_existingImages"]; ok {
		t.Fatal("reserved column retained")
	}
	if payload["title"] != "Keep" {
		t.Fatal("row data changed")
	}
	for _, raw := range []interface{}{map[string]int{"source_row_id": 9}, []map[string]int{{"relation_id": -1, "source_row_id": 9}}, []map[string]int{{"relation_id": 17, "source_row_id": 9}, {"relation_id": 17, "source_row_id": 9}}} {
		if _, e := TakeSelections(map[string]interface{}{"_existingImages": raw}); e == nil {
			t.Fatal("accepted invalid selection")
		}
	}
}
func disposableDB(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("FILTEREST_TEST_DISPOSABLE_POSTGRES") != "1" {
		t.Skip("set FILTEREST_TEST_DISPOSABLE_POSTGRES=1")
	}
	root := t.TempDir()
	socket := filepath.Join(root, "socket")
	os.Mkdir(socket, 0700)
	bin := "/usr/lib/postgresql/16/bin/"
	run := func(name string, args ...string) {
		t.Helper()
		if b, e := exec.Command(bin+name, args...).CombinedOutput(); e != nil {
			t.Fatalf("%s: %v %s", name, e, b)
		}
	}
	run("initdb", "-D", filepath.Join(root, "db"), "-A", "trust", "-U", "test_owner", "--no-locale", "--encoding=UTF8")
	run("pg_ctl", "-D", filepath.Join(root, "db"), "-l", filepath.Join(root, "pg.log"), "-o", "-h '' -k '"+socket+"' -p 15459", "-w", "start")
	t.Cleanup(func() {
		exec.Command(bin+"pg_ctl", "-D", filepath.Join(root, "db"), "-m", "fast", "-w", "stop").CombinedOutput()
	})
	db, e := sql.Open("postgres", "host="+socket+" port=15459 user=test_owner dbname=postgres sslmode=disable")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	administratorruletest.Install(t, db)
	return db
}

const fixtureSchema = `
CREATE TABLE system_lang_keys(id bigserial PRIMARY KEY,lang_key text UNIQUE,fi text,en text,creation_spec text,updated timestamptz);
CREATE TABLE system_lang_key_translations(lang_key_id bigint,language_code text,translation text,source_kind text,review_status text,updated timestamptz,UNIQUE(lang_key_id,language_code));
CREATE TABLE system_lang_key_sources(lang_key_id bigint,source_type text,source_high text,source_low text,usage_explanation text,last_seen date,UNIQUE(lang_key_id,source_type,source_high));
CREATE TABLE system_db_version(version text,description text);
CREATE TABLE system_db_tables(table_uid bigint PRIMARY KEY,table_name text,schema_name text);
CREATE TABLE system_column_details(table_uid bigint,column_name text,must_be_true_unless_own boolean);
CREATE TABLE system_foreign_key_relations_1_m(id bigint PRIMARY KEY,source_table_uid bigint,target_table_uid bigint,source_column_name text,target_insert_specs jsonb);
CREATE TABLE system_permission_actions(id bigint PRIMARY KEY,action_key text,enabled boolean DEFAULT true,scope_type text DEFAULT 'row');
CREATE TABLE system_row_access_rules(table_uid bigint,action_id bigint,row_id bigint DEFAULT 1,user_id bigint DEFAULT 2,group_id bigint,effect text DEFAULT 'deny',valid_from timestamptz DEFAULT now(),valid_until timestamptz);
CREATE TABLE system_row_group_memberships(table_uid bigint);
-- disabled mirrors the real column: the permission check reads it, so a
-- fixture without it would pass for a reason production does not share.
CREATE TABLE system_functions(id bigint PRIMARY KEY,url_route_endpoint text,disabled boolean DEFAULT false);
CREATE TABLE system_group_table_func_rights(user_group_id bigint,function_id bigint,target_table_uid bigint);
CREATE TABLE system_user_group_memberships(user_id bigint,group_id bigint);
CREATE TABLE specimen_parent(id bigint PRIMARY KEY,cached_image text);
CREATE TABLE specimen_media(id bigint GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,parent_id bigint REFERENCES specimen_parent(id) ON DELETE CASCADE,
 filename text,asset_kind text,original_name text,mime_type text,size_bytes bigint,title jsonb,description jsonb,sort_order int DEFAULT 0,is_primary boolean DEFAULT false,created timestamptz DEFAULT now());
INSERT INTO system_db_tables VALUES(101,'specimen_parent','public'),(102,'specimen_media','public');
INSERT INTO system_permission_actions(id,action_key) VALUES(1,'read'),(2,'update'),(3,'delete');
INSERT INTO system_functions VALUES(1,'/api/get-results'),(2,'/api/update-row'),(3,'/api/add-row-multipart'),(4,'/api/delete-rows');
INSERT INTO system_group_table_func_rights SELECT 7,id,uid FROM system_functions CROSS JOIN (VALUES(101),(102)) AS u(uid);
INSERT INTO system_user_group_memberships VALUES(2,7),(1,7);
INSERT INTO specimen_parent VALUES(1,'101_1_9.png'),(2,NULL),(3,NULL);
INSERT INTO specimen_media(id,parent_id,filename,asset_kind,original_name,mime_type,size_bytes,title,description)
 VALUES(9,1,'101_1_9.png','image','Original.png','image/png',19,'{"fi":"Kuva","en":"Image"}','{"fi":"Selite","en":"Caption"}');
SELECT setval(pg_get_serial_sequence('specimen_media','id'),10);
`

// This real-PG test covers the supported ordinary dataset. It intentionally
// refuses every row-dependent policy instead of emulating a broader ACL engine.
func TestDisposableAttachReadRepeatDetachRevocationAndRollbackPostgres(t *testing.T) {
	db := disposableDB(t)
	execSQL := func(sql string, args ...interface{}) {
		t.Helper()
		if _, e := db.Exec(sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	execSQL(fixtureSchema)
	canonicalResolver, e := os.ReadFile("../../../server_tools/migrations/20260902000004_finalize_row_access_fail_closed_defaults.sql")
	if e != nil {
		t.Fatal(e)
	}
	resolverText := string(canonicalResolver)
	begin := strings.Index(resolverText, "CREATE OR REPLACE FUNCTION public.resolve_effective_row_access(")
	end := strings.Index(resolverText[begin:], "$$;") + 3
	execSQL(resolverText[begin : begin+end])

	specs, _ := json.Marshal(links.BuildTargetInsertSpecs(links.BuildImageFileUploadConfig("specimen_parent", 10, []string{"png"})))
	execSQL("INSERT INTO system_foreign_key_relations_1_m VALUES(17,102,101,'parent_id',$1)", string(specs))
	migration, e := os.ReadFile("../../../server_tools/migrations/20260908000006_add_media_asset_registry.sql")
	if e != nil {
		t.Fatal(e)
	}
	execSQL(string(migration))
	execSQL(string(migration))
	root := t.TempDir()
	seedImage(t, root)
	actor := dbutils.NewRequestActorContext(2, "basic")
	apply := func(parent int64, commit bool) (Result, error) {
		lt := dbutils.NewLazyTx(db)
		ctx := dbutils.SetLazyTx(context.Background(), lt)
		tx, e := lt.Begin()
		if e != nil {
			return Result{}, e
		}
		result, e := Attach(ctx, tx, root, actor, Request{Dataset: "specimen_parent", RelationID: 17, SourceRowID: 9, ParentRowID: parent})
		if e != nil || !commit {
			lt.Rollback()
		} else {
			e = lt.Commit()
		}
		return result, e
	}

	deniedTx := dbutils.NewLazyTx(db)
	deniedCtx := dbutils.SetLazyTx(context.Background(), deniedTx)
	tx0, _ := deniedTx.Begin()
	tx0.Exec("INSERT INTO specimen_parent VALUES(99,NULL)")
	_, err0 := Attach(deniedCtx, tx0, root, actor, Request{Dataset: "wrong_dataset", RelationID: 17, SourceRowID: 9, ParentRowID: 99})
	if err0 == nil {
		t.Fatal("cross-dataset source admitted")
	}
	deniedTx.Rollback()
	var partial bool
	db.QueryRow("SELECT EXISTS(SELECT 1 FROM specimen_parent WHERE id=99)").Scan(&partial)
	if partial {
		t.Fatal("failed create retained parent")
	}
	first, e := apply(2, true)
	if e != nil {
		t.Fatal("attach", e)
	}
	if !AuthorizeStorageRead(db, actor, first.AssetID, "image.png") {
		t.Fatal("new image unreadable")
	}
	if !AuthorizeStorageRead(db, dbutils.NewRequestActorContext(1, "guest"), first.AssetID, "image.png") {
		t.Fatal("guest with identical dataset rights denied")
	}

	execSQL("CREATE ROLE media_reader")
	execSQL("GRANT USAGE ON SCHEMA public TO media_reader")
	execSQL("GRANT SELECT ON ALL TABLES IN SCHEMA public TO media_reader")
	execSQL("REVOKE SELECT ON specimen_media FROM media_reader")
	execSQL("GRANT SELECT(id,parent_id,asset_kind,original_name,mime_type,size_bytes,title,description,sort_order,is_primary,created) ON specimen_media TO media_reader")
	readTx, _ := db.Begin()
	readTx.Exec("SET LOCAL ROLE media_reader")
	if AuthorizeStorageRead(readTx, actor, first.AssetID, "image.png") {
		t.Fatal("hidden filename column allowed")
	}
	readTx.Rollback()
	execSQL("GRANT SELECT(filename) ON specimen_media TO media_reader")
	readTx, _ = db.Begin()
	readTx.Exec("SET LOCAL ROLE media_reader")
	if !AuthorizeStorageRead(readTx, actor, first.AssetID, "image.png") {
		t.Fatal("ordinary reader with complete column grants denied")
	}
	readTx.Rollback()
	repeat, e := apply(2, true)
	if e != nil || !repeat.Unchanged || repeat.UsageRowID != first.UsageRowID {
		t.Fatal("repeat duplicated", repeat, e)
	}
	var text string
	db.QueryRow("SELECT title->>'fi'||':'||(description->>'en') FROM specimen_media WHERE id=$1", first.UsageRowID).Scan(&text)
	if text != "Kuva:Caption" {
		t.Fatal("captions not preserved", text)
	}
	second, e := apply(3, true)
	if e != nil {
		t.Fatal(e)
	}
	execSQL("INSERT INTO system_row_access_rules(table_uid,action_id) VALUES(101,1)")
	responseRows := []map[string]interface{}{{"cached_image": first.URL, "cached_image_title": "derived caption", "cached_image_metadata_json": "derived metadata", "title": "Own title", "description": "Own description"}}
	read.FilterIndependentMediaRows(db, actor, responseRows)
	if responseRows[0]["cached_image"] != nil || responseRows[0]["cached_image_title"] != nil || responseRows[0]["cached_image_metadata_json"] != nil {
		t.Fatal("revoked cached image metadata exposed")
	}
	if responseRows[0]["title"] != "Own title" || responseRows[0]["description"] != "Own description" {
		t.Fatal("authored content removed")
	}

	if AuthorizeStorageRead(db, actor, first.AssetID, "image.png") {
		t.Fatal("row read policy failed to revoke even admin")
	}
	if _, e = apply(2, true); !errors.Is(e, ErrUnsupported) {
		t.Fatal("unsupported audience attach allowed", e)
	}
	execSQL("DELETE FROM system_row_access_rules")
	execSQL("DELETE FROM system_group_table_func_rights WHERE target_table_uid=101 AND function_id=1")
	if AuthorizeStorageRead(db, actor, first.AssetID, "image.png") {
		t.Fatal("dataset ACL revocation ignored")
	}
	execSQL("INSERT INTO system_group_table_func_rights VALUES(7,1,101)")
	execSQL("UPDATE system_foreign_key_relations_1_m SET source_column_name='other' WHERE id=17")
	if AuthorizeStorageRead(db, actor, first.AssetID, "image.png") {
		t.Fatal("relation drift admitted")
	}
	execSQL("UPDATE system_foreign_key_relations_1_m SET source_column_name='parent_id' WHERE id=17")
	lt := dbutils.NewLazyTx(db)
	ctx := dbutils.SetLazyTx(context.Background(), lt)
	tx, _ := lt.Begin()
	if e = Detach(ctx, tx, actor, Request{Dataset: "specimen_parent", RelationID: 17, ParentRowID: 2, AssetID: first.AssetID}); e != nil {
		lt.Rollback()
		t.Fatal("detach", e)
	}
	if e = lt.Commit(); e != nil {
		t.Fatal(e)
	}
	if !AuthorizeStorageRead(db, actor, first.AssetID, "image.png") {
		t.Fatal("other usage disappeared")
	}
	execSQL("DELETE FROM specimen_parent WHERE id=1")
	if !AuthorizeStorageRead(db, actor, first.AssetID, "image.png") {
		t.Fatal("source deletion broke reused image")
	}
	if _, e = os.Stat(filepath.Join(root, "media", first.AssetID, "original", "image.png")); e != nil {
		t.Fatal("shared file removed", e)
	}
	execSQL("DELETE FROM specimen_media WHERE id=$1", second.UsageRowID)
	if AuthorizeStorageRead(db, actor, first.AssetID, "image.png") {
		t.Fatal("stale usage authorized")
	}
	// A separate source gives rollback a new physical identity. No orphan survives a normal rollback.
	execSQL("INSERT INTO specimen_parent VALUES(1,NULL)")
	execSQL("INSERT INTO specimen_media(id,parent_id,filename,asset_kind) VALUES(9,1,'101_1_9.png','image')")
	entries, _ := os.ReadDir(filepath.Join(root, "media"))
	before := len(entries)
	os.WriteFile(filepath.Join(root, "101/1/original/101_1_9.png"), []byte("new file revision"), 0600)
	rolled, e := apply(2, false)
	if e != nil {
		t.Fatal("rollback setup", e)
	}
	entries, _ = os.ReadDir(filepath.Join(root, "media"))
	if len(entries) != before {
		t.Fatal("rollback leaked copy")
	}
	if AuthorizeStorageRead(db, actor, rolled.AssetID, "image.png") {
		t.Fatal("rolled back usage readable")
	}
}

// A parent whose preview is the only reference to its own stored picture keeps
// that picture as a gallery row through Attach, gets it back as the preview on
// Detach, and a parent without a preview returns to having none.
func TestDisposableAttachDetachKeepsAnOnlyCopyPreviewPostgres(t *testing.T) {
	db := disposableDB(t)
	execSQL := func(sql string, args ...interface{}) {
		t.Helper()
		if _, e := db.Exec(sql, args...); e != nil {
			t.Fatal(e)
		}
	}
	execSQL(fixtureSchema)
	canonicalResolver, e := os.ReadFile("../../../server_tools/migrations/20260902000004_finalize_row_access_fail_closed_defaults.sql")
	if e != nil {
		t.Fatal(e)
	}
	resolverText := string(canonicalResolver)
	begin := strings.Index(resolverText, "CREATE OR REPLACE FUNCTION public.resolve_effective_row_access(")
	end := strings.Index(resolverText[begin:], "$$;") + 3
	execSQL(resolverText[begin : begin+end])
	specs, _ := json.Marshal(links.BuildTargetInsertSpecs(links.BuildImageFileUploadConfig("specimen_parent", 10, []string{"png"})))
	execSQL("INSERT INTO system_foreign_key_relations_1_m VALUES(17,102,101,'parent_id',$1)", string(specs))
	migration, e := os.ReadFile("../../../server_tools/migrations/20260908000006_add_media_asset_registry.sql")
	if e != nil {
		t.Fatal(e)
	}
	execSQL(string(migration))

	// The guard looks for the kept picture under the configured storage root.
	originalPaths := runtimepaths.Current()
	t.Cleanup(func() { _ = runtimepaths.Configure(originalPaths) })
	installation := t.TempDir()
	paths, e := runtimepaths.Resolve(filepath.Join(installation, "app"), installation, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = runtimepaths.Configure(paths); e != nil {
		t.Fatal(e)
	}
	root := paths.StorageRoot
	seedImage(t, root)
	if e = os.MkdirAll(filepath.Join(root, "101/4/original"), 0750); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, "101/4/original/101_4_4.png"), []byte("only copy"), 0600); e != nil {
		t.Fatal(e)
	}
	execSQL("INSERT INTO specimen_parent VALUES(4,'101_4_4.png')")

	actor := dbutils.NewRequestActorContext(2, "basic")
	inTransaction := func(work func(ctx context.Context, tx *sql.Tx) error) {
		t.Helper()
		lt := dbutils.NewLazyTx(db)
		ctx := dbutils.SetLazyTx(context.Background(), lt)
		tx, e := lt.Begin()
		if e != nil {
			t.Fatal(e)
		}
		if e = work(ctx, tx); e != nil {
			lt.Rollback()
			t.Fatal(e)
		}
		if e = lt.Commit(); e != nil {
			t.Fatal(e)
		}
	}
	preview := func(parent int64) string {
		t.Helper()
		var value sql.NullString
		if e := db.QueryRow("SELECT cached_image FROM specimen_parent WHERE id=$1", parent).Scan(&value); e != nil {
			t.Fatal(e)
		}
		return value.String
	}

	// An attached library picture is a new gallery row: it goes after the row's other
	// pictures, so it becomes the card picture only on a row without one (K120).
	wantAfterAttach := map[int64]func(Result) string{
		4: func(Result) string { return "101_4_4.png" },
		2: func(attached Result) string { return attached.URL },
	}
	for _, parent := range []int64{4, 2} {
		var attached Result
		inTransaction(func(ctx context.Context, tx *sql.Tx) error {
			var e error
			attached, e = Attach(ctx, tx, root, actor, Request{Dataset: "specimen_parent", RelationID: 17, SourceRowID: 9, ParentRowID: parent})
			return e
		})
		if got, want := preview(parent), wantAfterAttach[parent](attached); got != want {
			t.Fatalf("parent %d preview after attach = %q, want %q", parent, got, want)
		}
		inTransaction(func(ctx context.Context, tx *sql.Tx) error {
			return Detach(ctx, tx, actor, Request{Dataset: "specimen_parent", RelationID: 17, ParentRowID: parent, AssetID: attached.AssetID})
		})
	}

	if got := preview(4); got != "101_4_4.png" {
		t.Fatalf("parent 4 preview after detach = %q, want its own 101_4_4.png", got)
	}
	var kept int
	if e := db.QueryRow("SELECT count(*) FROM specimen_media WHERE parent_id=4 AND filename='101_4_4.png'").Scan(&kept); e != nil {
		t.Fatal(e)
	}
	if kept != 0 {
		t.Fatalf("gallery rows for 101_4_4.png = %d, want none: the card picture was never replaced, so nothing needed keeping", kept)
	}
	if got := preview(2); got != "" {
		t.Fatalf("parent 2 preview after detach = %q, want none as before", got)
	}
}
