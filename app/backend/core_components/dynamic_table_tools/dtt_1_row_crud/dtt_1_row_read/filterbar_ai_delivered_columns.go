// filterbar_ai_delivered_columns.go
// Lists the columns the AI planner may be told about.
// Bridges the dataset editor's column descriptions with the delivery rules of result rows.
// Exists so a plan and its answer name only fields the dataset's readers can receive.
package dtt_1_row_read

import (
	dtt_2_column_crud "easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_read"
)

// readFilterbarAIDeliveredColumns keeps the editor's description of the delivered columns.
func readFilterbarAIDeliveredColumns(dataset string) ([]map[string]interface{}, error) {
	columns, err := dtt_2_column_crud.GetTableColumnsWithTypesAndIDs(dataset)
	if err != nil {
		return nil, err
	}
	metadata, err := dtt_2_column_read.GetColumnsMapForTable(dataset)
	if err != nil {
		return nil, err
	}
	delivered := make(map[string]bool, len(metadata))
	for _, column := range metadata {
		delivered[column.ColumnName] = true
	}
	kept := make([]map[string]interface{}, 0, len(columns))
	for _, column := range columns {
		if name, _ := column["column_name"].(string); delivered[name] {
			kept = append(kept, column)
		}
	}
	return kept, nil
}
