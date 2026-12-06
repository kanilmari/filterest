// asset_linking_identifier_test.go
// Covers the dataset-name check EnsureCachedImageColumn makes before any DDL.
// Between the image-linking handler and the ALTER TABLE that adds the cache column.
// Exists because the function interpolated the name it was handed straight into
// the statement.
package dtt_asset_linking

import (
	"strings"
	"testing"
)

// The name is refused before the statement is built, so a nil querier is
// enough: reaching the database at all would panic and fail the test.
func TestEnsureCachedImageColumnRefusesACraftedDatasetName(t *testing.T) {
	err := EnsureCachedImageColumn(nil, `photos"; DROP TABLE system_users; --`)
	if err == nil || !strings.Contains(err.Error(), "identifier") {
		t.Fatalf("error = %v, want a refusal naming the invalid identifier", err)
	}
}
