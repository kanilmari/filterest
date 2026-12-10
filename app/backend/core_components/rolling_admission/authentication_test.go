// authentication_test.go
// Proves exact old/new identity and compiled-source binding using real signatures.
// Exercises the same closed schema check used by startup and readiness.
// Authenticated compatibility never enables the current mutating serving path.
package rolling_admission

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	buildstamp "easelect/backend/core_components/build_stamp"
)

func TestAuthenticateExactOldAndNewBuildWithLaterExternalContract(t *testing.T) {
	f := newSignedFixture(t)
	for _, test := range []struct{ root, commit, build string }{
		{f.oldRoot, f.contract.OldBuild.PublishedCommit, f.contract.OldBuild.Identity.BuildID},
		{f.root, f.contract.NewBuild.PublishedCommit, f.contract.NewBuild.Identity.BuildID},
	} {
		stamp := buildstamp.Resolve(test.commit, "false", "")
		state, err := authenticate(test.root, f.inputs, stamp, f.now)
		if err != nil || state.buildID != test.build {
			t.Fatalf("exact named build authentication = %v", err)
		}
	}
}

func TestAuthenticatedCompatibilityNeverAuthorizesServing(t *testing.T) {
	f := newSignedFixture(t)
	f.environment(t)
	t.Cleanup(func() { authenticated.Store(nil) })
	if err := checkStartup(f.root, buildstamp.Resolve(f.contract.NewBuild.PublishedCommit, "false", ""), f.now); !errors.Is(err, ErrServingNotSupported) {
		t.Fatalf("positive rolling startup must still refuse serving: %v", err)
	}
	for _, version := range []string{"9.10.0", "9.10.1"} {
		if err := ValidateSchema(f.contract.NewBuild.Identity.BuildID, version); err != nil {
			t.Fatalf("closed schema endpoint refused: %v", err)
		}
		if err := CheckReadiness(f.contract.NewBuild.Identity.BuildID, version); !errors.Is(err, ErrServingNotSupported) {
			t.Fatalf("compatible schema opened readiness: %v", err)
		}
	}
	for _, version := range []string{"9.9.9", "9.10.2", "99.0.0", "09.10.0", "9.10.0.extra", ""} {
		if err := ValidateSchema(f.contract.NewBuild.Identity.BuildID, version); err == nil {
			t.Fatalf("out-of-contract schema accepted: %s", version)
		}
	}
	if err := ValidateSchema(f.contract.OldBuild.Identity.BuildID, "9.10.0"); !errors.Is(err, ErrRuntimeIdentity) {
		t.Fatalf("local identity changed to peer build after authentication: %v", err)
	}
	for _, now := range []time.Time{f.now.Add(-2 * time.Hour), f.now.Add(2 * time.Hour)} {
		if err := validateSchemaAt(f.contract.NewBuild.Identity.BuildID, "9.10.0", now); !errors.Is(err, ErrNotAuthenticated) {
			t.Fatalf("stale or future authenticated snapshot survived: %v", err)
		}
	}
}

func TestRuntimeSourceStampCannotBeGuessedOrDirty(t *testing.T) {
	f := newSignedFixture(t)
	for _, stamp := range []buildstamp.Stamp{
		buildstamp.Resolve("", "", ""),
		buildstamp.Resolve(f.contract.NewBuild.PublishedCommit, "true", ""),
		buildstamp.Resolve(f.contract.NewBuild.Identity.Source.Commit, "false", ""),
		buildstamp.Resolve(strings.Repeat("9", 40), "false", ""),
	} {
		if _, err := authenticate(f.root, f.inputs, stamp, f.now); !errors.Is(err, ErrRuntimeIdentity) {
			t.Fatalf("unverified source stamp accepted: %v", err)
		}
	}
}

func TestRuntimeIdentityRequiresCompleteMatchingLocalLedger(t *testing.T) {
	for _, variant := range []string{"missing-identity", "bad-ledger", "different-complete-identity"} {
		t.Run(variant, func(t *testing.T) {
			f := newSignedFixture(t)
			switch variant {
			case "missing-identity":
				if err := os.Remove(filepath.Join(f.root, "BUILD_IDENTITY.json")); err != nil {
					t.Fatal(err)
				}
			case "bad-ledger":
				writeFixture(t, filepath.Join(f.root, "server_tools/versioning/release_ledger.v1.jsonl"), []byte("{}\n"))
			case "different-complete-identity":
				identity := f.contract.NewBuild.Identity
				identity.CreatedAt = f.now.Add(-2 * time.Hour).Format(time.RFC3339)
				localIdentity(t, f.root, identity)
			}
			if _, err := authenticate(f.root, f.inputs, buildstamp.Resolve(f.contract.NewBuild.PublishedCommit, "false", ""), f.now); !errors.Is(err, ErrRuntimeIdentity) {
				t.Fatalf("unbound local identity accepted: %v", err)
			}
		})
	}
}

func TestInvalidAuthenticationCannotReuseAnEarlierSnapshot(t *testing.T) {
	f := newSignedFixture(t)
	f.environment(t)
	t.Cleanup(func() { authenticated.Store(nil) })
	stamp := buildstamp.Resolve(f.contract.NewBuild.PublishedCommit, "false", "")
	if err := checkStartup(f.root, stamp, f.now); !errors.Is(err, ErrServingNotSupported) {
		t.Fatal(err)
	}
	writeFixture(t, f.inputs.signatures, []byte("{}\n"))
	if err := checkStartup(f.root, stamp, f.now); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("bad proof was not refused: %v", err)
	}
	if err := ValidateSchema(f.contract.NewBuild.Identity.BuildID, "9.10.0"); !errors.Is(err, ErrNotAuthenticated) {
		t.Fatalf("prior authenticated state survived a new failed preflight: %v", err)
	}
}

func TestRuntimeRetainsProtectedTrustFilePermissionBoundary(t *testing.T) {
	f := newSignedFixture(t)
	if err := os.Chmod(f.inputs.policy, 0666); err != nil {
		t.Fatal(err)
	}
	if _, err := authenticate(f.root, f.inputs, buildstamp.Resolve(f.contract.NewBuild.PublishedCommit, "false", ""), f.now); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("group/world-writable trust accepted: %v", err)
	}
}
