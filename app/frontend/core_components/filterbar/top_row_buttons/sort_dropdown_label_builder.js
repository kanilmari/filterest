// sort_dropdown_label_builder.js
// Builds descriptive Järjestä labels from a column name, data type, direction and UI language.
// Bridges localized field names with the shared numeric and temporal type detectors.
// Exists so the sort dropdown can describe directions without depending on legacy column_asc/_desc keys.

import { resolveNumberInputStep } from "../../general_tables/gt_1_row_crud/number_input_step_resolver.js";
import { getTranslationForKey } from "../../lang/translation_handler.js";
import { getLanguageWithBrowserFallback } from "../../state_stores/lang_preference_reader.js";
import { getTemporalValueKind } from "../../table_views/temporal_value_formatter.js";
import { readSortCopyFallback } from "./sort_dropdown_copy.js";

const COLUMN_TOKEN = "{column}";
const TEXT_SORT_TYPES = new Set([
    "text",
    "character varying",
    "character",
    "varchar",
    "char",
    "citext",
    "name",
    "uuid",
]);
const NON_LATIN_SORT_LANGUAGES = /^(?:ja|ch|zh|yue)(?:-|$)/i;

/**
 * Read a PostgreSQL type from either a metadata object or a bare type string.
 * Missing metadata stays unknown so a column without a type does not pretend
 * to be text.
 *
 * @param {string|{data_type?: string}|null|undefined} columnMeta
 * @returns {string}
 */
export function readSortColumnDataType(columnMeta) {
    if (typeof columnMeta === "string") return columnMeta.trim().toLowerCase();
    if (columnMeta && typeof columnMeta === "object" && columnMeta.data_type) {
        return String(columnMeta.data_type).trim().toLowerCase();
    }
    return "";
}

/**
 * Classify a sortable column for the short direction example.
 * Numeric detection uses the shared number-step resolver, not the filter-kind
 * helper, because a foreign key can still sort as a number.
 *
 * @param {string|{data_type?: string}|null|undefined} columnMeta
 * @returns {'numeric'|'time'|'text'|'unknown'}
 */
export function resolveSortColumnKind(columnMeta) {
    const dataType = readSortColumnDataType(columnMeta);
    if (!dataType) return "unknown";
    if (resolveNumberInputStep(dataType) !== null) return "numeric";
    if (getTemporalValueKind(dataType) !== null) return "time";
    if (TEXT_SORT_TYPES.has(dataType) || dataType.startsWith("character")) return "text";
    return "unknown";
}

function translateSortCopy(key, fallback, language) {
    return getTranslationForKey(key, { fallback, language, countUsage: false }) || fallback;
}

function usesLatinDirectionExamples(language) {
    return !NON_LATIN_SORT_LANGUAGES.test(String(language || "").trim());
}

/**
 * Short direction example for one non-time column sort.
 *
 * @param {'numeric'|'text'|'unknown'} kind
 * @param {string} direction
 * @param {{language?: string}} [options]
 * @returns {string}
 */
export function buildSortDirectionExample(kind, direction, {
    language = getLanguageWithBrowserFallback(),
} = {}) {
    const descending = String(direction || "").toUpperCase() === "DESC";
    if (kind === "numeric") return descending ? "9 → 0" : "0 → 9";
    if (kind === "text" && usesLatinDirectionExamples(language)) {
        return descending
            ? translateSortCopy("sort_text_descending", "z → a", language)
            : translateSortCopy("sort_text_ascending", "a → z", language);
    }
    return descending
        ? translateSortCopy("sort_descending", "Descending", language)
        : translateSortCopy("sort_ascending", "Ascending", language);
}

/**
 * Localized column name, falling back to an explicit override or the raw key.
 *
 * @param {string} column
 * @param {{columnLabels?: Object<string, string>, language?: string}} [options]
 * @returns {string}
 */
export function resolveSortColumnDisplayName(column, {
    columnLabels = {},
    language = getLanguageWithBrowserFallback(),
} = {}) {
    if (columnLabels[column]) return columnLabels[column];
    return translateSortCopy(column, column, language);
}

// Bypass the shared catalogue on misses. Only the canonical English seed
// counts as a copied translation, matching the time-key migration.
function readSortTemplate(key, language = getLanguageWithBrowserFallback()) {
    const missing = `\u0000missing ${key}`;
    const stored = getTranslationForKey(key, { language, fallback: missing, countUsage: false });
    const canonicalEnglish = readSortCopyFallback(key, "en");
    const isEnglish = /^en(?:-|$)/i.test(String(language || ""));
    if (stored !== missing && (isEnglish || stored !== canonicalEnglish)) return stored;
    return readSortCopyFallback(key, language) || canonicalEnglish;
}

/**
 * Full visible label for one column sort option.
 *
 * @param {string} column
 * @param {string} direction
 * @param {string|{data_type?: string}|null|undefined} columnMeta
 * @param {{columnLabels?: Object<string, string>, language?: string}} [options]
 * @returns {{label: string, name: string, directionExample: string, directionJoined: boolean}}
 */
export function buildColumnSortLabel(column, direction, columnMeta, options = {}) {
    const name = resolveSortColumnDisplayName(column, options);
    const kind = resolveSortColumnKind(columnMeta);
    if (kind === "time") {
        const key = String(direction).toUpperCase() === "DESC" ? "sort_column_newest_first" : "sort_column_oldest_first";
        const template = readSortTemplate(key, options.language);
        if (template.includes(COLUMN_TOKEN)) {
            const directionJoined = template.startsWith(COLUMN_TOKEN);
            const label = template.replaceAll(COLUMN_TOKEN, () => name);
            // A site may put the direction first. Render that translation as a single string.
            return { name, label, directionJoined, directionExample: directionJoined ? label.slice(name.length) : "" };
        }
        return { name, directionExample: template, label: `${name} ${template}`, directionJoined: false };
    }
    const directionExample = buildSortDirectionExample(kind, direction, options);
    return { name, directionExample, label: `${name} ${directionExample}`.trim(), directionJoined: false };
}
