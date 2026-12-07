// related_relation_delivery_postgres_test.go
// Proves that related rows do not tell the value of a relation column the reader does not receive.
// Connects the real related-rows handler with every delivery setting, direction and kind of reader.
// Exists because two rows listed as related give the column away without naming it.
package dtt_1_row_read

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"easelect/backend/core_components/dataset_kinds"
	"easelect/backend/core_components/dbutils"
)

func relatedDeliveryAnswer(t *testing.T, actor dbutils.RequestActorContext, child string) (map[string]RelatedTableResult, string) {
	t.Helper()
	for _, dataset := range []string{"parent_rows", "note_rows", "holder_rows", "parent_rows_assets", "parent_rows_documents"} {
		InvalidateSchemaCache(dataset)
	}
	dataset_kinds.InvalidateAll()
	request := httptest.NewRequest("POST", "/api/fetch-dynamic-children?dataset=parent_rows",
		strings.NewReader(fmt.Sprintf(`{"parent_dataset":"parent_rows","parent_pk_value":"3","child_table":%q}`, child)))
	request = request.WithContext(dbutils.SetRequestActorContext(request.Context(), actor))
	response := httptest.NewRecorder()
	GetDynamicRelatedItemsHandler(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body)
	}
	var body struct {
		Children []RelatedTableResult `json:"child_tables"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	related := map[string]RelatedTableResult{}
	for _, table := range body.Children {
		related[table.Table_name] = table
	}
	return related, response.Body.String()
}

func relatedDeliveryPostgres(t *testing.T) *galleryPictureFileProof {
	t.Helper()
	proof := galleryPictureFilePostgres(t)
	baselineExec(t, proof.owner, `
ALTER TABLE note_rows ADD created text, ADD updated text; UPDATE note_rows SET created='c'||id, updated='u'||id;
ALTER TABLE holder_rows ADD created text, ADD updated text; UPDATE holder_rows SET created='c', updated='u';
INSERT INTO system_user_group_memberships VALUES (2, 1);
UPDATE system_users SET admin_access_allowed = true WHERE id = 2;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO gallery_guest, wl58_reader;`)
	previous := resolveCurrentUserRole
	resolveCurrentUserRole = func(user int) (string, error) {
		return map[int]string{1: "guest", 2: "admin"}[user] + map[bool]string{true: "basic"}[user > 2], nil
	}
	t.Cleanup(func() { resolveCurrentUserRole = previous })
	return proof
}

var relatedDeliveryReaders = []struct {
	name          string
	actor         dbutils.RequestActorContext
	administrator bool
}{
	{"visitor", dbutils.NewRequestActorContext(1, "guest"), false}, {"signed-in", dbutils.NewRequestActorContext(44, "basic"), false},
	{"former administrator", dbutils.NewRequestActorContext(44, "admin"), false}, {"administrator", dbutils.NewRequestActorContext(2, "admin"), true},
}

// The gallery (22) and the documents (23) are the parent row's own files; the notes (25)
// refer to it, and it refers to its holder (24).
func TestRelatedRowsFollowOnlyDeliveredColumnsPostgres(t *testing.T) {
	proof := relatedDeliveryPostgres(t)
	for _, setting := range []struct {
		hidden, mode string
		withheld     bool
	}{{"false", "include", false}, {"true", "include", true}, {"false", "server_only", true}, {"NULL", "NULL", false}} {
		mode := "'" + setting.mode + "'"
		if setting.mode == "NULL" {
			mode = "NULL"
		}
		baselineExec(t, proof.owner, fmt.Sprintf(`
DELETE FROM system_column_details WHERE column_name IN ('parent_rows_id','holder_id');
INSERT INTO system_column_details(table_uid,column_name,hide_everywhere,client_delivery_mode)
 SELECT d.uid, d.name, %s, %s FROM (VALUES (20,'holder_id'),(22,'parent_rows_id'),(23,'parent_rows_id'),(25,'parent_rows_id')) d(uid,name)`, setting.hidden, mode))
		for _, reader := range relatedDeliveryReaders {
			for _, child := range []string{"", "note_rows", "holder_rows", "parent_rows_assets", "parent_rows_documents"} {
				related, body := relatedDeliveryAnswer(t, reader.actor, child)
				follows := reader.administrator || !setting.withheld
				for dataset, want := range map[string]bool{"note_rows": follows, "holder_rows": follows, "parent_rows_assets": true, "parent_rows_documents": true} {
					want = want && (child == "" || child == dataset)
					if _, listed := related[dataset]; listed != want {
						t.Errorf("hidden=%s mode=%s, %s, asked %q: %s listed: %t, want %t", setting.hidden, setting.mode, reader.name, child, dataset, listed, want)
					}
				}
				if !follows && (strings.Contains(body, "note_rows") || strings.Contains(body, "holder_rows") || strings.Contains(body, "Holder")) {
					t.Errorf("hidden=%s mode=%s, %s: the answer names the relation: %s", setting.hidden, setting.mode, reader.name, body)
				}
			}
		}
	}
}

func TestRelatedRowsHoldOnlyDeliveredTimesPostgres(t *testing.T) {
	proof := relatedDeliveryPostgres(t)
	for _, setting := range []struct {
		hidden, mode string
		withheld     bool
	}{{"false", "include", false}, {"true", "include", true}, {"false", "server_only", true}} {
		baselineExec(t, proof.owner, fmt.Sprintf(`
DELETE FROM system_column_details WHERE column_name='created' AND table_uid IN (24,25);
INSERT INTO system_column_details(table_uid,column_name,hide_everywhere,client_delivery_mode)
 SELECT uid, 'created', %s, '%s' FROM (VALUES (24),(25)) d(uid)`, setting.hidden, setting.mode))
		for _, reader := range relatedDeliveryReaders {
			for _, dataset := range []string{"note_rows", "holder_rows"} {
				related, _ := relatedDeliveryAnswer(t, reader.actor, dataset)
				if len(related[dataset].Rows) != 1 {
					t.Fatalf("%s, %s: rows missing: %v", reader.name, dataset, related)
				}
				row := related[dataset].Rows[0]
				_, created := row["created"]
				if _, updated := row["updated"]; created == setting.withheld || !updated {
					t.Errorf("hidden=%s mode=%s, %s, %s: %v", setting.hidden, setting.mode, reader.name, dataset, row)
				}
			}
		}
	}
}

// A gallery known by its columns alone is the row's own files as well.
func TestRelatedRowsKeepAGalleryWithoutUploadSettingsPostgres(t *testing.T) {
	proof := relatedDeliveryPostgres(t)
	baselineExec(t, proof.owner, `UPDATE system_foreign_key_relations_1_m SET target_insert_specs='{}' WHERE source_table_uid=22;
DELETE FROM system_column_details WHERE table_uid=22 AND column_name='parent_rows_id';
INSERT INTO system_column_details(table_uid,column_name,hide_everywhere,client_delivery_mode) VALUES (22,'parent_rows_id',true,'include')`)
	for _, reader := range relatedDeliveryReaders {
		if related, body := relatedDeliveryAnswer(t, reader.actor, ""); len(related["parent_rows_assets"].Rows) == 0 {
			t.Errorf("%s: the gallery is gone: %s", reader.name, body)
		}
	}
}

// A dataset whose columns cannot be listed is left out; the files stay.
func TestRelatedRowsWithUnreadableDeliverySettingsPostgres(t *testing.T) {
	proof := relatedDeliveryPostgres(t)
	closed := proof.guest
	_ = closed.Close()
	relations := []FKInfo{{Referencing_table: "note_rows", Referencing_column: "parent_rows_id"}}
	if kept := deliverableIncomingRelations(closed, relations, "parent_rows", nil, searchReader{"guest", 1}); len(kept) != 0 {
		t.Error("kept", kept)
	}
	if kept := deliverableIncomingRelations(proof.reader, relations, "parent_rows", nil, searchReader{"guest", 1}); len(kept) != 1 {
		t.Error("the fixture's relation must be readable", kept)
	}
}
