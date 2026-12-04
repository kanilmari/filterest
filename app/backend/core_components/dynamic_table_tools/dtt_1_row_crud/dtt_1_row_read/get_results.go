// get_results.go
// Main HTTP handler for fetching dynamic table data.
// Bridges authentication, the dynamic query builder, and the formatted JSON response.
// Exists to orchestrate the full get-results pipeline from request to formatted rows.
package dtt_1_row_read

import (
	backend "easelect/backend/core_components"
	store "easelect/backend/core_components/dataset_appearance_store"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/middlewares"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	auth "easelect/backend/core_components/auth"
	"easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/row_mutation_policy"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_read"
	dtt_models "easelect/backend/core_components/dynamic_table_tools/dtt_models"
	e_sessions "easelect/backend/core_components/sessions"
)

// GetResultsHandlerWrapper ...
func GetResultsHandlerWrapper(w http.ResponseWriter, r *http.Request) {
	table_name := r.URL.Query().Get("dataset")
	if table_name == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "missing 'dataset' query parameter")
		return
	}
	GetResults(w, r)
}

func GetResults(response_writer http.ResponseWriter, request *http.Request) {
	table_name := request.URL.Query().Get("dataset")
	if table_name == "" {
		httpresponse.RespondWithError(response_writer, http.StatusBadRequest, "table name is missing")
		return
	}
	previewLimit, limitErr := parseResultsLimit(request.URL.Query())
	if limitErr != nil {
		httpresponse.RespondWithError(response_writer, http.StatusBadRequest, limitErr.Error())
		return
	}
	rowGroupFilters, filterErr := parseRowGroupFilters(request.URL.Query())
	if filterErr != nil {
		httpresponse.RespondWithRefusal(response_writer, invalidRowGroupFilters())
		return
	}
	support := resolveRowSupportRequest(request.URL.Query())
	viewKey := support.viewKey

	// 1. Hae user_id sessiosta
	userID, err := e_sessions.GetUserIDFromSession(request)
	if err != nil || userID <= 0 {
		httpresponse.RespondWithError(response_writer, http.StatusUnauthorized, "Unauthorized: login required")
		return
	}

	if !allowResultsPresentationRead(response_writer, table_name, userID, viewKey) {
		return
	}
	registryQuerier, _, err := dbutils.BeginReadBudget(request.Context(), backend.Db)
	if err != nil {
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error initializing bounded metadata read")
		return
	}
	if !allowDatasetUIReadWithQuerier(response_writer, table_name, userID, registryQuerier) {
		return
	}
	// 1b. Hae myös user_role sessiosta, valitse oikea DB.
	session, sessErr := e_sessions.GetOrCreateSession(nil, request)
	if sessErr != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(sessErr, "GetResults", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching session")
		return
	}

	userRole, _ := session.Values["user_role"].(string)
	if userRole == "" {
		userRole = "guest"
	}

	// Valitaan oikea tietokantayhteys käyttäjän roolin perusteella
	currentDb := auth.GetDBForRole(userRole)
	readQuerier, err := getPilotReadQuerier(request.Context(), table_name, currentDb)
	if err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error initializing pilot read transaction")
		return
	}
	// Optional Home reads carry a separate database budget. The pilot above
	// must open its shared transaction using the original request lifetime.
	readQuerier, finishRead, err := dbutils.BeginReadBudget(request.Context(), readQuerier)
	if err != nil {
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error initializing bounded read")
		return
	}
	defer func() {
		if err := finishRead(); err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
		}
	}()
	// Preserve the role/owner split while carrying the box deadline through all
	// catalogue helpers and their owning-pool fallbacks. Ordinary results keep
	// their existing unbounded pool behavior.
	metadataQuerier := dbutils.ReadBudgetFallback(readQuerier, currentDb)

	// Varmistetaan, että dataset on olemassa (cached, 5 min TTL).
	var datasetExists bool
	if cached := getCachedDatasetExists(table_name); cached != nil {
		datasetExists = cached.exists
	} else {
		err = metadataQuerier.QueryRow(
			"SELECT EXISTS (SELECT 1 FROM system_db_tables WHERE table_name = $1)",
			table_name,
		).Scan(&datasetExists)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error checking table existence")
			return
		}
		setCachedDatasetExists(table_name, &existsCacheEntry{exists: datasetExists, cachedAt: time.Now()})
	}
	if !datasetExists {
		httpresponse.RespondWithError(response_writer, http.StatusNotFound, fmt.Sprintf("dataset %q not found", table_name))
		return
	}

	// 2. Haetaan results_per_load (cached, 5 min TTL).
	results_per_load := ResultsPageSizeFromContext(request.Context())
	if results_per_load == 0 {
		if cached := getCachedConfig("results_load_amount"); cached != nil {
			results_per_load = cached.resultsPerLoad
		} else {
			var results_per_load_str string
			err = metadataQuerier.QueryRow(
				"SELECT int_value FROM system_config WHERE key = 'results_load_amount'",
			).Scan(&results_per_load_str)
			if err != nil {
				log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
				httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching configuration")
				return
			}
			results_per_load, err = strconv.Atoi(results_per_load_str)
			if err != nil {
				log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
				httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "invalid configuration value")
				return
			}
			setCachedConfig("results_load_amount", &configCacheEntry{resultsPerLoad: results_per_load, cachedAt: time.Now()})
		}
	}

	if previewLimit > 0 {
		results_per_load = previewLimit
	}

	offset_str := request.URL.Query().Get("offset")
	offset_value := 0
	if offset_str != "" {
		offset_value, err = strconv.Atoi(offset_str)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusBadRequest, "invalid offset parameter")
			return
		}
	}

	// Parse optional row_count from client (skip COUNT(*) on scroll batches).
	clientRowCount := -1
	if rowCountParam := request.URL.Query().Get("row_count"); rowCountParam != "" {
		if parsed, parseErr := strconv.Atoi(rowCountParam); parseErr == nil && parsed >= 0 {
			clientRowCount = parsed
		}
	}

	// 3. Haetaan käyttäjän sarakeasetukset (cached, 2 min TTL).
	var userColumnSettings []UserColumnSetting
	if cached := getCachedUserColumnSettings(userID, table_name, viewKey); cached != nil {
		userColumnSettings = cached.settings
	} else {
		generation := columnSettingsCacheGeneration(table_name)
		userColumnSettings, err = fetchUserColumnSettingsOrDefaults(userID, table_name, viewKey, metadataQuerier)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching column settings")
			return
		}
		setCachedUserColumnSettingsAtGeneration(userID, table_name, viewKey, &ucsCacheEntry{settings: userColumnSettings, cachedAt: time.Now()}, generation)
	}

	// 3b. Haetaan sarakkeet, joihin roolilla on SELECT-oikeus (cached, 30 s TTL).
	var allowedColumns []string
	if cached := getCachedPermissions(userRole, table_name); cached != nil {
		allowedColumns = cached.columns
	} else {
		allowedColumns, err = fetchUserSelectableColumns(metadataQuerier, table_name)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching column permissions")
			return
		}
		setCachedPermissions(userRole, table_name, &permCacheEntry{columns: allowedColumns, cachedAt: time.Now()})
	}

	allowedColumnsMap := make(map[string]bool, len(allowedColumns))
	for _, ac := range allowedColumns {
		allowedColumnsMap[ac] = true
	}

	// 4. Haetaan skeemametadata (cached per metadata pool, 5 min TTL, invalidated on DDL).
	var column_data_types map[string]interface{}
	var columnsMap map[int]dtt_models.ColumnInfo
	var tableMeta dtt_models.TableReadMeta
	var readPolicy ReadRowPolicy
	var geomCols []string
	var geomSrcs []string
	var actorColumns row_mutation_policy.RowActorColumns

	if cached := getCachedSchemaMetadata(currentDb, table_name); cached != nil {
		column_data_types = cached.columnDataTypes
		columnsMap = cached.columnsMap
		tableMeta = cached.tableMeta
		readPolicy = cached.readPolicy
		geomCols = cached.geomCols
		geomSrcs = cached.geomSrcs
		actorColumns = cached.actorColumns
	} else {
		generation := schemaCacheGeneration(table_name)
		column_data_types, err = getColumnDataTypesWithFK(table_name, metadataQuerier)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching column data types")
			return
		}

		columnsMap, err = dtt_2_column_read.GetColumnsMapForTableWithQuerier(table_name, registryQuerier)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching column data")
			return
		}

		tableMeta, err = fetchTableReadMeta(metadataQuerier, table_name)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching table metadata")
			return
		}

		readPolicy, err = getLegacyMustTrueReadPolicy(metadataQuerier, table_name)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching row policy metadata")
			return
		}

		// The article hides hide_on_bg_crd_if_not_own fields unless the row is
		// the viewer's own. The browser learns the proven owner column only from
		// this mark and hides such fields when no column carries it.
		var rowOwnerColumn string
		rowOwnerColumn, err = resolveResultsRowOwnerColumn(metadataQuerier, table_name, readPolicy, column_data_types)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching row owner metadata")
			return
		}
		column_data_types = markRowOwnerColumnDescription(column_data_types, rowOwnerColumn)

		geomCols, err = getGeometryColumns(metadataQuerier, table_name)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching geo columns")
			return
		}
		geomSrcs, err = getGeometrySourceTables(metadataQuerier, table_name)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching geo sources")
			return
		}
		actorColumns, err = readRowActorMarks(metadataQuerier, table_name)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching row actor columns")
			return
		}

		setCachedSchemaMetadataAtGeneration(currentDb, table_name, &schemaCacheEntry{
			columnDataTypes: column_data_types,
			columnsMap:      columnsMap,
			tableMeta:       tableMeta,
			readPolicy:      readPolicy,
			geomCols:        geomCols,
			geomSrcs:        geomSrcs,
			actorColumns:    actorColumns,
			cachedAt:        time.Now(),
		}, generation)
	}

	// A signed-out visitor never receives a row's creator or owner, whatever the
	// dataset's field sets say (signed_out_reader_columns.go).
	userColumnSettings = omitRowActorColumnsForSignedOutReader(userID, actorColumns, allowedColumnsMap, userColumnSettings)

	// The cache contains only client-deliverable geometry; response metadata and
	// optional enrichment must also respect this reader's SELECT grants.
	geomCols = filterAllowedGeometryColumns(geomCols, allowedColumnsMap)
	hasGeo := len(geomCols) > 0 || len(geomSrcs) > 0

	visibleColUids := make([]int, 0)
	visibleColumnNames := make([]string, 0, len(userColumnSettings))
	for _, cs := range userColumnSettings {
		if cs.IsHidden {
			continue
		}
		if !allowedColumnsMap[cs.ColumnName] {
			continue
		}
		visibleColumnNames = append(visibleColumnNames, cs.ColumnName)
		for uid, colInfo := range columnsMap {
			if colInfo.ColumnName == cs.ColumnName {
				visibleColUids = append(visibleColUids, uid)
				break
			}
		}
	}
	visibleColUids = appendRequiredClientTransportColumnUIDs(columnsMap, visibleColUids)

	cardSupportColumnsLoadedWithMainQuery := []string(nil)
	if support.includeCardSupport {
		visibleColUids, cardSupportColumnsLoadedWithMainQuery = appendHiddenCardSupportColumnUIDs(
			filterReadableColumnMetadata(columnsMap, allowedColumnsMap),
			visibleColumnNames,
			visibleColUids,
		)
	}

	// 6. Build and Execute Query
	ctx := QueryBuilderContext{
		DB:              readQuerier,
		RowGroupFilters: &rowGroupFilters,
		TableName:       table_name,
		ColumnsMap:      columnsMap,
		AllowedColumns:  allowedColumnsMap,
		VisibleColUIDs:  visibleColUids,
		QueryParams:     request.URL.Query(),
		ColumnDataTypes: column_data_types,
		ResultsPerLoad:  results_per_load,
		Offset:          offset_value,
		UserID:          userID,
		UserRole:        userRole,
		ReadPolicy:      readPolicy,
		ClientRowCount:  clientRowCount,
	}

	query, query_args, rowCount, rowGroupFacets, rowGroupSelection, err := BuildSelectQuery(ctx)
	if err != nil {
		var refusal *httpresponse.Refusal
		if errors.As(err, &refusal) {
			httpresponse.RespondWithRefusal(response_writer, refusal)
			return
		}
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error building query")
		return
	}

	datasetUID := 0
	if backend.Db != nil {
		datasetUID, err = store.UIDForName(registryQuerier, table_name)
		if err != nil {
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error resolving dataset identity")
			return
		}
	}

	rows_result, err := readQuerier.Query(query, query_args...)
	if err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching data")
		return
	}
	defer rows_result.Close()

	// 7. Process Results
	result_columns, query_results, err := formatSearchRowsToMaps(rows_result, true, "GetResults", table_name)
	if err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error processing results")
		return
	}

	if err := enrichServiceCatalogModerationRows(readQuerier, table_name, query_results, userRole, userID); err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error enriching service moderation data")
		return
	}
	result_columns = appendServiceCatalogModerationColumns(table_name, result_columns, query_results, userRole)

	if err := prepareRowsForResponse(readQuerier, table_name, query_results, columnsMap, result_columns,
		dbutils.NewRequestActorContext(userID, userRole), support, geomCols); err != nil {
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error authorizing card pictures")
		return
	}
	result_columns = filterCardSupportColumnsFromResultColumns(result_columns, cardSupportColumnsLoadedWithMainQuery)
	result_columns = filterTransportOnlyColumnsFromPresentation(result_columns, visibleColumnNames)

	column_data_types = enrichServiceCatalogModerationDataTypes(table_name, column_data_types)

	// The row query above proves this actor may read the dataset. Resolve its
	// presentation media through the backend registry connection so the client
	// does not need access to the administrator-only navigation tree.
	datasetPresentation := DatasetPresentationMedia{}
	if backend.Db != nil {
		datasetPresentation, err = fetchDatasetPresentationMedia(registryQuerier, table_name)
		if err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching dataset presentation")
			return
		}
	}

	var datasetAppearance store.AppearanceResponse
	if backend.Db != nil {
		var appearanceErr error
		datasetAppearance, appearanceErr = store.ReadAppearanceForName(registryQuerier, datasetUID, table_name, os.Getenv("ENVIRONMENT_TYPE") == "dev")
		if appearanceErr != nil {
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error fetching dataset appearance")
			return
		}
		// Appearance is mutable and must never be frozen by the schema cache.
		tableMeta.CardStyleVariant, tableMeta.CardDetailColumns = store.CardProjections(datasetAppearance.Overrides)
	}

	FilterIndependentMediaRows(readQuerier, dbutils.NewRequestActorContext(userID, userRole), query_results)

	// Kootaan vastaus
	response_data := map[string]interface{}{
		"columns":              result_columns,
		"data":                 query_results,
		"types":                resultsRecordTitleAliasSources(readQuerier, table_name, column_data_types),
		"table_meta":           authorizedRecordTitleMeta(tableMeta, visibleColumnNames, column_data_types),
		"effective_sort":       effectiveNewestSort(ctx.QueryParams, filterReadableColumnMetadata(ctx.ColumnsMap, allowedColumnsMap)),
		"resultsPerLoad":       results_per_load,
		"userColumnSettings":   userColumnSettings,
		"row_count":            rowCount,
		"has_geo":              hasGeo,
		"geom_columns":         geomCols,
		"geom_sources":         geomSrcs,
		"dataset_presentation": datasetPresentation,
		"dataset_appearance":   datasetAppearance.ForClient(store.RequestedAppearance(response_writer, request)),
	}
	// Facets describe the complete first-page query universe. Later infinite-scroll
	// batches omit the field so clients retain the authoritative first-page metadata.
	if offset_value == 0 {
		response_data["row_group_facets"] = rowGroupFacets
		response_data["row_group_selection"] = rowGroupSelection
	}

	response_writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	// Kind evidence is refreshed even on a schema-cache hit, after row access
	// succeeds; capabilities follow schema metadata TTL and commit invalidation.
	addResultsDatasetKindCapabilities(request.Context(), table_name, response_data, readQuerier)
	rows_result.Close()
	if err := finishRead(); err != nil {
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error finishing bounded read")
		return
	}
	if err := json.NewEncoder(response_writer).Encode(response_data); err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "GetResults", table_name))
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error encoding response")
		return
	}
}
