// sort_dropdown_builder_helpers.js
// Pure helper functions extracted from sort_dropdown_builder.js for testability.
// Zero DOM access — all functions are pure input→output.
// Matches the reviewed Finnish/English seed without introducing a sorting prefix.

export const IMAGE_FIRST_SORT_COLUMN = "__images_first";
export const IMAGE_FIRST_SORT_DIRECTION = "DESC";
export const NEWEST_SORT_COLUMN = "__newest";
export const NEWEST_SORT_DIRECTION = "DESC";
export const NEWEST_SORT_VALUE = `${NEWEST_SORT_COLUMN}:${NEWEST_SORT_DIRECTION}`;

/**
 * Filter columns to only those that are sortable (not created/updated, and have sco_number).
 * Returns them sorted by sco_number ascending.
 *
 * @param {string[]} columns - All column names
 * @param {Object<string, {sco_number?: number}>} dataTypes - Column metadata keyed by column name
 * @returns {string[]} Sortable column names, ordered by sco_number
 */
export function filterSortableColumns(columns, dataTypes) {
    const extra = columns.filter(
        (col) =>
            col !== "created" &&
            col !== "updated" &&
            dataTypes[col]?.sco_number != null
    );
    extra.sort((a, b) => dataTypes[a].sco_number - dataTypes[b].sco_number);
    return extra;
}

function columnSortOption(column, direction, dataTypes, labelOptions) {
    const parts = typeof labelOptions.buildColumnSortLabel === "function"
        ? labelOptions.buildColumnSortLabel(column, direction, dataTypes?.[column], labelOptions)
        : {
            name: labelOptions.columnLabels?.[column] || column,
            directionExample: direction === "DESC" ? "Descending" : "Ascending",
            label: `${labelOptions.columnLabels?.[column] || column} ${direction === "DESC" ? "Descending" : "Ascending"}`,
        };
    return {
        value: `${column}:${direction}`,
        label: parts.label,
        labelName: parts.name,
        labelDirection: parts.directionExample,
        labelJoined: parts.directionJoined,
        // Keep the historical key available for stored defaults and older tests,
        // but the visible copy is generated from column metadata.
        langKey: undefined,
        legacyLangKey: `${column}_${direction.toLowerCase()}`,
        group: column,
    };
}

/**
 * Build the full sort dropdown options array from sortable columns.
 * Includes the default static options (relevance, newest, oldest, etc.)
 * plus ASC/DESC entries for each extra sortable column.
 *
 * @param {string[]} sortableColumns - Pre-filtered and sorted column names
 * @param {string[]} [availableColumns]
 * @param {Object} [dataTypes]
 * @param {{columnLabels?: Object<string, string>, language?: string, resolveSortColumnKind?: Function, buildColumnSortLabel?: Function}} [labelOptions]
 * @returns {Array<{value: string, label: string, langKey?: string, group: string}>}
 */
export function buildSortOptions(sortableColumns, availableColumns = [], dataTypes = {}, labelOptions = {}) {
    const availableColumnSet = new Set(availableColumns);
    const options = [
        { value: "", label: "Search relevance", langKey: "search_relevance", group: "relevance" },
        {
            value: `${IMAGE_FIRST_SORT_COLUMN}:${IMAGE_FIRST_SORT_DIRECTION}`,
            label: "Rows with images first",
            langKey: "sort_images_first",
            group: "images",
        },
        { value: NEWEST_SORT_VALUE, label: "Newest first", langKey: "sort_newest", group: "created" },
        { value: `${NEWEST_SORT_COLUMN}:ASC`, label: "Oldest first", langKey: "sort_oldest", group: "created" },
    ];

    if (availableColumnSet.has("updated")) {
        const updatedMeta = dataTypes.updated || { data_type: "timestamp with time zone" };
        options.push(
            {
                ...columnSortOption("updated", "DESC", { updated: updatedMeta }, labelOptions),
                group: "updated",
            },
            {
                ...columnSortOption("updated", "ASC", { updated: updatedMeta }, labelOptions),
                group: "updated",
            },
        );
    }

    sortableColumns.forEach((col) => {
        const isTime = labelOptions.resolveSortColumnKind?.(dataTypes[col]) === "time";
        for (const direction of isTime ? ["DESC", "ASC"] : ["ASC", "DESC"]) {
            options.push(columnSortOption(col, direction, dataTypes, labelOptions));
        }
    });

    return options;
}

/**
 * Keep a route/state selection representable by this dataset's dropdown.
 * Unknown legacy values fall back to the semantic newest/oldest contract,
 * which is also what the server applies for unavailable columns.
 */
export function normalizeSortSelection(value, availableValues) {
    const normalizedValue = String(value || "").trim();
    if (!normalizedValue || availableValues.has(normalizedValue)) {
        return normalizedValue;
    }

    const separator = normalizedValue.lastIndexOf(":");
    const direction = separator >= 0
        ? normalizedValue.slice(separator + 1).trim().toUpperCase()
        : "";
    if (direction === "ASC" || direction === "DESC") {
        return `${NEWEST_SORT_COLUMN}:${direction}`;
    }
    return NEWEST_SORT_VALUE;
}
