// rolling_startup_process_test.go
// Runs real startup refusals with isolated process and protected-file settings.
// Compares every temporary installation file before and after the child exits.
// Keeps rolling configuration failures ahead of bootstrap, sessions and databases.
package application_runtime

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func rollingInstallationFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			files[relative] = "directory"
			return nil
		}
		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[relative] = fmt.Sprintf("%x", sha256.Sum256(contents))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestRollingStartupRefusesBeforeAnySharedEffect(t *testing.T) {
	if os.Getenv("FILTEREST_TEST_ROLLING_STARTUP_PROCESS") == "1" {
		root := os.Getenv("FILTEREST_TEST_STARTUP_ROOT")
		Run(Options{InstallationRoot: root, ApplicationRoot: filepath.Join(root, "app"),
			BuildEnvironment: "dev", MaterializePublicBootstrapMedia: true})
		return
	}
	for _, test := range []struct{ name, mode, protected, reason string }{
		{"process-env", "rolling", "", "rolling_configuration_invalid"},
		{"protected-env-only", "", "FILTEREST_UPDATE_MODE=rolling\n", "rolling_configuration_invalid"},
		{"unknown-process-mode", "parallel", "", "rolling_update_mode_invalid"},
		{"unknown-protected-mode", "", "FILTEREST_UPDATE_MODE=ROLLING\n", "rolling_update_mode_invalid"},
		{"malformed-protected-env", "", "FILTEREST_UPDATE_MODE=rolling\nSECRET='synthetic-never-disclose-this-value\n", "protected environment could not be loaded"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			app := filepath.Join(root, "app")
			if err := os.Mkdir(app, 0700); err != nil {
				t.Fatal(err)
			}
			for path, value := range map[string]string{filepath.Join(app, "VERSION_APP"): "9.6.27\n", filepath.Join(app, "VERSION_DB"): "9.13.18\n", filepath.Join(app, "go.mod"): "module synthetic-native-fixture\n"} {
				if err := os.WriteFile(path, []byte(value), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if test.protected != "" {
				directory := filepath.Join(root, "keys", "filterest_runtime")
				if err := os.MkdirAll(directory, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(directory, "runtime_environment.env"), []byte(test.protected), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before := rollingInstallationFiles(t, root)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRollingStartupRefusesBeforeAnySharedEffect$")
			command.Dir = root
			command.Env = []string{"FILTEREST_TEST_ROLLING_STARTUP_PROCESS=1", "FILTEREST_TEST_STARTUP_ROOT=" + root,
				"FILTEREST_UPDATE_MODE=" + test.mode, "ENVIRONMENT_TYPE=dev",
				"SESSION_KEY=synthetic-session-signing", "SESSION_SECRET_KEY=synthetic-session-encryption",
				"DB_HOST=dummy.invalid", "DB_PORT=5432", "DB_NAME='unterminated-dummy",
				"DB_ADMIN_USER=synthetic_admin", "DB_ADMIN_PASSWORD=synthetic",
				"DB_READONLY_USER=synthetic_reader", "DB_READONLY_PASSWORD=synthetic",
				"DB_BASIC_USER=synthetic_basic", "DB_BASIC_PASSWORD=synthetic",
				"DB_GUEST_USER=synthetic_guest", "DB_GUEST_PASSWORD=synthetic",
				"DB_CONFIDENTIAL_USER=synthetic_confidential", "DB_CONFIDENTIAL_PASSWORD=synthetic"}
			// godotenv preserves an already exported empty key. Absence, rather
			// than an empty process value, proves protected-file-only selection.
			if test.mode == "" {
				command.Env = append(command.Env[:2], command.Env[3:]...)
			}
			output, err := command.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || ctx.Err() != nil {
				t.Fatalf("startup did not refuse promptly: %v", err)
			}
			text := string(output)
			if !strings.Contains(text, test.reason) {
				t.Fatalf("missing bounded refusal reason %q", test.reason)
			}
			for _, forbidden := range []string{"[PUBLIC BOOTSTRAP MEDIA]", "DB-yhteys", "unterminated quoted string", "synthetic-never-disclose-this-value", "Starting server"} {
				if strings.Contains(text, forbidden) {
					t.Fatalf("refusal was late or disclosed protected configuration: %q", forbidden)
				}
			}
			if !reflect.DeepEqual(before, rollingInstallationFiles(t, root)) {
				t.Fatal("rolling refusal changed the temporary installation")
			}
		})
	}
}
