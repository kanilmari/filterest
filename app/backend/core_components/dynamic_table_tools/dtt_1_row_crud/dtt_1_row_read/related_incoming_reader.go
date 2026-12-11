// related_incoming_reader.go
// Reads incoming relations with a bounded gallery snapshot lifetime.
// Separates administrator metadata from the viewer's gallery and picture reads.
// Releases the snapshot before any other pooled read, preserving response order.
package dtt_1_row_read

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/row_mutation_policy"
	"easelect/backend/core_components/dynamic_table_tools/dtt_card_picture"
	dtt_utils "easelect/backend/core_components/dynamic_table_tools/dtt_utils"
)

type incomingRelatedMetadata struct {
	fk           FKInfo
	types        map[string]interface{}
	foreignKeys  map[string]dtt_utils.ForeignKey
	titleTargets map[string]recordTitleTargetMetadata
	kind         string
}

// prepareIncomingRelatedMetadata performs the owner-only catalogue reads before
// reserving the gallery connection. A role transaction cannot replace these
// reads: information_schema hides foreign keys from non-owning roles.
//
// A relation answered with its count alone sends no rows, so it needs no column,
// label or title metadata: the browser asks for a tab's rows, with this metadata,
// when the tab opens. Skipping catalogue reads for count-only relations
// keeps the initial article request independent of their column metadata.
func prepareIncomingRelatedMetadata(currentDb *sql.DB, fkInfos []FKInfo, childFilter, userRole string,
	kinds map[string]string, regularCount int, canRead relatedDatasetPermissionChecker) ([]incomingRelatedMetadata, error) {
	metadata := make([]incomingRelatedMetadata, 0, len(fkInfos))
	for _, fk := range fkInfos {
		if childFilter != "" && fk.Referencing_table != childFilter {
			continue
		}
		kind := classifyRelatedTableKind(fk.Referencing_table, kinds)
		if !shouldEagerLoadRelatedRows(childFilter, kind, regularCount) {
			metadata = append(metadata, incomingRelatedMetadata{fk: fk, kind: kind})
			continue
		}
		types, err := getIncomingRelatedColumnDataTypes(fk.Referencing_table, currentDb)
		if err != nil {
			log.Printf("\033[33mwarning: related items type metadata lookup failed for %s: %s\033[0m", fk.Referencing_table, err)
			types = map[string]interface{}{}
		} else {
			types = enrichServiceCatalogModerationDataTypes(fk.Referencing_table, types)
		}
		foreignKeys, err := dtt_utils.GetForeignKeysForTable(fk.Referencing_table)
		if err != nil {
			log.Printf("\033[33mwarning: related label metadata unavailable for table %s: %s\033[0m", fk.Referencing_table, err)
			foreignKeys = map[string]dtt_utils.ForeignKey{}
		}
		labels, types, err := authorizeRelatedNestedMetadata(foreignKeys, types, canRead)
		if err != nil {
			log.Printf("\033[31merror: authorizing nested foreign keys from table %s: %s\033[0m", fk.Referencing_table, err)
			return nil, errors.New("error authorizing related datasets")
		}
		types, titleTargets := relatedRecordTitleAliasSources(currentDb, labels, types)
		// Keep all FK candidates for NULL projections; only authorized metadata
		// above may describe their targets to the frontend.
		metadata = append(metadata, incomingRelatedMetadata{fk: fk, types: types, foreignKeys: foreignKeys, titleTargets: titleTargets, kind: kind})
	}
	return metadata, nil
}

// readIncomingRelatedTable uses only its querier, including policy, audit and
// media reads. Calling it with a snapshot never acquires a second connection.
func readIncomingRelatedTable(q dbutils.Querier, meta incomingRelatedMetadata, parentID int,
	childFilter string, regularCount int, actor dbutils.RequestActorContext, gallery *dtt_card_picture.PictureRelation) (*RelatedTableResult, error) {
	fk := meta.fk
	result := RelatedTableResult{Table_name: fk.Referencing_table, Column_name: fk.Referencing_column,
		RelationKind: meta.kind, ReferenceDirection: relatedReferenceDirectionIncoming,
		FilterValue: parentID, Types: meta.types, Rows: []map[string]interface{}{}}
	if !shouldEagerLoadRelatedRows(childFilter, meta.kind, regularCount) {
		policy, err := getLegacyMustTrueReadPolicy(q, fk.Referencing_table)
		if err != nil {
			log.Printf("\033[31merror: fetching row policy metadata for table %s: %s\033[0m", fk.Referencing_table, err)
			return nil, nil
		}
		result.RowCount, err = countRelatedRows(q, fk.Referencing_table, fk.Referencing_column, parentID, actor.UserRole, actor.UserID, policy)
		if err != nil {
			log.Printf("\033[31merror: counting related rows from table %s: %s\033[0m", fk.Referencing_table, err)
			return nil, nil
		}
		return &result, nil
	}
	columns, err := getVisibleColumnNames(q, fk.Referencing_table)
	if err != nil {
		log.Printf("\033[31merror: fetching visible columns from table %s: %s\033[0m", fk.Referencing_table, err)
		return nil, nil
	}
	actors, err := row_mutation_policy.ReadRowActorColumns(q, fk.Referencing_table)
	if err != nil {
		return nil, errors.New("error reading related actor columns")
	}
	policy, err := getLegacyMustTrueReadPolicy(q, fk.Referencing_table)
	if err != nil {
		log.Printf("\033[31merror: fetching row policy metadata for table %s: %s\033[0m", fk.Referencing_table, err)
		return nil, nil
	}
	order := ""
	if gallery != nil && gallery.ChildTable == fk.Referencing_table && gallery.ForeignKey == fk.Referencing_column {
		order = galleryRowsOrder(gallery)
	}
	query, args := buildRelatedItemsQueryWithFKLabels(fk.Referencing_table, columns, meta.foreignKeys, meta.titleTargets, actors,
		fk.Referencing_column, parentID, actor.UserRole, actor.UserID, policy, order,
		newForeignLabelAuthorization(q, actor.UserRole, actor.UserID))
	rows, err := q.Query(query, args...)
	if err != nil {
		log.Printf("\033[31merror: fetching related rows from table %s: %s\033[0m", fk.Referencing_table, err)
		return nil, nil
	}
	result.Rows, err = scanRowsToMaps(rows)
	rows.Close()
	if err != nil {
		log.Printf("\033[31merror: reading related rows from table %s: %s\033[0m", fk.Referencing_table, err)
		return nil, nil
	}
	FilterIndependentMediaRows(q, actor, result.Rows)
	result.RowCount = len(result.Rows)
	return &result, nil
}

