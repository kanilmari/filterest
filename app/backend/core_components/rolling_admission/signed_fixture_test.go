// signed_fixture_test.go
// Builds disposable signed coexistence inputs with independently random test keys.
// Reuses the real manifest shape, local identity ledger and production signers.
// Gives runtime authentication tests full-byte provenance without operator data.
package rolling_admission

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	release "easelect/backend/core_components/release_updates"
)

type signedFixture struct {
	root, oldRoot string
	inputs        inputFiles
	now           time.Time
	contract      release.RollingContractV1
}

func canonicalFixture(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var generic any
	if err := json.Unmarshal(encoded, &generic); err != nil {
		t.Fatal(err)
	}
	var result bytes.Buffer
	encoder := json.NewEncoder(&result)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(generic); err != nil {
		t.Fatal(err)
	}
	return result.Bytes()
}

func writeFixture(t *testing.T, path string, value []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, value, 0600); err != nil {
		t.Fatal(err)
	}
}

func localIdentity(t *testing.T, root string, identity release.BuildIdentityV1) release.BuildIdentityV1 {
	t.Helper()
	record := map[string]any{"schema_version": 1, "record_type": "build", "record_id": identity.LedgerRecordID,
		"previous_record_sha256": nil, "product": identity.Product, "build_id": identity.BuildID,
		"app_version": identity.AppVersion, "artifact_type": identity.ArtifactType, "channel": identity.Channel,
		"maturity": identity.Maturity, "source": identity.Source, "database": identity.Database, "created_at": identity.CreatedAt}
	ledger := canonicalFixture(t, record)
	identity.LedgerRecordSHA256 = fmt.Sprintf("%x", sha256.Sum256(ledger))
	writeFixture(t, filepath.Join(root, "BUILD_IDENTITY.json"), canonicalFixture(t, identity))
	writeFixture(t, filepath.Join(root, "server_tools/versioning/release_ledger.v1.jsonl"), ledger)
	writeFixture(t, filepath.Join(root, "VERSION_APP"), []byte(identity.AppVersion+"\n"))
	writeFixture(t, filepath.Join(root, "VERSION_DB"), []byte(identity.Database.TargetVersion+"\n"))
	return identity
}

