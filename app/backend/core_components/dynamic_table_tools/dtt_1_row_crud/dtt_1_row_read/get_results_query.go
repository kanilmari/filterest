// get_results_query.go
// Builds dynamic SQL queries for table data retrieval.
// Bridges user input, column permissions, and search parameters into SQL WHERE/ORDER/JOIN clauses.
// Exists to construct safe parameterised queries with pagination for the get-results handler.
package dtt_1_row_read

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	dtt_models "easelect/backend/core_components/dynamic_table_tools/dtt_models"
	dtt_search_vectors "easelect/backend/core_components/dynamic_table_tools/search_vectors"

	"github.com/lib/pq"
)

const imageFirstSortColumn = "__images_first"
const semanticNewestSortColumn = "__newest"

// ------------------------------------------------------------
// APURI – poistaa "<table>_"‑prefiksin, jos sellainen on.
// ------------------------------------------------------------
func stripTablePrefix(param, tableName string) string {
	prefix := tableName + "_"
	if strings.HasPrefix(param, prefix) {
		return param[len(prefix):]
	}
	return param
}

// resolveFilterColumn gives real metadata names priority over optional filter suffixes.
// The WHERE builder and text-search validator share this interpretation so a
// selectable valid_from/ship_to/status_exclude field cannot be dropped or retargeted.
func resolveFilterColumn(name string, knownColumn func(string) bool) (column string, exclude bool, rangeOperator string) {
	if knownColumn(name) {
		return name, false, ""
	}
	logicalName := name
	exclude = strings.HasSuffix(logicalName, "_exclude")
	if exclude {
		logicalName = strings.TrimSuffix(logicalName, "_exclude")
		if knownColumn(logicalName) {
			return logicalName, true, ""
		}
	}
	base := ""
	if strings.HasSuffix(logicalName, "_from") {
		base = strings.TrimSuffix(logicalName, "_from")
		rangeOperator = ">="
	} else if strings.HasSuffix(logicalName, "_to") {
		base = strings.TrimSuffix(logicalName, "_to")
		rangeOperator = "<="
	}
	if base != "" && knownColumn(base) {
		return base, exclude, rangeOperator
	}
	return "", false, ""
}

func sanitizeLanguageParam(lang string) string {
	for _, r := range lang {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return ""
		}
	}
	return lang
}

