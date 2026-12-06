// column_create.go
// Executes ALTER TABLE ADD COLUMN statements for newly added columns.
// Called as part of the column modification workflow when new columns
// are added to an existing table.

package dtt_2_column_create

import (
	"database/sql"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud" // esim. täältä saa ModifiedCol
	"easelect/backend/core_components/lang"
	security "easelect/backend/core_components/security"
	"fmt"
	"strings"
)

func AddNewColumns(tx *sql.Tx, sanitizedTableName string, addedCols []dtt_2_column_crud.ModifiedCol) error {
	fmt.Println("Adding new columns (if any):", addedCols)
	// The parameter name promises a sanitised table name, and the handler does
	// sanitise it. The promise is checked here as well, because this function
	// assembles the statement: a later caller that forgets must fail, not
	// compose SQL from whatever it was given.
	sTableName, err := security.SanitizeIdentifier(sanitizedTableName)
	if err != nil {
		return err
	}
	addedColumnNames := make([]string, 0, len(addedCols))
	for _, acol := range addedCols {
		fmt.Println("Adding column:", acol)
		sNewName, err2 := security.SanitizeIdentifier(acol.NewName)
		if err2 != nil {
			return err2
		}

		newType := strings.ToUpper(acol.DataType)
		if newType == "VARCHAR" && acol.Length != nil {
			newType = fmt.Sprintf("VARCHAR(%d)", *acol.Length)
		}
		// The column type is the one part of this statement that is not an
		// identifier, so it is checked against the shared allowlist here rather
		// than only in the handler above.
		if !security.AllowedDataType(newType) {
			return fmt.Errorf("column type not allowed for %s.%s: %s", sTableName, sNewName, newType)
		}

		addStmt := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s",
			sTableName, sNewName, newType)

		fmt.Println("Executing:", addStmt)
		_, err2 = tx.Exec(addStmt)
		if err2 != nil {
			fmt.Println("Error adding new column:", err2)
			return err2
		}
		addedColumnNames = append(addedColumnNames, sNewName)
	}
	return lang.EnsureColumnInterfaceLabels(tx, sTableName, addedColumnNames)
}
