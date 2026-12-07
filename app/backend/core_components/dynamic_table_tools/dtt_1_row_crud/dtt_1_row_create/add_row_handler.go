// add_row_handler.go
// Entry-point HTTP handler for the add-row feature.
// Bridges multipart form data from the frontend, database insertion, and file storage.
// Exists to orchestrate the full add-row flow across add_row_db and add_row_files.
package dtt_1_row_create

import (
	"easelect/backend/core_components/accountwrite"
	"easelect/backend/core_components/media_library"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dynamic_table_tools/ai_features"
	dtt_1_row_read "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_read"
	row_mutation_policy "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/row_mutation_policy"
	"easelect/backend/core_components/event_bus"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/runtime_grant_mutations"
	"easelect/backend/core_components/runtimepaths"

	"easelect/backend/core_components/dbutils"
)

// AddRowMultipartHandlerWrapper hoitaa /api/add-row-multipart?dataset=... -pyyntöjä
// Between: HTTP Request -> AddRowMultipartHandler
// Why: Wrapper to handle query parameters and transaction setup for add-row requests.
func AddRowMultipartHandlerWrapper(w http.ResponseWriter, r *http.Request) {
	tableName := r.URL.Query().Get("dataset")
	tableUID := r.URL.Query().Get("table_uid")
	if tableName == "" && tableUID == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "missing 'dataset' or 'table_uid' query parameter")
		return
	}

	if tableName == "" {
		name, err := getTableNameFromUID(tableUID, backend.Db)
		if err != nil {
			fmt.Printf("\033[31m[add_row_handler.go] [AddRowMultipartHandlerWrapper] error: %s\033[0m\n", err.Error())
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "failed to fetch table name")
			return
		}
		tableName = name
	}

	AddRowMultipartHandler(w, r, tableName)
}

