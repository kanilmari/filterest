// site_share_image.go
// Uploads and removes the site's link-preview image and crops it to the shared frame (K68).
// Connects the shared presentation saver with request commit and rollback hooks.
// Removes replaced files only after commit, never while another request still uses them.
package system_table_tools

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"path/filepath"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	create "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_create"
	"easelect/backend/core_components/httpresponse"
)

const siteShareImageRoot = "site_media/share"

// Share images keep the Home background's image limit.
const siteShareImageMaxBytes int64 = 10 << 20

// siteShareImageInvalidLangKey names the one message an administrator sees for a
// wrong type, size or too small picture; its fallback copy is in front_page_share_image_copy.js.
const siteShareImageInvalidLangKey = "front_page_share_image_invalid"

// siteShareImageReader serves the Home settings read, which runs before its transaction;
// siteShareImageTxReader reads inside the upload's transaction, so a one-connection pool
// never waits for a second connection while holding the lock.
var siteShareImageReader = backend.ReadSiteShareImage
var siteShareImageTxReader = backend.ReadSiteShareImageTx

func isAllowedShareImageExtension(ext string) bool {
	return backend.ShareImageMIMEType(ext) != ""
}

// SiteShareImageHandler saves or removes the image that link previews of the site show.
// POST /api/admin/front-page/share-image accepts one multipart file "share_image"
// (PNG or JPEG, under 10 MiB, at least 600×315 px). The server crops it around its
// centre to 1200×630 px; pages without their own picture share that crop instead of
// the site icon. DELETE removes it. Returns {share_image}, null when removed.
func SiteShareImageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		w.Header().Set("Allow", "POST, DELETE")
		httpresponse.RespondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, siteShareImageMaxBytes+(1<<20))
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: http.StatusBadRequest, LangKey: siteShareImageInvalidLangKey, Message: "invalid share image upload"})
			return
		}
		defer r.MultipartForm.RemoveAll()
	}
	tx, ok := dbutils.RequireTx(r.Context())
	if !ok {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "request transaction unavailable")
		return
	}
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended('site_share_image',0))`); err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "share image unavailable")
		return
	}
	old, oldErr := siteShareImageTxReader(r.Context(), tx)
	// A malformed value is shown by GET; replacement or removal repairs it, while
	// cleanup refuses its untrusted path. No file outside this root is ever removed.
	if oldErr != nil {
		log.Printf("[SiteShareImageHandler] replacing invalid configuration: %v", oldErr)
	}
	storageDir := resolveStorageDir()
	var image *backend.SiteShareImage
	if r.Method == http.MethodPost {
		files := r.MultipartForm.File["share_image"]
		if len(files) != 1 {
			httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: http.StatusBadRequest, LangKey: siteShareImageInvalidLangKey, Message: "one share image required"})
			return
		}
		saved, err := savePresentationMediaFile(storageDir, siteShareImageRoot, files[0], isAllowedShareImageExtension,
			siteShareImageMaxBytes, func(filename, _ string) error {
				return createPresentationMediaShareVariant(storageDir, siteShareImageRoot, filename)
			})
		if err != nil {
			if !errors.Is(err, create.ErrImageTooSmallForFrame) {
				log.Printf("[SiteShareImageHandler] upload refused: %v", err)
			}
			httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: http.StatusBadRequest, LangKey: siteShareImageInvalidLangKey, Message: "invalid share image"})
			return
		}
		cleanup := func() {
			removePresentationMediaFiles(storageDir, siteShareImageRoot, filepath.Base(saved.StorageKey))
		}
		if !dbutils.RegisterAfterRollbackHook(r.Context(), cleanup) {
			cleanup()
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "rollback hook unavailable")
			return
		}
		image = &backend.SiteShareImage{StorageKey: saved.StorageKey, OriginalName: saved.OriginalName, MIMEType: saved.MIMEType}
	}
	raw, err := json.Marshal(image)
	if err == nil {
		_, err = tx.Exec(`INSERT INTO public.system_config(key,json_value,value_type,creation_spec)
            VALUES ($1,$2::jsonb,5,'Link preview image of the site; written only by its administrator API (K68).')
            ON CONFLICT(key) DO UPDATE SET json_value=EXCLUDED.json_value,value_type=5,updated=now()`,
			backend.SiteShareImageConfigKey, string(raw))
	}
	if err != nil {
		log.Printf("[SiteShareImageHandler] save failed: %v", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "share image save failed")
		return
	}
	if old != nil && (image == nil || old.StorageKey != image.StorageKey) {
		if !dbutils.RegisterAfterCommitHook(r.Context(), func() {
			removePresentationMediaFiles(storageDir, siteShareImageRoot, filepath.Base(old.StorageKey))
		}) {
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "commit hook unavailable")
			return
		}
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, map[string]any{"share_image": image})
}
