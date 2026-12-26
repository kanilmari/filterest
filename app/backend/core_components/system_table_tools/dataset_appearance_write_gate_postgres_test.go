// dataset_appearance_write_gate_postgres_test.go
// Proves publication-gate refusals preserve storage and valid saves preserve reads.
// Connects HTTP handlers, caller-owned transactions and authorized result requests.
// Uses only opt-in disposable PostgreSQL; never an installation database.
package system_table_tools

import (
	"database/sql"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	store "easelect/backend/core_components/dataset_appearance_store"
	read "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_read"
)

func readAppearanceWriteStorage(t *testing.T, db *sql.DB) string {
	t.Helper()
	var storage string
	// Include every row, revision and timestamp that these routes could touch.
	err := db.QueryRow(`SELECT jsonb_build_object(
 'shared', (SELECT COALESCE(jsonb_agg(to_jsonb(c) ORDER BY c.key),'[]'::jsonb) FROM system_config c),
 'overrides', (SELECT COALESCE(jsonb_agg(to_jsonb(a) ORDER BY a.table_uid),'[]'::jsonb) FROM system_dataset_appearance a),
 'datasets', (SELECT COALESCE(jsonb_agg(to_jsonb(d) ORDER BY d.table_uid),'[]'::jsonb) FROM system_db_tables d),
 'columns', (SELECT COALESCE(jsonb_agg(to_jsonb(c) ORDER BY c.column_uid),'[]'::jsonb) FROM system_column_details c)
 )::text`).Scan(&storage)
	if err != nil {
		t.Fatal(err)
	}
	return storage
}

func sharedAppearanceHTTPInput(t *testing.T, settings SitePresentationSettingsResponse) appearanceHTTPRefusalRequest {
	t.Helper()
	raw, err := json.Marshal(sitePresentationPatchFromSettings(settings))
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	return appearanceHTTPRefusalRequest{path: "/api/admin/site-presentation-settings", body: body, handler: AdminSitePresentationSettingsHandler}
}

func commitAppearanceHTTP(t *testing.T, db *sql.DB, input appearanceHTTPRefusalRequest) {
	t.Helper()
	w, lazy := invokeAppearanceHandler(t, db, input)
	if w.Code != http.StatusOK {
		t.Fatalf("save refused: %d %s", w.Code, w.Body.String())
	}
	if err := lazy.Commit(); err != nil {
		t.Fatal(err)
	}
}

func setAppearanceResultsTestDefaults(settings SitePresentationSettingsResponse, index int) {
	// These maps are compared with JSON-decoded responses, whose numbers are
	// float64. Go int values would falsely report stale results after a valid save.
	settings.Defaults["shared.card_image_width"] = float64(300 + index)
	settings.Defaults["shared.card_detail_columns"] = float64(1 + index%4)
	settings.Defaults["shared.card_style_variant"] = []string{"standard", "modern"}[index%2]
}