// ---------------------------------------------------------------------------
// KORJATTU buildWhereClause – tukee *_from / *_to ja tauluprefiksin.
// ---------------------------------------------------------------------------
func buildWhereClause(
	queryParams url.Values,
	tableName string,
	columnsByName map[string]dtt_models.ColumnInfo,
	columnExpressions map[string]string,
	columnDataTypes map[string]interface{},
	allowedColumns map[string]bool,
	argumentOffsets ...int,
) (string, []interface{}, error) {

	var whereClauses []string
	var args []interface{}
	argIdx := 1
	// Search queries already bind rank/authorization parameters before optional filters.
	if len(argumentOffsets) > 0 {
		argIdx += argumentOffsets[0]
	}
	lang := sanitizeLanguageParam(queryParams.Get("lang"))

	for param, values := range queryParams {
		// Skip bare controls before stripping the dataset prefix; qualified
		// keys still address real fields with the same name.
		if param == "dataset" || param == "limit" || param == "sort_column" || param == "sort_order" || param == "offset" || param == "view_key" || param == "lang" || param == rowGroupFilterQueryKey || param == rowGroupModeQueryKey || param == datasetSearchQueryKey {
			continue
		}
		if len(values) == 0 {
			continue
		}

		rawValue := values[0]
		plainParamName := stripTablePrefix(param, tableName)
		logicalParamName, isExcludeFilter, rangeOperator := resolveFilterColumn(plainParamName, func(name string) bool {
			_, columnKnown := columnsByName[name]
			_, expressionKnown := columnExpressions[name]
			_, metadataKnown := columnDataTypes[name]
			return columnKnown || expressionKnown || metadataKnown
		})
		// Resolve exact names before checking grants: an unreadable ship_to
		// field must not be reinterpreted as a range on readable ship.
		if !queryColumnIsReadable(logicalParamName, columnsByName, columnExpressions, allowedColumns) {
			continue
		}

		// -------- 1) *_from / *_to  (>= / <=) ----------------------------
		if rangeOperator != "" {
			op := rangeOperator
			colBase := logicalParamName

			// varmista että sarake on sallittu
			if _, ok := columnsByName[colBase]; !ok {
				continue
			}

			colExpr := fmt.Sprintf("%s.%s",
				pq.QuoteIdentifier(tableName),
				pq.QuoteIdentifier(colBase),
			)

			whereClauses = append(
				whereClauses,
				fmt.Sprintf("%s %s $%d", colExpr, op, argIdx),
			)
			args = append(args, rawValue)
			argIdx++
			continue
		}

		// -------- 2) Normaali haku ILIKE‑tokeneilla ----------------------
		targetColumn := ""

		if expr, ok := columnExpressions[logicalParamName]; ok {
			targetColumn = expr
		} else if colInfo, ok := columnsByName[logicalParamName]; ok {
			quotedTable := pq.QuoteIdentifier(tableName)
			quotedColumn := pq.QuoteIdentifier(logicalParamName)
			effectiveLang := lang
			if effectiveLang == "" && colInfo.IsMultilingual {
				effectiveLang = "en"
			}
			if effectiveLang != "" && (colInfo.DataType == "json" || colInfo.DataType == "jsonb" || colInfo.IsMultilingual) {
				if colInfo.IsMultilingual && colInfo.DataType != "json" && colInfo.DataType != "jsonb" {
					// Safe cast: only extract from rows that look like JSON, fall back to raw text
					targetColumn = fmt.Sprintf(
						"CASE WHEN %s.%s LIKE '{%%' AND %s.%s LIKE '%%}' THEN (%s.%s)::jsonb->>'%s' ELSE %s.%s END",
						quotedTable, quotedColumn, quotedTable, quotedColumn, quotedTable, quotedColumn, effectiveLang, quotedTable, quotedColumn,
					)
				} else {
					targetColumn = fmt.Sprintf("%s.%s->>'%s'", quotedTable, quotedColumn, effectiveLang)
				}
			} else {
				targetColumn = fmt.Sprintf("%s.%s", quotedTable, quotedColumn)
			}
		} else {
			// tuntematon parametri → ohita
			continue
		}

		var colType string
		if info, ok := columnDataTypes[logicalParamName]; ok {
			if m, ok := info.(map[string]interface{}); ok {
				if dt, ok := m["data_type"].(string); ok {
					colType = dt
				}
			}
		}

		// -------- 2b) Comma-separated IN-list ------------------------------
		if strings.Contains(rawValue, ",") && !strings.ContainsAny(rawValue, " \"'") {
			parts := strings.Split(rawValue, ",")
			if len(parts) > 1 {
				isInt := strings.Contains(colType, "int")
				placeholders := make([]string, 0, len(parts))
				inArgs := make([]interface{}, 0, len(parts))
				startIdx := argIdx
				valid := true

				for _, p := range parts {
					p = strings.TrimSpace(p)
					if p == "" {
						valid = false
						break
					}
					if isInt {
						if intVal, err := strconv.Atoi(p); err == nil {
							placeholders = append(placeholders, fmt.Sprintf("$%d", argIdx))
							inArgs = append(inArgs, intVal)
						} else {
							valid = false
							break
						}
					} else {
						placeholders = append(placeholders, fmt.Sprintf("$%d", argIdx))
						inArgs = append(inArgs, p)
					}
					argIdx++
				}

				if valid && len(placeholders) > 0 {
					whereClauses = append(whereClauses,
						fmt.Sprintf(
							"%s %s (%s)",
							targetColumn,
							map[bool]string{true: "NOT IN", false: "IN"}[isExcludeFilter],
							strings.Join(placeholders, ", "),
						),
					)
					args = append(args, inArgs...)
					continue
				}
				argIdx = startIdx
			}
		}

		if isExcludeFilter {
			lowerVal := strings.ToLower(rawValue)
			if colType == "boolean" && (lowerVal == "true" || lowerVal == "false") {
				whereClauses = append(whereClauses, fmt.Sprintf("%s <> $%d", targetColumn, argIdx))
				args = append(args, lowerVal == "true")
				argIdx++
				continue
			}
			if strings.Contains(colType, "int") {
				if intVal, err := strconv.Atoi(rawValue); err == nil {
					whereClauses = append(whereClauses, fmt.Sprintf("%s <> $%d", targetColumn, argIdx))
					args = append(args, intVal)
					argIdx++
					continue
				}
			}

			whereClauses = append(whereClauses, fmt.Sprintf("%s <> $%d", targetColumn, argIdx))
			args = append(args, rawValue)
			argIdx++
			continue
		}

		tokens := parseAdvancedSearch(rawValue)
		if len(tokens) == 0 {
			continue
		}

		cond, condArgs, nextIdx := buildConditionForTokens(targetColumn, tokens, argIdx, colType)
		if cond != "" {
			whereClauses = append(whereClauses, cond)
			args = append(args, condArgs...)
			argIdx = nextIdx
		}
	}

	finalWhere := ""
	if len(whereClauses) > 0 {
		finalWhere = " WHERE " + strings.Join(whereClauses, " AND ")
	}
	return finalWhere, args, nil
}

