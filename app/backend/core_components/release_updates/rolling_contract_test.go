// rolling_contract_test.go
// Exercises shared Go/Python coexistence documents with test-only in-memory keys.
// Checks exact signatures, manifest/build routes, bounded windows and refusals.
// No installation, database, network, production key or runtime is opened.
package release_updates

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func rollingJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var object any
	if err := decoder.Decode(&object); err != nil {
		t.Fatal(err)
	}
	var result bytes.Buffer
	encoder := json.NewEncoder(&result)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(object); err != nil {
		t.Fatal(err)
	}
	return result.Bytes()
}

func rollingFixture(t *testing.T) (*RollingContractV1, []byte, []byte) {
	t.Helper()
	data := contractFixture(t, "rolling_contract.json")
	manifest := contractFixture(t, "rolling_manifest.json")
	c, err := ParseRollingContract(data)
	if err != nil {
		t.Fatal(err)
	}
	return c, data, manifest
}

func verifyRollingFixture(t *testing.T, data, manifest []byte) (*VerifiedRollingContract, error) {
	t.Helper()
	return VerifyRollingContract(data, rawContractSignatures(t, data, "public", RollingContractSignatureDomain),
		manifest, rawContractSignatures(t, manifest, "public", ManifestSignatureDomain),
		contractFixturePolicy(t), contractOptions("filterest"))
}

func TestRollingContractSharedDocumentsAuthenticateAndAcceptBothNamedBuilds(t *testing.T) {
	c, data, manifest := rollingFixture(t)
	if !bytes.Equal(data, rollingJSON(t, c)) {
		t.Fatal("shared contract is not canonical")
	}
	if err := ValidateRollingManifestBinding(c, manifest); err != nil {
		t.Fatal(err)
	}
	v, err := verifyRollingFixture(t, data, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if v.ContractSHA256 != fmt.Sprintf("%x", sha256.Sum256(data)) || v.Manifest.ManifestSHA256 != c.ReleaseManifestSHA256 || v.TrustPolicyRevision != 1 || len(v.KeyFingerprints) != 1 {
		t.Fatal("verified evidence is not bound to exact bytes and independent policy")
	}
	for _, build := range []RollingBuildV1{c.OldBuild, c.NewBuild} {
		for _, version := range []string{c.SchemaWindow.MinVersion, c.SchemaWindow.MaxVersion} {
			if err := ValidateRollingBuildSchema(&v.Contract, build.Identity.BuildID, version); err != nil {
				t.Fatalf("named build rejected in inclusive window: %v", err)
			}
		}
	}
	if c.OldBuild.Identity.BuildID == v.Manifest.Manifest.BuildIdentity.BuildID {
		t.Fatal("fixture did not distinguish an old slot from its later target manifest")
	}
}

func TestRollingContractRejectsWrongBuildRangeAndSignature(t *testing.T) {
	c, data, manifest := rollingFixture(t)
	for _, id := range []string{"", "unknown", c.OldBuild.Identity.AppVersion, c.OldBuild.Identity.BuildID + "-other"} {
		if ValidateRollingBuildSchema(c, id, c.SchemaWindow.MinVersion) == nil {
			t.Fatalf("unknown build accepted: %q", id)
		}
	}
	for _, version := range []string{"9.9.999", "9.10.2", "9.10", "9.10.0.1", "9.10.0\n", "-1.0.0", "999999999999999999999999999999.0.0"} {
		if ValidateRollingBuildSchema(c, c.OldBuild.Identity.BuildID, version) == nil {
			t.Fatalf("unknown or out-of-range schema accepted: %q", version)
		}
	}
	manifestProof := rawContractSignatures(t, manifest, "public", ManifestSignatureDomain)
	for _, proof := range [][]byte{
		rawContractSignatures(t, data, "wrong", RollingContractSignatureDomain),
		rawContractSignatures(t, data, "public", ManifestSignatureDomain),
		rawContractSignatures(t, data, "public", TrustPolicySignatureDomain),
		[]byte("{}"), nil,
	} {
		if _, err := VerifyRollingContract(data, proof, manifest, manifestProof, contractFixturePolicy(t), contractOptions("filterest")); err == nil {
			t.Fatal("wrong key, domain or missing signature accepted")
		}
	}
	// An envelope label alone must not relabel a signature made in another scope.
	mislabelled := rawContractSignatures(t, data, "public", ManifestSignatureDomain)
	mislabelled = bytes.ReplaceAll(mislabelled, []byte(ManifestSignatureDomain), []byte(RollingContractSignatureDomain))
	if _, err := VerifyRollingContract(data, mislabelled, manifest, manifestProof, contractFixturePolicy(t), contractOptions("filterest")); err == nil {
		t.Fatal("cross-domain signature substitution accepted")
	}
	if _, err := verifyRollingFixture(t, append(append([]byte{}, data...), ' '), manifest); err == nil {
		t.Fatal("noncanonical signed contract accepted")
	}
}

func TestRollingContractSignedMutationsCannotChangeTargetOrRoute(t *testing.T) {
	cases := map[string]func(*RollingContractV1){
		"manifest digest":            func(c *RollingContractV1) { c.ReleaseManifestSHA256 = strings.Repeat("f", 64) },
		"new full identity":          func(c *RollingContractV1) { c.NewBuild.Identity.LedgerRecordSHA256 = strings.Repeat("f", 64) },
		"new commit":                 func(c *RollingContractV1) { c.NewBuild.PublishedCommit = strings.Repeat("f", 40) },
		"new revision":               func(c *RollingContractV1) { c.NewBuild.CompositionRevision++ },
		"old route":                  func(c *RollingContractV1) { c.OldBuild.Identity.Database.TargetVersion = "9.9.3" },
		"missing migration":          func(c *RollingContractV1) { c.Preparation.Migrations = c.Preparation.Migrations[1:] },
		"migration hash":             func(c *RollingContractV1) { c.Preparation.Migrations[0].ContentSHA256 = strings.Repeat("f", 64) },
		"migration transaction":      func(c *RollingContractV1) { c.Preparation.Migrations[0].TransactionPolicy = "self_managed" },
		"migration error policy":     func(c *RollingContractV1) { c.Preparation.Migrations[0].ErrorPolicy = "optional" },
		"composition substitution":   func(c *RollingContractV1) { c.Product, c.CompositionID = "other", "other" },
		"publisher substitution":     func(c *RollingContractV1) { c.Publisher = "other" },
		"contract predates manifest": func(c *RollingContractV1) { c.CreatedAt = "2026-10-07T07:00:30Z" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c, _, manifest := rollingFixture(t)
			mutate(c)
			if _, err := verifyRollingFixture(t, rollingJSON(t, c), manifest); err == nil {
				t.Fatal("trusted signature authorized a contradictory contract")
			}
		})
	}
	c, _, manifest := rollingFixture(t)
	var m ManifestV1
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatal(err)
	}
	m.Protocol.RequiredCapabilities = []string{"signed_manifest"}
	manifest = rollingJSON(t, m)
	c.ReleaseManifestSHA256 = fmt.Sprintf("%x", sha256.Sum256(manifest))
	if _, err := verifyRollingFixture(t, rollingJSON(t, c), manifest); err == nil {
		t.Fatal("contract without signed anti-stripping capability accepted")
	}
}

