// product_card_view_printer.js
// Renders dense product-style cards for generic dataset rows.
// Bridges table-view row payloads, resolved product-card fields, and row-article opening behavior.
// Exists to provide a reusable listing-card view without adding backend-specific product code.

import { bindRowActivation } from "../card_view/default_row_affordance.js";
import { openDefaultRowPresentation } from "../row_presentation/row_presentation_dispatcher.js";
import { getLanguageWithBrowserFallback } from "../../state_stores/lang_preference_reader.js";
import { setUnifiedTableState } from "../../state_stores/table_state_store.js";
import { setChosenDatasetView } from "../../state_stores/dataset_view_choice_saver.js";
import { resolveProductCardFields } from "./product_card_view_field_resolver.js";
import {
    bindDatasetLanguageRenderer,
    refreshLocalizedDatasetValues,
} from "../dataset_value_localizer.js";
import { setReadingLanguage } from "../../../reusable_components/reading_hyphenation/reading_hyphenation.js";
import { appendImageWithSvgPresentation } from "../card_view/svg_image_presentation.js";
import {
    buildCardImageRenderOptions,
    CARD_IMAGE_RENDER_SLOTS,
} from "../card_view/card_image_render_options.js";

const EMPTY_STATE_LANG_KEY = "no_rows";
const NO_IMAGE_LANG_KEY = "no_image";
const MAX_TITLE_LENGTH = 120;
const MAX_DETAIL_LENGTH = 96;

/**
 * Creates the product-card dataset view.
 *
 * @param {string} table_name - Dataset/table name.
 * @param {string[]} columns - Visible columns supplied by the dataset renderer.
 * @param {Object<string, *>[]} data - Row payloads to render.
 * @param {Object<string, object>} data_types - Column metadata from system_column_details.
 * @returns {HTMLElement}
 */
export function create_product_card_view(
    table_name,
    columns,
    data,
    data_types = {}
) {
    const preferredLanguage = getLanguageWithBrowserFallback();
    const safeColumns = Array.isArray(columns) ? columns : [];
    const safeData = Array.isArray(data) ? data : [];
    const safeDataTypes = data_types || {};

    const wrapper = document.createElement("div");
    wrapper.classList.add("product-card-view");
    wrapper.dataset.tableName = table_name;
    wrapper.dataset.testid = "product-card-view";
    wrapper.dataset.datasetRowCommitter = "product-card";

    const context = {
        tableName: table_name,
        columns: safeColumns,
        rows: safeData,
        dataTypes: safeDataTypes,
        preferredLanguage,
    };
    // Rows and language share this root's current state. A later language
    // render must never resurrect the first page or rows replaced by search.
    wrapper.commitDatasetRows = (rows, { append, isCurrent }) => {
        if (!isCurrent()) return false;
        const addedRows = append ? unseenProductRows(rows, context.rows) : rows;
        if (append && addedRows.length === 0) return true;
        const content = buildProductCardContent({ ...context, rows: addedRows }, context.preferredLanguage);
        if (!isCurrent()) return false;
        const grid = append && wrapper.querySelector('[data-testid="product-card-view-grid"]');
        if (grid) grid.append(...content.childNodes);
        else wrapper.replaceChildren(content);
        context.rows = append ? [...context.rows, ...addedRows] : rows;
        return true;
    };
    bindDatasetLanguageRenderer(
        wrapper,
        (chosenLanguage) => {
            context.preferredLanguage = chosenLanguage;
            wrapper.replaceChildren(buildProductCardContent(context, chosenLanguage));
        },
        preferredLanguage
    );
    return wrapper;
}

/**
 * Refreshes mounted product cards after the active language changes.
 * Operates between retained raw row data and already rendered product-card roots.
 * Exists so titles and details switch language without refetching or mutating rows.
 *
 * @param {string} chosenLanguage - Active UI language code.
 */
export function refreshProductCardLanguages(
    chosenLanguage = getLanguageWithBrowserFallback()
) {
    return refreshLocalizedDatasetValues(chosenLanguage, document);
}

// The pagination owner already filters its retained prefix. Also protect this
// root when a caller commits overlapping pages directly through the interface.
function unseenProductRows(rows, previousRows) {
    const seen = new Set(previousRows.filter(row => row?.id != null).map(row => String(row.id)));
    return rows.filter(row => {
        if (row?.id == null) return true;
        const key = String(row.id);
        if (seen.has(key)) return false;
        seen.add(key);
        return true;
    });
}

function buildProductCardContent(context, preferredLanguage) {
    if (context.rows.length === 0) {
        return createEmptyState();
    }

    const grid = document.createElement("div");
    grid.classList.add("product-card-view-grid");
    grid.dataset.testid = "product-card-view-grid";

    for (const rowItem of context.rows) {
        grid.appendChild(
            createProductCard({
                rowItem,
                columns: context.columns,
                tableName: context.tableName,
                dataTypes: context.dataTypes,
                preferredLanguage,
            })
        );
    }

    return grid;
}

/**
 * Builds one product-card DOM node from a dataset row.
 *
 * @param {object} options - Row rendering context.
 * @returns {HTMLElement}
 */
function createProductCard({
    rowItem,
    columns,
    tableName,
    dataTypes,
    preferredLanguage,
}) {
    const { title, image, detailEntries } = resolveProductCardFields({
        rowItem,
        columns,
        tableName,
        dataTypes,
        preferredLanguage,
    });

    const card = document.createElement("article");
    card.classList.add("product-card-view-card", "saturate_on_hover");
    card.dataset.testid = "product-card";
    card.dataset.tableName = tableName;
    card.tabIndex = 0;
    card.setAttribute("role", "button");
    card.setAttribute("aria-label", title.text);
    if (rowItem?.id != null) {
        card.dataset.rowId = String(rowItem.id);
        card.dataset.id = String(rowItem.id);
    }

    card.appendChild(createMediaElement(
        image,
        title,
        rowItem,
        tableName,
    ));
    card.appendChild(createBodyElement(title, detailEntries));
    attachRowOpenBehavior(card, rowItem, tableName);

    return card;
}

