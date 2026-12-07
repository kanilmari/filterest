// storage_handler.go
// Serves public and row-scoped files from the local storage root.
// Bridges filesystem delivery with session, dataset, row, field, and asset-relation authorization.
// Exists so protected media keeps HTTP range behavior without becoming a static authorization bypass.
package router

import (
	"easelect/backend/core_components/browsing_mode"
	"easelect/backend/core_components/media_library"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/auth_generation"
	"easelect/backend/core_components/dbutils"
	dtt_1_row_create "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_create"
	dtt_1_row_read "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_read"
	filevalidation "easelect/backend/core_components/filevalidation"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/media_utils"
	"easelect/backend/core_components/middlewares"
	e_sessions "easelect/backend/core_components/sessions"

	"github.com/gorilla/sessions"
	"golang.org/x/sys/unix"
)

var protectedStorageVariants = map[string]struct{}{
	"300":      {},
	"1000":     {},
	"2160":     {},
	"original": {},
}

var storageFrontPageSettingsReader = backend.ReadFrontPageSettings
var storageFrontPageBackgroundReader = backend.ReadFrontPageBackground
var storageSiteShareImageReader = backend.ReadSiteShareImage

var storageAuthorizeRead = dtt_1_row_read.AuthorizeStorageRead
var storageAuthorizeDatasetMediaRead = dtt_1_row_read.AuthorizeDatasetMediaStorageRead
var storageCheckLoginToBrowse = middlewares.CheckLoginToBrowse
var storageAuthenticationGenerationMatches = backend.AuthenticatedSessionMatches

type storageAuthorizationDecision uint8

const (
	storageAuthorizationNotFound storageAuthorizationDecision = iota
	storageAuthorizationAllowed
	storageAuthorizationForbidden
	storageAuthorizationInternalError
)

// isPublicStoragePath names the only storage files served without login: the
// legacy service catalog logos. The retired project banner files
// (project_logo.*) may still sit at the storage root on older installations;
// they are deliberately not listed here, so they stay on disk but are no
// longer served.
func isPublicStoragePath(cleanRel string) bool {
	return media_utils.IsPublicStoragePath(cleanRel)
}

