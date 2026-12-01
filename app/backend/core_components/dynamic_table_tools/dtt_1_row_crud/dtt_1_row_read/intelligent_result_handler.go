// intelligent_result_handler.go
// Orchestrates intelligent search by combining full-text and optional vector search.
// Bridges the search query, the FTS/vector fetchers, and the HTTP response (blocking or streaming).
// Exists to merge results from both search sources ranked by semantic distance.

package dtt_1_row_read

import (
	"easelect/backend/core_components/dbutils"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"

	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/middlewares"

	auth "easelect/backend/core_components/auth"
	dtt_openai "easelect/backend/core_components/dynamic_table_tools/ai_features"
	dtt_search_vectors "easelect/backend/core_components/dynamic_table_tools/search_vectors"
	e_sessions "easelect/backend/core_components/sessions"
)

type rowSemanticScore struct {
	RowID         int
	RowName       string
	DistanceScore float64
	// MatchLanguage is the language of the embedding the row ranked by; empty
	// for the general row embedding.
	MatchLanguage string
}

type rowTextRank struct {
	RowID   int
	RowName string
	Rank    float64
}

/* ===========================================================
 *  HTTP-kääre
 * =========================================================*/

func GetIntelligentResultsHandlerWrapper(w http.ResponseWriter, r *http.Request) {

	if _, err := parseIntelligentSearchFilters(r.URL.Query().Get("filters")); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid search filters")
		return
	}
	if _, err := parseRowGroupFilters(r.URL.Query()); err != nil {
		httpresponse.RespondWithRefusal(w, invalidRowGroupFilters())
		return
	}

	// Apply the shared UI visibility policy before either response mode reads
	// search metadata or writes a first streamed packet. Admin membership is
	// resolved by the same current database policy as ordinary row reads.
	userID, _ := e_sessions.GetUserIDFromSession(r)
	if !allowDatasetUIRead(w, r.URL.Query().Get("dataset"), userID) {
		return
	}

	// 🔄 UUSI: jos stream‑parametri, käytä virtaavaa vastausta
	if r.URL.Query().Get("stream") == "1" {
		if err := queryIntelligentResultsStream(w, r); err != nil {
			fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetIntelligentResultsHandlerWrapper", r.URL.Query().Get("dataset")))
			respondIntelligentSearchError(w, err)
		}
		return
	}

	// Vanha, blokkaava versio (muuttumaton)
	if err := queryIntelligentResults(w, r); err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetIntelligentResultsHandlerWrapper", r.URL.Query().Get("dataset")))
		respondIntelligentSearchError(w, err)
	}
}

/* ===========================================================
 *  UUSI FUNKTIO: virtaava vastaus kahdessa erässä ✅
 * =========================================================*/