func TestRollingContractStrictJSONAndCrossFieldRefusals(t *testing.T) {
	cases := map[string]func(*RollingContractV1){
		"schema":                func(c *RollingContractV1) { c.SchemaVersion = 2 },
		"type":                  func(c *RollingContractV1) { c.ContractType = "other" },
		"invalid build":         func(c *RollingContractV1) { c.OldBuild.Identity.BuildID = "unknown" },
		"same build":            func(c *RollingContractV1) { c.OldBuild = c.NewBuild },
		"backward revision":     func(c *RollingContractV1) { c.OldBuild.CompositionRevision = c.NewBuild.CompositionRevision },
		"unknown release class": func(c *RollingContractV1) { c.ReleaseClass = "R4" },
		"reversed window":       func(c *RollingContractV1) { c.SchemaWindow.MaxVersion = "9.9.2" },
		"below build minimum":   func(c *RollingContractV1) { c.SchemaWindow.MinVersion = "9.9.2" },
		"target outside window": func(c *RollingContractV1) { c.SchemaWindow.MinVersion = "9.10.1" },
		"malformed version":     func(c *RollingContractV1) { c.SchemaWindow.MaxVersion = "9.10.1\n" },
		"budget zero":           func(c *RollingContractV1) { c.Preparation.MaxLockWaitMS = 0 },
		"budget overflow": func(c *RollingContractV1) {
			c.Preparation.MaxLockWaitMS, c.Preparation.MaxLockHoldMS, c.Preparation.MaxTotalMS = ^uint64(0), 1, ^uint64(0)
		},
		"budget overrun": func(c *RollingContractV1) { c.Preparation.MaxTotalMS = 1001 },
		"unknown effect": func(c *RollingContractV1) { c.Preparation.SharedEffects[0].Kind = "execute_shell" },
		"duplicate effect": func(c *RollingContractV1) {
			c.Preparation.SharedEffects = append(c.Preparation.SharedEffects, c.Preparation.SharedEffects[0])
		},
		"schema contraction":  func(c *RollingContractV1) { c.Preparation.SharedEffects[0].Kind = "schema_contract" },
		"missing policy hash": func(c *RollingContractV1) { c.Preparation.RegistrarPolicySHA256 = "" },
		"unknown transaction": func(c *RollingContractV1) { c.Preparation.Migrations[0].TransactionPolicy = "unknown" },
		"reversed migrations": func(c *RollingContractV1) {
			c.Preparation.Migrations[0], c.Preparation.Migrations[1] = c.Preparation.Migrations[1], c.Preparation.Migrations[0]
		},
		"invalid rollback":     func(c *RollingContractV1) { c.Rollback.Boundary = "never" },
		"unknown rollback":     func(c *RollingContractV1) { c.Rollback.Boundary = "after_anything" },
		"old browser":          func(c *RollingContractV1) { c.Compatibility.OldBrowserToNewAPI = false },
		"new browser":          func(c *RollingContractV1) { c.Compatibility.NewBrowserToOldAPI = false },
		"missing assets":       func(c *RollingContractV1) { c.Compatibility.AssetRetentionSeconds = 0 },
		"one asset generation": func(c *RollingContractV1) { c.Compatibility.MinimumAssetGenerations = 1 },
		"R0 effects":           func(c *RollingContractV1) { c.ReleaseClass = "R0" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			c, _, _ := rollingFixture(t)
			mutate(c)
			if _, err := ParseRollingContract(rollingJSON(t, c)); err == nil {
				t.Fatal("contradictory contract parsed")
			}
		})
	}
	_, data, _ := rollingFixture(t)
	for _, input := range [][]byte{
		bytes.Replace(data, []byte(`"schema_version":1`), []byte(`"schema_version":1,"schema_version":1`), 1),
		bytes.Replace(data, []byte(`"max_lock_wait_ms":1000`), []byte(`"max_lock_wait_ms":1.0`), 1),
		bytes.Replace(data, []byte(`"shared_effects":[`), []byte(`"unexpected":true,"shared_effects":[`), 1),
		bytes.Replace(data, []byte(`"minimum_trust_policy_revision":1`), []byte(`"minimum_trust_policy_revision":null`), 1),
		append(append([]byte{}, data...), []byte(`{}`)...),
		bytes.Repeat([]byte(" "), MaxRollingContractBytes+1), nil,
	} {
		if _, err := ParseRollingContract(input); err == nil {
			t.Fatal("ambiguous, unknown, null, oversized or trailing JSON accepted")
		}
	}
}

