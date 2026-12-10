// runtime_process_test.go
// Compiles the real application runner with a synthetic clean publication stamp.
// Feeds fully authenticated own files to ordinary Run in a bounded child process.
// Proves valid compatibility still cannot enter mutating full startup in A01.
package rolling_admission

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidContractRealRunStillRefusesBeforeBootstrapAndDatabase(t *testing.T) {
	f := newSignedFixture(t)
	directory := t.TempDir()
	source := filepath.Join(directory, "main.go")
	binary := filepath.Join(directory, "own-runtime")
	program := `package main
import (
 "os"
 "path/filepath"
 runtime "easelect/backend/core_components/application_runtime"
)
func main() {
 root:=os.Getenv("A01_APPLICATION_ROOT")
 runtime.Run(runtime.Options{InstallationRoot:filepath.Dir(root),ApplicationRoot:root,BuildEnvironment:"dev",MaterializePublicBootstrapMedia:true})
}
`
	writeFixture(t, source, []byte(program))
	moduleRoot, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	flags := "-X easelect/backend/core_components/build_stamp.gitCommit=" + f.contract.NewBuild.PublishedCommit +
		" -X easelect/backend/core_components/build_stamp.sourceDirty=false"
	build := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-ldflags", flags, "-o", binary, source)
	build.Dir = moduleRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("compile own real runner: %v: %s", err, output)
	}
	runContext, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	command := exec.CommandContext(runContext, binary)
	command.Dir = filepath.Dir(f.root)
	command.Env = []string{"A01_APPLICATION_ROOT=" + f.root, "ENVIRONMENT_TYPE=dev", "FILTEREST_UPDATE_MODE=rolling",
		"FILTEREST_ROLLING_CONTRACT_FILE=" + f.inputs.contract,
		"FILTEREST_ROLLING_SIGNATURES_FILE=" + f.inputs.signatures,
		"FILTEREST_ROLLING_TARGET_MANIFEST_FILE=" + f.inputs.manifest,
		"FILTEREST_ROLLING_TARGET_SIGNATURES_FILE=" + f.inputs.manifestSignatures,
		"FILTEREST_ROLLING_TRUST_POLICY_FILE=" + f.inputs.policy,
		"FILTEREST_ROLLING_MINIMUM_TRUST_POLICY_REVISION=1", "FILTEREST_ROLLING_COMPOSITION=filterest",
		"DB_HOST=dummy.invalid", "DB_NAME='unterminated-dummy"}
	output, err := command.CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || runContext.Err() != nil {
		t.Fatalf("valid contract did not produce bounded startup refusal: %v", err)
	}
	text := string(output)
	if !strings.Contains(text, "[ROLLING] startup refused: rolling_serving_not_supported") {
		t.Fatal("real runner did not authenticate and refuse unsupported serving")
	}
	for _, forbidden := range []string{"[PUBLIC BOOTSTRAP MEDIA]", "DB-yhteys", "Configuration validation failed", "unterminated quoted string"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("valid contract reached a later startup stage: %q", forbidden)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(f.root), "data")); !os.IsNotExist(err) {
		t.Fatal("valid contract created mutable application data")
	}
}