func queryIntelligentResultsStream(w http.ResponseWriter, r *http.Request) error {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("streaming unsupported by server")
	}

	//------------------------------------------------
	// 1. Nopea täyden tekstin haku
	//------------------------------------------------
	tableName := r.URL.Query().Get("dataset")
	userQuery := r.URL.Query().Get("query")
	lang := r.URL.Query().Get("lang")
	if tableName == "" || userQuery == "" {
		return fmt.Errorf("table or query parameter missing")
	}
	support := resolveRowSupportRequest(r.URL.Query())

	session, _ := e_sessions.GetOrCreateSession(nil, r)
	userRole, _ := session.Values["user_role"].(string)
	if userRole == "" {
		userRole = "guest"
	}
	userID, _ := e_sessions.GetUserIDFromSession(r)
	currentDb := auth.GetDBForRole(userRole)
	readQuerier, err := getPilotReadQuerier(r.Context(), tableName, currentDb)
	if err != nil {
		return fmt.Errorf("pilot read transaction init: %w", err)
	}
	authorization, err := resolveIntelligentSearchAuthorization(
		currentDb,
		readQuerier,
		tableName,
		userRole,
		userID,
		r.URL.Query(),
	)
	if err != nil {
		return err
	}
	authorization, err = withIntelligentSearchFilters(currentDb, tableName, r.URL.Query().Get("filters"), lang, authorization)
	if err != nil {
		return err
	}
	permittedGeometry := resolveSearchMapSupportColumns(currentDb, tableName, support)

	textHits, err := fetchFullTextRows(readQuerier, tableName, userQuery, authorization)
	if err != nil {
		return fmt.Errorf("full‑text search failed: %w", err)
	}
	var order []int
	for _, h := range textHits {
		order = append(order, h.RowID)
	}
	textRows, textCols, err := fetchRowsInOrder(readQuerier, tableName, order, authorization)
	if err != nil {
		return fmt.Errorf("fetchRowsInOrder(text): %w", err)
	}
	if err := prepareRowsForResponse(readQuerier, tableName, textRows, nil, textCols,
		dbutils.NewRequestActorContext(userID, userRole), support, permittedGeometry); err != nil {
		return fmt.Errorf("authorize card pictures: %w", err)
	}
	types, err := getColumnDataTypesWithFK(tableName, currentDb)
	if err != nil {
		return fmt.Errorf("getColumnDataTypesWithFK: %w", err)
	}
	types = enrichServiceCatalogModerationDataTypes(tableName, types)

	//------------------------------------------------
	// 2. Lähetä ensimmäinen paketti (stage="text")
	//------------------------------------------------
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	FilterIndependentMediaRows(readQuerier, dbutils.NewRequestActorContext(userID, userRole), textRows)
	first := intelligentResultStage("text", tableName, textCols, textRows, types)
	addDatasetKindCapabilities(r.Context(), tableName, first)
	if err := json.NewEncoder(w).Encode(first); err != nil {
		return err
	}
	flusher.Flush()

	//------------------------------------------------
	// 3. Embedding-haku — vain tulokset joita EI ole teksti-osumissa
	//------------------------------------------------
	// Every stored embedding is searched, in every language. The reader's
	// language (lang) only ranks a match in that language slightly ahead.
	sources, sourcesErr := resolveReaderSemanticSources(readQuerier, tableName, authorization.searchReader())
	if sourcesErr != nil {
		fmt.Printf("\033[31membedding sources error: %s\033[0m\n", middlewares.AppLogSearchError(sourcesErr, "queryIntelligentResultsStream", tableName))
		sources = semanticSources{}
	}

	if sources.any() {
		vec, vErr := generateVectorParam(userQuery)
		if vErr != nil {
			fmt.Printf("\033[31membedding vector error: %s\033[0m\n", middlewares.AppLogSearchError(vErr, "queryIntelligentResultsStream", tableName))
		} else {
			semanticHits, sErr := fetchSimilarRows(readQuerier, tableName, lang, vec, authorization, sources, semanticCandidateLimit)
			if sErr != nil {
				fmt.Printf("\033[31membedding search error: %s\033[0m\n", middlewares.AppLogSearchError(sErr, "queryIntelligentResultsStream", tableName))
			} else {
				var nearOrder []int
				for _, hit := range relatedSemanticHits(semanticHits, dtt_openai.SemanticDistanceCutoff()) {
					nearOrder = append(nearOrder, hit.RowID)
				}
				// The AI group holds only what the text search does not return:
				// every row the dataset's own listing shows for this search is
				// left out, not only the first text hits sent above. The
				// candidates were read beyond the final limit so that leaving
				// those rows out still leaves the AI group something to show.
				aiOrder, oErr := rowsOutsideDatasetTextSearch(readQuerier, tableName, authorization.searchReader(), userQuery, nearOrder)
				if oErr != nil {
					fmt.Printf("\033[31mrowsOutsideDatasetTextSearch(ai): %s\033[0m\n", middlewares.AppLogSearchError(oErr, "queryIntelligentResultsStream", tableName))
					aiOrder = nil
				}
				if len(aiOrder) > semanticResultLimit {
					aiOrder = aiOrder[:semanticResultLimit]
				}
				if len(aiOrder) > 0 {
					aiRows, aiCols, aErr := fetchRowsInOrder(readQuerier, tableName, aiOrder, authorization)
					if aErr != nil {
						fmt.Printf("\033[31mfetchRowsInOrder(ai): %s\033[0m\n", middlewares.AppLogSearchError(aErr, "queryIntelligentResultsStream", tableName))
					} else {
						if err := prepareRowsForResponse(readQuerier, tableName, aiRows, nil, aiCols,
							dbutils.NewRequestActorContext(userID, userRole), support, permittedGeometry); err != nil {
							return fmt.Errorf("authorize card pictures: %w", err)
						}
						cols := aiCols
						if len(cols) == 0 {
							cols = textCols
						}
						FilterIndependentMediaRows(readQuerier, dbutils.NewRequestActorContext(userID, userRole), aiRows)
						aiPacket := intelligentResultStage("ai", tableName, cols, aiRows, types)
						if capabilities, present := first["kind_capabilities"]; present {
							aiPacket["kind_capabilities"] = capabilities
						}
						if err := json.NewEncoder(w).Encode(aiPacket); err != nil {
							return err
						}
						flusher.Flush()
					}
				}
			}
		}
	}

	return nil
}

