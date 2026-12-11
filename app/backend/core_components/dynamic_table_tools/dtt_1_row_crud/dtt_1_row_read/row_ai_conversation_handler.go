// row_ai_conversation_handler.go
// Authorizes one signed-in viewer and one concrete row before loading or advancing a private chat.
// Leaves the old dataset conversation API unchanged. Model calls never hold a row lock.
package dtt_1_row_read

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/permissions"
	"github.com/google/uuid"
)

const rowAIMessageLimit = 4000

type rowAIConversation struct {
	Token    uuid.UUID                   `json:"row_token"`
	Revision uuid.UUID                   `json:"revision"`
	Messages []aiChatConversationMessage `json:"messages"`
}

type rowAIRequest struct {
	Action   string    `json:"action"`
	OwnerID  int       `json:"owner_id"`
	Dataset  string    `json:"dataset"`
	RowID    string    `json:"row_id"`
	Token    uuid.UUID `json:"row_token"`
	Revision uuid.UUID `json:"revision"`
	Question string    `json:"question"`
	Lang     string    `json:"lang"`
}

var rowAIAnswerer = answerFilterbarAIQueryWithLLM
var errRowAIStale = errors.New("row conversation has changed")

// RowAIConversationHandler loads history or asks a question about a single row.
// Opening records a lifetime token but does not create a conversation or call AI.
func RowAIConversationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	owner, ok := requireAuthenticatedAIChatConversationUser(w, r)
	if !ok {
		return
	}
	if r.Method != http.MethodPost {
		httpresponse.RespondWithError(w, http.StatusMethodNotAllowed, "only POST accepted")
		return
	}
	var req rowAIRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 40<<10))
	if err := decoder.Decode(&req); err != nil || decoder.Decode(new(any)) != io.EOF {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid row conversation request")
		return
	}
	req.Question = strings.TrimSpace(req.Question)
	opening := req.Action == "open" && req.Token == uuid.Nil && req.Revision == uuid.Nil && req.Question == ""
	asking := req.Action == "ask" && req.Token != uuid.Nil && req.Question != "" &&
		utf8.RuneCountInString(req.Question) <= rowAIMessageLimit && len(req.Lang) <= 24
	if !opening && !asking {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid row conversation action")
		return
	}
	req.Dataset = strings.TrimSpace(req.Dataset)
	row, err := strconv.Atoi(req.RowID)
	if req.Dataset == "" || len(req.Dataset) > 63 || err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid row conversation target")
		return
	}
	if req.OwnerID != owner {
		httpresponse.RespondWithError(w, http.StatusConflict, "conversation belongs to another account")
		return
	}
	var eligible bool
	if err := backend.Db.QueryRowContext(r.Context(), "SELECT EXISTS ("+rowAIDatasetSQL+")", req.Dataset).Scan(&eligible); err != nil {
		respondRowAIError(w, err)
		return
	}
	if !eligible {
		respondRowAIError(w, sql.ErrNoRows)
		return
	}
	if !requireRowAIReadAccess(w, r, owner, req.Dataset, row) {
		return
	}
	state, err := accessRowAIConversation(r.Context(), req.Dataset, row, owner, req.Token, req.Revision, nil)
	if err != nil {
		respondRowAIError(w, err)
		return
	}
	if !requireRowAIReadAccess(w, r, owner, req.Dataset, row) {
		return
	}
	if opening {
		httpresponse.RespondWithJSON(w, http.StatusOK, state)
		return
	}

	// Only the user's question and prior messages of this private thread go to
	// the configured answerer. Do not copy row cells, identifiers or other
	// dataset results into the provider request or run the dataset planner.
	payload := filterbarAIQueryRequest{Query: req.Question, Lang: req.Lang, Messages: state.Messages}
	result := filterbarAIResultContext{Mode: "answer_only", Level: "conversation", Rows: []filterbarAIResultContextRow{}}
	reply, err := rowAIAnswerer(r.Context(), payload, filterbarAIPlannerResponse{}, result)
	if err != nil {
		if errors.Is(err, errFilterbarAIOpenAIKeyMissing) {
			httpresponse.RespondWithError(w, http.StatusServiceUnavailable, "openai_api_key_missing")
		} else {
			httpresponse.RespondWithError(w, http.StatusBadGateway, "row conversation answer unavailable")
		}
		return
	}
	if strings.TrimSpace(reply.Answer) == "" {
		httpresponse.RespondWithError(w, http.StatusBadGateway, "row conversation answer unavailable")
		return
	}
	// Do not save an answer after the account loses visibility while the model runs.
	if !requireRowAIReadAccess(w, r, owner, req.Dataset, row) {
		return
	}
	messages := append(state.Messages, aiChatConversationMessage{Role: "user", Content: req.Question},
		aiChatConversationMessage{Role: "assistant", Content: clipRowAIMessage(reply.Answer), Usage: reply.Usage})
	if len(messages) > 24 {
		messages = messages[len(messages)-24:]
	}
	saved, err := accessRowAIConversation(r.Context(), req.Dataset, row, owner, state.Token, state.Revision, messages)
	if err != nil {
		respondRowAIError(w, err)
		return
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, saved)
}

// The existing AI query grant remains the site's gate for both chat surfaces.
func requireRowAIReadAccess(w http.ResponseWriter, r *http.Request, owner int, dataset string, row int) bool {
	const aiRoute = "/api/app/ai-chat/query"
	scoped, err := permissions.FunctionSpecificTableRelated(backend.Db, aiRoute, permissions.DisabledFunctionStrictFalse)
	scope := permissions.RouteTableScope{}
	if scoped {
		scope.TableName = dataset
	}
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusForbidden, "AI conversation access required")
		return false
	}
	allowed, err := permissions.CheckRouteTablePermission(backend.Db, aiRoute, owner, scope, permissions.StrictRouteTableOptions())
	if err != nil || !allowed {
		httpresponse.RespondWithError(w, http.StatusForbidden, "AI conversation access required")
		return false
	}
	return requireCommentReadAccess(w, r, dataset, []int{row})
}

func clipRowAIMessage(s string) string {
	if len(s) <= rowAIMessageLimit {
		return s
	}
	runes := []rune(s)
	if len(runes) <= rowAIMessageLimit {
		return s
	}
	return string(runes[:rowAIMessageLimit])
}

func respondRowAIError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		httpresponse.RespondWithError(w, http.StatusNotFound, "row conversation is not available")
	case errors.Is(err, errRowAIStale):
		httpresponse.RespondWithError(w, http.StatusConflict, "row conversation has changed")
	default:
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error accessing row conversation")
	}
}
