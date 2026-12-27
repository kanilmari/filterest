// filter_column_symbol.js
// Resolves the compact symbol shown before a filter-bar column name.
// Bridges column metadata, card-detail icon keys and field-type fallbacks.
// Exists so every accordion header can show one consistent, themeable mark.

import { resolveCardDetailIconKey } from "../../table_views/card_view/card_detail_icon_builder.js";
import { resolveFilterElementKind } from "./filter_column_builder_helpers.js";

const FILTER_KIND_SYMBOL_KEYS = Object.freeze({
    foreign_key: "layers",
    date_range: "calendar",
    numeric_range: "hash",
    boolean_select: "check-circle",
    choice: "check-circle",
    text_input: "description",
});

/**
 * Prefer the column's configured card-detail symbol, then a semantic name match,
 * then a field-type fallback that already exists in the shared symbol library.
 *
 * @param {string} column
 * @param {object|string|null} colType
 * @returns {string}
 */
export function resolveFilterColumnSymbolKey(column, colType) {
    const configuredKey = typeof colType === "object" ? colType?.card_detail_icon_key : "";
    const namedKey = resolveCardDetailIconKey(configuredKey, column);
    if (namedKey) {
        return namedKey;
    }

    const kind = resolveFilterElementKind(colType);
    if (kind === "text_input") {
        const dataType = String(
            typeof colType === "object" && colType?.data_type ? colType.data_type : colType || ""
        ).toLowerCase();
        if (dataType === "text" || dataType.includes("text")) {
            return "file-text";
        }
    }
    return FILTER_KIND_SYMBOL_KEYS[kind] || "description";
}
