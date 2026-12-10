// rolling_input_test.go
// Checks the owner CLI's rolling-document binding and encrypted-key custody.
// Uses only shared test documents, random temporary keys and a test-only reader.
// Rejects wrong products/manifests before prompting and never overwrites proofs.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	release "easelect/backend/core_components/release_updates"
)

func rollingSigningFixture(t *testing.T) ([]string, string, string, []byte, []byte) {
	t.Helper()
	directory := t.TempDir()
	keyPath := filepath.Join(directory, "own-test.container")
	if _, err := release.GenerateSigningKeyFile(keyPath, keyPath+".public", []byte("fixed TEST ONLY passphrase")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FILTEREST_RELEASE_SIGNING_KEY_FILE", keyPath)
	t.Setenv("EASELECT_RELEASE_SIGNING_KEY_FILE", keyPath)
	contract, manifest := signingFixture(t, "rolling_contract.json"), signingFixture(t, "rolling_manifest.json")
	input, target, output := filepath.Join(directory, "contract.json"), filepath.Join(directory, "manifest.json"), filepath.Join(directory, "proof.json")
	if err := os.WriteFile(input, contract, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, manifest, 0600); err != nil {
		t.Fatal(err)
	}
	return []string{"sign-rolling", "--product", "filterest", "--input-file", input, "--manifest-file", target, "--output-file", output}, keyPath, output, contract, manifest
}

func TestOwnerRollingSigningUsesDomainAndExclusiveOutput(t *testing.T) {
	args, keyPath, proofPath, contract, manifest := rollingSigningFixture(t)
	var output bytes.Buffer
	if code := runTest(args, &output); code != 0 {
		t.Fatalf("rolling owner signing failed: %d %s", code, output.String())
	}
	proofBytes, err := os.ReadFile(proofPath)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := release.ParseSignatures(proofBytes, release.RollingContractSignatureDomain)
	if err != nil || len(proof.Signatures) != 1 {
		t.Fatal("rolling signature uses the wrong scope:", err)
	}
	key, err := release.ReadSigningKeyFile(keyPath, []byte("fixed TEST ONLY passphrase"))
	if err != nil {
		t.Fatal(err)
	}
	defer clear(key)
	wanted, err := release.SignRollingContract(contract, key)
	if err != nil || wanted.Signatures[0] != proof.Signatures[0] {
		t.Fatal("owner CLI did not sign the exact canonical contract:", err)
	}
	before := sha256.Sum256(proofBytes)
	if code := runTest(args, &output); code != 1 {
		t.Fatal("existing output was overwritten")
	}
	after, err := os.ReadFile(proofPath)
	if err != nil || sha256.Sum256(after) != before {
		t.Fatal("exclusive proof output changed:", err)
	}
	// Appended proofs cannot relabel a manifest signature as a rolling proof.
	manifestProof, err := release.SignManifest(manifest, key)
	if err != nil {
		t.Fatal(err)
	}
	prior, _ := json.Marshal(manifestProof)
	priorPath := filepath.Join(filepath.Dir(proofPath), "other-domain.json")
	os.WriteFile(priorPath, prior, 0600)
	for i := range args {
		if args[i] == proofPath {
			args[i] += ".different"
		}
	}
	args = append(args, "--append-signatures-file", priorPath)
	if code := runTest(args, &output); code != 1 {
		t.Fatal("cross-domain signature append accepted")
	}
}

func TestOwnerRollingSigningRefusesBeforeUnlockForWrongBinding(t *testing.T) {
	for _, kind := range []string{"changed manifest", "wrong composition", "missing manifest", "nonrolling manifest flag"} {
		t.Run(kind, func(t *testing.T) {
			args, _, outputPath, _, _ := rollingSigningFixture(t)
			for i := range args {
				if kind == "wrong composition" && args[i] == "filterest" {
					args[i] = "easelect"
				}
				if kind == "changed manifest" && args[i] == "--manifest-file" {
					if err := os.WriteFile(args[i+1], signingFixture(t, "public_manifest.json"), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			if kind == "missing manifest" {
				args = append(args[:5], args[7:]...)
			}
			if kind == "nonrolling manifest flag" {
				args[0] = "sign"
			}
			reads := 0
			var output bytes.Buffer
			code := runWithPassphraseReader(args, &output, func(string) ([]byte, error) {
				reads++
				return []byte("fixed TEST ONLY passphrase"), nil
			})
			if code == 0 || reads != 0 || strings.Contains(output.String(), "2/3:") {
				t.Fatalf("invalid rolling input reached key unlock: code=%d reads=%d %s", code, reads, output.String())
			}
			if _, err := os.Stat(outputPath); !os.IsNotExist(err) {
				t.Fatal("refused signing produced an output")
			}
		})
	}
}
