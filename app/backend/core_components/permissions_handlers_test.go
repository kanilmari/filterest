// permissions_handlers_test.go
// Verifies replacement scope and the dataset-scope rule every rights write shares.
// Bridges permission payload normalization and dataset lookup expectations in isolation.
// Prevents hidden grants being replaced, site-wide rights being refused or given a
// dataset, and unresolved dataset names being accepted.

package backend

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
)

func TestPermissionReplacementDeleteMatchesDisplayableScope(t *testing.T) {
	query := strings.Join(strings.Fields(deleteDisplayablePermissionsSQL), " ")
	for _, predicate := range []string{
		"DELETE FROM system_group_table_func_rights agr",
		"WHERE agr.target_schema_name=$1 AND agr.target_table_uid IS NOT DISTINCT FROM $2",
		"AND EXISTS ( SELECT 1 FROM system_functions f WHERE f.id = agr.function_id AND f.disabled = false )",
	} {
		if !strings.Contains(query, predicate) {
			t.Errorf("replacement query lacks %q: %s", predicate, query)
		}
	}
}

// noDatasetLookup fails a test that resolves a dataset name it should not need.
func noDatasetLookup(t *testing.T) func(string) (int, error) {
	return func(name string) (int, error) {
		t.Helper()
		t.Fatalf("lookup(%q) called, want no dataset lookup", name)
		return 0, nil
	}
}

// scopeRefusal reports whether err is a 400 refusal mentioning want.
func scopeRefusal(err error, want string) bool {
	var refusal *permissionScopeError
	return errors.As(err, &refusal) && strings.Contains(refusal.message, want)
}

func TestPermissionScopeKeepsAnExistingDatasetUID(t *testing.T) {
	for _, requireDataset := range []bool{false, true} {
		resolved, err := checkPermissionScope(Permission{FunctionID: 5, TargetTableName: "users", TargetTableUID: 42}, true, requireDataset, noDatasetLookup(t))
		if err != nil || resolved.TargetTableUID != 42 {
			t.Fatalf("requireDataset=%v: uid %d, err %v; want 42 without lookup", requireDataset, resolved.TargetTableUID, err)
		}
	}
}

func TestPermissionScopeFillsTheUIDOfANamedDataset(t *testing.T) {
	resolved, err := checkPermissionScope(Permission{FunctionID: 5, TargetTableName: "users"}, true, true, func(name string) (int, error) {
		if name != "users" {
			t.Fatalf("lookup name = %q, want users", name)
		}
		return 77, nil
	})
	if err != nil || resolved.TargetTableUID != 77 {
		t.Fatalf("uid %d, err %v; want 77", resolved.TargetTableUID, err)
	}
}

// A site-wide right such as ui.view.article_view has no dataset (kotirobotti.fi, 3.12.).
func TestPermissionScopeAcceptsASiteWideRightWithoutADataset(t *testing.T) {
	for _, requireDataset := range []bool{false, true} {
		p := Permission{AuthUserGroupID: 3, FunctionID: 9, TargetSchemaName: "public"}
		resolved, err := checkPermissionScope(p, false, requireDataset, noDatasetLookup(t))
		if err != nil || resolved != p {
			t.Fatalf("requireDataset=%v: got %+v, err %v; want the row unchanged", requireDataset, resolved, err)
		}
	}
}

func TestPermissionScopeRefusesASiteWideRightThatNamesADataset(t *testing.T) {
	for _, p := range []Permission{
		{FunctionID: 9, TargetTableUID: 42},
		{FunctionID: 9, TargetTableName: "users"},
	} {
		for _, requireDataset := range []bool{false, true} {
			_, err := checkPermissionScope(p, false, requireDataset, noDatasetLookup(t))
			if !scopeRefusal(err, "function 9 applies to the whole site and cannot name a target dataset") {
				t.Fatalf("%+v requireDataset=%v: err = %v, want the site-wide refusal", p, requireDataset, err)
			}
		}
	}
}

func TestPermissionScopeDatasetSpecificRightWithoutADataset(t *testing.T) {
	// A row change must name the dataset of a dataset-specific right.
	_, err := checkPermissionScope(Permission{FunctionID: 5}, true, true, noDatasetLookup(t))
	if !scopeRefusal(err, "function 5 is dataset-specific and needs a target dataset") {
		t.Fatalf("err = %v, want the dataset-specific refusal", err)
	}
	// A full replacement may resubmit such a row it already holds.
	if _, err := checkPermissionScope(Permission{FunctionID: 5}, true, false, noDatasetLookup(t)); err != nil {
		t.Fatalf("replacement: err = %v, want none", err)
	}
}

func TestPermissionScopeRefusesAnUnknownDatasetName(t *testing.T) {
	_, err := checkPermissionScope(Permission{FunctionID: 5, TargetTableName: "ghost_table"}, true, true, func(string) (int, error) {
		return 0, sql.ErrNoRows
	})
	if !scopeRefusal(err, `target dataset "ghost_table" does not exist`) {
		t.Fatalf("err = %v, want the unknown-dataset refusal", err)
	}
}

// A failed read is a database failure (500), never the caller's mistake (400).
func TestPermissionScopeKeepsADatabaseFailureApartFromARefusal(t *testing.T) {
	failure := errors.New("connection reset")
	_, err := checkPermissionScope(Permission{FunctionID: 5, TargetTableName: "users"}, true, true, func(string) (int, error) {
		return 0, failure
	})
	var refusal *permissionScopeError
	if !errors.Is(err, failure) || errors.As(err, &refusal) {
		t.Fatalf("err = %v, want the database failure itself", err)
	}
}
