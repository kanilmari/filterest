// dataset_header_config.go
// Admin API handlers for dataset header copy and dataset presentation media.
// Bridges system metadata, validated storage uploads, and the admin editor workflow.
// Exists to keep dataset header configuration in one backend surface instead of generic CRUD routes.
package system_table_tools

import (
	"database/sql"
	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/lang_key_naming"
	"easelect/backend/core_components/runtimepaths"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

type datasetHeaderTextConfig struct {
	LangKey          string `json:"lang_key"`
	Fi               string `json:"fi"`
	En               string `json:"en"`
	Ch               string `json:"ch"`
	UsageExplanation string `json:"usage_explanation"`
}

type datasetHeaderConfigResponse struct {
	DatasetName           string                  `json:"dataset_name"`
	Title                 datasetHeaderTextConfig `json:"title"`
	Slogan                datasetHeaderTextConfig `json:"slogan"`
	SearchPlaceholder     datasetHeaderTextConfig `json:"search_placeholder"`
	CoverImagePath        string                  `json:"cover_image_path"`
	BackgroundImagePath   string                  `json:"background_image_path"`
	CoverImageHidden      bool                    `json:"cover_image_hidden"`
	BackgroundImageHidden bool                    `json:"background_image_hidden"`
	// ShareImagePath is the 1200×630 crop a shared link to the dataset previews (K68); "" when unset.
	ShareImagePath string `json:"share_image_path"`
}

// datasetShareImageInvalidLangKey names the one message for a share image of the wrong
// type, size or dimensions; its fallback copy is in dataset_header_config_translation_fallbacks.js.
const datasetShareImageInvalidLangKey = "dataset_header_config_share_image_invalid"

type datasetHeaderQueryer interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

// GetDatasetHeaderConfigHandler returns dataset header copy overrides for one dataset.
// GET /api/dataset-header-config/{datasetName}
func GetDatasetHeaderConfigHandler(w http.ResponseWriter, r *http.Request) {

	datasetName := strings.TrimPrefix(r.URL.Path, "/api/dataset-header-config/")
	if datasetName == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "dataset name is required")
		return
	}

	config, err := readDatasetHeaderConfigWithQueryer(backend.Db, datasetName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpresponse.RespondWithError(w, http.StatusNotFound, "dataset not found")
			return
		}
		log.Printf("\033[31merror: [GetDatasetHeaderConfigHandler] read failed for %q: %v\033[0m", datasetName, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error fetching dataset header config")
		return
	}

	httpresponse.RespondWithJSON(w, http.StatusOK, config)
}

