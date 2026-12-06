// database_consistency_drop_statement_test.go
// Covers identifier quoting in the consistency report's drop-table repair.
// Between the repair action and the PostgreSQL statement it executes.
// Exists because the statement used to wrap its identifiers in hand-written
// double quotes, which a name containing a quote could end.
package system_table_tools

import (
	"strings"
	"testing"
)

func TestDropUnregisteredTableStatementQuotesOrdinaryNames(t *testing.T) {
	got := dropUnregisteredTableStatement("public", "orphan_rows")
	want := `DROP TABLE IF EXISTS "public"."orphan_rows" CASCADE`
	if got != want {
		t.Fatalf("statement = %q, want %q", got, want)
	}
}

func TestDropUnregisteredTableStatementEscapesAQuoteInTheName(t *testing.T) {
	got := dropUnregisteredTableStatement("public", `orphan"; DROP TABLE system_users; --`)

	// The quote is doubled, so the crafted name stays one quoted identifier and
	// the statement that follows it is still only CASCADE.
	want := `DROP TABLE IF EXISTS "public"."orphan""; DROP TABLE system_users; --" CASCADE`
	if got != want {
		t.Fatalf("statement = %q, want %q", got, want)
	}
	if !strings.HasSuffix(got, `--" CASCADE`) {
		t.Fatalf("the crafted name ended its own quoting: %q", got)
	}
}
