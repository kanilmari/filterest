// column_create_validation_test.go
// Covers the checks AddNewColumns makes before it assembles any DDL.
// Between a column definition from the modify-columns workflow and ALTER TABLE.
// Exists because the function used to trust its caller for both the dataset
// name and the column type, and composed the statement from whatever it got.
package dtt_2_column_create

import (
	"strings"
	"testing"

	dtt_2_column_crud "easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud"
)

// Every case below must be refused before the statement is built, so a nil
// transaction is enough: reaching the database at all would panic and fail.
func TestAddNewColumnsRefusesACraftedDatasetName(t *testing.T) {
	err := AddNewColumns(nil, `my_table"; DROP TABLE system_users; --`, []dtt_2_column_crud.ModifiedCol{
		{NewName: "note", DataType: "TEXT"},
	})
	if err == nil || !strings.Contains(err.Error(), "identifier") {
		t.Fatalf("error = %v, want a refusal naming the invalid identifier", err)
	}
}

func TestAddNewColumnsRefusesACraftedColumnType(t *testing.T) {
	err := AddNewColumns(nil, "my_table", []dtt_2_column_crud.ModifiedCol{
		{NewName: "note", DataType: "TEXT; DROP TABLE system_users"},
	})
	if err == nil || !strings.Contains(err.Error(), "column type not allowed") {
		t.Fatalf("error = %v, want a refusal naming the disallowed column type", err)
	}
}

func TestAddNewColumnsRefusesACraftedColumnName(t *testing.T) {
	err := AddNewColumns(nil, "my_table", []dtt_2_column_crud.ModifiedCol{
		{NewName: `note" , add_column int; --`, DataType: "TEXT"},
	})
	if err == nil || !strings.Contains(err.Error(), "identifier") {
		t.Fatalf("error = %v, want a refusal naming the invalid identifier", err)
	}
}
