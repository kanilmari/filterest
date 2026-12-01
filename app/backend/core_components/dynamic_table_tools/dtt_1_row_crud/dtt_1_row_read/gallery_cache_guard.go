// gallery_cache_guard.go
// Authorizes existing gallery-derived caches independently of optional enrichment.
// Between every row response and the file route on one side and the gallery's own rights on the other.
// Relation metadata and filename classification stay server-side; visible rows use the caller.
// Preserves K121 kept pictures and never fills a cache after the guard removes it.
package dtt_1_row_read

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/dynamic_table_tools/dtt_card_picture"
	dtt_models "easelect/backend/core_components/dynamic_table_tools/dtt_models"
	"github.com/lib/pq"
)

func prepareRowsForCardResponse(q dbutils.Querier, table string, rows []map[string]interface{}, columns map[int]dtt_models.ColumnInfo, visible []string, actor dbutils.RequestActorContext, enrich bool) error {
	gallery := &cardGalleryRead{}
	if enrich {
		logCardSupportEnrichmentWarning(table, enrichRowsWithCardSupportColumns(q, table, rows, columns, visible, actor, gallery))
	}
	return guardGalleryCachedImages(q, table, rows, actor, gallery)
}

func guardGalleryCachedImages(q dbutils.Querier, table string, rows []map[string]interface{}, actor dbutils.RequestActorContext, gallery *cardGalleryRead) error {
	// Use the existing owning relation-metadata connection for classification,
	// even if the caller cannot SELECT the gallery. Only parent-bound file references
	// are read; normalization and ownership classification stay in the K121 resolver.
	return guardGalleryCachedImagesOn(q, galleryMetadataQuerier(q), table, rows, actor, gallery)
}

// guardGalleryCachedImagesOn is the guard for a caller that names the owning metadata
// connection itself; see cardGalleryRead.discoverOn.
func guardGalleryCachedImagesOn(q, metadata dbutils.Querier, table string, rows []map[string]interface{}, actor dbutils.RequestActorContext, gallery *cardGalleryRead) error {
	var cachedRows []map[string]interface{}
	for _, row := range rows {
		if normalizeCardSupportValue(row["cached_image"]) != "" {
			cachedRows = append(cachedRows, row)
		}
	}
	if len(cachedRows) == 0 {
		return nil
	}
	if gallery == nil {
		gallery = &cardGalleryRead{}
	}
	err := gallery.discoverOn(metadata, metadata, table)
	if err != nil || gallery.relation == nil {
		return err
	}
	matching, err := readMatchingGalleryFilenames(metadata, *gallery.relation, cachedRows, gallery.parentTableUID)
	if err != nil {
		return err
	}
	if len(matching) == 0 {
		return nil
	}
	images, _ := gallery.visibleImages(q, collectCardSupportRowIDs(cachedRows), actor)
	// Permission/content failures cannot rescue a gallery-derived cache through
	// the metadata connection. Independent media still passes its own response guard.
	filterGalleryCachedImages(cachedRows, matching, images, gallery.parentTableUID)
	return nil
}

// clearUnidentifiedCachedImages removes the cached picture of rows the guard cannot
// match with their gallery, because the response has no usable row id for them.
func clearUnidentifiedCachedImages(rows []map[string]interface{}) {
	for _, row := range rows {
		if id, ok := coerceCardSupportRowID(row["id"]); !ok || id <= 0 {
			clearGalleryCachedImage(row)
		}
	}
}

// guardRowsOfDataset authorizes the cached pictures of rows a response lists for one
// dataset beside its main rows. metadata is the request's own owning connection.
func guardRowsOfDataset(q, metadata dbutils.Querier, table string, rows []map[string]interface{}, actor dbutils.RequestActorContext) error {
	clearUnidentifiedCachedImages(rows)
	return guardGalleryCachedImagesOn(q, metadata, table, rows, actor, nil)
}

// requestGalleryMetadata is the owning connection a request classifies cached pictures
// through. It stays on the request transaction when that one belongs to the same pool, so
// classification never waits for a second connection of a pool the request already holds.
func requestGalleryMetadata(request *http.Request, currentDb *sql.DB) dbutils.Querier {
	if backend.Db == nil {
		return currentDb
	}
	return newStoragePermissionQuerier(request.Context(), backend.Db, currentDb)
}

