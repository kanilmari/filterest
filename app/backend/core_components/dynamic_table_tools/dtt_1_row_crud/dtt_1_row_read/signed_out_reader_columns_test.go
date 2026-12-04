// signed_out_reader_columns_test.go
// Proves a signed-out visitor loses the creator and owner columns, and nobody else does.
// Between the GetResults column rule and the dataset's actor-column marks.
// Guards the Fintravel finding where system_about delivered created_by and owner_id to visitors.
package dtt_1_row_read

import (
	"database/sql/driver"
	"reflect"
	"strings"
	"testing"

	"easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/row_mutation_policy"
)

func signedOutReaderFixture() (row_mutation_policy.RowActorColumns, map[string]bool, []UserColumnSetting) {
	marks := row_mutation_policy.RowActorColumns{"created_by": "creator", "owner_id": "owner"}
	grants := map[string]bool{"id": true, "title": true, "created_by": true, "owner_id": true, "created": true}
	settings := []UserColumnSetting{
		{ColumnName: "title", SortOrder: 1},
		{ColumnName: "created_by", SortOrder: 2},
		{ColumnName: "owner_id", SortOrder: 3},
		{ColumnName: "created", SortOrder: 4},
	}
	return marks, grants, settings
}

func TestSignedOutReaderLosesCreatorAndOwnerColumns(t *testing.T) {
	marks, grants, settings := signedOutReaderFixture()
	cached := append([]UserColumnSetting(nil), settings...)

	got := omitRowActorColumnsForSignedOutReader(1, marks, grants, settings)

	if names := settingNames(got); !reflect.DeepEqual(names, []string{"title", "created"}) {
		t.Fatalf("signed-out reader settings = %v, want title and created only", names)
	}
	// Neither selectable nor usable as a filter or sort: the grant itself is gone.
	for _, column := range []string{"created_by", "owner_id"} {
		if grants[column] {
			t.Fatalf("signed-out reader still holds the %s grant", column)
		}
	}
	if !grants["title"] || !grants["id"] || !grants["created"] {
		t.Fatalf("ordinary grants were removed: %v", grants)
	}
	// The settings may come from the per-user cache; the cached slice stays whole.
	if !reflect.DeepEqual(settings, cached) {
		t.Fatalf("cached settings were changed: %v", settings)
	}
}

func TestSignedInReaderKeepsCreatorAndOwnerColumns(t *testing.T) {
	marks, grants, settings := signedOutReaderFixture()

	got := omitRowActorColumnsForSignedOutReader(42, marks, grants, settings)

	if !reflect.DeepEqual(got, settings) || !grants["created_by"] || !grants["owner_id"] {
		t.Fatalf("a signed-in reader lost actor columns: settings %v grants %v", settingNames(got), grants)
	}
}

func TestDatasetWithoutActorMarksIsUnchangedForSignedOutReader(t *testing.T) {
	_, grants, settings := signedOutReaderFixture()

	got := omitRowActorColumnsForSignedOutReader(1, row_mutation_policy.RowActorColumns{}, grants, settings)

	if !reflect.DeepEqual(got, settings) || !grants["created_by"] {
		t.Fatalf("an unmarked dataset changed: settings %v grants %v", settingNames(got), grants)
	}
}

func TestSignedOutSearchCannotMatchCreatorOrOwner(t *testing.T) {
	marks, _, _ := signedOutReaderFixture()
	document := searchDocument{columns: []string{"id", "title", "created_by", "owner_id"}, hasID: true}

	got := withoutRowActorSearchColumns(document, marks)

	if !reflect.DeepEqual(got.columns, []string{"id", "title"}) || !got.hasID || got.withheldText {
		t.Fatalf("signed-out search document = %+v, want id and title only", got)
	}
	if !reflect.DeepEqual(document.columns, []string{"id", "title", "created_by", "owner_id"}) {
		t.Fatalf("the caller's document was changed: %v", document.columns)
	}
}

// The whole search path: a visitor's text search never reads the owner column, a
// signed-in reader's still does (Codex review r1, P1).
func TestSignedOutTextSearchSkipsOwnerColumnEndToEnd(t *testing.T) {
	for _, tc := range []struct {
		name      string
		reader    intelligentSearchAuthorization
		wantOwner bool
	}{
		{"signed out", intelligentSearchAuthorization{userID: 1, userRole: "guest"}, false},
		{"signed in", intelligentSearchAuthorization{userID: 42, userRole: "user"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, state := openIntelligentFetcherTestDB(t, intelligentFetcherTestState{
				headerExists:     true,
				queryableColumns: []string{"header", "owner_id"},
				actorMarks:       [][]driver.Value{{"owner_id", "owner"}},
				finalRows:        [][]driver.Value{},
			})
			defer db.Close()
			if _, err := fetchFullTextRows(db, "app_owned_rows", "42", tc.reader); err != nil {
				t.Fatalf("fetchFullTextRows: %v", err)
			}
			if got := strings.Contains(state.finalQuery, "owner_id"); got != tc.wantOwner {
				t.Fatalf("search reads owner_id = %v, want %v; query %s", got, tc.wantOwner, state.finalQuery)
			}
		})
	}
}

func settingNames(settings []UserColumnSetting) []string {
	names := make([]string, 0, len(settings))
	for _, setting := range settings {
		names = append(names, setting.ColumnName)
	}
	return names
}