func readIncomingRelatedTables(request *http.Request, currentDb *sql.DB, metadata []incomingRelatedMetadata,
	parentTable string, parentID int, childFilter string, regularCount int,
	actor dbutils.RequestActorContext, gallery *dtt_card_picture.PictureRelation) ([]RelatedTableResult, map[string]interface{}, error) {
	results := make([]*RelatedTableResult, len(metadata))
	picture := map[string]interface{}{}
	shown := relatedPicture{}
	useSnapshot := gallery != nil && parentTable != rlsPilotTableName && gallery.ChildTable != rlsPilotTableName
	if useSnapshot {
		// Only gallery rows and the shown picture need one REPEATABLE READ
		// snapshot. End it before ordinary relations, appearance or capabilities
		// acquire pooled connections; saturation must never require two slots.
		err := func() error {
			tx, err := currentDb.BeginTx(request.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
			if err != nil {
				log.Printf("\033[31merror: gallery snapshot unavailable for %s: %s\033[0m", parentTable, err)
				return errors.New("error reading the gallery")
			}
			defer tx.Rollback()
			q := dbutils.BindQueryContext(request.Context(), tx)
			for i, meta := range metadata {
				if meta.fk.Referencing_table != gallery.ChildTable || meta.fk.Referencing_column != gallery.ForeignKey {
					continue
				}
				results[i], err = readIncomingRelatedTable(q, meta, parentID, childFilter, regularCount, actor, gallery)
				if err != nil {
					return err
				}
			}
			shown = readRelatedPicture(q, actor, parentTable, parentID)
			return nil
		}()
		if err != nil {
			return nil, nil, err
		}
	}
	for i, meta := range metadata {
		if useSnapshot && meta.fk.Referencing_table == gallery.ChildTable && meta.fk.Referencing_column == gallery.ForeignKey {
			continue
		}
		q, err := getPilotReadQuerier(request.Context(), meta.fk.Referencing_table, currentDb)
		if err != nil {
			return nil, nil, errors.New("error initializing related row visibility check")
		}
		results[i], err = readIncomingRelatedTable(q, meta, parentID, childFilter, regularCount, actor, gallery)
		if err != nil {
			return nil, nil, err
		}
	}
	// The galleries decide the cached pictures only here: their classification needs the
	// owning connection, which nothing may wait for while the snapshot holds another one.
	metadataDB := requestGalleryMetadata(request, currentDb)
	for i, result := range results {
		if result == nil || len(result.Rows) == 0 {
			continue
		}
		q, err := getPilotReadQuerier(request.Context(), result.Table_name, currentDb)
		if err != nil {
			return nil, nil, errors.New("error initializing related row visibility check")
		}
		if err := guardRowsOfDataset(q, metadataDB, result.Table_name, result.Rows, actor); err != nil {
			log.Printf("\033[31merror: authorizing card pictures of related table %s: %s\033[0m", result.Table_name, err)
			results[i] = nil
		}
	}
	ordered := []RelatedTableResult{}
	for _, result := range results {
		if result != nil {
			ordered = append(ordered, *result)
		}
	}
	// The pilot picture stays after its rows in the request transaction.
	parentQuerier, err := getPilotReadQuerier(request.Context(), parentTable, currentDb)
	if !useSnapshot && err == nil {
		shown = readRelatedPicture(parentQuerier, actor, parentTable, parentID)
	}
	if shown.fromCache && err == nil {
		shown.value, err = authorizeRelatedCardPicture(parentQuerier, metadataDB, actor, parentTable, parentID, shown.value)
	}
	if err != nil && shown.hasFields {
		log.Printf("\033[33mwarning: shown picture of %s row %d not authorized: %s\033[0m", parentTable, parentID, err)
	} else if shown.hasFields {
		picture["card_picture"] = shown.value
	}
	return ordered, picture, nil
}

// relatedPicture is the parent's shown picture before its gallery has authorized it.
// hasFields is false when the response names no picture at all.
type relatedPicture struct {
	value                string
	fromCache, hasFields bool
}

func readRelatedPicture(q dbutils.Querier, actor dbutils.RequestActorContext, parentTable string, parentID int) relatedPicture {
	value, fromCache, hasFields, err := readRelatedCardPicture(q, actor, parentTable, parentID)
	if err != nil {
		log.Printf("\033[33mwarning: shown picture of %s row %d not readable: %s\033[0m", parentTable, parentID, err)
		return relatedPicture{}
	}
	return relatedPicture{value, fromCache, hasFields}
}
