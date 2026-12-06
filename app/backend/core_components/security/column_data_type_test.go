// column_data_type_test.go
// Covers the shared column type allowlist used by every DDL builder.
// Between a column definition from a request and the statement built from it.
// Exists so the allowlist stays one decision with one set of accepted spellings.
package security

import "testing"

func TestAllowedDataTypeAcceptsTheOrdinarySpellings(t *testing.T) {
	for _, dataType := range []string{
		"TEXT", "text", " TEXT ", "BOOLEAN", "INTEGER", "BIGINT", "JSONB", "DATE",
		"VARCHAR", "VARCHAR(255)", "NUMERIC(10,2)",
		"TIMESTAMPTZ", "TIMESTAMP WITH TIME ZONE",
		"TIMESTAMPTZ NOT NULL DEFAULT NOW()", "BOOLEAN NOT NULL DEFAULT FALSE",
		"INTEGER DEFAULT 0", "NUMERIC(5,2) DEFAULT -1.5",
	} {
		if !AllowedDataType(dataType) {
			t.Errorf("AllowedDataType(%q) = false, want true", dataType)
		}
	}
}

func TestAllowedDataTypeRefusesAnythingElse(t *testing.T) {
	for _, dataType := range []string{
		"", "   ", "TEXT; DROP TABLE system_users", "TEXT, add_column",
		"MONEY", "TEXT DEFAULT (SELECT password FROM restricted.users_restricted)",
		"VARCHAR(255", "VARCHAR(255))", "VARCHAR((255))", "VARCHAR()",
		"TEXT DEFAULT 'x'", "TEXT CHECK (1=1)", "SERIAL REFERENCES system_users(id)",
	} {
		if AllowedDataType(dataType) {
			t.Errorf("AllowedDataType(%q) = true, want false", dataType)
		}
	}
}
