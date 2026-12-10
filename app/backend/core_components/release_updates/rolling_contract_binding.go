// rolling_contract_binding.go
// Binds coexistence claims to one final manifest and its exact old-build route.
// Shares the closed schema-window check with startup, readiness and offline tools.
// Establishes compatibility only; writer ownership and serving remain separate gates.
package release_updates

import (
	"crypto/sha256"
	"fmt"
	"reflect"
)

// ValidateRollingManifestBinding checks structure and byte identity, not trust.
// Keeping the contract outside manifest.artifacts avoids a circular pair of hashes.
func ValidateRollingManifestBinding(c *RollingContractV1, manifestBytes []byte) error {
	if c == nil {
		return ErrInvalidRollingContract
	}
	if err := validateRollingContract(*c); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidRollingContract, err)
	}
	m, err := ParseManifest(manifestBytes)
	if err != nil {
		return err
	}
	if err := ValidateCanonicalReleaseJSON(manifestBytes); err != nil {
		return err
	}
	if c.ReleaseManifestSHA256 != fmt.Sprintf("%x", sha256.Sum256(manifestBytes)) ||
		c.Publisher != m.Publisher || c.Product != m.Product || c.CompositionID != m.Composition.ID ||
		c.NewBuild.Identity != m.BuildIdentity || c.NewBuild.PublishedCommit != m.PublishedCommit ||
		c.NewBuild.CompositionRevision != m.Composition.Revision ||
		c.Compatibility.APIProtocolVersion != m.Protocol.Version {
		return fmt.Errorf("%w: final manifest or new-build pin differs", ErrInvalidRollingContract)
	}
	if !containsFingerprint(m.Protocol.RequiredCapabilities, RollingContractCapability) {
		return fmt.Errorf("%w: signed manifest must require rolling contract metadata", ErrInvalidRollingContract)
	}
	created, _ := contractTime(c.CreatedAt)
	manifestCreated, _ := contractTime(m.CreatedAt)
	if created.Before(manifestCreated) {
		return fmt.Errorf("%w: contract predates its final manifest", ErrInvalidRollingContract)
	}
	var route *DatabaseStartV1
	for i := range m.Database.SupportedStarts {
		start := &m.Database.SupportedStarts[i]
		if start.AppVersion == c.OldBuild.Identity.AppVersion &&
			start.DatabaseVersion == c.OldBuild.Identity.Database.TargetVersion &&
			start.CompositionRevision == c.OldBuild.CompositionRevision {
			route = start
		}
	}
	if route == nil {
		return fmt.Errorf("%w: old build has no declared starting route", ErrInvalidRollingContract)
	}
	migrations := make([]MigrationV1, 0, len(route.MigrationIDs))
	byID := map[string]MigrationV1{}
	for _, migration := range m.Database.Migrations {
		byID[migration.ID] = migration
	}
	for _, id := range route.MigrationIDs {
		migrations = append(migrations, byID[id])
	}
	if !reflect.DeepEqual(c.Preparation.Migrations, migrations) {
		return fmt.Errorf("%w: preparation differs from the exact old-build migration route", ErrInvalidRollingContract)
	}
	return nil
}

// ValidateRollingBuildSchema checks only the authenticated named build and the
// inclusive schema window. Its success is not authorization to activate a slot.
func ValidateRollingBuildSchema(c *RollingContractV1, buildID, databaseVersion string) error {
	if c == nil {
		return ErrInvalidRollingContract
	}
	if err := validateRollingContract(*c); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidRollingContract, err)
	}
	if c.ReleaseClass == "R2" || c.ReleaseClass == "R3" ||
		(buildID != c.OldBuild.Identity.BuildID && buildID != c.NewBuild.Identity.BuildID) ||
		!contractVersionPattern.MatchString(databaseVersion) {
		return ErrRollingIncompatible
	}
	if compareContractVersions(databaseVersion, c.SchemaWindow.MinVersion) < 0 ||
		compareContractVersions(databaseVersion, c.SchemaWindow.MaxVersion) > 0 {
		return ErrRollingIncompatible
	}
	return nil
}

// ParseRollingRuntimeBuildIdentity shares the manifest's strict published-build
// shape. Runtime callers must additionally verify local ledger/marker binding
// and the executable's independent clean published-commit stamp.
func ParseRollingRuntimeBuildIdentity(data []byte) (*BuildIdentityV1, error) {
	var identity BuildIdentityV1
	if err := decodeContractJSON(data, 64<<10, &identity); err != nil {
		return nil, err
	}
	if err := validateManifestIdentity(identity); err != nil {
		return nil, err
	}
	return &identity, nil
}
