// site_share_image.go
// Reads the site's and each dataset's optional link-preview image and the one frame it is shared in.
// Connects the administrator uploads, storage delivery and every page head.
// A missing or malformed setting leaves link previews on the site icon, as before (K68).
package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"

	"easelect/backend/core_components/system_config_checks"
)

// DatasetShareImageRole is the dataset image registry's role for a dataset's own share image.
const DatasetShareImageRole = "share"

// SiteShareImageConfigKey names the settings row that only its administrator API writes;
// the generic settings writers refuse it (system_config_checks).
const SiteShareImageConfigKey = system_config_checks.SiteShareImageKey

// The frame every link preview is cropped to: 1.91:1, the size Facebook, LinkedIn
// and X recommend for a large preview. The variant folder is named after it.
const (
	ShareImageWidth   = 1200
	ShareImageHeight  = 630
	ShareImageVariant = "1200x630"
)

// SiteShareImage is the stored original; pages and previews use its cropped variant.
type SiteShareImage struct {
	StorageKey   string `json:"storage_key"`
	OriginalName string `json:"original_name"`
	MIMEType     string `json:"mime_type"`
}

// shareImageMIMETypes lists the formats every preview service reads; WebP is left
// out because several of them still ignore it.
var shareImageMIMETypes = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg"}

// ShareImageMIMEType answers the stored type of an allowed share image extension, or "".
func ShareImageMIMEType(ext string) string {
	return shareImageMIMETypes[strings.ToLower(ext)]
}

// siteShareImageQuery reads the setting; the upload reads it inside its own transaction.
const siteShareImageQuery = `SELECT json_value FROM public.system_config WHERE key = $1`

// ReadSiteShareImage returns nil when no image is set or it was removed.
func ReadSiteShareImage(ctx context.Context, db *sql.DB) (*SiteShareImage, error) {
	if db == nil {
		return nil, errors.New("site share image database unavailable")
	}
	return scanSiteShareImage(db.QueryRowContext(ctx, siteShareImageQuery, SiteShareImageConfigKey))
}

// ReadSiteShareImageTx is ReadSiteShareImage inside the caller's transaction, so a
// writer holding the pool's only connection never waits for a second one.
func ReadSiteShareImageTx(ctx context.Context, tx *sql.Tx) (*SiteShareImage, error) {
	if tx == nil {
		return nil, errors.New("site share image transaction unavailable")
	}
	return scanSiteShareImage(tx.QueryRowContext(ctx, siteShareImageQuery, SiteShareImageConfigKey))
}

func scanSiteShareImage(row *sql.Row) (*SiteShareImage, error) {
	var raw []byte
	err := row.Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var image SiteShareImage
	if err := json.Unmarshal(raw, &image); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", SiteShareImageConfigKey, err)
	}
	if err := ValidateSiteShareImage(image); err != nil {
		return nil, err
	}
	return &image, nil
}

// ValidateSiteShareImage confines configuration, delivery and cleanup to this feature's files.
func ValidateSiteShareImage(image SiteShareImage) error {
	key := image.StorageKey
	parts := strings.Split(key, "/")
	if len(parts) != 4 || parts[0] != "site_media" || parts[1] != "share" || parts[2] != "original" ||
		key != path.Clean(key) || strings.Contains(key, `\`) || strings.TrimSpace(parts[3]) != parts[3] ||
		parts[3] == "" || strings.HasPrefix(parts[3], ".") {
		return errors.New("invalid site share image storage key")
	}
	if mimeType := ShareImageMIMEType(path.Ext(key)); mimeType == "" || image.MIMEType != mimeType {
		return errors.New("invalid site share image media type")
	}
	return nil
}

// SiteShareImageVariantKey is the storage key of the cropped image previews use.
func SiteShareImageVariantKey(image *SiteShareImage) string {
	if image == nil || ValidateSiteShareImage(*image) != nil {
		return ""
	}
	return path.Join("site_media", "share", ShareImageVariant, path.Base(image.StorageKey))
}

// SiteShareImageMatches serves only the configured image's cropped variant: the
// original stays private, and no other file under site_media/share is reachable.
func SiteShareImageMatches(image *SiteShareImage, key string) bool {
	variant := SiteShareImageVariantKey(image)
	return variant != "" && key == variant
}

// DatasetShareImageVariantKey names the cropped variant of a dataset's stored share
// image, or "" when the stored key is not exactly <table_uid>/dataset_media/share/original/<file>
// of an allowed type, so a page head never points at another dataset's or row's file.
func DatasetShareImageVariantKey(tableUID int, storageKey string) string {
	if tableUID <= 0 {
		return ""
	}
	folder := path.Join(strconv.Itoa(tableUID), "dataset_media", DatasetShareImageRole)
	name, found := strings.CutPrefix(storageKey, folder+"/original/")
	if !found || name == "" || storageKey != path.Clean(storageKey) || strings.ContainsAny(name, `/\`) ||
		strings.TrimSpace(name) != name || strings.HasPrefix(name, ".") || ShareImageMIMEType(path.Ext(name)) == "" {
		return ""
	}
	return path.Join(folder, ShareImageVariant, name)
}

// ReadDatasetShareImageVariantKey answers the cropped share image of one dataset, or ""
// when it has none. A page head shows it only to a reader the page already admitted, and
// storage serves it only to a reader of that dataset.
func ReadDatasetShareImageVariantKey(ctx context.Context, db *sql.DB, tableUID int) (string, error) {
	if db == nil {
		return "", errors.New("dataset share image database unavailable")
	}
	var storageKey string
	err := db.QueryRowContext(ctx, `SELECT storage_key FROM public.system_dataset_media WHERE table_uid = $1 AND media_role = $2`,
		tableUID, DatasetShareImageRole).Scan(&storageKey)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return DatasetShareImageVariantKey(tableUID, storageKey), nil
}
