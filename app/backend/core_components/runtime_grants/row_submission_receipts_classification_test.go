// row_submission_receipts_classification_test.go
// Holds the new-row save receipts (#194) to an internal table with one operational contract.
// Connects classification, the internal-registry list and the generic-write refusal.
// Keeps dataset tools from registering, editing or removing the receipts as a dataset.
package runtime_grants

import (
	"reflect"
	"testing"

	"easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/row_mutation_policy"
)

func TestRowSubmissionReceiptsAreInternalWithOperationalGrants(t *testing.T) {
	name := "system_row_submission_receipts"
	class, err := ClassifyTable(Object{Schema: "public", Name: name})
	if err != nil || class != Dedicated || !productTables[name] {
		t.Fatal("receipts are not an internal product table", class, err)
	}
	if !row_mutation_policy.IsInternalRegistryTable(name) || !row_mutation_policy.RequiresDedicatedMutationAPI(name) {
		t.Fatal("dataset tools could register, edit or remove the receipts")
	}
	if got := operationalPrivileges[name]; !reflect.DeepEqual(got, []string{"SELECT", "INSERT", "UPDATE"}) {
		t.Fatal("receipt privileges changed", got)
	}
}