// cachedPictureFileVisible decides a file that a derived cache of the parent row names,
// by the same gallery, the same identity and the same visible rows as the row responses.
// A gallery row carries the file when the classifier or the file route itself reads its
// stored name as this file, so no spelling makes the two disagree. A file no gallery row of
// that parent carries is not the gallery's to hide, unless the parent's relations could
// not all be read: an unreadable one may be the gallery that hides it, so then only a
// visible row opens the file. metadata reads relations and file references only; q is the
// caller's connection, and a failed gallery read is returned as an error, never retried on
// metadata.
func cachedPictureFileVisible(q func(galleryTable string) (dbutils.Querier, error), metadata dbutils.Querier, actor dbutils.RequestActorContext, parentTable string, request StorageReadRequest, relationsReadable bool) (bool, error) {
	gallery := &cardGalleryRead{}
	if err := gallery.discoverOn(metadata, metadata, parentTable); err != nil {
		return false, err
	}
	if gallery.relation == nil {
		return relationsReadable, nil
	}
	file := fmt.Sprintf("%s/%d/%s", request.TableUID, request.ParentRowID, request.Filename)
	identity, own := ownGalleryPictureIdentity(file, gallery.parentTableUID, request.ParentRowID)
	// The classifier shortens a name with a ? or #. A shortened name may say that a gallery
	// could carry this file, but never that a visible row does.
	exact := own && identity == file
	carries := func(filename string, identityDecides bool) bool {
		if storageReferenceMatches(filename, gallery.parentTableUID, request.ParentRowID, request) {
			return true
		}
		galleryIdentity, galleryOwn := ownGalleryPictureIdentity(filename, gallery.parentTableUID, request.ParentRowID)
		return own && galleryOwn && galleryIdentity == identity && identityDecides
	}
	filenames, err := readGalleryFilenames(metadata, *gallery.relation, []interface{}{request.ParentRowID})
	if err != nil {
		return false, err
	}
	derived := false
	for _, stored := range filenames {
		derived = derived || carries(stored.filename, true)
	}
	if !derived {
		return relationsReadable, nil
	}
	reader, err := q(gallery.relation.ChildTable)
	if err != nil {
		return false, err
	}
	images, err := gallery.visibleImages(reader, []int64{request.ParentRowID}, actor)
	if err != nil {
		return false, err
	}
	for _, filename := range images[fmt.Sprint(request.ParentRowID)].visibleFilenames {
		if carries(filename, exact) {
			return true, nil
		}
	}
	return false, nil
}

func readMatchingGalleryFilenames(q dbutils.Querier, relation dtt_card_picture.PictureRelation, parents []map[string]interface{}, parentTableUID string) (map[string][]string, error) {
	var ids []interface{}
	identities := map[int64]string{}
	for _, row := range parents {
		id, ok := coerceCardSupportRowID(row["id"])
		if !ok {
			continue
		}
		identity, own := ownGalleryPictureIdentity(normalizeCardSupportValue(row["cached_image"]), parentTableUID, id)
		if !own {
			continue
		}
		identities[id] = identity
		ids = append(ids, id)
	}
	matching := map[string][]string{}
	filenames, err := readGalleryFilenames(q, relation, ids)
	if err != nil {
		return nil, err
	}
	for _, stored := range filenames {
		if identity, own := ownGalleryPictureIdentity(stored.filename, parentTableUID, stored.parentID); own && identity == identities[stored.parentID] {
			key := fmt.Sprint(stored.parentID)
			matching[key] = append(matching[key], stored.filename)
		}
	}
	return matching, nil
}

type storedGalleryFilename struct {
	parentID int64
	filename string
}

// readGalleryFilenames reads only the file references of these parents' gallery pictures.
// The callers compare them in Go, through K121, rather than duplicating its placement
// rules in SQL.
func readGalleryFilenames(q dbutils.Querier, relation dtt_card_picture.PictureRelation, parentIDs []interface{}) ([]storedGalleryFilename, error) {
	if len(parentIDs) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(parentIDs))
	for index := range parentIDs {
		placeholders[index] = fmt.Sprintf("$%d", index+1)
	}
	query := fmt.Sprintf("SELECT %s,%s FROM %s WHERE %s IN (%s) AND %s", pq.QuoteIdentifier(relation.ForeignKey), pq.QuoteIdentifier(relation.FilenameColumn), pq.QuoteIdentifier(relation.ChildTable), pq.QuoteIdentifier(relation.ForeignKey), strings.Join(placeholders, ","), relation.PictureCondition(""))
	result, err := q.Query(query, parentIDs...)
	if err != nil {
		return nil, err
	}
	defer result.Close()
	var filenames []storedGalleryFilename
	for result.Next() {
		var stored storedGalleryFilename
		if err := result.Scan(&stored.parentID, &stored.filename); err != nil {
			return nil, err
		}
		filenames = append(filenames, stored)
	}
	return filenames, result.Err()
}