// SaveDatasetHeaderConfigHandler stores header copy and dataset-specific presentation media.
// POST /api/dataset-header-config/save
// Multipart fields cover_image/background_image (with remove_* and hide_*) and share_image
// (with remove_share_image). The share image takes one PNG or JPEG under 10 MiB of at least
// 600×315 px and is cropped around its centre to 1200×630 px; it has no hide switch.
func SaveDatasetHeaderConfigHandler(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseMultipartForm(20 << 20); err != nil {
		log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] multipart parse failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusBadRequest, "multipart parse error")
		return
	}

	datasetName := strings.TrimSpace(r.FormValue("dataset_name"))
	if datasetName == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "dataset_name is required")
		return
	}

	tx, ok := dbutils.RequireTx(r.Context())
	if !ok {
		log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] failed to acquire transaction\033[0m")
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "transaction start failed")
		return
	}

	var tableUID int
	if err := tx.QueryRow(`SELECT table_uid FROM system_db_tables WHERE table_name = $1`, datasetName).Scan(&tableUID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpresponse.RespondWithError(w, http.StatusNotFound, "dataset not found")
			return
		}
		log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] dataset existence check failed for %q: %v\033[0m", datasetName, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error validating dataset")
		return
	}

	if err := saveDatasetHeaderLangKeyConfig(tx, datasetName, buildDatasetHeaderTextConfigs(r, datasetName)); err != nil {
		log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] lang key update failed for %q: %v\033[0m", datasetName, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error saving dataset header translations")
		return
	}

	storageDir := resolveStorageDir()

	for _, request := range []struct {
		role        string
		fileField   string
		removeField string
		hideField   string // "" for a role that is never hidden
	}{
		// The share image goes first: its stricter checks can refuse the request before a
		// cover or background file, which has no rollback cleanup, is written.
		{role: backend.DatasetShareImageRole, fileField: "share_image", removeField: "remove_share_image"},
		{role: "cover", fileField: "cover_image", removeField: "remove_cover_image", hideField: "hide_cover_image"},
		{role: "background", fileField: "background_image", removeField: "remove_background_image", hideField: "hide_background_image"},
	} {
		removeMedia := strings.EqualFold(strings.TrimSpace(r.FormValue(request.removeField)), "true")
		hideMedia := request.hideField != "" && strings.EqualFold(strings.TrimSpace(r.FormValue(request.hideField)), "true")
		fileHeader, err := readOptionalMultipartFile(r, request.fileField)
		if err != nil {
			log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] %s upload read failed: %v\033[0m", request.role, err)
			httpresponse.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}
		shareRole := request.role == backend.DatasetShareImageRole
		if shareRole && r.MultipartForm != nil && len(r.MultipartForm.File[request.fileField]) > 1 {
			httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: http.StatusBadRequest, LangKey: datasetShareImageInvalidLangKey, Message: "one share image required"})
			return
		}
		// The share image's replaced files are removed after commit, and a new upload's
		// files after rollback, as for the site share image (K68).
		oldShareKey, newShareKey := "", ""
		if shareRole && (removeMedia || fileHeader != nil) {
			if oldShareKey, err = lockDatasetShareImageKey(tx, tableUID); err != nil {
				log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] share image read failed: %v\033[0m", err)
				httpresponse.RespondWithError(w, http.StatusInternalServerError, "error reading dataset media")
				return
			}
		}
		if removeMedia {
			if _, err := tx.Exec(`DELETE FROM public.system_dataset_media WHERE table_uid = $1 AND media_role = $2`, tableUID, request.role); err != nil {
				log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] %s removal failed: %v\033[0m", request.role, err)
				httpresponse.RespondWithError(w, http.StatusInternalServerError, "error removing dataset media")
				return
			}
		}
		if fileHeader != nil {
			savedFile, err := saveDatasetMediaFile(storageDir, tableUID, request.role, fileHeader)
			if err != nil {
				log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] %s save failed: %v\033[0m", request.role, err)
				if request.role == backend.DatasetShareImageRole {
					httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: http.StatusBadRequest, LangKey: datasetShareImageInvalidLangKey, Message: "invalid share image"})
					return
				}
				httpresponse.RespondWithError(w, http.StatusBadRequest, err.Error())
				return
			}
			if shareRole {
				newShareKey = savedFile.StorageKey
				cleanup := func() {
					removePresentationMediaFiles(storageDir, datasetShareImageRoot(tableUID), filepath.Base(newShareKey))
				}
				if !dbutils.RegisterAfterRollbackHook(r.Context(), cleanup) {
					cleanup()
					httpresponse.RespondWithError(w, http.StatusInternalServerError, "rollback hook unavailable")
					return
				}
			}
			if _, err := tx.Exec(`
				INSERT INTO public.system_dataset_media (
					table_uid, media_role, storage_key, original_name, mime_type, hidden
				) VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (table_uid, media_role) DO UPDATE
				SET storage_key = EXCLUDED.storage_key,
				    original_name = EXCLUDED.original_name,
				    mime_type = EXCLUDED.mime_type,
				    hidden = EXCLUDED.hidden,
				    updated = now()
			`, tableUID, request.role, savedFile.StorageKey, savedFile.OriginalName, savedFile.MIMEType, hideMedia); err != nil {
				log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] %s metadata save failed: %v\033[0m", request.role, err)
				httpresponse.RespondWithError(w, http.StatusInternalServerError, "error saving dataset media metadata")
				return
			}
		} else if !removeMedia && request.hideField != "" {
			// Update only a stored image: hiding an empty slot must not create media.
			if _, err := tx.Exec(`UPDATE public.system_dataset_media SET hidden = $3, updated = now()
				WHERE table_uid = $1 AND media_role = $2`, tableUID, request.role, hideMedia); err != nil {
				log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] %s visibility save failed: %v\033[0m", request.role, err)
				httpresponse.RespondWithError(w, http.StatusInternalServerError, "error saving dataset media visibility")
				return
			}
		}
		if oldShareKey != "" && oldShareKey != newShareKey && backend.DatasetShareImageVariantKey(tableUID, oldShareKey) != "" {
			replaced := filepath.Base(oldShareKey)
			if !dbutils.RegisterAfterCommitHook(r.Context(), func() {
				removePresentationMediaFiles(storageDir, datasetShareImageRoot(tableUID), replaced)
			}) {
				httpresponse.RespondWithError(w, http.StatusInternalServerError, "commit hook unavailable")
				return
			}
		}
	}

	config, err := readDatasetHeaderConfigWithQueryer(tx, datasetName)
	if err != nil {
		log.Printf("\033[31merror: [SaveDatasetHeaderConfigHandler] read-after-write failed for %q: %v\033[0m", datasetName, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error reading saved dataset header config")
		return
	}

	httpresponse.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"message": "Dataset header config saved",
		"config":  config,
	})
}

