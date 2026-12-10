// startup.go
// Authenticates a later rolling contract against the running immutable build.
// Binds complete identity, local ledger and compiled source to the signed pair.
// Refuses serving until a nonmutating startup and writer handover are implemented.
package rolling_admission

import (
	"path/filepath"
	"time"

	buildstamp "easelect/backend/core_components/build_stamp"
	productidentity "easelect/backend/core_components/product_identity"
	release "easelect/backend/core_components/release_updates"
)

// CheckStartup must run after protected configuration is loaded and before
// bootstrap media, session initialization, database work, jobs or listeners.
func CheckStartup(applicationRoot string) error {
	return checkStartup(applicationRoot, buildstamp.Current(), time.Now().UTC())
}

func checkStartup(applicationRoot string, stamp buildstamp.Stamp, now time.Time) error {
	authenticated.Store(nil)
	rolling, err := requestedMode()
	if err != nil || !rolling {
		return err
	}
	inputs, err := environmentInputs()
	if err != nil {
		return err
	}
	state, err := authenticate(applicationRoot, inputs, stamp, now)
	if err != nil {
		return err
	}
	authenticated.Store(state)
	// Authentication and compatibility are evidence, not activation authority.
	// Running today's full startup here would mutate the shared database.
	return ErrServingNotSupported
}

func authenticate(applicationRoot string, inputs inputFiles, stamp buildstamp.Stamp, now time.Time) (*authenticatedState, error) {
	if err := validateIndependentPolicy(inputs.policy, applicationRoot, inputs); err != nil {
		return nil, err
	}
	policy, err := release.ReadTrustPolicyFile(inputs.policy)
	if err != nil {
		return nil, ErrAuthentication
	}
	contract, err := release.ReadReleaseInputFile(inputs.contract, release.MaxRollingContractBytes)
	if err != nil {
		return nil, ErrAuthentication
	}
	signatures, err := release.ReadReleaseInputFile(inputs.signatures, release.MaxSignatureBytes)
	if err != nil {
		return nil, ErrAuthentication
	}
	manifest, err := release.ReadReleaseInputFile(inputs.manifest, release.MaxManifestBytes)
	if err != nil {
		return nil, ErrAuthentication
	}
	manifestSignatures, err := release.ReadReleaseInputFile(inputs.manifestSignatures, release.MaxSignatureBytes)
	if err != nil {
		return nil, ErrAuthentication
	}
	verified, err := release.VerifyRollingContract(contract, signatures, manifest, manifestSignatures, policy,
		release.VerificationOptions{CompositionID: inputs.composition, MinimumTrustPolicyRevision: inputs.revision, Now: now})
	if err != nil {
		return nil, ErrAuthentication
	}
	localBytes, err := release.ReadReleaseInputFile(filepath.Join(applicationRoot, "BUILD_IDENTITY.json"), 64<<10)
	if err != nil {
		return nil, ErrRuntimeIdentity
	}
	local, err := release.ParseRollingRuntimeBuildIdentity(localBytes)
	if err != nil {
		return nil, ErrRuntimeIdentity
	}
	detected := productidentity.Detect(applicationRoot)
	if detected.Verification != productidentity.IdentityVerificationLocalContract ||
		detected.IdentitySource != productidentity.IdentitySourceBuildIdentityV1 ||
		detected.BuildID != local.BuildID || detected.ArtifactType != productidentity.ArtifactTypeRuntime {
		return nil, ErrRuntimeIdentity
	}
	selected := verified.Contract.OldBuild
	if *local != selected.Identity {
		selected = verified.Contract.NewBuild
		if *local != selected.Identity {
			return nil, ErrRuntimeIdentity
		}
	}
	if stamp.SourceStatus != "stamped" || stamp.SourceDirty == nil || *stamp.SourceDirty || stamp.GitCommitSHA != selected.PublishedCommit {
		return nil, ErrRuntimeIdentity
	}
	validFrom, err := time.Parse(time.RFC3339, verified.Contract.CreatedAt)
	if err != nil {
		return nil, ErrAuthentication
	}
	validUntil, err := time.Parse(time.RFC3339, verified.Contract.ExpiresAt)
	if err != nil {
		return nil, ErrAuthentication
	}
	return &authenticatedState{contract: &verified.Contract, buildID: local.BuildID, validFrom: validFrom, validUntil: validUntil}, nil
}