func newSignedFixture(t *testing.T) signedFixture {
	t.Helper()
	base := t.TempDir()
	f := signedFixture{root: filepath.Join(base, "new", "app"), oldRoot: filepath.Join(base, "old", "app"), now: time.Now().UTC().Truncate(time.Second)}
	format := func(ago time.Duration) string { return f.now.Add(ago).Format(time.RFC3339) }
	data, err := os.ReadFile("../release_updates/testdata/test_only/public_manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest release.ManifestV1
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	manifest.CreatedAt = format(-30 * time.Minute)
	manifest.BuildIdentity.CreatedAt = format(-time.Hour)
	manifest.BuildIdentity = localIdentity(t, f.root, manifest.BuildIdentity)
	manifest.Protocol.RequiredCapabilities = append(manifest.Protocol.RequiredCapabilities, release.RollingContractCapability)
	old := manifest.BuildIdentity
	old.AppVersion, old.Source.Commit = "9.3.21", strings.Repeat("3", 40)
	old.BuildID = "filterest-9.3.21-stable-runtime-" + old.Source.Commit[:12]
	old.LedgerRecordID = "build:" + old.BuildID
	old.Database.MinVersion, old.Database.TargetVersion = "9.9.2", "9.9.2"
	old = localIdentity(t, f.oldRoot, old)
	manifestBytes := canonicalFixture(t, manifest)
	f.contract = release.RollingContractV1{
		SchemaVersion: 1, ContractType: "filterest_rolling", Publisher: "filterest", Product: "filterest", CompositionID: "filterest",
		MinimumTrustPolicyRevision: 1, CreatedAt: format(-time.Minute), ExpiresAt: format(time.Hour),
		ReleaseManifestSHA256: fmt.Sprintf("%x", sha256.Sum256(manifestBytes)),
		OldBuild:              release.RollingBuildV1{Identity: old, PublishedCommit: strings.Repeat("4", 40), CompositionRevision: 1},
		NewBuild:              release.RollingBuildV1{Identity: manifest.BuildIdentity, PublishedCommit: manifest.PublishedCommit, CompositionRevision: manifest.Composition.Revision},
		SchemaWindow:          release.RollingSchemaWindowV1{MinVersion: "9.10.0", MaxVersion: "9.10.1"}, ReleaseClass: "R1",
		Preparation: release.RollingPreparationV1{SharedEffects: []release.RollingSharedEffectV1{
			{ID: "first_migration", Kind: "schema_expand", ContentSHA256: manifest.Database.Migrations[0].ContentSHA256},
			{ID: "schema_version", Kind: "metadata", ContentSHA256: manifest.Database.Migrations[1].ContentSHA256}},
			Migrations: manifest.Database.Migrations, MaxLockWaitMS: 100, MaxLockHoldMS: 100, MaxTotalMS: 1000,
			RegistrarPolicySHA256: strings.Repeat("a", 64), GrantPolicySHA256: strings.Repeat("b", 64)},
		Rollback:      release.RollingRollbackV1{Eligible: true, Boundary: "before_target_writes"},
		Compatibility: release.RollingBrowserCompatibility{APIProtocolVersion: 1, OldBrowserToNewAPI: true, NewBrowserToOldAPI: true, AssetRetentionSeconds: 86400, MinimumAssetGenerations: 2},
	}
	public, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	policy := map[string]any{"schema_version": 1, "policy_type": "filterest_release_trust", "policy_revision": 1,
		"issued_at": format(-24 * time.Hour), "expires_at": format(24 * time.Hour),
		"compositions": []any{map[string]any{"id": "filterest", "publisher": "filterest", "keys": []any{map[string]any{
			"fingerprint": release.KeyFingerprint(public), "public_key": base64.StdEncoding.EncodeToString(public),
			"not_before": format(-24 * time.Hour), "not_after": format(24 * time.Hour), "revoked": false}}}}}
	contractBytes := canonicalFixture(t, f.contract)
	proofs, err := release.SignRollingContract(contractBytes, key)
	if err != nil {
		t.Fatal(err)
	}
	manifestProofs, err := release.SignManifest(manifestBytes, key)
	if err != nil {
		t.Fatal(err)
	}
	candidate := filepath.Join(base, "candidate")
	f.inputs = inputFiles{contract: filepath.Join(candidate, "rolling.json"), signatures: filepath.Join(candidate, "rolling-proofs.json"),
		manifest: filepath.Join(candidate, "manifest.json"), manifestSignatures: filepath.Join(candidate, "manifest-proofs.json"),
		policy: filepath.Join(base, "independent", "trust.json"), composition: "filterest", revision: 1}
	for path, value := range map[string][]byte{f.inputs.contract: contractBytes, f.inputs.signatures: canonicalFixture(t, proofs),
		f.inputs.manifest: manifestBytes, f.inputs.manifestSignatures: canonicalFixture(t, manifestProofs), f.inputs.policy: canonicalFixture(t, policy)} {
		writeFixture(t, path, value)
	}
	return f
}

func (f signedFixture) environment(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{"FILTEREST_UPDATE_MODE": "rolling",
		"FILTEREST_ROLLING_CONTRACT_FILE": f.inputs.contract, "FILTEREST_ROLLING_SIGNATURES_FILE": f.inputs.signatures,
		"FILTEREST_ROLLING_TARGET_MANIFEST_FILE": f.inputs.manifest, "FILTEREST_ROLLING_TARGET_SIGNATURES_FILE": f.inputs.manifestSignatures,
		"FILTEREST_ROLLING_TRUST_POLICY_FILE": f.inputs.policy, "FILTEREST_ROLLING_MINIMUM_TRUST_POLICY_REVISION": "1", "FILTEREST_ROLLING_COMPOSITION": "filterest"} {
		t.Setenv(name, value)
	}
}