// AddRowMultipartHandler lukee multipart/form-data -pyynnön, jossa
//   - jsonPayload (lomakkeen tekstikentät JSON:na)
//   - mahdolliset tiedostot lapsitauluille (file_child_0, file_child_1, ...)
//   - submission_attempt_id (lomakkeen yritystunniste, #194)
//
// Tallennuksen logiikka:
//  0. varaa kirjautuneen käyttäjän yritystunnisteen ennen kirjoituksia; saman tallennuksen
//     uusinta saa ensimmäisen tuloksen eikä luo riviä, kuvaa tai tapahtumaa uudelleen
//  1. luo päärivin (RETURNING id -> mainRowID)
//  2. luo vain sallitut asset-lapsirivit ja liittää valitut olemassa olevat liiketoimintarivit
//  3. tallentaa tiedostot polkuun: storage/<tableUID>/<mainRowID>/, nimeksi <tableUID>_<mainRowID>_<childRowID>.ext
//  4. päivittää lapsirivin "filename" (ja mahdolliset cacheTargets) samalle nimelle
//  5. Jos taulu käyttää embeddingeja ja sillä on erikseen hyväksyttyjä lähdekenttiä,
//     jonottaa uuden rivin päivityksen samaan transaktioon. Ulkoinen kutsu tehdään vasta commitin jälkeen.
//
// Between: HTTP Request -> Database & Filesystem
// Why: Main handler for adding a new row with potential child rows and file uploads.
func AddRowMultipartHandler(w http.ResponseWriter, r *http.Request, tableName string) {
	// Refuse before opening a policy transaction or examining the submitted fields.
	if err := accountwrite.RequireAdministrator(w, r, tableName); err != nil {
		return
	}
	if row_mutation_policy.RequiresDedicatedMutationAPI(tableName) {
		httpresponse.RespondWithError(w, http.StatusForbidden, "dataset_requires_dedicated_mutation_api")
		return
	}
	err := r.ParseMultipartForm(50 << 20) // sallit. esim. 50 MB
	if err != nil {
		fmt.Printf("\033[31m[add_row_handler.go] [AddRowMultipartHandler] error: %s\033[0m\n", err.Error())
		httpresponse.RespondWithError(w, http.StatusBadRequest, "multipart parse error")
		return
	}

	tx, mutation, err := runtime_grant_mutations.BeginGeneric(r.Context(), w, tableName)
	if err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}

	tableUID, err := getTableUID(tableName, tx)
	if err != nil {
		fmt.Printf("\033[31m[add_row_handler.go] [AddRowMultipartHandler] error: %s\033[0m\n", err.Error())
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "table uid not found for table")
		return
	}

	jsonPayload := r.FormValue("jsonPayload")
	if jsonPayload == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "jsonPayload is missing")
		return
	}

	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(jsonPayload), &payload); err != nil {
		fmt.Printf("\033[31m[add_row_handler.go] [AddRowMultipartHandler] error: %s\033[0m\n", err.Error())
		httpresponse.RespondWithError(w, http.StatusBadRequest, "error parsing JSON")
		return
	}

	// 0) A resend of a save that already succeeded answers here, before any write.
	receipt, proceed := reserveAddRowSubmission(w, r, tx, tableUID, mutation)
	if !proceed {
		return
	}

	mutation.IncludeValues(tableName, payload)
	selections, selectionErr := media_library.TakeSelections(payload)
	if selectionErr != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "media_reuse_not_allowed")
		return
	}

	// 1) Lisätään data kantaan (pää, lapsirivit, M2M) -> saamme mainRowID + lapsirivien tiedot
	mainRowID, childInsertResults, err := insertDataAccordingToPayload(w, r, tableName, tableUID, payload, tx)
	if err != nil {
		// insertDataAccordingToPayload hoitaa virhevastausten antamisen
		return
	}

	// 2) Tallennetaan tiedostot
	if err := saveUploadedFiles(r.Context(), tx, w, r.MultipartForm.File, currentUploadStorageRoot(), tableName, tableUID, mainRowID, childInsertResults); err != nil {
		return
	}

	// Existing image uses join the same transaction as the new parent.
	if err := media_library.ApplySelections(r, tableName, mainRowID, selections); err != nil {
		httpresponse.RespondWithError(w, http.StatusConflict, "media_reuse_not_supported_for_permissions")
		return
	}

	// 3) Persist the content-free refresh request in the same transaction. This
	// keeps provider latency and failures outside the row-creation transaction.
	numericTableUID, parseErr := strconv.ParseInt(tableUID, 10, 64)
	if parseErr != nil {
		log.Printf("embedding refresh scheduling failed: invalid table identifier")
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "Error scheduling embedding refresh")
		return
	}
	if _, queueErr := ai_features.EnqueueCreatedEmbeddingRefresh(
		tx,
		tableName,
		numericTableUID,
		mainRowID,
	); queueErr != nil {
		log.Printf("embedding refresh scheduling failed table_uid=%s row_id=%d", tableUID, mainRowID)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "Error scheduling embedding refresh")
		return
	}

	// The receipt names the new row and commits with it.
	if receipt != nil {
		if err := receipt.Complete(r.Context(), tx, mainRowID); err != nil {
			log.Printf("add-row submission receipt: completion failed table_uid=%s", tableUID)
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "submission receipt failed")
			return
		}
	}

	if err := mutation.Finish(r.Context()); err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}

	eventToPublish := event_bus.Event{
		Table:  tableName,
		RowID:  mainRowID,
		Action: "create",
	}
	if !dbutils.RegisterAfterCommitHook(r.Context(), func() {
		event_bus.Bus.Publish(tableName, eventToPublish)
		// Group membership changes can change the winning per-view field set.
		if tableName == "system_user_group_memberships" {
			dtt_1_row_read.InvalidateUserColumnSettingsCache("", "")
		}
	}) {
		// Non-lazy test/tool contexts publish immediately as a fallback.
		event_bus.Bus.Publish(tableName, eventToPublish)
		// Keep the fallback behavior equivalent to the normal post-commit hook.
		if tableName == "system_user_group_memberships" {
			dtt_1_row_read.InvalidateUserColumnSettingsCache("", "")
		}
	}

	httpresponse.RespondWithJSON(w, http.StatusCreated, addRowResult{Message: addRowSuccessMessage, RowID: mainRowID})
}

func currentUploadStorageRoot() string {
	return runtimepaths.Current().StorageRoot
}