// intelligentResultStage copies title facts after this stage has built its joins.
// An empty text stage does not load join metadata; later AI rows must use the
// facts their own query loaded rather than the earlier stage's unproven types.
func intelligentResultStage(stage, tableName string, columns []string, rows []map[string]interface{}, types map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"stage": stage, "filters_applied": true, "columns": columns, "data": rows,
		"types": recordTitleAliasSources(tableName, types),
	}
}

/* ===========================================================
 *  FUNKTIO: executeInternalIntelligentQuery ✅
 *  (käyttää valmista queryIntelligentResults‑logiikkaa sisäisesti
 *   eikä duplicoi massiivista koodia — näin pidämme yhden lähteen totuudelle)
 * =========================================================*/
func executeInternalIntelligentQuery(r *http.Request, tableName, userQuery string, columnDataTypes map[string]interface{}) (map[string]interface{}, error) {
	// Tehdään kopio pyynnöstä, jotta alkuperäiseen ei kajota
	clone := r.Clone(r.Context())
	q := clone.URL.Query()
	q.Set("table", tableName)
	q.Set("query", userQuery)
	// varmuuden vuoksi poistetaan mahdollinen stream‑parametri
	q.Del("stream")
	clone.URL.RawQuery = q.Encode()

	// Käytetään httptest‑recorderia kaappaamaan JSON‑vastaus
	rec := httptest.NewRecorder()
	if err := queryIntelligentResults(rec, clone); err != nil {
		return nil, err
	}

	// Parsitaan runko mapiksi
	var parsed map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		return nil, fmt.Errorf("cannot parse internal JSON: %w", err)
	}

	// Varmistetaan, että columnDataTypes menee mukana (voi olla jo siellä)
	if _, ok := parsed["types"]; !ok {
		parsed["types"] = columnDataTypes
	}
	return parsed, nil
}

/* ===========================================================
 *  Päätefunktio – älykäs (mutta kevyt) haku
 *  • 1) täysi teksti  • 2) vektorit (jos sarake löytyy)
 *  • Kirjaa lokiin, mistä rivit tulivat ja millaisin arvoin
 * =========================================================*/