// buildOrderByClause hakee sort_column ja sort_order -parametrit.
func buildOrderByClause(
	queryParams url.Values,
	tableName string,
	columnsByName map[string]dtt_models.ColumnInfo,
	columnExpressions map[string]string,
	allowedColumns map[string]bool,
) (string, error) {

	sortColumn := queryParams.Get("sort_column")
	sortOrder := strings.ToUpper(queryParams.Get("sort_order"))
	lang := sanitizeLanguageParam(queryParams.Get("lang"))

	if sortColumn == "" {
		return "", nil
	}
	if sortOrder != "ASC" && sortOrder != "DESC" {
		sortOrder = "DESC"
	}
	// Defaults, image presence and ID tie-breakers also reference only readable fields.
	readableColumns := readableSortColumns(columnsByName, allowedColumns)
	if sortColumn == imageFirstSortColumn {
		return buildImageFirstOrderByClause(tableName, readableColumns), nil
	}
	if sortColumn == semanticNewestSortColumn {
		return buildSemanticNewestOrderByClause(tableName, readableColumns, sortOrder), nil
	}
	if !queryColumnIsReadable(sortColumn, columnsByName, columnExpressions, allowedColumns) {
		return buildSemanticNewestOrderByClause(tableName, readableColumns, sortOrder), nil
	}

	var columnName string
	if expr, ok := columnExpressions[sortColumn]; ok {
		columnName = expr
	} else if colInfo, exists := columnsByName[sortColumn]; exists {
		quotedTable := pq.QuoteIdentifier(tableName)
		quotedColumn := pq.QuoteIdentifier(sortColumn)
		effectiveLang := lang
		if effectiveLang == "" && colInfo.IsMultilingual {
			effectiveLang = "en"
		}
		if effectiveLang != "" && (colInfo.DataType == "json" || colInfo.DataType == "jsonb" || colInfo.IsMultilingual) {
			if colInfo.IsMultilingual && colInfo.DataType != "json" && colInfo.DataType != "jsonb" {
				// Safe cast: only extract from rows that look like JSON, fall back to raw text
				columnName = fmt.Sprintf(
					"CASE WHEN %s.%s LIKE '{%%' AND %s.%s LIKE '%%}' THEN (%s.%s)::jsonb->>'%s' ELSE %s.%s END",
					quotedTable, quotedColumn, quotedTable, quotedColumn, quotedTable, quotedColumn, effectiveLang, quotedTable, quotedColumn,
				)
			} else {
				columnName = fmt.Sprintf("%s.%s->>'%s'", quotedTable, quotedColumn, effectiveLang)
			}
		} else {
			columnName = fmt.Sprintf("%s.%s", quotedTable, quotedColumn)
		}
	} else {
		return buildSemanticNewestOrderByClause(tableName, readableColumns, sortOrder), nil
	}

	orderByParts := []string{fmt.Sprintf("%s %s", columnName, sortOrder)}
	if sortColumn != "id" {
		if _, hasIDColumn := readableColumns["id"]; hasIDColumn {
			orderByParts = append(
				orderByParts,
				fmt.Sprintf("%s.%s %s", pq.QuoteIdentifier(tableName), pq.QuoteIdentifier("id"), sortOrder),
			)
		}
	}

	orderByClause := fmt.Sprintf(" ORDER BY %s", strings.Join(orderByParts, ", "))
	return orderByClause, nil
}