func TestDatasetAppearancePostgresMaskHTTPRefusalLeavesStorageUnchanged(t *testing.T) {
	db, uid := datasetAppearanceFixture(t)
	for _, existing := range []bool{false, true} {
		if existing {
			if _, err := datasetAppearanceTestSave(db, uid, DatasetAppearancePatch{Set: map[string]any{"shared.card_style_variant": "standard"}}, "none"); err != nil {
				t.Fatal(err)
			}
		}
		current, err := store.ReadAppearance(db, uid, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, patch := range []DatasetAppearancePatch{
			{Set: map[string]any{"light.center_opacity": 0.6, "shared.card_detail_columns": 4}},
			{Unset: []string{"light.center_opacity", "shared.card_style_variant"}},
		} {
			before := readAppearanceWriteStorage(t, db)
			input := appearanceHTTPRefusalRequest{path: "/api/admin/dataset-appearance", handler: AdminDatasetAppearanceHandler, body: map[string]any{
				"schema_version": 2, "dataset_uid": uid, "set": patch.Set, "unset": patch.Unset,
				"shared_version": current.SharedVersion, "version": current.Version,
			}}
			w, lazy := invokeAppearanceHandler(t, db, input)
			assertAppearanceHTTPRefusal(t, w, http.StatusBadRequest, "dataset_appearance_invalid")
			if lazy.WasStarted() {
				t.Fatal("mask patch opened a transaction")
			}
			if err := lazy.Commit(); err != nil {
				t.Fatal(err)
			}
			if after := readAppearanceWriteStorage(t, db); after != before {
				t.Fatal("refused mask patch changed storage")
			}
		}
	}
}

func TestDatasetAppearancePostgresHTTPMissingAndEmptyRevisionsLeaveStorageUnchanged(t *testing.T) {
	db, uid := datasetAppearanceFixture(t)
	registerAppearanceTestColumns(t)
	var columnUID int
	if err := db.QueryRow(`SELECT column_uid FROM system_column_details WHERE table_uid=$1 AND column_name='id'`, uid).Scan(&columnUID); err != nil {
		t.Fatal(err)
	}
	for _, populated := range []bool{false, true} {
		if populated {
			settings, err := readSitePresentationSettingsFromDB()
			if err != nil {
				t.Fatal(err)
			}
			settings.Defaults["shared.card_image_width"] = 408
			commitAppearanceHTTP(t, db, sharedAppearanceHTTPInput(t, settings))
			if _, err := datasetAppearanceTestSave(db, uid, DatasetAppearancePatch{Set: map[string]any{"shared.card_style_variant": "standard", "shared.card_detail_columns": 2}}, "none"); err != nil {
				t.Fatal(err)
			}
		}
		current, err := store.ReadAppearance(db, uid, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, input := range appearanceRevisionRefusalRequests(t, uid, columnUID, current.SharedVersion, current.Version) {
			t.Run(input.name+map[bool]string{true: "/populated", false: "/absent"}[populated], func(t *testing.T) {
				before := readAppearanceWriteStorage(t, db)
				w, lazy := invokeAppearanceHandler(t, db, input)
				assertAppearanceHTTPRefusal(t, w, http.StatusConflict, "dataset_appearance_conflict")
				if lazy.WasStarted() {
					t.Fatal("missing revision opened a transaction")
				}
				// Committing even a refused request must leave all storage unchanged.
				if err := lazy.Commit(); err != nil {
					t.Fatal(err)
				}
				if after := readAppearanceWriteStorage(t, db); after != before {
					t.Fatal("revisionless HTTP refusal changed storage")
				}
			})
		}
	}
}

func TestDatasetAppearancePostgresCardOverridesKeepResultsReadableAfterValidSharedSaves(t *testing.T) {
	db, uid := datasetAppearanceFixture(t)
	registerAppearanceTestColumns(t)
	frontPageRuntimeDB(t, db)
	frontPageExec(t, db, `INSERT INTO wl143_content(id,title) VALUES(1,'Gate regression')`)
	choices := []map[string]any{{}}
	for _, style := range []string{"standard", "modern"} {
		choices = append(choices, map[string]any{"shared.card_style_variant": style})
		for columns := 1; columns <= 4; columns++ {
			choices = append(choices, map[string]any{"shared.card_style_variant": style, "shared.card_detail_columns": columns})
		}
	}
	for columns := 1; columns <= 4; columns++ {
		choices = append(choices, map[string]any{"shared.card_detail_columns": columns})
	}
	for _, overrides := range choices {
		current, err := store.ReadAppearance(db, uid, false)
		if err != nil {
			t.Fatal(err)
		}
		unset := []string{}
		for _, path := range []string{"shared.card_style_variant", "shared.card_detail_columns"} {
			if _, set := overrides[path]; !set {
				unset = append(unset, path)
			}
		}
		commitAppearanceHTTP(t, db, appearanceHTTPRefusalRequest{path: "/api/admin/dataset-appearance", handler: AdminDatasetAppearanceHandler, body: map[string]any{
			"schema_version": 2, "dataset_uid": uid, "set": overrides, "unset": unset, "version": current.Version, "shared_version": current.SharedVersion,
		}})
		stored, err := ReadDatasetAppearance(db, uid, false)
		if err != nil {
			t.Fatal(err)
		}
		// Site changes update inherited defaults while owned tab masks stay fixed.
		for index := 0; index < 5; index++ {
			settings, err := readSitePresentationSettingsFromDB()
			if err != nil {
				t.Fatal(err)
			}
			setAppearanceResultsTestDefaults(settings, index)

			commitAppearanceHTTP(t, db, sharedAppearanceHTTPInput(t, settings))
			savedSettings, err := readSitePresentationSettingsFromDB()
			if err != nil || savedSettings.Version == settings.Version || !reflect.DeepEqual(savedSettings.SiteValues, settings.SiteValues) || !reflect.DeepEqual(savedSettings.Defaults, settings.Defaults) {
				t.Fatal("shared save did not persist requested settings and a new revision", savedSettings, err)
			}
			after, err := ReadDatasetAppearance(db, uid, false)
			if err != nil || !reflect.DeepEqual(after, stored) {
				t.Fatal("shared save changed overrides or revision", after, err)
			}
			for _, contract := range []string{"disclosure-defaults", "card-heading-layout", "card-heading-icon", "card-links-clickable"} {
				expectedDefaults := maps.Clone(settings.Defaults)
				if contract != "card-links-clickable" {
					delete(expectedDefaults, store.CardLinksPath)
				}
				if contract != "card-heading-icon" && contract != "card-links-clickable" {
					delete(expectedDefaults, store.HeadingIconPath)
				}
				if contract == "disclosure-defaults" {
					delete(expectedDefaults, store.HeadingLayoutPath)
				}
				for _, role := range []string{"basic", "guest"} {
					w := httptest.NewRecorder()
					request := frontPageSessionRequest(t, 42, role, "GET", "/api/get-results?dataset=wl143_content")
					request.Header.Set(store.AppearanceHeader, contract)
					read.GetResults(w, request)
					if w.Code != http.StatusOK {
						t.Fatalf("valid shared save made dataset unreadable: role=%s overrides=%v status=%d body=%s", role, overrides, w.Code, w.Body.String())
					}
					var response struct {
						Appearance store.AppearanceResponse `json:"dataset_appearance"`
					}
					if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || !reflect.DeepEqual(response.Appearance.Overrides, stored.Overrides) || response.Appearance.Effective.Light.CenterOpacity != .4 || response.Appearance.Effective.Dark.MidOpacity != .7 {
						t.Fatal("results lost overrides or shared mask", response, err)
					}
					if !reflect.DeepEqual(response.Appearance.SiteValues, settings.SiteValues) || !reflect.DeepEqual(response.Appearance.Defaults, expectedDefaults) || response.Appearance.Version != stored.Revision {
						t.Fatal("results returned stale shared settings or dataset revision", response)
					}
					if response.Appearance.SharedVersion != savedSettings.Version {
						t.Fatal("results returned stale shared revision", response.Appearance.SharedVersion, savedSettings.Version)
					}
					for path, value := range stored.Overrides {
						if response.Appearance.Sources[path] != "override" ||
							(path == "shared.card_style_variant" && response.Appearance.Effective.Shared.CardStyleVariant != value) ||
							(path == "shared.card_detail_columns" && float64(response.Appearance.Effective.Shared.CardDetailColumns) != value) {
							t.Fatal("shared save replaced an effective card override", response)
						}
					}
				}
			}
		}
	}
}

func TestPreviousBrowserAppearanceSavePreservesDisclosurePostgres(t *testing.T) {
	db, uid := datasetAppearanceFixture(t)
	const field = "shared.article_view_details_initial_open"
	settings, err := readSitePresentationSettingsFromDB()
	if err != nil {
		t.Fatal(err)
	}
	settings.Defaults[field] = true
	commitAppearanceHTTP(t, db, sharedAppearanceHTTPInput(t, settings))
	dataset, err := datasetAppearanceTestSave(db, uid, DatasetAppearancePatch{Set: map[string]any{field: false}}, "none")
	if err != nil {
		t.Fatal(err)
	}

	// Simulate the still-open 9.6.8 browser. Its complete settings draft contains
	// only the fields in its negotiated GET response.
	request := httptest.NewRequest(http.MethodGet, "/api/admin/site-presentation-settings", nil)
	request.Header.Set(store.AppearanceHeader, "row-presentation")
	response := httptest.NewRecorder()
	AdminSitePresentationSettingsHandler(response, request)
	var draft SitePresentationSettingsResponse
	if response.Code != http.StatusOK {
		t.Fatal(response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &draft); err != nil {
		t.Fatal(err)
	}
	if _, present := draft.Defaults[field]; present {
		t.Fatal("old browser received disclosure settings")
	}
	draft.Defaults["shared.card_image_width"] = float64(420)
	oldHandler := func(handler http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(store.AppearanceHeader, "row-presentation")
			handler(w, r)
		}
	}
	input := sharedAppearanceHTTPInput(t, draft)
	input.handler = oldHandler(AdminSitePresentationSettingsHandler)
	commitAppearanceHTTP(t, db, input)
	settings, err = readSitePresentationSettingsFromDB()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Defaults[field] != true || settings.Defaults["shared.card_image_width"] != float64(420) {
		t.Fatal("old site's save lost the disclosure default or failed to apply the edit", settings.Defaults)
	}
	commitAppearanceHTTP(t, db, appearanceHTTPRefusalRequest{path: "/api/admin/dataset-appearance", handler: oldHandler(AdminDatasetAppearanceHandler), body: map[string]any{
		"schema_version": 2, "dataset_uid": uid, "set": map[string]any{"shared.card_image_width": 430}, "unset": []string{},
		"version": dataset.Revision, "shared_version": settings.Version,
	}})
	snapshot, err := store.ReadAppearance(db, uid, false)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Defaults[field] != true || snapshot.Overrides[field] != false || snapshot.Sources[field] != "override" || snapshot.Overrides["shared.card_image_width"] != float64(430) {
		t.Fatal("old dataset save lost saved preferences", snapshot.Overrides, snapshot.Sources[field])
	}
}

func TestCardHeadingOverrideSurvivesSiteChangesPostgres(t *testing.T) {
	const single, multi = "full_width_single_line", "beside_image_multi_line"
	const key = store.HeadingLayoutPath
	db, uid := datasetAppearanceFixture(t)
	registerAppearanceTestColumns(t)
	frontPageRuntimeDB(t, db)
	frontPageExec(t, db, "INSERT INTO wl143_content(id,title) VALUES(1,'Heading inheritance')")

	readBack := func(site, source string) store.AppearanceResponse {
		t.Helper()
		w := httptest.NewRecorder()
		r := frontPageSessionRequest(t, 42, "basic", "GET", "/api/get-results?dataset=wl143_content")
		r.Header.Set(store.AppearanceHeader, "card-links-clickable")
		read.GetResults(w, r)
		var result struct {
			Appearance store.AppearanceResponse `json:"dataset_appearance"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != http.StatusOK {
			t.Fatal(w.Code, err)
		}
		a := result.Appearance
		want := site
		override, present := a.Overrides[key]
		if source == "override" {
			want = single
		}
		if a.DatasetUID != uid || a.Defaults[key] != site || a.Sources[key] != source ||
			present != (source == "override") || (present && override != single) ||
			a.Effective.Shared.CardHeadingLayout != want || a.Version == "" || a.SharedVersion == "" {
			t.Fatalf("want site=%s source=%s effective=%s, got %+v", site, source, want, a)
		}
		t.Logf("site=%s effective=%s source=%s dataset=%s shared=%s", site, want, source, a.Version, a.SharedVersion)
		return a
	}
	current := readBack(single, "default")
	for _, step := range []struct{ action, site, source string }{
		{"site", multi, "default"},
		{"set", multi, "override"},
		{"site", single, "override"},
		{"site", multi, "override"},
		{"unset", multi, "default"},
	} {
		var input appearanceHTTPRefusalRequest
		if step.action == "site" {
			settings, err := readSitePresentationSettingsFromDB()
			if err != nil || settings.Version != current.SharedVersion {
				t.Fatal("shared revision mismatch before save", err)
			}
			settings.Defaults[key] = step.site
			input = sharedAppearanceHTTPInput(t, settings)
		} else {
			set, unset := map[string]any{}, []string{}
			if step.action == "set" {
				set[key] = single
			} else {
				unset = append(unset, key)
			}
			input = appearanceHTTPRefusalRequest{path: "/api/admin/dataset-appearance", handler: AdminDatasetAppearanceHandler, body: map[string]any{
				"schema_version": 2, "dataset_uid": uid, "set": set, "unset": unset, "version": current.Version, "shared_version": current.SharedVersion,
			}}
		}
		handler := input.handler
		input.handler = func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set(store.AppearanceHeader, "card-links-clickable")
			handler(w, r)
		}
		commitAppearanceHTTP(t, db, input)
		next := readBack(step.site, step.source)
		if (next.SharedVersion != current.SharedVersion) != (step.action == "site") ||
			(next.Version != current.Version) != (step.action != "site") {
			t.Fatalf("wrong revision changed after %s", step.action)
		}
		current = next
	}
}