func parseProtectedStoragePath(cleanRel string) (dtt_1_row_read.StorageReadRequest, bool) {
	normalized := filepath.ToSlash(cleanRel)
	if strings.Contains(normalized, `\`) {
		return dtt_1_row_read.StorageReadRequest{}, false
	}
	parts := strings.Split(normalized, "/")
	if len(parts) != 4 || !canonicalStorageID(parts[0]) || !canonicalStorageID(parts[1]) {
		return dtt_1_row_read.StorageReadRequest{}, false
	}
	if _, ok := protectedStorageVariants[parts[2]]; !ok {
		return dtt_1_row_read.StorageReadRequest{}, false
	}
	filename := parts[3]
	if filename == "" || filename != strings.TrimSpace(filename) || filename == "." || filename == ".." || filepath.Base(filename) != filename {
		return dtt_1_row_read.StorageReadRequest{}, false
	}

	parentRowID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || parentRowID <= 0 {
		return dtt_1_row_read.StorageReadRequest{}, false
	}
	return dtt_1_row_read.StorageReadRequest{
		TableUID:    parts[0],
		ParentRowID: parentRowID,
		Variant:     parts[2],
		Filename:    filename,
	}, true
}

func parseDatasetMediaStoragePath(cleanRel string) (dtt_1_row_read.DatasetMediaStorageReadRequest, bool) {
	normalized := filepath.ToSlash(cleanRel)
	if strings.Contains(normalized, `\`) {
		return dtt_1_row_read.DatasetMediaStorageReadRequest{}, false
	}
	parts := strings.Split(normalized, "/")
	if len(parts) != 5 || !canonicalStorageID(parts[0]) || parts[1] != "dataset_media" {
		return dtt_1_row_read.DatasetMediaStorageReadRequest{}, false
	}
	switch parts[2] {
	case "cover", "background":
		if _, ok := protectedStorageVariants[parts[3]]; !ok {
			return dtt_1_row_read.DatasetMediaStorageReadRequest{}, false
		}
	case backend.DatasetShareImageRole:
		// A dataset's share image is delivered only as its 1200×630 crop (K68).
		if parts[3] != backend.ShareImageVariant {
			return dtt_1_row_read.DatasetMediaStorageReadRequest{}, false
		}
	default:
		return dtt_1_row_read.DatasetMediaStorageReadRequest{}, false
	}
	filename := parts[4]
	if filename == "" || filename != strings.TrimSpace(filename) || filename == "." || filename == ".." || filepath.Base(filename) != filename {
		return dtt_1_row_read.DatasetMediaStorageReadRequest{}, false
	}
	return dtt_1_row_read.DatasetMediaStorageReadRequest{
		TableUID: parts[0],
		Role:     parts[2],
		Variant:  parts[3],
		Filename: filename,
	}, true
}

// canonicalStorageID uses the one storage folder-name rule that storage cleanup
// also applies, so a path this route serves as dataset media is exactly a folder
// that cleanup may treat as a dataset's.
func canonicalStorageID(value string) bool {
	return media_utils.IsCanonicalStorageID(value)
}

func storageRequestActor(w http.ResponseWriter, r *http.Request) (dbutils.RequestActorContext, storageAuthorizationDecision) {
	session, err := e_sessions.GetOrCreateSession(w, r)
	if err != nil {
		log.Printf("\033[31m[ServeStorage] session lookup failed: %v\033[0m", err)
		return dbutils.RequestActorContext{}, storageAuthorizationInternalError
	}
	r = e_sessions.AnonymizeUnboundSession(r, session)
	if userID, ok := session.Values["user_id"].(int); ok && userID > 1 {
		generationMatches, generationErr := storageAuthenticationGenerationMatches(r.Context(), backend.DbConfidential, session, userID)
		if generationErr != nil {
			log.Printf("\033[31m[ServeStorage] authentication state unavailable for user_id=%d: %v\033[0m", userID, generationErr)
			return dbutils.RequestActorContext{}, storageAuthorizationInternalError
		}
		if generationMatches {
			return storageActorFromSession(session, userID), storageAuthorizationAllowed
		}
		auth_generation.ClearIdentity(session)
		if saveErr := e_sessions.Save(w, r, session); saveErr != nil {
			return dbutils.RequestActorContext{}, storageAuthorizationInternalError
		}
	}

	loginToBrowse, err := storageCheckLoginToBrowse()
	if err != nil {
		log.Printf("\033[31m[ServeStorage] login_to_browse fetch failed: %v\033[0m", err)
		return dbutils.RequestActorContext{}, storageAuthorizationInternalError
	}
	if loginToBrowse {
		return dbutils.RequestActorContext{}, storageAuthorizationForbidden
	}

	ensureStorageGuestSession(w, r, session)
	userID, ok := session.Values["user_id"].(int)
	if !ok || userID <= 0 {
		return dbutils.RequestActorContext{}, storageAuthorizationInternalError
	}
	return storageActorFromSession(session, userID), storageAuthorizationAllowed
}

func storageActorFromSession(session *sessions.Session, userID int) dbutils.RequestActorContext {
	if userID == 1 {
		return dbutils.NewRequestActorContext(userID, "guest")
	}
	userRole, _ := session.Values["user_role"].(string)
	return dbutils.NewRequestActorContext(userID, dbutils.EffectiveUserRole(userID, userRole))
}

// ensureStorageGuestSession retains guest CSRF/language state without enrolling
// a device. Older guest bindings must not survive the next generic session save.
func ensureStorageGuestSession(w http.ResponseWriter, r *http.Request, session *sessions.Session) {
	userID, _ := session.Values["user_id"].(int)
	if userID > 1 {
		return
	}
	changed := e_sessions.ClearGuestBrowserBindings(w, session)
	if userID != 1 {
		session.Values["user_id"] = 1
		changed = true
	}
	if changed || session.IsNew {
		_ = e_sessions.Save(w, r, session)
	}
}

var storageAuthorizeMediaRead = media_library.AuthorizeStorageRead

// isSiteShareImageStoragePath names the folder of the site's link-preview image (K68).
func isSiteShareImageStoragePath(cleanRel string) bool {
	return strings.HasPrefix(filepath.ToSlash(cleanRel), "site_media/share/")
}

func authorizeStorageRequest(w http.ResponseWriter, r *http.Request, cleanRel string) storageAuthorizationDecision {
	// The link-preview image is public like the site icon: preview services fetch it
	// without a session, also from a site that requires signing in (K68). Only the
	// configured image's cropped variant is reachable; its original stays private.
	if isSiteShareImageStoragePath(cleanRel) {
		image, err := storageSiteShareImageReader(r.Context(), backend.Db)
		if err != nil || !backend.SiteShareImageMatches(image, filepath.ToSlash(cleanRel)) {
			return storageAuthorizationNotFound
		}
		return storageAuthorizationAllowed
	}
	if strings.HasPrefix(cleanRel, "site_media/front_page/") {
		_, decision := storageRequestActor(w, r)
		if decision != storageAuthorizationAllowed {
			return storageAuthorizationNotFound
		}
		settings, err := storageFrontPageSettingsReader(r.Context(), backend.Db)
		if err != nil || !settings.SeparateFrontPage {
			return storageAuthorizationNotFound
		}
		background, err := storageFrontPageBackgroundReader(r.Context(), backend.Db)
		if err != nil || !backend.FrontPageBackgroundMatches(background, cleanRel) {
			return storageAuthorizationNotFound
		}
		return storageAuthorizationAllowed
	}

	// Reused images retain the existing protected response and contained-open path.
	if strings.HasPrefix(cleanRel, "media/") {
		id, _, filename, ok := media_utils.ParseMediaLibraryStoragePath(cleanRel)
		if !ok {
			return storageAuthorizationNotFound
		}
		actor, decision := storageRequestActor(w, r)
		if decision != storageAuthorizationAllowed {
			return decision
		}
		roleDB := backend.GetRequestDBForRole(actor.UserRole)
		if roleDB == nil || !storageAuthorizeMediaRead(roleDB, actor, id, filename) {
			return storageAuthorizationNotFound
		}
		return storageAuthorizationAllowed
	}

	if isPublicStoragePath(cleanRel) {
		return storageAuthorizationAllowed
	}

	if datasetMediaRequest, ok := parseDatasetMediaStoragePath(cleanRel); ok {
		actor, actorDecision := storageRequestActor(w, r)
		if actorDecision != storageAuthorizationAllowed {
			return actorDecision
		}
		if backend.Db == nil {
			log.Printf("\033[31m[ServeStorage] dataset media authorization database unavailable for user_id=%d\033[0m", actor.UserID)
			return storageAuthorizationInternalError
		}
		decision, err := storageAuthorizeDatasetMediaRead(backend.Db, actor, datasetMediaRequest)
		if err != nil {
			log.Printf(
				"\033[31m[ServeStorage] dataset media authorization failed for table_uid=%s role=%s user_id=%d: %v\033[0m",
				datasetMediaRequest.TableUID,
				datasetMediaRequest.Role,
				actor.UserID,
				err,
			)
			return storageAuthorizationInternalError
		}
		return storageReadDecisionToAuthorization(decision)
	}

	storageRequest, ok := parseProtectedStoragePath(cleanRel)
	if !ok {
		return storageAuthorizationNotFound
	}
	actor, actorDecision := storageRequestActor(w, r)
	if actorDecision != storageAuthorizationAllowed {
		return actorDecision
	}
	roleDB := backend.GetRequestDBForRole(actor.UserRole)
	if backend.Db == nil || roleDB == nil {
		log.Printf("\033[31m[ServeStorage] authorization database unavailable for user_id=%d\033[0m", actor.UserID)
		return storageAuthorizationInternalError
	}

	decision, err := storageAuthorizeRead(
		r.Context(),
		backend.Db,
		roleDB,
		actor,
		storageRequest,
	)
	if err != nil {
		log.Printf(
			"\033[31m[ServeStorage] authorization failed for table_uid=%s row_id=%d user_id=%d: %v\033[0m",
			storageRequest.TableUID,
			storageRequest.ParentRowID,
			actor.UserID,
			err,
		)
		return storageAuthorizationInternalError
	}
	return storageReadDecisionToAuthorization(decision)
}

func storageReadDecisionToAuthorization(decision dtt_1_row_read.StorageReadDecision) storageAuthorizationDecision {
	switch decision {
	case dtt_1_row_read.StorageReadAllowed:
		return storageAuthorizationAllowed
	case dtt_1_row_read.StorageReadForbidden:
		return storageAuthorizationForbidden
	default:
		return storageAuthorizationNotFound
	}
}

func respondToStorageAuthorization(w http.ResponseWriter, decision storageAuthorizationDecision) {
	if decision == storageAuthorizationAllowed {
		return
	}
	// Every protected authorization failure is deliberately indistinguishable
	// from a missing file. Detailed causes are logged before this boundary.
	httpresponse.RespondWithError(w, http.StatusNotFound, "file not found")
}

func setProtectedStorageHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Vary", "Cookie")
}

func setStorageDownloadHeaders(w http.ResponseWriter, cleanRel string) {
	extension := filepath.Ext(cleanRel)
	protectedSVG := strings.EqualFold(extension, ".svg") && !isPublicStoragePath(cleanRel)
	if filevalidation.IsInlineSafeImageExtension(extension) && !protectedSVG {
		return
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{
		"filename": filepath.Base(cleanRel),
	})
	w.Header().Set("Content-Disposition", disposition)
}

// openContainedStorageFile walks every path component relative to an open
// storage-root descriptor. O_NOFOLLOW on every openat call prevents both final
// and intermediate symlink swaps from escaping the root between validation and
// use.
func openContainedStorageFile(storageRoot, cleanRel string) (*os.File, error) {
	resolvedRoot, err := filepath.EvalSymlinks(storageRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve storage root: %w", err)
	}
	resolvedRoot, err = filepath.Abs(resolvedRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve absolute storage root: %w", err)
	}

	if cleanRel == "" || cleanRel != filepath.Clean(cleanRel) || filepath.IsAbs(cleanRel) {
		return nil, fmt.Errorf("invalid relative storage path")
	}
	components := strings.Split(cleanRel, string(filepath.Separator))
	for _, component := range components {
		if component == "" || component == "." || component == ".." {
			return nil, fmt.Errorf("invalid storage path component")
		}
	}

	currentFD, err := unix.Open(
		resolvedRoot,
		unix.O_RDONLY|unix.O_CLOEXEC|unix.O_DIRECTORY|unix.O_NOFOLLOW,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("open storage root without following links: %w", err)
	}

	for index, component := range components {
		flags := unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK
		if index < len(components)-1 {
			flags |= unix.O_DIRECTORY
		}
		nextFD, openErr := unix.Openat(currentFD, component, flags, 0)
		_ = unix.Close(currentFD)
		if openErr != nil {
			return nil, fmt.Errorf("open storage path component %q without following links: %w", component, openErr)
		}
		currentFD = nextFD
	}

	targetName := filepath.Join(resolvedRoot, cleanRel)
	storageFile := os.NewFile(uintptr(currentFD), targetName)
	if storageFile == nil {
		_ = unix.Close(currentFD)
		return nil, fmt.Errorf("open contained storage target: invalid file descriptor")
	}
	return storageFile, nil
}

func shouldSkipDisplayVariantGeneration(filename string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".svg", ".gif":
		return true
	default:
		return false
	}
}

func tryGenerateDisplayVariant(cleanRel, requestedVariant string) *os.File {
	// A standby reader uses an existing authorized variant or the original.
	if browsing_mode.Enabled() {
		return nil
	}
	maxDimension, convErr := strconv.Atoi(requestedVariant)
	if convErr != nil || maxDimension <= 0 || shouldSkipDisplayVariantGeneration(filepath.Base(cleanRel)) {
		return nil
	}
	originalRel, ok := media_utils.ReplaceVariantFolder(cleanRel, media_utils.OriginalVariant)
	if !ok {
		return nil
	}
	originalAbs := filepath.Join(localStorageDir, filepath.FromSlash(originalRel))
	variantAbs := filepath.Join(localStorageDir, filepath.FromSlash(cleanRel))
	if genErr := dtt_1_row_create.CreateImageDisplayVariant(originalAbs, variantAbs, maxDimension); genErr != nil {
		log.Printf("ServeStorage: display variant %s: %v", cleanRel, genErr)
		return nil
	}
	generated, openErr := openContainedStorageFile(localStorageDir, cleanRel)
	if openErr != nil {
		return nil
	}
	return generated
}

func openAuthorizedStorageFile(cleanRel string) (*os.File, error) {
	storageFile, err := openContainedStorageFile(localStorageDir, cleanRel)
	if err == nil {
		return storageFile, nil
	}

	requestedVariant, ok := media_utils.VariantFromRelativePath(cleanRel)
	if !ok || requestedVariant == media_utils.OriginalVariant {
		return nil, err
	}

	if generated := tryGenerateDisplayVariant(cleanRel, requestedVariant); generated != nil {
		return generated, nil
	}

	for _, variant := range media_utils.FallbackOrder(requestedVariant) {
		if variant == requestedVariant {
			continue
		}
		candidateRel, replaceOK := media_utils.ReplaceVariantFolder(cleanRel, variant)
		if !replaceOK {
			continue
		}
		candidate, openErr := openContainedStorageFile(localStorageDir, candidateRel)
		if openErr == nil {
			return candidate, nil
		}
	}
	return nil, err
}

// ServeStorage serves public allowlisted files and database-authorized row assets.
func ServeStorage(w http.ResponseWriter, r *http.Request) {
	relativePath := strings.TrimPrefix(r.URL.Path, "/storage/")
	if relativePath == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "filename missing")
		return
	}

	cleanRel := filepath.Clean(relativePath)
	if strings.HasPrefix(cleanRel, "..") || filepath.IsAbs(cleanRel) {
		log.Printf("ServeStorage: rejecting path (invalid): %s", relativePath)
		httpresponse.RespondWithError(w, http.StatusForbidden, "403 - Forbidden")
		return
	}

	if !isPublicStoragePath(cleanRel) {
		setProtectedStorageHeaders(w)
	}
	if decision := authorizeStorageRequest(w, r, cleanRel); decision != storageAuthorizationAllowed {
		respondToStorageAuthorization(w, decision)
		return
	}
	if isSiteShareImageStoragePath(cleanRel) {
		// Allowed only as the current public share image: shared caches may keep it
		// but must revalidate, so a replaced or removed image is not served on.
		w.Header().Set("Cache-Control", "public, no-cache")
		w.Header().Del("Vary")
	}

	storageFile, err := openAuthorizedStorageFile(cleanRel)
	if err != nil {
		log.Printf("ServeStorage: contained open failed: %v", err)
		httpresponse.RespondWithError(w, http.StatusNotFound, "file not found")
		return
	}
	defer storageFile.Close()

	info, err := storageFile.Stat()
	if err != nil {
		log.Printf("ServeStorage: opened-file stat failed: %v", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "500 - Internal Server Error")
		return
	}
	if !info.Mode().IsRegular() {
		httpresponse.RespondWithError(w, http.StatusNotFound, "file not found")
		return
	}

	setStorageDownloadHeaders(w, cleanRel)
	http.ServeContent(w, r, filepath.Base(cleanRel), info.ModTime(), storageFile)
}
