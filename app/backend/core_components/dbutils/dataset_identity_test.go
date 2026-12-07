package dbutils

import (
	"strings"
	"testing"
)

func TestDatasetRecordMatchUsesTheDatasetNumber(t *testing.T) {
	match := DatasetRecordMatchSQL("sc.table_uid", "sc.table_name", "$1")
	for _, part := range []string{"sc.table_uid = (SELECT registry.table_uid", "sc.table_uid IS NULL", "sc.table_name = $1"} {
		if !strings.Contains(match, part) {
			t.Errorf("match lost %q:\n%s", part, match)
		}
	}
	if !RecordIdentityInDatabase() {
		t.Error("RecordIdentityInDatabase is false by default")
	}
}

// A maintenance reader serving a standby older than migration 20261207011145
// must not name the table_uid column the standby does not have.
func TestAnOlderDatabaseMatchesRecordsByName(t *testing.T) {
	recordIdentityAbsent.Store(true)
	t.Cleanup(func() { recordIdentityAbsent.Store(false) })
	match := DatasetRecordMatchSQL("sc.table_uid", "sc.table_name", "$1")
	if match != "(sc.table_name = $1)" {
		t.Errorf("older database match = %s", match)
	}
	if strings.Contains(match, "table_uid") {
		t.Errorf("older database match names table_uid:\n%s", match)
	}
	if RecordIdentityInDatabase() {
		t.Error("RecordIdentityInDatabase on an older database")
	}
}