func queryIntelligentResults(w http.ResponseWriter, r *http.Request) error {
	//------------------------------------------------
	// 1. Input ja sessiorooli
	//------------------------------------------------
	tableName := r.URL.Query().Get("dataset")
	userQuery := strings.TrimSpace(r.URL.Query().Get("query"))
	lang := r.URL.Query().Get("lang")
	if tableName == "" || userQuery == "" {
		return fmt.Errorf("table or query parameter missing")
	}
	support := resolveRowSupportRequest(r.URL.Query())

	session, _ := e_sessions.GetOrCreateSession(nil, r)
	userRole, _ := session.Values["user_role"].(string)
	if userRole == "" {
		userRole = "guest"
	}
	userID, _ := e_sessions.GetUserIDFromSession(r)
	currentDb := auth.GetDBForRole(userRole)
	readQuerier, err := getPilotReadQuerier(r.Context(), tableName, currentDb)
	if err != nil {
		return fmt.Errorf("pilot read transaction init: %w", err)
	}
	authorization, err := resolveIntelligentSearchAuthorization(
		currentDb,
		readQuerier,
		tableName,
		userRole,
		userID,
		r.URL.Query(),
	)
	if err != nil {
		return err
	}
	authorization, err = withIntelligentSearchFilters(currentDb, tableName, r.URL.Query().Get("filters"), lang, authorization)
	if err != nil {
		return err
	}
	idSearch, err := dtt_search_vectors.DatasetIDSearch(readQuerier, tableName, userQuery)
	if err != nil {
		return err
	}
	permittedGeometry := resolveSearchMapSupportColumns(currentDb, tableName, support)

	//------------------------------------------------
	// 2. Which embeddings the dataset stores
	//------------------------------------------------
	sources, sourcesErr := resolveReaderSemanticSources(readQuerier, tableName, authorization.searchReader())
	if sourcesErr != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(sourcesErr, "queryIntelligentResults", tableName))
		sources = semanticSources{}
	}
	embeddingsPresent := sources.any()

	//------------------------------------------------
	// 3. Kerää kandidaatit + kerää lokia varten raakadata
	//------------------------------------------------
	type candidate struct {
		RowID    int
		RowName  string
		SemDist  float64
		HasSem   bool
		ExactHit bool
		Rank     float64
	}
	candidates := make(map[int]*candidate)

	/* A) Täysi teksti --------------------------------------------------*/
	textHits, textErr := fetchFullTextRows(readQuerier, tableName, userQuery, authorization)
	if textErr != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(textErr, "queryIntelligentResults", tableName))
	}

	for _, hit := range textHits {
		c := candidates[hit.RowID]
		if c == nil {
			c = &candidate{RowID: hit.RowID, RowName: hit.RowName}
			candidates[hit.RowID] = c
		}
		c.ExactHit = true
		c.Rank = hit.Rank
	}

	/* B) Embeddings ----------------------------------------------------*/
	var semanticHits []rowSemanticScore
	if embeddingsPresent {
		vec, vErr := generateVectorParam(userQuery)
		if vErr != nil {
			fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(vErr, "queryIntelligentResults", tableName))
		} else {
			semanticHits, err = fetchSimilarRows(readQuerier, tableName, lang, vec, authorization, sources, semanticResultLimit)
			if err != nil {
				fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "queryIntelligentResults", tableName))
			} else {
				// Only rows related in meaning become candidates; the rest are
				// logged below but never returned.
				for _, near := range relatedSemanticHits(semanticHits, dtt_openai.SemanticDistanceCutoff()) {
					c := candidates[near.RowID]
					if c == nil {
						c = &candidate{RowID: near.RowID, RowName: near.RowName}
						candidates[near.RowID] = c
					}
					c.HasSem = true
					c.SemDist = near.DistanceScore
				}
			}
		}
	}

	/* 🔎 Kirjataan lokiin, mistä rivit tulivat ja arvoillaan -----------*/
	logSearchDiagnostics(userQuery, textHits, semanticHits, embeddingsPresent)

	if len(candidates) == 0 {
		return writeEmptyResultJSON(w, r, tableName)
	}

	//------------------------------------------------
	// 4. Järjestä paremmuus – ensin semanttisesti lähellä, sitten muut
	//------------------------------------------------
	var near, far []rowSemanticScore
	for _, c := range candidates {
		if c.HasSem {
			near = append(near, rowSemanticScore{RowID: c.RowID, RowName: c.RowName, DistanceScore: c.SemDist})
		} else {
			far = append(far, rowSemanticScore{RowID: c.RowID, RowName: c.RowName, DistanceScore: c.SemDist})
		}
	}
	sort.SliceStable(near, func(i, j int) bool { return near[i].DistanceScore < near[j].DistanceScore })
	sort.SliceStable(far, func(i, j int) bool { return far[i].DistanceScore < far[j].DistanceScore })

	rowOrder := make([]int, 0, len(near)+len(far))
	for _, c := range near {
		rowOrder = append(rowOrder, c.RowID)
	}
	for _, c := range far {
		rowOrder = append(rowOrder, c.RowID)
	}
	rowOrder = idSearch.Prioritize(rowOrder)

	//------------------------------------------------
	// 5. Hae rivit ja metatiedot
	//------------------------------------------------
	columnDataTypes, err := getColumnDataTypesWithFK(tableName, currentDb)
	if err != nil {
		return fmt.Errorf("getColumnDataTypesWithFK: %w", err)
	}
	columnDataTypes = enrichServiceCatalogModerationDataTypes(tableName, columnDataTypes)

	rowsJSON, resultColumns, err := fetchRowsInOrder(readQuerier, tableName, rowOrder, authorization)
	if err != nil {
		return fmt.Errorf("fetchRowsInOrder: %w", err)
	}
	if err := prepareRowsForResponse(readQuerier, tableName, rowsJSON, nil, resultColumns,
		dbutils.NewRequestActorContext(userID, userRole), support, permittedGeometry); err != nil {
		return fmt.Errorf("authorize card pictures: %w", err)
	}

	//------------------------------------------------
	// 6. results_per_load
	//------------------------------------------------
	var resultsPerLoadStr string
	err = currentDb.QueryRow(`
		SELECT int_value
		FROM system_config
		WHERE key = 'results_load_amount'`).Scan(&resultsPerLoadStr)
	if err != nil {
		return fmt.Errorf("config fetch error: %w", err)
	}
	resultsPerLoad, _ := strconv.Atoi(resultsPerLoadStr)

	//------------------------------------------------
	// 7. JSON-vastaus
	//------------------------------------------------
	FilterIndependentMediaRows(readQuerier, dbutils.NewRequestActorContext(userID, userRole), rowsJSON)
	respJSON := map[string]interface{}{
		"columns":        resultColumns,
		"data":           rowsJSON,
		"types":          recordTitleAliasSources(tableName, columnDataTypes),
		"resultsPerLoad": resultsPerLoad,
	}
	addDatasetKindCapabilities(r.Context(), tableName, respJSON)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(respJSON)
}

