// admin_version_info_handler_test.go
// Verifies the administrator version endpoint's compact payload and method contract.
// Bridges the injected readiness snapshot with the role-gated HTTP handler.
// Exists to keep product and database versions aligned with the canonical readiness source.
package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	buildstamp "easelect/backend/core_components/build_stamp"
	productidentity "easelect/backend/core_components/product_identity"
	releaseupdates "easelect/backend/core_components/release_updates"
)

func TestAdminVersionInfoBuildStamp(t *testing.T) {
	restoreProbe := replaceSystemReadinessProbe(func() systemReadyResponse { return systemReadyResponse{} })
	t.Cleanup(restoreProbe)
	oldStamp, oldCheck, oldCheckNow := adminBuildStamp, adminLatestStableReleaseCheck, adminLatestStableReleaseCheckNow
	t.Cleanup(func() {
		adminBuildStamp, adminLatestStableReleaseCheck, adminLatestStableReleaseCheckNow = oldStamp, oldCheck, oldCheckNow
	})
	check := func(context.Context, string) releaseupdates.Status { return releaseupdates.Status{} }
	adminLatestStableReleaseCheck, adminLatestStableReleaseCheckNow = check, check
	sha, built := strings.Repeat("a", 40), "2026-10-22T11:05:00Z"
	for _, tc := range []struct {
		name, commit, dirty, status string
		wantDirty                   any
	}{
		{"clean", sha, "false", "stamped", false},
		{"dirty", sha, "true", "stamped", true},
		{"invalid", "source-copy", "false", "invalid", nil},
		{"missing", "", "", "missing", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			adminBuildStamp = func() buildstamp.Stamp { return buildstamp.Resolve(tc.commit, tc.dirty, built) }
			var get map[string]any
			for _, method := range []string{http.MethodGet, http.MethodPost} {
				recorder := httptest.NewRecorder()
				adminVersionInfoHandler(recorder, httptest.NewRequest(method, "/api/admin/version-info", nil))
				if recorder.Code != http.StatusOK || recorder.Header().Get("Cache-Control") != "private, no-store" {
					t.Fatalf("%s status/cache = %d/%q", method, recorder.Code, recorder.Header().Get("Cache-Control"))
				}
				var got map[string]any
				if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				for _, key := range []string{"git_commit_sha", "source_dirty", "built_at", "source_status"} {
					if _, ok := got[key]; !ok {
						t.Errorf("%s missing %s", method, key)
					}
				}
				wantCommit := ""
				if tc.status == "stamped" {
					wantCommit = sha
				}
				if got["git_commit_sha"] != wantCommit || got["source_dirty"] != tc.wantDirty || got["built_at"] != built || got["source_status"] != tc.status {
					t.Fatalf("%s stamp = %#v", method, got)
				}
				if method == http.MethodGet {
					get = got
				} else if !reflect.DeepEqual(get, got) {
					t.Fatal("GET and POST payloads differ")
				}
			}
		})
	}
}

func TestAdminVersionInfoHandlerReturnsReadinessVersions(t *testing.T) {
	t.Setenv("EASELECT_RUNTIME_MODE", "docker")
	t.Setenv("FILTEREST_UPDATE_CHECKOUT_BRANCH", "main")
	restoreProbe := replaceSystemReadinessProbe(func() systemReadyResponse {
		return systemReadyResponse{
			identity:             productidentity.Identity{LedgerRecordID: "release-fixture", DatabaseMinVersion: "8.0.54", DatabaseTargetVersion: "8.0.55"},
			ProductName:          "Filterest",
			AppVersion:           "8.27.99",
			ReleaseChannel:       "stable",
			ArtifactPurpose:      "public_release",
			ArtifactType:         "runtime",
			ReleaseMaturity:      "published",
			IdentityVerification: "local_contract_validated",
			BuildID:              "filterest-8.27.99-stable-runtime-0123456789ab",
			PublicDistribution:   true,
			DBVersion:            "8.0.55",
			RequiredDBVersion:    "8.0.55",
			DBCompatible:         true,
		}
	})
	defer restoreProbe()
	originalReleaseCheck := adminLatestStableReleaseCheck
	adminLatestStableReleaseCheck = func(context.Context, string) releaseupdates.Status {
		return releaseupdates.Status{
			LatestStableVersion:    "8.28.0",
			UpdateStatus:           releaseupdates.UpdateStatusAvailable,
			UpdateAvailable:        true,
			ReleaseURL:             "https://github.com/fixture-owner/filterest/releases/tag/v8.28.0",
			CheckedAt:              "2026-08-14T09:00:00Z",
			LastSuccessfulCheckAt:  "2026-08-14T09:00:00Z",
			RefreshAllowedAt:       "2026-08-14T09:00:30Z",
			UpstreamCheckPerformed: true,
		}
	}
	defer func() { adminLatestStableReleaseCheck = originalReleaseCheck }()

	request := httptest.NewRequest(http.MethodGet, "/api/admin/version-info", nil)
	recorder := httptest.NewRecorder()

	adminVersionInfoHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("adminVersionInfoHandler status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var response adminVersionInfoResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if response.ProductName != "Filterest" || response.AppVersion != "8.27.99" {
		t.Fatalf("product/version = %q/%q, want Filterest/8.27.99", response.ProductName, response.AppVersion)
	}
	if identity := response.ProductIdentity; identity.LedgerRecordID != "release-fixture" ||
		identity.DatabaseMinVersion != "8.0.54" || identity.DatabaseTargetVersion != "8.0.55" {
		t.Fatalf("administrator release details = %+v", identity)
	}
	if response.ReleaseChannel != "stable" || response.ArtifactPurpose != "public_release" || !response.PublicDistribution {
		t.Fatalf("release identity payload = %#v, want stable public release", response)
	}
	if response.ArtifactType != "runtime" || response.ReleaseMaturity != "published" ||
		response.IdentityVerification != "local_contract_validated" || response.BuildID == "" {
		t.Fatalf("build identity payload = %#v, want validated published runtime", response)
	}
	if response.LatestStableVersion != "8.28.0" || response.UpdateStatus != releaseupdates.UpdateStatusAvailable || !response.UpdateAvailable {
		t.Fatalf("release update payload = %#v, want available 8.28.0", response)
	}
	if response.LatestReleaseURL == "" || response.UpdateCheckedAt == "" || response.RefreshAllowedAt == "" {
		t.Fatalf("release update metadata = %#v, want URL and checked time", response)
	}
	if !response.UpstreamCheckPerformed {
		t.Fatalf("release update metadata = %#v, want upstream check evidence", response)
	}
	if response.DBVersion != "8.0.55" || response.RequiredDBVersion != "8.0.55" || !response.DBCompatible {
		t.Fatalf("database version payload = %#v, want compatible 8.0.55", response)
	}
	if response.UpdateProcedure != "main_checkout" || response.LastSuccessfulCheckAt != "2026-08-14T09:00:00Z" {
		t.Fatalf("update guidance/success evidence = %#v", response)
	}
	if response.RuntimeMode != "docker" {
		t.Fatalf("runtime mode = %q, want docker", response.RuntimeMode)
	}
}