func buildSemanticNewestOrderByClause(
	tableName string,
	columnsByName map[string]dtt_models.ColumnInfo,
	sortOrder string,
) string {
	effectiveSort := resolveSemanticNewestSort(columnsByName, sortOrder)
	if effectiveSort == nil {
		return ""
	}
	newestColumn := effectiveSort.Column
	sortOrder = effectiveSort.Direction

	quotedTable := pq.QuoteIdentifier(tableName)
	orderByParts := []string{
		fmt.Sprintf(
			"%s.%s %s NULLS LAST",
			quotedTable,
			pq.QuoteIdentifier(newestColumn),
			sortOrder,
		),
	}
	if newestColumn != "id" {
		if _, hasIDColumn := columnsByName["id"]; hasIDColumn {
			orderByParts = append(
				orderByParts,
				fmt.Sprintf("%s.%s %s", quotedTable, pq.QuoteIdentifier("id"), sortOrder),
			)
		}
	}

	return fmt.Sprintf(" ORDER BY %s", strings.Join(orderByParts, ", "))
}

func buildImageFirstOrderByClause(
	tableName string,
	columnsByName map[string]dtt_models.ColumnInfo,
) string {
	type imageColumn struct {
		name     string
		coNumber int
	}

	imageColumns := make([]imageColumn, 0)
	for columnName, columnInfo := range columnsByName {
		if !strings.Contains(strings.ToLower(strings.TrimSpace(columnInfo.CardElement)), "image") &&
			!strings.EqualFold(strings.TrimSpace(columnInfo.DataType), "image") {
			continue
		}
		imageColumns = append(imageColumns, imageColumn{name: columnName, coNumber: columnInfo.CoNumber})
	}
	sort.SliceStable(imageColumns, func(left, right int) bool {
		if imageColumns[left].coNumber == imageColumns[right].coNumber {
			return imageColumns[left].name < imageColumns[right].name
		}
		return imageColumns[left].coNumber < imageColumns[right].coNumber
	})

	quotedTable := pq.QuoteIdentifier(tableName)
	orderByParts := make([]string, 0, 2)
	if len(imageColumns) > 0 {
		presenceChecks := make([]string, 0, len(imageColumns))
		for _, column := range imageColumns {
			presenceChecks = append(
				presenceChecks,
				fmt.Sprintf(
					"NULLIF(BTRIM(%s.%s::text), '') IS NOT NULL",
					quotedTable,
					pq.QuoteIdentifier(column.name),
				),
			)
		}
		orderByParts = append(
			orderByParts,
			fmt.Sprintf("CASE WHEN %s THEN 0 ELSE 1 END ASC", strings.Join(presenceChecks, " OR ")),
		)
	}
	if _, hasIDColumn := columnsByName["id"]; hasIDColumn {
		orderByParts = append(orderByParts, fmt.Sprintf("%s.%s DESC", quotedTable, pq.QuoteIdentifier("id")))
	}
	if len(orderByParts) == 0 {
		return ""
	}

	return fmt.Sprintf(" ORDER BY %s", strings.Join(orderByParts, ", "))
}

