// add_row_submission_receipt.go
// Makes a resent add-row save return the first save's result instead of a second row (#194).
// Bridges AddRowMultipartHandler and the row_submission_receipts package.
// Exists so the handler keeps one decision point: proceed, replay, or refuse.
package dtt_1_row_create

import (
	"database/sql"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"

	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/row_submission_receipts"
	"easelect/backend/core_components/runtime_grant_mutations"
)

const addRowSuccessMessage = "rivi (ja tiedostot) lisätty onnistuneesti ☀️"

// addRowResult is the success body. RowID lets a resend and its first attempt be
// compared; Replayed marks an answer that wrote nothing.
type addRowResult struct {
	Message  string `json:"message"`
	RowID    int64  `json:"row_id"`
	Replayed bool   `json:"replayed,omitempty"`
}

// reserveAddRowSubmission claims the browser's attempt id before any row or file
// is written. It returns proceed=false after it has answered the request itself:
// with the first save's result, or with a refusal. A request without an attempt
// id, or from a person who is not signed in, keeps the earlier behaviour: there is
// no verified person to bind a receipt to.
func reserveAddRowSubmission(w http.ResponseWriter, r *http.Request, tx *sql.Tx, tableUID string, mutation *runtime_grant_mutations.Mutation) (*row_submission_receipts.Reservation, bool) {
	attemptID, sent, err := row_submission_receipts.AttemptID(r.MultipartForm)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid submission attempt id")
		return nil, false
	}
	if !sent {
		return nil, true
	}
	actor := dbutils.RequestActorContextFromRequest(r)
	if actor.UserID <= 1 {
		return nil, true
	}
	numericTableUID, err := strconv.ParseInt(tableUID, 10, 64)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "table uid not found for table")
		return nil, false
	}
	digest, err := addRowSubmissionDigest(r, numericTableUID)
	if err != nil {
		log.Printf("add-row submission receipt: content digest failed")
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "submission receipt failed")
		return nil, false
	}
	reservation, err := row_submission_receipts.Reserve(r.Context(), tx, row_submission_receipts.Key{
		UserID: actor.UserID, Action: row_submission_receipts.ActionAddRow, AttemptID: attemptID,
	}, numericTableUID, digest)
	if err != nil {
		log.Printf("add-row submission receipt: reservation failed table_uid=%s: %v", tableUID, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "submission receipt failed")
		return nil, false
	}
	switch reservation.Outcome {
	case row_submission_receipts.Reserved:
		return &reservation, true
	case row_submission_receipts.Replayed:
		// Nothing changed, but every success answer passes the policy completion.
		if err := mutation.Finish(r.Context()); err != nil {
			runtime_grant_mutations.RespondError(w, err)
			return nil, false
		}
		httpresponse.RespondWithJSON(w, http.StatusCreated, addRowResult{
			Message: addRowSuccessMessage, RowID: reservation.RowID, Replayed: true,
		})
	case row_submission_receipts.Conflict:
		httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{
			Status: http.StatusConflict, LangKey: "row_submission_attempt_conflict",
			Message: "this form was already saved with different content",
		})
	default:
		httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{
			Status: http.StatusConflict, LangKey: "row_submission_attempt_in_progress",
			Message: "the first save of this form is still in progress",
		})
	}
	return nil, false
}

// addRowSubmissionDigest fingerprints every value the handler can read. r.Form holds
// the URL query as well as the multipart fields, and r.FormValue prefers the query,
// so a query value is content too: a resend that changes it is a conflict.
func addRowSubmissionDigest(r *http.Request, tableUID int64) (string, error) {
	return row_submission_receipts.Digest(&multipart.Form{Value: r.Form, File: r.MultipartForm.File},
		row_submission_receipts.ActionAddRow, tableUID)
}
