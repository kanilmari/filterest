// admission.go
// Holds authenticated rolling compatibility without granting runtime activation.
// Shares the release validator between startup and infrastructure readiness.
// Keeps the current mutating full-start path unavailable for concurrent serving.
package rolling_admission

import (
	"errors"
	"os"
	"sync/atomic"
	"time"

	release "easelect/backend/core_components/release_updates"
)

var (
	ErrInvalidMode         = errors.New("rolling_update_mode_invalid")
	ErrInvalidConfig       = errors.New("rolling_configuration_invalid")
	ErrAuthentication      = errors.New("rolling_contract_authentication_failed")
	ErrRuntimeIdentity     = errors.New("rolling_runtime_build_identity_unverified")
	ErrNotAuthenticated    = errors.New("rolling_contract_not_authenticated")
	ErrServingNotSupported = errors.New("rolling_serving_not_supported")
)

type authenticatedState struct {
	contract              *release.RollingContractV1
	buildID               string
	validFrom, validUntil time.Time
}

var authenticated atomic.Pointer[authenticatedState]

func requestedMode() (bool, error) {
	switch os.Getenv("FILTEREST_UPDATE_MODE") {
	case "", "single":
		return false, nil
	case "rolling":
		return true, nil
	default:
		return false, ErrInvalidMode
	}
}

// Enabled includes invalid explicit modes so callers cannot bypass refusal by
// treating an unknown mode as ordinary single-instance operation.
func Enabled() bool {
	rolling, err := requestedMode()
	return rolling || err != nil
}

// ValidateSchema applies the single authoritative closed-window validator to
// the build authenticated at startup. It is compatibility, not write authority.
func ValidateSchema(buildID, databaseVersion string) error {
	return validateSchemaAt(buildID, databaseVersion, time.Now().UTC())
}

func validateSchemaAt(buildID, databaseVersion string, now time.Time) error {
	rolling, err := requestedMode()
	if err != nil || !rolling {
		return err
	}
	state := authenticated.Load()
	if state == nil || state.contract == nil {
		return ErrNotAuthenticated
	}
	if now.Before(state.validFrom) || !now.Before(state.validUntil) {
		return ErrNotAuthenticated
	}
	if buildID == "" || buildID != state.buildID {
		return ErrRuntimeIdentity
	}
	return release.ValidateRollingBuildSchema(state.contract, buildID, databaseVersion)
}

// CheckReadiness never turns authenticated compatibility into serving approval.
// A05 must supply a side-effect-free serving path before this refusal changes.
func CheckReadiness(buildID, databaseVersion string) error {
	if err := ValidateSchema(buildID, databaseVersion); err != nil {
		return err
	}
	if Enabled() {
		return ErrServingNotSupported
	}
	return nil
}