// buildConditionForTokens rakentaa ehdon annetuista hakutokeneista (ILIKE, NOT ILIKE, jne.)
func buildConditionForTokens(
	columnName string,
	tokens []Token,
	argIndex int,
	columnType string,
) (string, []interface{}, int) {

	var exprParts []string
	var args []interface{}
	currentOp := "AND"

	for _, t := range tokens {
		switch t.Type {
		case TokenAnd:
			currentOp = "AND"
		case TokenOr:
			currentOp = "OR"
		case TokenAll:
			exprParts = append(exprParts, currentOp, "TRUE")
		case TokenExclude:
			if t.Value == "" {
				expr := fmt.Sprintf("(%s IS NOT NULL AND %s <> '')", columnName, columnName)
				exprParts = append(exprParts, currentOp, expr)
			} else {
				lowerVal := strings.ToLower(t.Value)
				if columnType == "boolean" && (lowerVal == "true" || lowerVal == "false") {
					boolVal := lowerVal == "true"
					expr := fmt.Sprintf("%s <> $%d", columnName, argIndex)
					exprParts = append(exprParts, currentOp, expr)
					args = append(args, boolVal)
					argIndex++
				} else if strings.Contains(columnType, "int") && !strings.ContainsAny(t.Value, "*%") {
					if intVal, err := strconv.Atoi(t.Value); err == nil {
						expr := fmt.Sprintf("%s <> $%d", columnName, argIndex)
						exprParts = append(exprParts, currentOp, expr)
						args = append(args, intVal)
						argIndex++
					} else {
						v := strings.ReplaceAll(t.Value, "*", "%")
						expr := fmt.Sprintf("%s::text NOT ILIKE $%d", columnName, argIndex)
						exprParts = append(exprParts, currentOp, expr)
						args = append(args, "%"+v+"%")
						argIndex++
					}
				} else {
					v := strings.ReplaceAll(t.Value, "*", "%")
					expr := fmt.Sprintf("%s::text NOT ILIKE $%d", columnName, argIndex)
					exprParts = append(exprParts, currentOp, expr)
					args = append(args, "%"+v+"%")
					argIndex++
				}
			}
		case TokenInclude:
			if t.Value == "" {
				expr := fmt.Sprintf("(%s IS NULL OR %s = '')", columnName, columnName)
				exprParts = append(exprParts, currentOp, expr)
			} else {
				lowerVal := strings.ToLower(t.Value)
				if columnType == "boolean" && (lowerVal == "true" || lowerVal == "false") {
					boolVal := lowerVal == "true"
					expr := fmt.Sprintf("%s = $%d", columnName, argIndex)
					exprParts = append(exprParts, currentOp, expr)
					args = append(args, boolVal)
					argIndex++
				} else if strings.Contains(columnType, "int") && !strings.ContainsAny(t.Value, "*%") {
					if intVal, err := strconv.Atoi(t.Value); err == nil {
						expr := fmt.Sprintf("%s = $%d", columnName, argIndex)
						exprParts = append(exprParts, currentOp, expr)
						args = append(args, intVal)
						argIndex++
					} else {
						v := strings.ReplaceAll(t.Value, "*", "%")
						expr := fmt.Sprintf("%s::text ILIKE $%d", columnName, argIndex)
						exprParts = append(exprParts, currentOp, expr)
						args = append(args, "%"+v+"%")
						argIndex++
					}
				} else {
					v := strings.ReplaceAll(t.Value, "*", "%")
					expr := fmt.Sprintf("%s::text ILIKE $%d", columnName, argIndex)
					exprParts = append(exprParts, currentOp, expr)
					args = append(args, "%"+v+"%")
					argIndex++
				}
			}
		}
	}

	if len(exprParts) == 0 {
		return "", nil, argIndex
	}
	if exprParts[0] == "AND" || exprParts[0] == "OR" {
		exprParts = exprParts[1:]
	}
	finalExpr := "(" + strings.Join(exprParts, " ") + ")"
	return finalExpr, args, argIndex
}

