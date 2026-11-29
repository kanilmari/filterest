// admin_version_info_handler.go
// Serves the running product and database versions to authorized administrators.
// Bridges the existing readiness snapshot with the filterbar's admin-only version indicator.
// Exists so the UI does not rely on a cosmetically hidden public endpoint for role-gated details.
package router

import (
	"net/http"
	"os"
	"strings"

	buildstamp "easelect/backend/core_components/build_stamp"
	"easelect/backend/core_components/httpresponse"
	productidentity "easelect/backend/core_components/product_identity"
	releaseupdates "easelect/backend/core_components/release_updates"
)

const (
	adminRuntimeModeDocker = "docker"
	adminRuntimeModeNative = "native"
)

type adminVersionInfoResponse struct {
	ProductIdentity        productidentity.Identity    `json:"product_identity"`
	ProductName            string                      `json:"product_name"`
	AppVersion             string                      `json:"app_version"`
	GitCommitSHA           string                      `json:"git_commit_sha"`
	SourceDirty            *bool                       `json:"source_dirty"`
	BuiltAt                string                      `json:"built_at"`
	SourceStatus           string                      `json:"source_status"`
	ReleaseChannel         string                      `json:"release_channel"`
	ArtifactPurpose        string                      `json:"artifact_purpose"`
	ArtifactType           string                      `json:"artifact_type"`
	ReleaseMaturity        string                      `json:"release_maturity"`
	IdentityVerification   string                      `json:"identity_verification"`
	BuildID                string                      `json:"build_id,omitempty"`
	PublicDistribution     bool                        `json:"public_distribution"`
	LatestStableVersion    string                      `json:"latest_stable_version,omitempty"`
	UpdateStatus           releaseupdates.UpdateStatus `json:"update_status"`
	UpdateAvailable        bool                        `json:"update_available"`
	LatestReleaseURL       string                      `json:"latest_release_url,omitempty"`
	UpdateCheckedAt        string                      `json:"update_checked_at,omitempty"`
	RefreshAllowedAt       string                      `json:"refresh_allowed_at,omitempty"`
	UpstreamCheckPerformed bool                        `json:"upstream_check_performed"`
	LastSuccessfulCheckAt  string                      `json:"last_successful_check_at,omitempty"`
	UpdateProcedure        string                      `json:"update_procedure"`
	DBVersion              string                      `json:"db_version"`
	RequiredDBVersion      string                      `json:"required_db_version"`
	DBCompatible           bool                        `json:"db_compatible"`
	RuntimeMode            string                      `json:"runtime_mode"`
}

var adminLatestStableReleaseCheck = releaseupdates.CheckLatestStable
var adminLatestStableReleaseCheckNow = releaseupdates.CheckLatestStableNow
var adminBuildStamp = buildstamp.Current

// currentAdminRuntimeMode returns a stable, non-secret execution-mode value.
// Docker images opt in through EASELECT_RUNTIME_MODE; ordinary host processes
// fall back to native so the admin UI never exposes an unreviewed env value.
func currentAdminRuntimeMode() string {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("EASELECT_RUNTIME_MODE")), adminRuntimeModeDocker) {
		return adminRuntimeModeDocker
	}
	return adminRuntimeModeNative
}

// adminVersionInfoHandler combines running readiness with advisory release-check
// history and installation guidance behind the router's administrator profile.
func adminVersionInfoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	stamp := adminBuildStamp()
	readiness := systemReadinessProbe()
	var updateStatus releaseupdates.Status
	if r.Method == http.MethodPost {
		updateStatus = adminLatestStableReleaseCheckNow(r.Context(), readiness.AppVersion)
	} else {
		updateStatus = adminLatestStableReleaseCheck(r.Context(), readiness.AppVersion)
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, adminVersionInfoResponse{
		ProductIdentity:        readiness.identity,
		ProductName:            readiness.ProductName,
		AppVersion:             readiness.AppVersion,
		GitCommitSHA:           stamp.GitCommitSHA,
		SourceDirty:            stamp.SourceDirty,
		BuiltAt:                stamp.BuiltAt,
		SourceStatus:           stamp.SourceStatus,
		ReleaseChannel:         readiness.ReleaseChannel,
		ArtifactPurpose:        readiness.ArtifactPurpose,
		ArtifactType:           readiness.ArtifactType,
		ReleaseMaturity:        readiness.ReleaseMaturity,
		IdentityVerification:   readiness.IdentityVerification,
		BuildID:                readiness.BuildID,
		PublicDistribution:     readiness.PublicDistribution,
		LatestStableVersion:    updateStatus.LatestStableVersion,
		UpdateStatus:           updateStatus.UpdateStatus,
		UpdateAvailable:        updateStatus.UpdateAvailable,
		LatestReleaseURL:       updateStatus.ReleaseURL,
		UpdateCheckedAt:        updateStatus.CheckedAt,
		RefreshAllowedAt:       updateStatus.RefreshAllowedAt,
		UpstreamCheckPerformed: updateStatus.UpstreamCheckPerformed,
		LastSuccessfulCheckAt:  updateStatus.LastSuccessfulCheckAt,
		UpdateProcedure:        currentAdminUpdateProcedure(r.Context()),
		DBVersion:              readiness.DBVersion,
		RequiredDBVersion:      readiness.RequiredDBVersion,
		DBCompatible:           readiness.DBCompatible,
		RuntimeMode:            currentAdminRuntimeMode(),
	})
}