func readDatasetHeaderConfig(datasetName string) (datasetHeaderConfigResponse, error) {
	return readDatasetHeaderConfigWithQueryer(backend.Db, datasetName)
}

func readDatasetHeaderConfigWithQueryer(q datasetHeaderQueryer, datasetName string) (datasetHeaderConfigResponse, error) {
	config := datasetHeaderConfigResponse{DatasetName: datasetName}

	var exists bool
	if err := q.QueryRow(`SELECT EXISTS (SELECT 1 FROM system_db_tables WHERE table_name = $1)`, datasetName).Scan(&exists); err != nil {
		return datasetHeaderConfigResponse{}, err
	}
	if !exists {
		return datasetHeaderConfigResponse{}, sql.ErrNoRows
	}

	var err error
	langKeys := datasetHeaderLangKeys(datasetName)
	config.Title, err = readDatasetHeaderTextConfig(q, langKeys.Title, datasetName, "title")
	if err != nil {
		return datasetHeaderConfigResponse{}, err
	}
	config.Slogan, err = readDatasetHeaderTextConfig(q, langKeys.Slogan, datasetName, "slogan")
	if err != nil {
		return datasetHeaderConfigResponse{}, err
	}
	config.SearchPlaceholder, err = readDatasetHeaderTextConfig(q, langKeys.SearchPlaceholder, datasetName, "search_placeholder")
	if err != nil {
		return datasetHeaderConfigResponse{}, err
	}
	var tableUID int
	var shareStorageKey string
	if err := q.QueryRow(`
		SELECT
			COALESCE(MAX(CASE WHEN media.media_role = 'cover' THEN '/storage/' || media.storage_key END), ''),
			COALESCE(MAX(CASE WHEN media.media_role = 'background' THEN '/storage/' || media.storage_key END), ''),
			COALESCE(BOOL_OR(media.hidden) FILTER (WHERE media.media_role = 'cover'), FALSE),
			COALESCE(BOOL_OR(media.hidden) FILTER (WHERE media.media_role = 'background'), FALSE),
			MAX(tables.table_uid),
			COALESCE(MAX(CASE WHEN media.media_role = 'share' THEN media.storage_key END), '')
		FROM public.system_db_tables AS tables
		LEFT JOIN public.system_dataset_media AS media ON media.table_uid = tables.table_uid
		WHERE tables.table_name = $1
	`, datasetName).Scan(&config.CoverImagePath, &config.BackgroundImagePath, &config.CoverImageHidden, &config.BackgroundImageHidden,
		&tableUID, &shareStorageKey); err != nil {
		return datasetHeaderConfigResponse{}, err
	}
	if variant := backend.DatasetShareImageVariantKey(tableUID, shareStorageKey); variant != "" {
		config.ShareImagePath = "/storage/" + variant
	}
	return config, nil
}

type datasetHeaderLangKeySet struct {
	Title             string
	Slogan            string
	SearchPlaceholder string
}

type datasetHeaderTextSaveRequest struct {
	FieldName        string
	LangKey          string
	Fi               string
	En               string
	Ch               string
	UsageExplanation string
}

func datasetHeaderLangKeys(datasetName string) datasetHeaderLangKeySet {
	return datasetHeaderLangKeySet{
		Title:             datasetName + "_front_page",
		Slogan:            "search_slogan_" + datasetName,
		SearchPlaceholder: lang_key_naming.SearchPlaceholderKey(datasetName),
	}
}

func datasetHeaderSourceHigh(datasetName, fieldName string) string {
	return datasetName
}

func legacyDatasetHeaderSourceHigh(datasetName, fieldName string) string {
	return fmt.Sprintf("%s:%s", datasetName, fieldName)
}

