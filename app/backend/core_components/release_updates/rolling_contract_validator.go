// rolling_contract_validator.go
// Defines the closed, signed claims for one old/new build coexistence window.
// Reuses release identities and migration policies without authorizing execution.
// Rejects ambiguous JSON and contradictory preparation, rollback or browser claims.
package release_updates

import (
	"errors"
	"fmt"
)

const (
	RollingContractSignatureDomain = "filterest-rolling-contract/v1"
	RollingContractCapability      = "rolling_contract_v1"
	MaxRollingContractBytes        = 4 << 20
)

var (
	ErrInvalidRollingContract = errors.New("invalid rolling contract")
	ErrRollingIncompatible    = errors.New("rolling build or schema is incompatible")
)

// RollingContractV1 is authenticated compatibility evidence, never a writer lease
// or permission to run migrations, start jobs or switch the public upstream.
type RollingContractV1 struct {
	SchemaVersion              int                         `json:"schema_version"`
	ContractType               string                      `json:"contract_type"`
	Publisher                  string                      `json:"publisher"`
	Product                    string                      `json:"product"`
	CompositionID              string                      `json:"composition_id"`
	MinimumTrustPolicyRevision uint64                      `json:"minimum_trust_policy_revision"`
	CreatedAt                  string                      `json:"created_at"`
	ExpiresAt                  string                      `json:"expires_at"`
	ReleaseManifestSHA256      string                      `json:"release_manifest_sha256"`
	OldBuild                   RollingBuildV1              `json:"old_build"`
	NewBuild                   RollingBuildV1              `json:"new_build"`
	SchemaWindow               RollingSchemaWindowV1       `json:"schema_window"`
	ReleaseClass               string                      `json:"release_class"`
	Preparation                RollingPreparationV1        `json:"preparation"`
	Rollback                   RollingRollbackV1           `json:"rollback"`
	Compatibility              RollingBrowserCompatibility `json:"compatibility"`
}

// Both complete identities are signed: matching a version or shortened source
// prefix alone cannot substitute for the independently observed installed build.
type RollingBuildV1 struct {
	Identity            BuildIdentityV1 `json:"identity"`
	PublishedCommit     string          `json:"published_commit"`
	CompositionRevision uint64          `json:"composition_revision"`
}

type RollingSchemaWindowV1 struct {
	MinVersion string `json:"min_version"`
	MaxVersion string `json:"max_version"`
}

type RollingPreparationV1 struct {
	SharedEffects         []RollingSharedEffectV1 `json:"shared_effects"`
	Migrations            []MigrationV1           `json:"migrations"`
	MaxLockWaitMS         uint64                  `json:"max_lock_wait_ms"`
	MaxLockHoldMS         uint64                  `json:"max_lock_hold_ms"`
	MaxTotalMS            uint64                  `json:"max_total_ms"`
	RegistrarPolicySHA256 string                  `json:"registrar_policy_sha256"`
	GrantPolicySHA256     string                  `json:"grant_policy_sha256"`
}

type RollingSharedEffectV1 struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	ContentSHA256 string `json:"content_sha256"`
}

type RollingRollbackV1 struct {
	Eligible bool   `json:"eligible"`
	Boundary string `json:"boundary"`
}

type RollingBrowserCompatibility struct {
	APIProtocolVersion      int    `json:"api_protocol_version"`
	OldBrowserToNewAPI      bool   `json:"old_browser_to_new_api"`
	NewBrowserToOldAPI      bool   `json:"new_browser_to_old_api"`
	AssetRetentionSeconds   uint64 `json:"asset_retention_seconds"`
	MinimumAssetGenerations uint64 `json:"minimum_asset_generations"`
}

func ParseRollingContract(data []byte) (*RollingContractV1, error) {
	var contract RollingContractV1
	if err := decodeContractJSON(data, MaxRollingContractBytes, &contract); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRollingContract, err)
	}
	if err := validateRollingContract(contract); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRollingContract, err)
	}
	return &contract, nil
}