func TestCurrentAdminRuntimeModeDefaultsToNative(t *testing.T) {
	t.Setenv("EASELECT_RUNTIME_MODE", "unexpected-value")

	if runtimeMode := currentAdminRuntimeMode(); runtimeMode != "native" {
		t.Fatalf("runtime mode = %q, want native", runtimeMode)
	}
}

func TestAdminVersionInfoHandlerPostChecksAgain(t *testing.T) {
	restoreProbe := replaceSystemReadinessProbe(func() systemReadyResponse {
		return systemReadyResponse{AppVersion: "8.27.99"}
	})
	defer restoreProbe()
	originalCheck := adminLatestStableReleaseCheck
	adminLatestStableReleaseCheck = func(context.Context, string) releaseupdates.Status {
		t.Fatal("POST must use only the forced release check")
		return releaseupdates.Status{}
	}
	defer func() { adminLatestStableReleaseCheck = originalCheck }()
	originalCheckNow := adminLatestStableReleaseCheckNow
	adminLatestStableReleaseCheckNow = func(_ context.Context, currentVersion string) releaseupdates.Status {
		if currentVersion != "8.27.99" {
			t.Fatalf("current version = %q, want 8.27.99", currentVersion)
		}
		return releaseupdates.Status{
			LatestStableVersion:    "8.28.1",
			UpdateStatus:           releaseupdates.UpdateStatusAvailable,
			UpdateAvailable:        true,
			CheckedAt:              "2026-08-25T18:00:00Z",
			RefreshAllowedAt:       "2026-08-25T18:00:30Z",
			UpstreamCheckPerformed: true,
		}
	}
	defer func() { adminLatestStableReleaseCheckNow = originalCheckNow }()

	request := httptest.NewRequest(http.MethodPost, "/api/admin/version-info", nil)
	recorder := httptest.NewRecorder()

	adminVersionInfoHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("adminVersionInfoHandler status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var response adminVersionInfoResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if response.LatestStableVersion != "8.28.1" || !response.UpstreamCheckPerformed {
		t.Fatalf("POST response = %#v, want forced upstream snapshot", response)
	}
}

func TestAdminVersionInfoHandlerRetainsFailureAndLastSuccessTimes(t *testing.T) {
	t.Setenv("EASELECT_RUNTIME_MODE", "docker")
	t.Setenv("FILTEREST_UPDATE_CHECKOUT_BRANCH", "")
	restoreProbe := replaceSystemReadinessProbe(func() systemReadyResponse {
		return systemReadyResponse{AppVersion: "9.3.21"}
	})
	defer restoreProbe()
	originalCheck := adminLatestStableReleaseCheck
	defer func() { adminLatestStableReleaseCheck = originalCheck }()
	adminLatestStableReleaseCheck = func(context.Context, string) releaseupdates.Status {
		return releaseupdates.Status{LatestStableVersion: "9.3.22", UpdateStatus: releaseupdates.UpdateStatusUnavailable,
			CheckedAt: "2026-10-06T10:01:00Z", LastSuccessfulCheckAt: "2026-10-06T10:00:00Z"}
	}
	recorder := httptest.NewRecorder()
	adminVersionInfoHandler(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/version-info", nil))
	var response adminVersionInfoResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.UpdateCheckedAt != "2026-10-06T10:01:00Z" || response.LastSuccessfulCheckAt != "2026-10-06T10:00:00Z" ||
		response.UpdateStatus != releaseupdates.UpdateStatusUnavailable || response.UpdateAvailable || response.LatestStableVersion != "9.3.22" ||
		response.UpdateProcedure != "site_operator" {
		t.Fatalf("failed check response = %#v", response)
	}
}