func TestRollingContractValidityTrustAndDomainRotation(t *testing.T) {
	for name, mutate := range map[string]func(*RollingContractV1){
		"expired":       func(c *RollingContractV1) { c.ExpiresAt = "2026-10-07T07:40:00Z" },
		"future":        func(c *RollingContractV1) { c.CreatedAt = "2026-10-07T07:41:00Z" },
		"future policy": func(c *RollingContractV1) { c.MinimumTrustPolicyRevision = 2 },
	} {
		t.Run(name, func(t *testing.T) {
			c, _, manifest := rollingFixture(t)
			mutate(c)
			if _, err := verifyRollingFixture(t, rollingJSON(t, c), manifest); err == nil {
				t.Fatal("invalid temporal/policy contract accepted")
			}
		})
	}
	_, data, manifest := rollingFixture(t)
	key := contractFixtureKey(t, "public")
	defer clear(key)
	proof, err := SignRollingContract(data, key)
	if err != nil || proof.Domain != RollingContractSignatureDomain {
		t.Fatalf("rolling signer: %v", err)
	}
	other, err := SignRollingContract(data, contractFixtureKey(t, "rotation"))
	if err != nil {
		t.Fatal(err)
	}
	merged, err := MergeSignatures(proof, other)
	if err != nil || len(merged.Signatures) != 2 {
		t.Fatalf("rolling rotation envelope: %v", err)
	}
	if _, err := MergeSignatures(proof, &SignatureEnvelopeV1{SchemaVersion: 1, SignatureType: "ed25519_detached", Domain: ManifestSignatureDomain, Signatures: other.Signatures}); err == nil {
		t.Fatal("mixed-domain rotation accepted")
	}
	encoded, _ := json.Marshal(merged)
	if _, err := VerifyRollingContract(data, encoded, manifest, rawContractSignatures(t, manifest, "public", ManifestSignatureDomain), contractFixturePolicy(t), contractOptions("filterest")); err != nil {
		t.Fatal(err)
	}
	for name, policy := range map[string]*TrustPolicyV1{"revoked": contractFixturePolicy(t), "not yet": contractFixturePolicy(t)} {
		if name == "revoked" {
			policy.Compositions[0].Keys[0].Revoked = true
		} else {
			policy.Compositions[0].Keys[0].NotBefore = "2026-10-07T08:00:00Z"
		}
		if _, err := VerifyRollingContract(data, encoded, manifest, rawContractSignatures(t, manifest, "public", ManifestSignatureDomain), policy, contractOptions("filterest")); err == nil {
			t.Fatal("revoked or future key accepted")
		}
	}
	options := contractOptions("filterest")
	options.MinimumTrustPolicyRevision = 2
	if _, err := VerifyRollingContract(data, encoded, manifest, rawContractSignatures(t, manifest, "public", ManifestSignatureDomain), contractFixturePolicy(t), options); err == nil {
		t.Fatal("independent policy revision floor ignored")
	}
	if _, err := SignRollingContract(data, ed25519.PrivateKey{}); err == nil {
		t.Fatal("missing signing key accepted")
	}
}