/**
 * Creates the image/placeholder area for one product card.
 *
 * @param {{src: string, column: string|null}} image
 * @param {{text: string, initial: string}} title
 * @returns {HTMLElement}
 */
function createMediaElement(image, title, rowItem = null, tableName = "") {
    const titleText = title.text;
    const media = document.createElement("div");
    media.classList.add("product-card-view-media");

    if (image.src) {
        const img = document.createElement("img");
        img.classList.add("product-card-view-image");
        img.src = image.src;
        img.alt = titleText;
        img.loading = "lazy";
        img.decoding = "async";
        const presentationHost = document.createElement("div");
        presentationHost.classList.add("product-card-view-image-presentation");
        const result = appendImageWithSvgPresentation(presentationHost, img, {
            imageSrc: image.src,
            rowLabel: titleText,
            renderSlot: CARD_IMAGE_RENDER_SLOTS.CARD_MEDIA,
            ...buildCardImageRenderOptions(
                rowItem,
                image.column || "cached_image",
                tableName,
                titleText,
                CARD_IMAGE_RENDER_SLOTS.CARD_MEDIA,
            ),
        });
        media.appendChild(result.isSvg ? presentationHost : img);
        return media;
    }

    const placeholder = document.createElement("div");
    placeholder.classList.add("product-card-view-image-placeholder");
    const initial = title.initial;
    if (initial) {
        placeholder.textContent = initial;
    } else {
        placeholder.dataset.langKey = NO_IMAGE_LANG_KEY;
        placeholder.textContent = "No image";
    }
    media.appendChild(placeholder);
    return media;
}

/**
 * Creates title and detail content for one product card. Details stay on one
 * line with an ellipsis, so only the title is opened to hyphenation.
 *
 * @param {{text: string, language: string, column: string|null, isFallback: boolean}} title
 * @param {Array<{column: string, label: string, value: string}>} detailEntries
 * @returns {HTMLElement}
 */
function createBodyElement(title, detailEntries) {
    const body = document.createElement("div");
    body.classList.add("product-card-view-body");

    for (const item of title.headers.length ? title.headers : [title]) {
        const heading = document.createElement("h2");
        heading.classList.add("product-card-view-title");
        heading.dataset.testid = "product-card-title";
        heading.textContent = truncateText(item.text, MAX_TITLE_LENGTH);
        heading.title = item.text;
        setReadingLanguage(heading, item.language);
        body.appendChild(heading);
    }

    if (detailEntries.length > 0) {
        const details = document.createElement("dl");
        details.classList.add("product-card-view-details");
        details.dataset.testid = "product-card-details";

        for (const entry of detailEntries) {
            details.appendChild(createDetailElement(entry));
        }

        body.appendChild(details);
    }

    return body;
}

/**
 * Creates one label/value detail row.
 *
 * @param {{column: string, label: string, value: string}} entry
 * @returns {HTMLElement}
 */
function createDetailElement(entry) {
    const row = document.createElement("div");
    row.classList.add("product-card-view-detail");
    row.dataset.column = entry.column;

    const label = document.createElement("dt");
    label.classList.add("product-card-view-detail-label");
    label.dataset.langKey = entry.column;
    label.textContent = entry.label;

    const value = document.createElement("dd");
    value.classList.add("product-card-view-detail-value");
    value.textContent = truncateText(entry.value, MAX_DETAIL_LENGTH);
    value.title = entry.value;

    row.appendChild(label);
    row.appendChild(value);
    return row;
}

/**
 * Adds click and keyboard row-opening behavior matching small-card affordances.
 *
 * @param {HTMLElement} card
 * @param {Object<string, *>} rowItem
 * @param {string} tableName
 */
function attachRowOpenBehavior(card, rowItem, tableName) {
    bindRowActivation(card, tableName, event => {
        if (event.type === 'click' && isInteractiveChildClick(event)) return;
        void openProductRowArticle(rowItem, tableName, card);
    }, { keyboard: true });
}

async function openProductRowArticle(rowItem, tableName, card) {
    return openDefaultRowPresentation(rowItem, tableName, card, { openClassic: openClassicRow });

    async function openClassicRow(row, table, selected, { isCurrent }) {
        const { refreshTableUnified } = await import(
            "../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js"
        );
        if (!isCurrent()) return;
        const rowId = row.id;

        setChosenDatasetView(tableName, "article_view");
        setUnifiedTableState(tableName, {
            articleView: {
                collapsed: true,
                expandedId: rowId,
                returnView: "product_card",
            },
        });

        await refreshTableUnified(tableName, { skipUrlParams: true, isCurrent });
    }
}

function isInteractiveChildClick(event) {
    const target = event.target;
    if (!(target instanceof Element)) {
        return false;
    }

    return Boolean(
        target.closest(
            "a, button, input, textarea, select, [data-product-card-ignore-open]"
        )
    );
}

function createEmptyState() {
    const emptyState = document.createElement("div");
    emptyState.classList.add("product-card-view-empty");
    emptyState.dataset.langKey = EMPTY_STATE_LANG_KEY;
    emptyState.dataset.testid = "product-card-empty";
    emptyState.textContent = "No rows";
    return emptyState;
}

function truncateText(value, maxLength) {
    const text = String(value ?? "");
    if (text.length <= maxLength) {
        return text;
    }

    return `${text.slice(0, Math.max(0, maxLength - 3)).trim()}...`;
}
