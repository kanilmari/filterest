// admission_test.go
// Exercises explicit mode refusal and operator-input boundaries without services.
// Preserves ordinary source startup while unknown rolling intent stays closed.
// Signed identity and real Run subprocess tests add separate positive evidence.
package rolling_admission

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestModeNeverDowngradesUnknownIntent(t *testing.T) {
	for _, test := range []struct {
		mode string
		want error
	}{
		{"", nil}, {"single", nil}, {"rolling", ErrInvalidConfig},
		{"ROLLING", ErrInvalidMode}, {" rolling", ErrInvalidMode}, {"unknown", ErrInvalidMode},
	} {
		t.Run(test.mode, func(t *testing.T) {
			t.Setenv("FILTEREST_UPDATE_MODE", test.mode)
			t.Setenv("FILTEREST_ROLLING_MINIMUM_TRUST_POLICY_REVISION", "")
			err := CheckStartup(filepath.Join(t.TempDir(), "does-not-exist"))
			if !errors.Is(err, test.want) {
				t.Fatalf("startup = %v, want %v", err, test.want)
			}
			wantRequired := test.mode != "" && test.mode != "single"
			if Enabled() != wantRequired {
				t.Fatal("unknown explicit mode escaped required checks")
			}
			if got := CheckReadiness("", ""); (got != nil) != wantRequired {
				t.Fatalf("readiness = %v, required = %v", got, wantRequired)
			}
		})
	}
}

func TestOperatorInputsRequireExactPositiveRevisionAndAbsolutePaths(t *testing.T) {
	variables := map[string]string{
		"FILTEREST_ROLLING_CONTRACT_FILE":                 "/candidate/rolling.json",
		"FILTEREST_ROLLING_SIGNATURES_FILE":               "/candidate/proofs.json",
		"FILTEREST_ROLLING_TARGET_MANIFEST_FILE":          "/candidate/manifest.json",
		"FILTEREST_ROLLING_TARGET_SIGNATURES_FILE":        "/candidate/manifest-proofs.json",
		"FILTEREST_ROLLING_TRUST_POLICY_FILE":             "/independent/policy.json",
		"FILTEREST_ROLLING_MINIMUM_TRUST_POLICY_REVISION": "1",
		"FILTEREST_ROLLING_COMPOSITION":                   "filterest",
	}
	for name, value := range variables {
		t.Setenv(name, value)
	}
	if _, err := environmentInputs(); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"", "0", "-1", "+1", "01", " 1", "18446744073709551616"} {
		t.Run("revision="+value, func(t *testing.T) {
			t.Setenv("FILTEREST_ROLLING_MINIMUM_TRUST_POLICY_REVISION", value)
			if _, err := environmentInputs(); !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("invalid floor accepted: %v", err)
			}
		})
	}
	for name := range variables {
		t.Run("missing="+name, func(t *testing.T) {
			t.Setenv(name, "")
			if _, err := environmentInputs(); !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("missing operator input accepted: %v", err)
			}
		})
	}
	for _, value := range []string{"relative.json", "/candidate/../policy.json"} {
		t.Run("path="+value, func(t *testing.T) {
			t.Setenv("FILTEREST_ROLLING_TRUST_POLICY_FILE", value)
			if _, err := environmentInputs(); !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("ambiguous policy path accepted: %v", err)
			}
		})
	}
}

func TestIndependentTrustCannotComeFromSourceCandidateOrSymlink(t *testing.T) {
	scratch := t.TempDir()
	root := filepath.Join(scratch, "runtime", "app")
	candidate := filepath.Join(scratch, "candidate")
	for _, path := range []string{root, candidate, filepath.Join(scratch, "trusted"), filepath.Join(scratch, "runtime-sibling")} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	inputs := inputFiles{contract: filepath.Join(candidate, "contract.json"), manifest: filepath.Join(candidate, "manifest.json")}
	for _, test := range []struct {
		relative string
		allowed  bool
	}{
		{"trusted/policy.json", true}, {"runtime-sibling/policy.json", true},
		{"runtime/app/policy.json", false}, {"runtime/.hidden/policy.json", false},
		{"candidate/policy.json", false},
	} {
		t.Run(test.relative, func(t *testing.T) {
			path := filepath.Join(scratch, test.relative)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
			err := validateIndependentPolicy(path, root, inputs)
			if (err == nil) != test.allowed {
				t.Fatalf("independent path = %v, allowed = %v", err, test.allowed)
			}
		})
	}
	for _, test := range []struct{ name, target, suffix string }{
		{"file-link", filepath.Join(scratch, "trusted", "policy.json"), ""},
		{"directory-link", filepath.Join(scratch, "trusted"), "policy.json"},
	} {
		link := filepath.Join(scratch, test.name)
		if err := os.Symlink(test.target, link); err != nil {
			t.Fatal(err)
		}
		if err := validateIndependentPolicy(filepath.Join(link, test.suffix), root, inputs); !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("symlink policy accepted: %v", err)
		}
	}
	// Canonical source/candidate boundaries must not be bypassed through an
	// otherwise allowed symlink on an untrusted document or application path.
	applicationAlias := filepath.Join(scratch, "application-alias")
	candidateAlias := filepath.Join(scratch, "candidate-alias")
	if err := os.Symlink(root, applicationAlias); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(candidate, candidateAlias); err != nil {
		t.Fatal(err)
	}
	if err := validateIndependentPolicy(filepath.Join(scratch, "runtime", ".hidden", "policy.json"), applicationAlias, inputs); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("source alias hid bundle-supplied policy: %v", err)
	}
	aliasedInputs := inputFiles{contract: filepath.Join(candidateAlias, "contract.json"), manifest: filepath.Join(candidateAlias, "manifest.json")}
	if err := validateIndependentPolicy(filepath.Join(candidate, "policy.json"), root, aliasedInputs); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("document alias hid bundle-supplied policy: %v", err)
	}
}
