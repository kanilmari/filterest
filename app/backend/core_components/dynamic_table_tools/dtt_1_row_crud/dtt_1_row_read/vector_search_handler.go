// vector_search_handler.go
// HTTP handler for semantic vector search over database rows.
// Bridges the embedding API, the vector column, and the search result response.
// Exists to generate query embeddings and rank rows by cosine distance across the stored embeddings.

package dtt_1_row_read

import (
	"context"
	"database/sql"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/middlewares"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/lib/pq"
	pgvector "github.com/pgvector/pgvector-go"

	auth "easelect/backend/core_components/auth"
	"easelect/backend/core_components/dbutils"
	dtt_openai "easelect/backend/core_components/dynamic_table_tools/ai_features"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_read"
	dtt_models "easelect/backend/core_components/dynamic_table_tools/dtt_models"
	e_sessions "easelect/backend/core_components/sessions"
)

// GetResultsVector on rinnakkainen endpoint GetResults-funktiolle, mutta tukee
// vector_query-parametria, jolla toteutetaan semanttinen haku (järjestys kosinietäisyyden mukaan, semanticMatchLateral).
func GetResultsVector(response_writer http.ResponseWriter, request *http.Request) {
	table_name := request.URL.Query().Get("dataset")
	if table_name == "" {
		httpresponse.RespondWithError(response_writer, http.StatusBadRequest, "table name is missing")
		return
	}
	rowGroupSelection, err := parseRowGroupFilters(request.URL.Query())
	if err != nil {
		httpresponse.RespondWithRefusal(response_writer, invalidRowGroupFilters())
		return
	}

	//------------------------------------------------
	// 1. Haetaan user_role sessiosta ja valitaan DB
	session, err := e_sessions.GetOrCreateSession(nil, request)
	if err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching session")
		return
	}
	userRole, _ := session.Values["user_role"].(string)
	if userRole == "" {
		userRole = "guest"
	}
	userID, _ := e_sessions.GetUserIDFromSession(request)
	if userID <= 0 {
		userID = 1
	}

	if !allowDatasetUIRead(response_writer, table_name, userID) {
		return
	}

	// Valitaan oikea tietokantayhteys käyttäjän roolin perusteella
	currentDb := auth.GetDBForRole(userRole)
	readQuerier, err := getPilotReadQuerier(request.Context(), table_name, currentDb)
	if err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error initializing pilot read transaction")
		return
	}

	//------------------------------------------------
	// 2. Luetaan results_per_load ja offset currentDb:ltä
	var results_per_load_str string
	err = currentDb.QueryRow(`
	SELECT int_value 
	FROM system_config 
	WHERE key = 'results_load_amount'
	`).Scan(&results_per_load_str)
	if err != nil {
		log.Printf("\033[31merror fetching results_load_amount: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching configuration")
		return
	}
	results_per_load, err := strconv.Atoi(results_per_load_str)
	if err != nil {
		log.Printf("\033[31merror converting results_load_amount to int: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "invalid configuration value")
		return
	}

	offset_str := request.URL.Query().Get("offset")
	offset_value := 0
	if offset_str != "" {
		offset_value, err = strconv.Atoi(offset_str)
		if err != nil {
			log.Printf("\033[31merror converting offset to int: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusBadRequest, "invalid offset parameter")
			return
		}
	}

	//------------------------------------------------
	// 3. Haetaan saraketiedot
	columns_map, err := dtt_2_column_read.GetColumnsMapForTable(table_name)
	if err != nil {
		log.Printf("\033[31merror fetching columns: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching columns")
		return
	}
	// 4. Haetaan sarakkeiden tietotyypit (mahdollisesti ulkoavaimet yms.)
	column_data_types, err := getColumnDataTypesWithFK(table_name, currentDb)
	if err != nil {
		log.Printf("\033[31merror fetching column data types: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching column data types")
		return
	}

	columns_by_name := make(map[string]dtt_models.ColumnInfo)
	for _, column_info := range columns_map {
		columns_by_name[column_info.ColumnName] = column_info
	}
	// Reuse one SELECT-grant lookup for projection, filters and sorting, just
	// as get-results does. Missing evidence adds no HTTP refusal path.
	allowedColumns := map[string]bool{}
	if selectable, permissionErr := fetchUserSelectableColumns(currentDb, table_name); permissionErr == nil {
		allowedColumns = selectableColumnSet(selectable)
	}
	column_uids := make([]int, 0, len(columns_map))
	for uid := range filterReadableColumnMetadata(columns_map, allowedColumns) {
		column_uids = append(column_uids, uid)
	}
	// Dataset read grants include id. Optional image/helper columns need no
	// exception; semantic distance is computed separately from this projection.

	//------------------------------------------------
	// 5. Rakennetaan SELECT- ja JOIN-lauseet
	select_columns, join_clauses, column_expressions, joinArgs, err :=
		buildJoinsWith1MRelations(readQuerier, table_name, columns_map, column_uids, newForeignLabelAuthorization(readQuerier, userRole, userID), 0)
	if err != nil {
		log.Printf("\033[31merror building JOIN clauses: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error building JOIN clauses")
		return
	}

	//------------------------------------------------
	// 6. Rakennetaan WHERE- ja ORDER BY -ehdot
	where_clause, query_args, err := buildWhereClause(
		request.URL.Query(),
		table_name,
		columns_by_name,
		column_expressions,
		column_data_types,
		allowedColumns,
		len(joinArgs),
	)
	if err != nil {
		log.Printf("\033[31merror building WHERE clause: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error building WHERE clause")
		return
	}
	query_args = append(joinArgs, query_args...)
	readPolicy, err := getLegacyMustTrueReadPolicy(currentDb, table_name)
	if err != nil {
		log.Printf("\033[31merror fetching row policy metadata: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching row policy metadata")
		return
	}
	where_clause, query_args = appendReadPolicyToWhereClause(
		table_name,
		userRole,
		userID,
		readPolicy,
		where_clause,
		query_args,
	)
	if len(rowGroupSelection.Slugs) > 0 || len(rowGroupSelection.Modes) > 0 {
		tableUIDText, uidErr := getTableUID(table_name, currentDb)
		tableUID, parseErr := strconv.ParseInt(tableUIDText, 10, 64)
		if uidErr != nil || parseErr != nil || tableUID <= 0 {
			log.Printf("\033[31merror resolving row-group dataset identity: %s\033[0m\n", middlewares.AppLogSearchError(fmt.Errorf("uid=%q query_error=%v parse_error=%v", tableUIDText, uidErr, parseErr), "GetResultsVector", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error resolving dataset identity")
			return
		}
		rowGroupSelection, err = resolveRowGroupSelection(readQuerier, table_name, tableUID, rowGroupSelection, userRole, userID, readPolicy)
		if err != nil {
			log.Printf("\033[31merror resolving row-group selection: %v\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
			var refusal *httpresponse.Refusal
			if errors.As(err, &refusal) {
				httpresponse.RespondWithRefusal(response_writer, refusal)
			} else {
				httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error resolving row-group selection")
			}
			return
		}
		where_clause, query_args, err = appendRowGroupFilterToWhereClause(
			rowGroupSelection,
			table_name,
			tableUID,
			columns_by_name,
			where_clause,
			query_args,
		)
		if err != nil {
			log.Printf("\033[31merror building row-group filter: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error building row-group filter")
			return
		}
	}
	order_by_clause, err := buildOrderByClause(
		request.URL.Query(),
		table_name,
		columns_by_name,
		column_expressions,
		allowedColumns,
	)
	if err != nil {
		log.Printf("\033[31merror building ORDER BY clause: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusBadRequest, "error building ORDER BY clause")
		return
	}

	//------------------------------------------------
	// 7. Tarkistetaan semanttisen haun parametri (vector_query=...)
	// The rows are ordered by their best distance across every embedding the
	// dataset stores. lang is the reader's language: a match in it ranks
	// slightly ahead, and no language is left out.
	vector_query := request.URL.Query().Get("vector_query")
	langCode := request.URL.Query().Get("lang")
	if vector_query != "" {
		sources, sourcesErr := resolveReaderSemanticSources(readQuerier, table_name, searchReader{userRole: userRole, userID: userID})
		if sourcesErr != nil || !sources.any() {
			if sourcesErr != nil {
				log.Printf("\033[31merror resolving embedding sources: %s\033[0m\n", middlewares.AppLogSearchError(sourcesErr, "GetResultsVector", table_name))
			}
			response_data := map[string]interface{}{"columns": []string{}, "data": []map[string]interface{}{}, "types": map[string]interface{}{}, "resultsPerLoad": 0}
			addDatasetKindCapabilities(request.Context(), table_name, response_data)
			json.NewEncoder(response_writer).Encode(response_data)
			return
		}

		vectorVal, embErr := generateVectorParam(vector_query)
		if embErr != nil {
			log.Printf("\033[31merror generateVectorParam: %s\033[0m\n", middlewares.AppLogSearchError(embErr, "GetResultsVector", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, fmt.Sprintf("error generateVectorParam: %v", embErr))
			return
		}

		query_args = append(query_args, vectorVal)
		vecIndex := len(query_args)
		langIndex := 0
		if sources.Language {
			query_args = append(query_args, readerContentLanguage(langCode))
			langIndex = len(query_args)
		}
		join_clauses += fmt.Sprintf(" CROSS JOIN LATERAL (%s\n) AS semantic",
			semanticMatchLateral(table_name, sources, vecIndex, langIndex))
		// Rows without an embedding keep their place after every matched row,
		// and the row id keeps equal distances in one order across pages.
		order_by_clause = fmt.Sprintf(
			" ORDER BY semantic.rank_score ASC NULLS LAST, semantic.distance ASC NULLS LAST, %s.id ASC",
			pq.QuoteIdentifier(table_name))
	}

	// ------------------------------------------------
	// 8. Kootaan lopullinen SQL-kysely
	query := fmt.Sprintf(
		"SELECT %s FROM %s %s%s%s LIMIT %d OFFSET %d",
		select_columns,
		pq.QuoteIdentifier(table_name),
		join_clauses,
		where_clause,
		order_by_clause,
		results_per_load,
		offset_value,
	)

	rows_result, err := readQuerier.Query(query, query_args...)
	if err != nil {
		log.Printf("\033[31merror executing query: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching data")
		return
	}
	defer rows_result.Close()

	// ------------------------------------------------
	// 9. Luetaan tulokset ja muotoillaan JSON
	result_columns, query_results, err := formatSearchRowsToMaps(rows_result, false, "GetResultsVector", table_name)
	if err != nil {
		log.Printf("\033[31merror formatting vector results: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error processing rows")
		return
	}

	// The same authorization as get-results, in its order: first the row's own gallery
	// decides its cached picture, then the media library its independent one. This
	// response adds no card support, and its projection has id only where the reader's
	// role can select it.
	actor := dbutils.NewRequestActorContext(userID, userRole)
	if err := guardRowsOfDataset(readQuerier, requestGalleryMetadata(request, currentDb), table_name, query_results, actor); err != nil {
		log.Printf("\033[31merror authorizing card pictures: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error authorizing card pictures")
		return
	}
	FilterIndependentMediaRows(readQuerier, actor, query_results)

	logVectorSearchResultMetadata(table_name, len(query_results))

	// 10. Palautetaan tulokset JSON-muodossa
	response_data := map[string]interface{}{
		"columns":        result_columns,
		"data":           query_results,
		"types":          recordTitleAliasSources(table_name, column_data_types),
		"resultsPerLoad": results_per_load,
	}

	response_writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	addDatasetKindCapabilities(request.Context(), table_name, response_data)
	if err := json.NewEncoder(response_writer).Encode(response_data); err != nil {
		log.Printf("\033[31merror encoding response: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResultsVector", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error encoding response")
		return
	}
}

// logVectorSearchResultMetadata records operational search results without
// exposing user search text, filter values, or generated embedding vectors.
func logVectorSearchResultMetadata(tableName string, resultCount int) {
	log.Printf("vector search returned %d rows for table %s", resultCount, tableName)
}

// generateVectorParam generates an embedding vector via the configured provider.
func generateVectorParam(queryText string) (pgvector.Vector, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	embedding, err := dtt_openai.GenerateEmbedding(ctx, queryText)
	if err != nil {
		return pgvector.Vector{}, err
	}
	return pgvector.NewVector(embedding), nil
}

func tableHasLangEmbeddings(db rowQueryer, table string) (bool, error) {
	var flag bool
	err := db.QueryRow(`SELECT multi_lang_embeddings FROM system_db_tables WHERE table_name=$1`, table).Scan(&flag)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return flag, nil
}
