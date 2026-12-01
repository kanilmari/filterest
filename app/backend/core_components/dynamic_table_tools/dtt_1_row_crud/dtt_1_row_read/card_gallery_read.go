// card_gallery_read.go
// Shares gallery discovery and authorized image results within one response page.
// Optional enrichment and mandatory cache authorization consume the same read result.
// Never shared across requests or streamed packets; failures never trigger an admin content read.
package dtt_1_row_read

import (
	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/dynamic_table_tools/dtt_card_picture"
	"easelect/backend/core_components/permissions"
)

type cardGalleryRead struct {
	relation       *dtt_card_picture.PictureRelation
	parentTableUID string
	discovered     bool
	discoveryErr   error
	contentRead    bool
	images         map[string]canonicalAssetImageValue
	contentErr     error
}

// galleryMetadataQuerier is the owning connection relation metadata and file references
// are read through, within the caller's read budget; without one it is q itself.
func galleryMetadataQuerier(q dbutils.Querier) dbutils.Querier {
	if backend.Db == nil {
		return q
	}
	return dbutils.ReadBudgetFallback(q, backend.Db)
}

func (gallery *cardGalleryRead) discover(q dbutils.Querier, parentTable string) error {
	return gallery.discoverOn(q, galleryMetadataQuerier(q), parentTable)
}

// discoverOn is discover for a caller that names the owning connection itself, so a
// request that already holds one connection never waits here for a second one.
func (gallery *cardGalleryRead) discoverOn(q, owner dbutils.Querier, parentTable string) error {
	if gallery.discovered {
		return gallery.discoveryErr
	}
	gallery.discovered = true
	relation, err := dtt_card_picture.PictureRelationOf(q, parentTable)
	if (relation == nil || err != nil) && q != owner {
		fallback, fallbackErr := dtt_card_picture.PictureRelationOf(owner, parentTable)
		if fallbackErr == nil && fallback != nil {
			relation, err = fallback, nil
		} else if err == nil {
			err = fallbackErr
		}
	}
	gallery.relation, gallery.discoveryErr = relation, err
	if err != nil || relation == nil {
		return err
	}
	gallery.parentTableUID, gallery.discoveryErr = getTableUID(parentTable, owner)
	return gallery.discoveryErr
}

func (gallery *cardGalleryRead) visibleImages(q dbutils.Querier, rowIDs []int64, actor dbutils.RequestActorContext) (map[string]canonicalAssetImageValue, error) {
	if gallery.contentRead {
		return gallery.images, gallery.contentErr
	}
	gallery.contentRead = true
	allowed, err := permissions.CheckRouteTablePermission(q, "/api/get-results", actor.UserID,
		permissions.RouteTableScope{TableName: gallery.relation.ChildTable}, permissions.AccessControlRouteTableOptions(false))
	if err == nil && allowed {
		gallery.images, err = fetchCanonicalAssetImageValues(q, *gallery.relation, rowIDs, actor)
	}
	gallery.contentErr = err
	return gallery.images, err
}