func buildDatasetHeaderTextConfigs(r *http.Request, datasetName string) []datasetHeaderTextSaveRequest {
	langKeys := datasetHeaderLangKeys(datasetName)
	return []datasetHeaderTextSaveRequest{
		{
			FieldName:        "title",
			LangKey:          langKeys.Title,
			Fi:               strings.TrimSpace(r.FormValue("title_fi")),
			En:               strings.TrimSpace(r.FormValue("title_en")),
			Ch:               strings.TrimSpace(r.FormValue("title_ch")),
			UsageExplanation: strings.TrimSpace(r.FormValue("title_usage_explanation")),
		},
		{
			FieldName:        "slogan",
			LangKey:          langKeys.Slogan,
			Fi:               strings.TrimSpace(r.FormValue("slogan_fi")),
			En:               strings.TrimSpace(r.FormValue("slogan_en")),
			Ch:               strings.TrimSpace(r.FormValue("slogan_ch")),
			UsageExplanation: strings.TrimSpace(r.FormValue("slogan_usage_explanation")),
		},
		{
			FieldName:        "search_placeholder",
			LangKey:          langKeys.SearchPlaceholder,
			Fi:               strings.TrimSpace(r.FormValue("placeholder_fi")),
			En:               strings.TrimSpace(r.FormValue("placeholder_en")),
			Ch:               strings.TrimSpace(r.FormValue("placeholder_ch")),
			UsageExplanation: strings.TrimSpace(r.FormValue("placeholder_usage_explanation")),
		},
	}
}

func readDatasetHeaderTextConfig(q datasetHeaderQueryer, langKey, datasetName, fieldName string) (datasetHeaderTextConfig, error) {
	config := datasetHeaderTextConfig{LangKey: langKey}
	var fi, en, ch, usageExplanation sql.NullString
	preferredSourceHigh := datasetHeaderSourceHigh(datasetName, fieldName)
	legacySourceHigh := legacyDatasetHeaderSourceHigh(datasetName, fieldName)
	err := q.QueryRow(`
		SELECT COALESCE(k.fi, ''),
		       COALESCE(k.en, ''),
		       COALESCE(k.ch, ''),
		       COALESCE(
		           (
		               SELECT s.usage_explanation
		               FROM system_lang_key_sources s
		               WHERE s.lang_key_id = k.id
		                 AND s.source_type = 'dataset_header'
		                 AND (
		                      (s.source_high = $2 AND s.source_low = $3)
		                      OR s.source_high = $4
		                 )
		                 AND s.usage_explanation != ''
		               ORDER BY s.id
		               LIMIT 1
		           ),
		           (
		               SELECT s.usage_explanation
		               FROM system_lang_key_sources s
		               WHERE s.lang_key_id = k.id
		                 AND s.usage_explanation != ''
		               ORDER BY CASE WHEN s.source_type = 'code' THEN 0 ELSE 1 END, s.id
		               LIMIT 1
		           ),
		           ''
		       )
		FROM system_lang_keys k
		WHERE k.lang_key = $1
	`, langKey, preferredSourceHigh, fieldName, legacySourceHigh).Scan(&fi, &en, &ch, &usageExplanation)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return config, nil
		}
		return datasetHeaderTextConfig{}, err
	}
	config.Fi = fi.String
	config.En = en.String
	config.Ch = ch.String
	config.UsageExplanation = usageExplanation.String
	return config, nil
}

type savedDatasetMediaFile struct {
	StorageKey   string
	OriginalName string
	MIMEType     string
}

func saveDatasetMediaFile(storageDir string, tableUID int, role string, fileHeader *multipart.FileHeader) (savedDatasetMediaFile, error) {
	if role == backend.DatasetShareImageRole {
		// The share image follows the site share image's rules and has only its crop (K68).
		root := datasetShareImageRoot(tableUID)
		return savePresentationMediaFile(storageDir, root, fileHeader, isAllowedShareImageExtension, siteShareImageMaxBytes,
			func(filename, _ string) error { return createPresentationMediaShareVariant(storageDir, root, filename) })
	}
	if role != "cover" && role != "background" {
		return savedDatasetMediaFile{}, fmt.Errorf("unsupported dataset media role: %s", role)
	}
	return savePresentationMediaFile(storageDir, filepath.Join(strconv.Itoa(tableUID), "dataset_media", role),
		fileHeader, isAllowedDatasetMediaExtension, 0, func(filename, ext string) error {
			createDatasetMediaDisplayVariants(storageDir, tableUID, role, filename, ext)
			return nil
		})
}

