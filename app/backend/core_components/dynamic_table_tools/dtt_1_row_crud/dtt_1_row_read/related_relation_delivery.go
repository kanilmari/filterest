// related_relation_delivery.go
// Leaves out the relations whose own column the reader does not receive.
// Bridges field delivery metadata with the related rows of both directions.
// Exists because listing two rows as related tells the value of the column that relates them.
package dtt_1_row_read

import (
	"log"
	"slices"

	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/dynamic_table_tools/dtt_card_picture"
	dtt_utils "easelect/backend/core_components/dynamic_table_tools/dtt_utils"
)

// deliverableIncomingRelations keeps the relations an ordinary reader may follow from the
// parent to the rows that refer to it. The parent's gallery and its other file relations
// stay whatever their column's setting: those files are the parent row's own content.
// An administrator follows every relation, as before. A dataset whose columns cannot be
// listed is left out.
func deliverableIncomingRelations(db dbutils.Querier, relations []FKInfo, parentTable string, gallery *dtt_card_picture.PictureRelation, reader searchReader) []FKInfo {
	if reader.isCurrentAdministrator() {
		return relations
	}
	statuses, err := dtt_card_picture.ListRelationStatuses(db, parentTable)
	if err != nil {
		log.Printf("\033[33mwarning: file relations of %s not readable: %s\033[0m", parentTable, err)
	}
	holdsFiles := func(relation FKInfo) bool {
		return gallery != nil && gallery.ChildTable == relation.Referencing_table && gallery.ForeignKey == relation.Referencing_column ||
			slices.ContainsFunc(statuses, func(status dtt_card_picture.RelationStatus) bool {
				return status.ChildTable == relation.Referencing_table && status.ForeignKeyColumn == relation.Referencing_column
			})
	}
	delivered := map[string][]string{}
	kept := make([]FKInfo, 0, len(relations))
	for _, relation := range relations {
		columns, read := delivered[relation.Referencing_table]
		if !read {
			if columns, err = getVisibleColumnNames(db, relation.Referencing_table); err != nil {
				log.Printf("\033[31merror: delivered columns of %s: %s\033[0m", relation.Referencing_table, err)
			}
			delivered[relation.Referencing_table] = columns
		}
		if slices.Contains(columns, relation.Referencing_column) || holdsFiles(relation) {
			kept = append(kept, relation)
		}
	}
	return kept
}

// deliverableOutgoingRelations keeps the relations an ordinary reader may follow from the
// row to the rows it refers to.
func deliverableOutgoingRelations(db dbutils.Querier, relations map[string]dtt_utils.ForeignKey, table string, reader searchReader) (map[string]dtt_utils.ForeignKey, error) {
	if len(relations) == 0 || reader.isCurrentAdministrator() {
		return relations, nil
	}
	columns, err := getVisibleColumnNames(db, table)
	if err != nil {
		return nil, err
	}
	kept := make(map[string]dtt_utils.ForeignKey, len(relations))
	for column, relation := range relations {
		if slices.Contains(columns, column) {
			kept[column] = relation
		}
	}
	return kept, nil
}
