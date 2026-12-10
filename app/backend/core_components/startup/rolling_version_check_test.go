// rolling_version_check_test.go
// Verifies the real startup version check selects authenticated rolling bounds.
// Supplies only synthetic SQL driver rows, preserving the ordinary lower-bound rule.
// Prevents a newer schema alone from being mistaken for rolling compatibility.
package startup

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"easelect/backend/core_components/rolling_admission"
)

type rollingVersionDriver struct{}
type rollingVersionConn struct{}
type rollingVersionRows struct {
	value driver.Value
	done  bool
}

func (rollingVersionDriver) Open(string) (driver.Conn, error)  { return rollingVersionConn{}, nil }
func (rollingVersionConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (rollingVersionConn) Close() error                        { return nil }
func (rollingVersionConn) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }
func (rollingVersionConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	var value driver.Value = "99.0.0"
	if strings.Contains(query, "information_schema.tables") {
		value = true
	}
	return &rollingVersionRows{value: value}, nil
}
func (*rollingVersionRows) Columns() []string { return []string{"value"} }
func (*rollingVersionRows) Close() error      { return nil }
func (r *rollingVersionRows) Next(values []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done, values[0] = true, r.value
	return nil
}

var rollingVersionDriverOnce sync.Once

func TestRollingVersionCheckCannotUseOrdinaryLowerBoundAsApproval(t *testing.T) {
	rollingVersionDriverOnce.Do(func() { sql.Register("rolling-version-fixture", rollingVersionDriver{}) })
	db, err := sql.Open("rolling-version-fixture", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "VERSION_DB"), []byte("9.13.18\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FILTEREST_UPDATE_MODE", "single")
	if err := CheckDatabaseVersion(db, root); err != nil {
		t.Fatalf("ordinary newer database compatibility changed: %v", err)
	}
	t.Setenv("FILTEREST_UPDATE_MODE", "rolling")
	if err := CheckDatabaseVersion(db, root); !errors.Is(err, rolling_admission.ErrNotAuthenticated) {
		t.Fatalf("ordinary lower bound granted rolling approval: %v", err)
	}
	t.Setenv("FILTEREST_UPDATE_MODE", "unknown")
	if err := CheckDatabaseVersion(db, root); !errors.Is(err, rolling_admission.ErrInvalidMode) {
		t.Fatalf("unknown mode escaped schema check: %v", err)
	}
}