func datasetMediaMIMEType(ext string) string {
	return map[string]string{
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".webp": "image/webp",
		".svg":  "image/svg+xml",
		".gif":  "image/gif",
	}[ext]
}

// isAllowedDatasetMediaExtension accepts exactly the image types that have a
// known MIME type above, so the upload allowlist and the stored MIME type
// cannot drift apart.
func isAllowedDatasetMediaExtension(ext string) bool {
	return datasetMediaMIMEType(ext) != ""
}

func createDatasetMediaDisplayVariants(storageDir string, tableUID int, role, fileName, ext string) {
	_ = createPresentationMediaDisplayVariants(storageDir, filepath.Join(strconv.Itoa(tableUID), "dataset_media", role),
		fileName, strings.ToLower(ext), []int{300, 1000, 2160}, false)
}

func saveDatasetHeaderLangKeyConfig(tx *sql.Tx, datasetName string, configs []datasetHeaderTextSaveRequest) error {
	for _, config := range configs {
		if err := upsertDatasetHeaderLangKey(tx, config); err != nil {
			return fmt.Errorf("upsert %s: %w", config.FieldName, err)
		}
		if err := upsertDatasetHeaderSource(tx, datasetName, config); err != nil {
			return fmt.Errorf("upsert source %s: %w", config.FieldName, err)
		}
	}
	return nil
}

func upsertDatasetHeaderLangKey(tx *sql.Tx, config datasetHeaderTextSaveRequest) error {
	if config.LangKey == "" {
		return fmt.Errorf("lang key is required")
	}

	_, err := tx.Exec(`
		INSERT INTO system_lang_keys (lang_key, fi, en, ch, created, updated)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (lang_key) DO UPDATE
		  SET fi = EXCLUDED.fi,
		      en = EXCLUDED.en,
		      ch = EXCLUDED.ch,
		      updated = NOW()
	`, config.LangKey, config.Fi, config.En, config.Ch)
	return err
}

func upsertDatasetHeaderSource(tx *sql.Tx, datasetName string, config datasetHeaderTextSaveRequest) error {
	var langKeyID int64
	if err := tx.QueryRow(`SELECT id FROM system_lang_keys WHERE lang_key = $1`, config.LangKey).Scan(&langKeyID); err != nil {
		return err
	}

	_, err := tx.Exec(`
		INSERT INTO system_lang_key_sources (lang_key_id, source_type, source_high, source_low, last_seen, usage_explanation)
		VALUES ($1, 'dataset_header', $2, $3, CURRENT_DATE, $4)
		ON CONFLICT (lang_key_id, source_type, source_high) DO UPDATE
		  SET source_low = EXCLUDED.source_low,
		      last_seen = CURRENT_DATE,
		      usage_explanation = EXCLUDED.usage_explanation
	`, langKeyID, datasetHeaderSourceHigh(datasetName, config.FieldName), config.FieldName, config.UsageExplanation)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		DELETE FROM system_lang_key_sources
		WHERE lang_key_id = $1
		  AND source_type = 'dataset_header'
		  AND source_high = $2
	`, langKeyID, legacyDatasetHeaderSourceHigh(datasetName, config.FieldName))
	return err
}

func resolveStorageDir() string {
	return runtimepaths.Current().StorageRoot
}

func readOptionalMultipartFile(r *http.Request, fieldName string) (*multipart.FileHeader, error) {
	if r.MultipartForm == nil || r.MultipartForm.File == nil {
		return nil, nil
	}
	fileHeaders := r.MultipartForm.File[fieldName]
	if len(fileHeaders) == 0 {
		return nil, nil
	}
	return fileHeaders[0], nil
}

// datasetShareImageRoot is the storage folder of one dataset's share image files.
func datasetShareImageRoot(tableUID int) string {
	return filepath.Join(strconv.Itoa(tableUID), "dataset_media", backend.DatasetShareImageRole)
}

// lockDatasetShareImageKey reads the stored share image inside the save's transaction and
// keeps its row locked until commit, so two saves cannot both treat it as theirs to remove.
func lockDatasetShareImageKey(tx *sql.Tx, tableUID int) (string, error) {
	var storageKey string
	err := tx.QueryRow(`SELECT storage_key FROM public.system_dataset_media WHERE table_uid = $1 AND media_role = $2 FOR UPDATE`,
		tableUID, backend.DatasetShareImageRole).Scan(&storageKey)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return storageKey, err
}