// BuildSelectQuery constructs the full SQL query including SELECT, JOIN, WHERE, ORDER BY, LIMIT, and OFFSET.
// It also executes a count query to get the total number of rows matching the filters.
func BuildSelectQuery(ctx QueryBuilderContext) (string, []interface{}, int, []RowGroupFacet, RowGroupSelection, error) {
	joinMetadata, err := loadJoinMetadata(ctx.DB, ctx.TableName)
	if err != nil {
		return "", nil, 0, nil, RowGroupSelection{}, fmt.Errorf("error loading dataset identity: %w", err)
	}
	tableUID, err := strconv.ParseInt(joinMetadata.tableUID, 10, 64)
	if err != nil || tableUID <= 0 {
		return "", nil, 0, nil, RowGroupSelection{}, fmt.Errorf("invalid registered dataset identity %q", joinMetadata.tableUID)
	}

	// 1. Build SELECT and JOIN parts
	selectColumns, joinClauses, columnExpressions, joinArgs, err := buildJoinsWith1MRelations(
		ctx.DB,
		ctx.TableName,
		ctx.ColumnsMap,
		ctx.VisibleColUIDs,
		newForeignLabelAuthorization(ctx.DB, ctx.UserRole, ctx.UserID), 0,
	)
	if err != nil {
		return "", nil, 0, nil, RowGroupSelection{}, fmt.Errorf("error building joins: %w", err)
	}
	columnsByName := buildColumnsByName(ctx.ColumnsMap)

	// 2. Build WHERE clause
	where_clause, query_args, err := buildWhereClause(
		ctx.QueryParams,
		ctx.TableName,
		columnsByName,
		columnExpressions,
		ctx.ColumnDataTypes,
		ctx.AllowedColumns,
		len(joinArgs),
	)
	if err != nil {
		return "", nil, 0, nil, RowGroupSelection{}, fmt.Errorf("error building where clause: %w", err)
	}
	query_args = append(joinArgs, query_args...)
	var textSearch dtt_search_vectors.TextSearch
	where_clause, query_args, textSearch, err = appendDatasetTextSearchToWhereClause(
		ctx.DB,
		ctx.QueryParams,
		ctx.TableName,
		searchReader{userRole: ctx.UserRole, userID: ctx.UserID},
		where_clause,
		query_args,
	)
	if err != nil {
		return "", nil, 0, nil, RowGroupSelection{}, fmt.Errorf("error building text search: %w", err)
	}
	// Resolve against readable rows before the column/text-filtered universe.
	var selection RowGroupSelection
	if ctx.RowGroupFilters != nil {
		selection = *ctx.RowGroupFilters
	} else {
		selection, err = parseRowGroupFilters(ctx.QueryParams)
		if err != nil {
			return "", nil, 0, nil, RowGroupSelection{}, err
		}
	}
	selection, err = resolveRowGroupSelection(ctx.DB, ctx.TableName, tableUID, selection, ctx.UserRole, ctx.UserID, ctx.ReadPolicy)
	if err != nil {
		return "", nil, 0, nil, RowGroupSelection{}, err
	}
	where_clause, query_args = appendReadPolicyToWhereClause(
		ctx.TableName, ctx.UserRole, ctx.UserID, ctx.ReadPolicy, where_clause, query_args,
	)
	// Keep authorization-only vocabulary apart from the text/column narrowing.
	facetWhereClause := where_clause
	facetArgs := append([]interface{}{}, query_args...)
	readableWhere, readableArgs := appendReadPolicyToWhereClause(ctx.TableName, ctx.UserRole, ctx.UserID, ctx.ReadPolicy, "", append([]interface{}{}, facetArgs...))
	readableScope := rowGroupReadScope{where: readableWhere, args: readableArgs[len(facetArgs):]}
	where_clause, query_args, err = appendRowGroupFilterToWhereClause(
		selection, ctx.TableName, tableUID, columnsByName, where_clause, query_args,
	)
	if err != nil {
		return "", nil, 0, nil, RowGroupSelection{}, err
	}

	// 3. Build ORDER BY clause
	order_by_clause, err := buildOrderByClause(
		ctx.QueryParams,
		ctx.TableName,
		columnsByName,
		columnExpressions,
		ctx.AllowedColumns,
	)
	if err != nil {
		return "", nil, 0, nil, RowGroupSelection{}, fmt.Errorf("error building order by clause: %w", err)
	}

	// The shared search rule lifts a matching ID ahead of any active sort.
	// All other matches keep that sort, or relevance when no sort was sent.
	order_by_clause = textSearch.OrderByWithSort(order_by_clause)

	// 5. Count total rows (skip if client provides a cached count)
	var rowCount int
	if ctx.ClientRowCount >= 0 {
		rowCount = ctx.ClientRowCount
	} else {
		countExpression := "COUNT(*)"
		if _, hasIDColumn := columnsByName["id"]; hasIDColumn {
			countExpression = fmt.Sprintf(`COUNT(DISTINCT %s."id")`, pq.QuoteIdentifier(ctx.TableName))
		}
		countQuery := fmt.Sprintf("SELECT %s FROM %s %s%s", countExpression, pq.QuoteIdentifier(ctx.TableName), joinClauses, where_clause)
		if err := ctx.DB.QueryRow(countQuery, query_args...).Scan(&rowCount); err != nil {
			return "", nil, 0, nil, RowGroupSelection{}, fmt.Errorf("error counting rows: %w", err)
		}
	}

	rowGroupFacets := make([]RowGroupFacet, 0)
	_, hasIDColumn := columnsByName["id"]
	if ctx.Offset == 0 && hasIDColumn {
		rowGroupFacets, err = fetchRowGroupFacets(
			ctx.DB,
			ctx.TableName,
			tableUID,
			joinClauses,
			facetWhereClause,
			facetArgs,
			selection,
			readableScope,
		)
		if err != nil {
			return "", nil, 0, nil, RowGroupSelection{}, err
		}
	}

	// 6. Construct final query
	query := fmt.Sprintf(
		"SELECT %s FROM %s %s%s%s LIMIT %d OFFSET %d",
		selectColumns,
		pq.QuoteIdentifier(ctx.TableName),
		joinClauses,
		where_clause,
		order_by_clause,
		ctx.ResultsPerLoad,
		ctx.Offset,
	)

	return query, query_args, rowCount, rowGroupFacets, selection, nil
}