/* ===========================================================
 *  Apuri: kirjaa hakutulokset lokiin ✅
 * =========================================================*/
func logSearchDiagnostics(userQuery string, textHits []rowTextRank, semHits []rowSemanticScore, embeddingsPresent bool) {
	// Result names can repeat the search words, so the whole diagnostic is opt-in.
	if !middlewares.CheckAppLogSearchTerms() {
		return
	}
	fmt.Println("--------------------------------------------------------")
	fmt.Printf("🔍 Search query: %q\n", userQuery)

	// Tekstihaun tulokset
	if len(textHits) == 0 {
		fmt.Println("✏️  Full text: no matches.")
	} else {
		fmt.Printf("✏️  Full text — %d matches:\n", len(textHits))
		for _, h := range textHits {
			fmt.Printf("    • id=%d name=%s (rank=%.4f)\n", h.RowID, h.RowName, h.Rank)
		}
	}

	// Embedding-tulokset
	if !embeddingsPresent {
		fmt.Println("🧩 Embedding search: column missing, skipping.")
	} else if len(semHits) == 0 {
		fmt.Println("🧩 Embedding search: no matches.")
	} else {
		fmt.Printf("🧩 Embedding search — %d matches:\n", len(semHits))
		for _, s := range semHits {
			fmt.Printf("    • id=%d name=%s (distance=%.4f, language=%q)\n", s.RowID, s.RowName, s.DistanceScore, s.MatchLanguage)
		}
	}
	fmt.Println("--------------------------------------------------------")
}

/* ===========================================================
 *  JSON-apuri tyhjille tuloksille
 * =========================================================*/

func writeEmptyResultJSON(w http.ResponseWriter, r *http.Request, tableName string) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	empty := map[string]interface{}{
		"columns":        []string{},
		"data":           []map[string]interface{}{},
		"types":          map[string]interface{}{},
		"resultsPerLoad": 0,
	}
	addDatasetKindCapabilities(r.Context(), tableName, empty)
	return json.NewEncoder(w).Encode(empty)
}

// Invalid optional filters are a request error, never an instruction to retry without them.
func respondIntelligentSearchError(w http.ResponseWriter, err error) {
	var refusal *httpresponse.Refusal
	if errors.As(err, &refusal) {
		httpresponse.RespondWithRefusal(w, refusal)
		return
	}
	if errors.Is(err, errInvalidIntelligentSearchFilters) {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid search filters")
		return
	}
	httpresponse.RespondWithError(w, http.StatusInternalServerError, "internal error")
}
