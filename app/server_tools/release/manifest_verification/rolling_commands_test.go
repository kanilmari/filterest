// rolling_commands_test.go
// Runs the production bridge against shared unsigned fixtures and random local keys.
// Separates authenticated compatibility from draft validation and activation.
// Proves malformed flags, changed bytes and untrusted inputs produce no success.
package main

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

func rollingBridgeFixture(t *testing.T) ([]string, *release.RollingContractV1, []byte) {
	t.Helper()
	fixtures := filepath.Join("..", "..", "..", "backend", "core_components", "release_updates", "testdata", "test_only")
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(fixtures, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	manifest, data := read("rolling_manifest.json"), read("rolling_contract.json")
	c, err := release.ParseRollingContract(data)
	if err != nil {
		t.Fatal(err)
	}
	public, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(key)
	manifestProof, err := release.SignManifest(manifest, key)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := release.SignRollingContract(data, key)
	if err != nil {
		t.Fatal(err)
	}
	before := "2026-10-06T00:00:00Z"
	after := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)
	policy := release.TrustPolicyV1{SchemaVersion: 1, PolicyType: "filterest_release_trust", PolicyRevision: 1,
		IssuedAt: before, ExpiresAt: after, Compositions: []release.CompositionTrustV1{{ID: "filterest", Publisher: "filterest",
			Keys: []release.TrustedKeyV1{{Fingerprint: release.KeyFingerprint(public), PublicKey: base64.StdEncoding.EncodeToString(public),
				NotBefore: before, NotAfter: after, Revoked: false}}}}}
	directory := t.TempDir()
	write := func(name string, value []byte) string {
		path := filepath.Join(directory, name)
		if err := os.WriteFile(path, value, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	encode := func(value any) []byte { result, _ := json.Marshal(value); return append(result, '\n') }
	args := []string{"verify-rolling", "--manifest", write("manifest.json", manifest),
		"--signatures", write("manifest-proofs.json", encode(manifestProof)),
		"--rolling-contract", write("contract.json", data), "--rolling-signatures", write("rolling-proofs.json", encode(proof)),
		"--trust-policy", write("policy.json", encode(policy)), "--composition", "filterest", "--minimum-trust-policy-revision", "1"}
	return args, c, data
}

func TestRollingBridgeAcceptsExactSharedBytesAndBothBuildRoles(t *testing.T) {
	args, c, data := rollingBridgeFixture(t)
	for _, build := range []release.RollingBuildV1{c.OldBuild, c.NewBuild} {
		var output, diagnostics bytes.Buffer
		current := append(append([]string{}, args...), "--running-build-id", build.Identity.BuildID, "--database-version", c.SchemaWindow.MinVersion)
		if code := run(current, strings.NewReader(""), &output, &diagnostics); code != 0 {
			t.Fatalf("bridge rejected named build: %d %s", code, diagnostics.String())
		}
		var report map[string]any
		if err := json.Unmarshal(output.Bytes(), &report); err != nil {
			t.Fatal(err)
		}
		if report["contract_valid"] != true || report["authenticated"] != true || report["compatibility_checked"] != true ||
			report["runtime_activation_authorized"] != false || report["contract_sha256"] != fmt.Sprintf("%x", sha256.Sum256(data)) ||
			report["manifest_sha256"] != c.ReleaseManifestSHA256 {
			t.Fatalf("incorrect evidence/scope: %v", report)
		}
	}
	var output, diagnostics bytes.Buffer
	if run(args, strings.NewReader(""), &output, &diagnostics) != 0 {
		t.Fatal(diagnostics.String())
	}
	var report map[string]any
	json.Unmarshal(output.Bytes(), &report)
	if report["compatibility_checked"] != false || report["runtime_activation_authorized"] != false {
		t.Fatal("unsupplied current observation was invented")
	}
}

func TestRollingBridgeRefusalsHaveNoSuccessOutput(t *testing.T) {
	args, c, _ := rollingBridgeFixture(t)
	change := func(flag, value string) []string {
		copy := append([]string{}, args...)
		for i := 1; i < len(copy)-1; i += 2 {
			if copy[i] == flag {
				copy[i+1] = value
				return copy
			}
		}
		return append(copy, flag, value)
	}
	for name, arguments := range map[string][]string{
		"missing manifest":  {"verify-rolling"},
		"unknown argument":  append(append([]string{}, args...), "--not-supported"),
		"zero floor":        change("--minimum-trust-policy-revision", "0"),
		"stale floor":       change("--minimum-trust-policy-revision", "2"),
		"wrong composition": change("--composition", "other"),
		"half observation":  append(append([]string{}, args...), "--running-build-id", c.OldBuild.Identity.BuildID),
		"unknown build":     append(append([]string{}, args...), "--running-build-id", "other", "--database-version", c.SchemaWindow.MinVersion),
		"too old schema":    append(append([]string{}, args...), "--running-build-id", c.OldBuild.Identity.BuildID, "--database-version", "0.0.0"),
		"too new schema":    append(append([]string{}, args...), "--running-build-id", c.NewBuild.Identity.BuildID, "--database-version", "999.0.0"),
	} {
		t.Run(name, func(t *testing.T) {
			var output, diagnostics bytes.Buffer
			if code := run(arguments, strings.NewReader(""), &output, &diagnostics); code != 1 || output.Len() != 0 || diagnostics.Len() == 0 {
				t.Fatalf("refusal was not truthful: %d %s %s", code, output.String(), diagnostics.String())
			}
		})
	}
	for i := 1; i < len(args)-1; i += 2 {
		if args[i] == "--rolling-contract" {
			if err := os.WriteFile(args[i+1], []byte("{}\n"), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	var output, diagnostics bytes.Buffer
	if run(args, strings.NewReader(""), &output, &diagnostics) != 1 || output.Len() != 0 {
		t.Fatal("changed signed input produced success")
	}
}

func TestRollingDraftAndCapabilityDoNotClaimAuthenticationOrActivation(t *testing.T) {
	args, contract, data := rollingBridgeFixture(t)
	var output, diagnostics bytes.Buffer
	if code := run([]string{"validate-rolling", "--manifest", args[2]}, bytes.NewReader(data), &output, &diagnostics); code != 0 {
		t.Fatalf("draft validation: %d %s", code, diagnostics.String())
	}
	var report map[string]any
	json.Unmarshal(output.Bytes(), &report)
	if report["authenticated"] != nil || report["contract_valid"] != true || report["runtime_activation_authorized"] != false {
		t.Fatal("draft validation misrepresented authentication")
	}
	if report["contract_sha256"] != fmt.Sprintf("%x", sha256.Sum256(data)) || report["manifest_sha256"] != contract.ReleaseManifestSHA256 {
		t.Fatal("draft report did not bind the exact input and manifest bytes")
	}
	output.Reset()
	if run([]string{"rolling-info"}, strings.NewReader(""), &output, &diagnostics) != 0 {
		t.Fatal(diagnostics.String())
	}
	json.Unmarshal(output.Bytes(), &report)
	if report["domain"] != release.RollingContractSignatureDomain || report["capability"] != release.RollingContractCapability ||
		report["rolling_serving_supported"] != false {
		t.Fatal("bridge capability misrepresented execution support")
	}
	for _, arguments := range [][]string{{"rolling-info", "extra"}, {"validate-rolling"}} {
		output.Reset()
		if run(arguments, strings.NewReader("{}"), &output, &diagnostics) != 1 || output.Len() != 0 {
			t.Fatal("invalid draft/info flags produced success")
		}
	}
}