func validateRollingContract(c RollingContractV1) error {
	if c.SchemaVersion != 1 || c.ContractType != "filterest_rolling" ||
		!contractIDPattern.MatchString(c.Publisher) || !contractIDPattern.MatchString(c.Product) ||
		c.CompositionID != c.Product || c.MinimumTrustPolicyRevision == 0 ||
		!contractHashPattern.MatchString(c.ReleaseManifestSHA256) {
		return errors.New("invalid rolling envelope, scope or manifest digest")
	}
	created, err := contractTime(c.CreatedAt)
	if err != nil {
		return err
	}
	expires, err := contractTime(c.ExpiresAt)
	if err != nil || !expires.After(created) {
		return errors.New("rolling validity window is invalid")
	}
	for _, build := range []RollingBuildV1{c.OldBuild, c.NewBuild} {
		if err := validateManifestIdentity(build.Identity); err != nil {
			return err
		}
		built, _ := contractTime(build.Identity.CreatedAt)
		if built.After(created) || !contractCommitPattern.MatchString(build.PublishedCommit) || build.CompositionRevision == 0 {
			return errors.New("invalid rolling build provenance")
		}
	}
	if c.OldBuild.Identity.BuildID == c.NewBuild.Identity.BuildID ||
		c.OldBuild.PublishedCommit == c.NewBuild.PublishedCommit ||
		c.OldBuild.CompositionRevision >= c.NewBuild.CompositionRevision {
		return errors.New("rolling contract must name distinct ordered builds")
	}
	w := c.SchemaWindow
	if !contractVersionPattern.MatchString(w.MinVersion) || !contractVersionPattern.MatchString(w.MaxVersion) ||
		compareContractVersions(w.MinVersion, w.MaxVersion) > 0 ||
		compareContractVersions(w.MinVersion, c.OldBuild.Identity.Database.MinVersion) < 0 ||
		compareContractVersions(w.MinVersion, c.NewBuild.Identity.Database.MinVersion) < 0 ||
		compareContractVersions(c.NewBuild.Identity.Database.TargetVersion, w.MinVersion) < 0 ||
		compareContractVersions(c.NewBuild.Identity.Database.TargetVersion, w.MaxVersion) > 0 {
		return errors.New("invalid shared schema window")
	}
	if c.ReleaseClass != "R0" && c.ReleaseClass != "R1" && c.ReleaseClass != "R2" && c.ReleaseClass != "R3" {
		return errors.New("unknown rolling release class")
	}
	p := c.Preparation
	if p.MaxLockWaitMS == 0 || p.MaxLockHoldMS == 0 || p.MaxTotalMS == 0 ||
		p.MaxLockWaitMS > p.MaxTotalMS || p.MaxLockHoldMS > p.MaxTotalMS-p.MaxLockWaitMS ||
		!contractHashPattern.MatchString(p.RegistrarPolicySHA256) || !contractHashPattern.MatchString(p.GrantPolicySHA256) {
		return errors.New("invalid preparation budgets or policy hashes")
	}
	seen := map[string]bool{}
	for _, effect := range p.SharedEffects {
		if !contractIDPattern.MatchString(effect.ID) || seen[effect.ID] || !contractHashPattern.MatchString(effect.ContentSHA256) {
			return errors.New("invalid or duplicate shared preparation effect")
		}
		seen[effect.ID] = true
		if c.ReleaseClass == "R0" && (effect.Kind == "schema_expand" || effect.Kind == "schema_contract" || effect.Kind == "index") {
			return errors.New("R0 cannot claim shared schema preparation")
		}
		switch effect.Kind {
		case "schema_expand", "registrar", "grants", "index", "metadata", "assets":
		case "schema_contract":
			if c.ReleaseClass != "R2" && c.ReleaseClass != "R3" {
				return errors.New("contracting schema changes cannot be rolling")
			}
		default:
			return errors.New("unknown shared preparation effect")
		}
	}
	previous := ""
	for _, migration := range p.Migrations {
		if !validContractMigrationFields(migration) || migration.ID <= previous ||
			(migration.PublishesDatabaseVersion && migration.ErrorPolicy != "required") {
			return errors.New("invalid rolling migration inventory")
		}
		previous = migration.ID
	}
	if c.ReleaseClass == "R0" && (c.OldBuild.Identity.Database.TargetVersion != c.NewBuild.Identity.Database.TargetVersion ||
		w.MinVersion != c.NewBuild.Identity.Database.TargetVersion || w.MaxVersion != w.MinVersion) {
		return errors.New("R0 requires an unchanged schema and exact schema window")
	}
	browser := c.Compatibility
	if browser.APIProtocolVersion != 1 || browser.AssetRetentionSeconds == 0 || browser.MinimumAssetGenerations < 2 ||
		((c.ReleaseClass == "R0" || c.ReleaseClass == "R1") && (!browser.OldBrowserToNewAPI || !browser.NewBrowserToOldAPI)) {
		return errors.New("incompatible browser/API or missing retained asset generations")
	}
	r := c.Rollback
	if r.Boundary != "before_target_writes" && r.Boundary != "while_schema_compatible" && r.Boundary != "never" {
		return errors.New("unknown rollback boundary")
	}
	if r.Eligible == (r.Boundary == "never") || ((c.ReleaseClass == "R2" || c.ReleaseClass == "R3") && r.Eligible) {
		return errors.New("rollback eligibility contradicts its boundary or release class")
	}
	return nil
}

// The manifest and rolling inventory share policy-field validation; ordering,
// source ownership and exact route binding remain their respective callers' jobs.
func validContractMigrationFields(m MigrationV1) bool {
	effectOK := m.DataEffect == "" || m.DataEffect == "schema_only" || m.DataEffect == "reversible_data" || m.DataEffect == "destructive"
	return contractMigrationPattern.MatchString(m.ID) && contractIDPattern.MatchString(m.Component) &&
		contractHashPattern.MatchString(m.ContentSHA256) && contractVersionPattern.MatchString(m.DatabaseVersion) &&
		(m.TransactionPolicy == "runner" || m.TransactionPolicy == "self_managed") &&
		(m.ErrorPolicy == "required" || m.ErrorPolicy == "optional") && effectOK
}