func TestRollingContractR0AndR3AreNotConfused(t *testing.T) {
	c, _, manifest := rollingFixture(t)
	var m ManifestV1
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatal(err)
	}
	m.Database.Migrations = []MigrationV1{}
	m.Database.SupportedStarts[0].MigrationIDs = []string{}
	m.Database.SupportedStarts[0].DatabaseVersion = m.Database.TargetVersion
	c.OldBuild.Identity.Database = c.NewBuild.Identity.Database
	c.SchemaWindow.MaxVersion = c.SchemaWindow.MinVersion
	c.Preparation.Migrations = []MigrationV1{}
	c.Preparation.SharedEffects = []RollingSharedEffectV1{}
	c.ReleaseClass = "R0"
	manifest = rollingJSON(t, m)
	c.ReleaseManifestSHA256 = fmt.Sprintf("%x", sha256.Sum256(manifest))
	if _, err := verifyRollingFixture(t, rollingJSON(t, c), manifest); err != nil {
		t.Fatal(err)
	}
	// R0 may prepare compatible metadata; absence of SQL files alone does not
	// establish this class. Actual source/effect compatibility needs later gates.
	c.Preparation.SharedEffects = []RollingSharedEffectV1{{ID: "compatible_metadata", Kind: "metadata", ContentSHA256: strings.Repeat("a", 64)}}
	if _, err := verifyRollingFixture(t, rollingJSON(t, c), manifest); err != nil {
		t.Fatal("compatible metadata declaration refused for R0:", err)
	}
	c.ReleaseClass = "R2"
	c.Rollback = RollingRollbackV1{Eligible: false, Boundary: "never"}
	c.Preparation.SharedEffects = []RollingSharedEffectV1{{ID: "retired_schema", Kind: "schema_contract", ContentSHA256: strings.Repeat("a", 64)}}
	c.Compatibility.OldBrowserToNewAPI, c.Compatibility.NewBrowserToOldAPI = false, false
	if _, err := verifyRollingFixture(t, rollingJSON(t, c), manifest); err != nil {
		t.Fatal("R2 contract metadata must remain representable after retirement:", err)
	}
	if ValidateRollingBuildSchema(c, c.OldBuild.Identity.BuildID, c.SchemaWindow.MinVersion) == nil {
		t.Fatal("R2 authorized coexistence with a retired old build")
	}
	c.ReleaseClass = "R3"
	c.Rollback = RollingRollbackV1{Eligible: false, Boundary: "never"}
	c.Compatibility.OldBrowserToNewAPI, c.Compatibility.NewBrowserToOldAPI = false, false
	if _, err := verifyRollingFixture(t, rollingJSON(t, c), manifest); err != nil {
		t.Fatal("R3 remains valid signed evidence for the packet route:", err)
	}
	if ValidateRollingBuildSchema(c, c.OldBuild.Identity.BuildID, c.SchemaWindow.MinVersion) == nil {
		t.Fatal("R3 authorized coexistence")
	}
	identity, err := ParseRollingRuntimeBuildIdentity(rollingJSON(t, c.OldBuild.Identity))
	if err != nil || *identity != c.OldBuild.Identity {
		t.Fatal("full installed identity parse changed fields:", err)
	}
	identity.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	identity.Maturity = "snapshot"
	if _, err := ParseRollingRuntimeBuildIdentity(rollingJSON(t, identity)); err == nil {
		t.Fatal("unpublished runtime identity accepted")
	}
}
