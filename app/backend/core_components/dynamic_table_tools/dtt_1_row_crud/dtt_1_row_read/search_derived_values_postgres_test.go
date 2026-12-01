// search_derived_values_postgres_test.go
// Proves that a search finds no row by values the server derives and decides about later.
// Connects every search surface with a copied card picture and a language embedding's checksum.
// Exists because both are ordinary delivered text columns by their settings.
package dtt_1_row_read

import (
	"slices"
	"testing"

	backend "easelect/backend/core_components"
)

func TestASearchDoesNotUseDerivedValuesPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	searchScopeOfflineProvider(t)
	baselineExec(t, owner, `
CREATE TABLE system_foreign_key_relations_1_m(id integer, source_table_uid integer, target_table_uid integer, source_column_name text, target_insert_specs jsonb);
GRANT SELECT ON system_foreign_key_relations_1_m TO wl58_reader;
ALTER TABLE search_scope_rows ADD cached_image text, ADD picture_note text, ADD host_row_id integer, ADD language_code text, ADD content_md5 text, ADD embedding vector;
INSERT INTO system_column_details(table_uid,column_uid,column_name,co_number,hide_everywhere,client_delivery_mode)
 SELECT 405, 4050+attnum, attname, attnum, false, 'include' FROM pg_attribute
 WHERE attrelid='search_scope_rows'::regclass AND attname IN ('cached_image','picture_note','host_row_id','language_code','content_md5','embedding');
GRANT SELECT(cached_image,picture_note,host_row_id,language_code,content_md5,embedding) ON search_scope_rows TO wl58_reader;
UPDATE search_scope_rows SET search_vector_simple=NULL, cached_image='405_5_lakeside.png', picture_note='meadow', content_md5='checksum5' WHERE id=5`)
	searchScopeClearCaches()
	for surface, chosen := range searchScopeSurfaces {
		if surface == searchScopeVectorSurface || len(chosen.params) > 0 && chosen.params.Get("stream") == "" {
			continue
		}
		for _, reader := range append(slices.Clone(searchScopeOrdinaryReaders), searchScopeAdministrator) {
			for term, ordinary := range map[string]bool{"405_5_lakeside.png": false, "lakeside": false, "checksum5": false, "checks": false, "meadow": true} {
				found := slices.Contains(searchScopeRows(t, searchScopeRequest(t, surface, reader, term)), 5)
				want := ordinary || reader == searchScopeAdministrator
				if found != want {
					t.Errorf("%s, %s: %q found row 5: %t, want %t", chosen.name, reader.name, term, found, want)
				}
			}
		}
	}
	// The name is withheld only in a language embedding table, which holds vectors.
	baselineExec(t, owner, `ALTER TABLE search_scope_rows ALTER embedding TYPE text`)
	searchScopeClearCaches()
	if rows := searchScopeRows(t, searchScopeRequest(t, 0, searchScopeOrdinaryReaders[0], "checksum5")); !slices.Contains(rows, 5) {
		t.Error("an ordinary dataset's own content_md5 field is no longer searchable", rows)
	}
}

// The copied picture is left out of the words only: it withholds nothing from AI matches.
func TestACopiedPictureKeepsAIMatchesPostgres(t *testing.T) {
	owner := searchScopePostgres(t)
	baselineExec(t, owner, `
CREATE TABLE pictured_rows(id integer PRIMARY KEY, title text, cached_image text);
INSERT INTO system_db_tables(table_uid,table_name) VALUES(406,'pictured_rows');
INSERT INTO system_column_details(table_uid,column_uid,column_name,co_number,hide_everywhere,client_delivery_mode)
 SELECT 406, 4060+attnum, attname, attnum, false, 'include' FROM pg_attribute WHERE attrelid='pictured_rows'::regclass AND attnum>0;
GRANT SELECT ON pictured_rows TO wl58_reader`)
	document, err := resolveDeliveredSearchDocument(backend.DbGuest, "pictured_rows")
	if err != nil || document.withheldText || !slices.Equal(document.columns, []string{"id", "title"}) {
		t.Errorf("document: %+v %v", document, err)
	}
}
