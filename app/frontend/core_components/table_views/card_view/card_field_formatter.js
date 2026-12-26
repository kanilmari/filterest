// card_field_formatter.js
// Formats individual card fields and manages the in-place editing lifecycle.
// Bridges raw column role metadata and field values with rendered, editable card DOM elements.
// Exists to centralise role parsing, column-name formatting, and edit send/disable logic for card fields.

const IS_DEV_MODE = document.querySelector('meta[name="app-env"]')?.content === 'dev';

import { appendHttpLinkList } from '../../../reusable_components/http_link_list/http_link_list_renderer.js';
import { endpoint_router } from '../../endpoints/endpoint_router.js';
import { isServiceUnavailableError } from '../../pipeline/api_pipeline_helpers.js';
import { renderAllowedHtml, containsAllowedHtml, containsHeadingMarkup } from '../../../reusable_components/dom_container_builder.js';
import { getLanguageWithBrowserFallback } from '../../state_stores/lang_preference_reader.js';
import { readCachedUserPermissions, canEditServiceCatalogColumn } from '../../service_catalog/service_catalog_moderation.js';
import { formatTimestampDisplayParts } from '../timestamp_display_formatter.js';
import { cardLinksClickable, linkifyHttpTextNodes } from '../../../reusable_components/http_text_linkifier.js';
import {
    formatTemporalValueForInput,
    getTemporalValueKind,
    serializeTemporalInputValue,
} from '../temporal_value_formatter.js';
import {
    resolveMultilingualValue,
    reconstructMultilingualValue,
    resolveInputType,
    buildColumnInfoMapFromDataTypes,
    getTicketStatusOptions,
    getTicketStatusTone,
    isTicketStatusField,
    normalizeTicketStatusForClient,
    normalizeTicketStatusForDb,
} from './card_field_formatter_helpers.js';
import { applyNumberInputStep } from '../../general_tables/gt_1_row_crud/number_input_step_resolver.js';
import { applyLabelValueLayout } from '../label_value_layout_adapter.js';
import { resolveCardFieldLabelPlacement } from './card_field_label_placement.js';
import { printEmptyValue } from '../../../reusable_components/key_value_container/empty_value_printer.js';
import { attachRowArticleHeadingHints } from './row_article_heading_hint.js';
import { applyRowArticleHeadingRules } from './row_article_heading_renderer.js';
import { resolveHeadingLanguage } from './row_article_heading_match.js';
import { extractLangValue } from '../../../reusable_components/lang_value_reader.js';

// Split comma-separated roles and recognize both +lang-key and +lang_key.
export function parseRoleString(roleStr) {
    if (!roleStr) return { baseRoles: [], hasLangKey: false };

    const rolesRaw = roleStr.split(',').map(r => r.trim());
    let hasLangKey = false;
    const baseRoles = [];

    rolesRaw.forEach(role => {
        if (role.includes('+')) {
            // rooli esim. "header+lang-key" tai "header+lang_key"
            const [mainRole, extra] = role.split('+').map(r => r.trim());
            baseRoles.push(mainRole);
            if (extra === 'lang-key' || extra === 'lang_key') {
                hasLangKey = true;
            }
        } else {
            baseRoles.push(role);
        }
    });

    return { baseRoles, hasLangKey };
}

// Store the original value for editing and show the formatted value or its language key.
export function createKeyValueElement(
    column_label,
    raw_value,
    column,
    hasLangKey,
    cssClass = "big_card_generic_field",
    display_value = raw_value,
    columnMeta = {},
    linkPolicy = {}
) {
    const wrapper = document.createElement("div");
    wrapper.classList.add("key_value_wrapper");
    /* ---------- LABEL ---------- */
    // Nimen paikka luetaan sarakkeesta, ei yhden rivin arvosta.
    const labelPlacement = resolveCardFieldLabelPlacement({
        labelRequested: Boolean(column_label),
        baseRoles: parseRoleString(columnMeta?.card_element || "").baseRoles,
        dataType: columnMeta?.data_type,
    });
    if (labelPlacement !== "hidden") {
        wrapper.dataset.cardLabelPlacement = labelPlacement;
        const labelDiv = document.createElement("div");
        labelDiv.classList.add("kv_label");
        // The translation owner supplies the field name without added punctuation.
        labelDiv.dataset.langKey = column;
        wrapper.appendChild(labelDiv);
    }
    /* ---------- VALUE ---------- */
    const valueDiv = document.createElement("div");
    valueDiv.classList.add(cssClass);
    // Keep the preview policy across in-place edit, cancel and save.
    if (!cssClass.startsWith('big_card_')) {
        valueDiv.dataset.cardLinksClickable = String(cardLinksClickable(columnMeta, linkPolicy));
    }
    valueDiv.setAttribute("data-column", column);
    // Tallennetaan raaka arvo muokkausta varten
    valueDiv.setAttribute("data-raw-value", String(raw_value ?? ''));
    const displayText = String(display_value ?? '');
    const timestampDisplay = formatTimestampDisplayParts(displayText, columnMeta);
    const resolvedDisplayText = timestampDisplay?.displayText ?? displayText;
    if (printEmptyValue(valueDiv, resolvedDisplayText)) {
        // All card field paths use the same accessible empty representation.
    } else if (hasLangKey) {
        valueDiv.dataset.langKey = resolvedDisplayText || String(raw_value ?? '');
    } else {
        if (timestampDisplay?.titleText) {
            valueDiv.title = timestampDisplay.titleText;
        }
        appendCardFieldText(valueDiv, resolvedDisplayText);
    }
    wrapper.appendChild(valueDiv);
    applyLabelValueLayout(wrapper, wrapper.querySelector(".kv_label"), valueDiv);
    return wrapper;
}
// Both configured and inferred headings keep inline formatting through edit, cancel and save.
export function appendCardFieldText(field, text) {
    if (field.dataset.httpLinkList === 'block' && appendHttpLinkList(field, text, 'block')) return;
    const clickable = field.dataset.cardLinksClickable !== 'false';
    const inlineOnly = field.matches('.header_value, .big_card_header_value');
    if (inlineOnly ? containsHeadingMarkup(text) : containsAllowedHtml(text)) {
        field.appendChild(renderAllowedHtml(text, { inlineOnly, clickable }));
    } else {
        field.textContent = text;
        field.style.whiteSpace = 'pre-wrap';
    }
    linkifyHttpTextNodes(field, clickable);
}

function restoreReadOnlyFieldContent(fieldElem, displayValue, fallbackText = '') {
    delete fieldElem.dataset.articleHeadingProcessed;
    const resolvedDisplayValue = (typeof displayValue === 'boolean')
        ? String(displayValue)
        : String(displayValue ?? fallbackText ?? '');
    fieldElem.textContent = '';
    if (printEmptyValue(fieldElem, resolvedDisplayValue)) return;
    appendCardFieldText(fieldElem, resolvedDisplayValue);
}

function normalizeComparableCardValue(value) {
    if (value === null || value === undefined) {
        return '';
    }
    if (typeof value === 'boolean') {
        return String(value);
    }
    return String(value).trim();
}

/**
 * Palauttaa kentät takaisin tavalliseen tilaan
 * ja kerää uudet arvot olioon { columnNimi: 'uusiArvo' }.
 */
export function disableEditing(container) {
    const langSelector = container.querySelector('.multilang-selector');
    if (langSelector) langSelector.remove();
    const tableName = container.dataset.cardEditTable || '';

    const textFields = container.querySelectorAll('[data-column]');
    const updatedValues = {};

    textFields.forEach((fieldElem) => {
        // Jos on <details>, ohitetaan
        const detailsEl = fieldElem.querySelector('details');
        if (detailsEl) {
            return;
        }
        const columnName = fieldElem.getAttribute('data-column') || '';
        const originalText = fieldElem.getAttribute('data-original-text') || '';
        const inputEl = fieldElem.querySelector('input, textarea, select');

        if (!inputEl) {
            return;
        }

        const originalRawValue = fieldElem.getAttribute('data-raw-value');
        const temporalDataType = fieldElem.getAttribute('data-edit-data-type') || '';
        const temporalKind = getTemporalValueKind(temporalDataType);
        const originalEditorValue = fieldElem.getAttribute('data-original-input-value') || '';
        let newValue;
        if (inputEl.type === 'checkbox') {
            newValue = inputEl.checked;
        } else {
            newValue = inputEl.value.trim();
        }

        const inputValue = newValue;
        let temporalSerializationValid = true;
        if (temporalKind) {
            newValue = serializeTemporalInputValue(inputValue, temporalDataType, originalRawValue);
            if (newValue === null) {
                temporalSerializationValid = false;
                newValue = originalRawValue ?? '';
            }
        }

        let displayValue = newValue;

        // If the field was a multilingual JSON, reconstruct the full object
        // with only the edited language updated.
        const multiLangJson = fieldElem.getAttribute('data-multilang-json');
        const editLang = fieldElem.getAttribute('data-multilang-edit-lang');
        if (multiLangJson && editLang && typeof newValue === 'string') {
            const reconstructed = reconstructMultilingualValue(multiLangJson, editLang, newValue);
            if (reconstructed !== null) {
                newValue = reconstructed;
                displayValue = extractLangValue(reconstructed, getLanguageWithBrowserFallback(), true);
            }
            fieldElem.removeAttribute('data-multilang-json');
            fieldElem.removeAttribute('data-multilang-edit-lang');
        }

        const originalComparableValue = multiLangJson
            ? (originalRawValue ?? '')
            : originalText;
        const valueChanged = temporalKind
            ? temporalSerializationValid
                && normalizeComparableCardValue(inputValue) !== normalizeComparableCardValue(originalEditorValue)
            : normalizeComparableCardValue(newValue) !== normalizeComparableCardValue(originalComparableValue);

        if (valueChanged) {
            if (
                Object.prototype.hasOwnProperty.call(updatedValues, columnName)
                && typeof updatedValues[columnName] === 'string'
                && typeof newValue === 'string'
            ) {
                updatedValues[columnName] = `${updatedValues[columnName]}, ${newValue}`;
            } else {
                updatedValues[columnName] = newValue;
            }
        }

        // Palautetaan tekstinä
        const savedRawValue = temporalKind && !valueChanged
            ? (originalRawValue ?? newValue)
            : newValue;
        const temporalDisplay = temporalKind
            ? formatTimestampDisplayParts(savedRawValue, temporalDataType)
            : null;
        const resolvedDisplayValue = isTicketStatusField(tableName, columnName)
            ? normalizeTicketStatusForClient(newValue)
            : (temporalDisplay?.displayText ?? displayValue);

        restoreReadOnlyFieldContent(fieldElem, resolvedDisplayValue, originalText);
        if (temporalKind) {
            if (temporalDisplay?.titleText) {
                fieldElem.title = temporalDisplay.titleText;
            } else if (fieldElem.dataset.titleLangKey !== 'unknown') {
                fieldElem.removeAttribute('title');
            }
        }
        if (isTicketStatusField(tableName, columnName)) {
            fieldElem.dataset.statusTone = getTicketStatusTone(resolvedDisplayValue);
            fieldElem.title = resolvedDisplayValue;
        }
        fieldElem.setAttribute('data-raw-value', String(savedRawValue ?? ''));
        // Recompute after reconstruction: a new translation may replace the displayed fallback.
        if (Object.hasOwn(fieldElem.dataset, 'articleHeadingLanguage')) fieldElem.dataset.articleHeadingLanguage = resolveHeadingLanguage(
            savedRawValue, multiLangJson ? true : undefined, getLanguageWithBrowserFallback());
        if (multiLangJson && Object.hasOwn(fieldElem.dataset, 'readingLanguage')) fieldElem.dataset.readingLanguage = resolveHeadingLanguage(
            savedRawValue, true, getLanguageWithBrowserFallback());
        fieldElem.removeAttribute('data-original-text');
        fieldElem.removeAttribute('data-original-input-value');
        fieldElem.removeAttribute('data-edit-data-type');
    });

    applyRowArticleHeadingRules(container);
    return updatedValues;
}

/**
 * Collects article-editor changes without changing the visible editing state.
 * Between live form controls and the sequential card-update request workflow.
 * Exists so read mode begins only after every requested field save has succeeded.
 */
export function collectCardUpdates(container) {
    const snapshot = container.cloneNode(true);
    const liveControls = container.querySelectorAll('input, textarea, select');
    const snapshotControls = snapshot.querySelectorAll('input, textarea, select');

    liveControls.forEach((liveControl, index) => {
        const snapshotControl = snapshotControls[index];
        if (!snapshotControl) return;
        snapshotControl.value = liveControl.value;
        if ('checked' in liveControl) snapshotControl.checked = liveControl.checked;
        if ('selectedIndex' in liveControl) snapshotControl.selectedIndex = liveControl.selectedIndex;
    });

    const updates = disableEditing(snapshot);
    delete updates.id;
    return updates;
}

/**
 * Peru editointi ilman tallennusta ja palauta kenttien alkuperäinen lukunäkymä.
 */
export function cancelEditing(container) {
    const langSelector = container.querySelector('.multilang-selector');
    if (langSelector) langSelector.remove();

    const textFields = container.querySelectorAll('[data-column]');

    textFields.forEach((fieldElem) => {
        const detailsEl = fieldElem.querySelector('details');
        if (detailsEl) {
            return;
        }

        const inputEl = fieldElem.querySelector('input, textarea, select');
        if (!inputEl) {
            return;
        }

        const originalText = fieldElem.getAttribute('data-original-text') || '';
        restoreReadOnlyFieldContent(fieldElem, originalText);
        fieldElem.removeAttribute('data-original-text');
        fieldElem.removeAttribute('data-multilang-json');
        fieldElem.removeAttribute('data-multilang-edit-lang');
    });
    applyRowArticleHeadingRules(container);
}

/** 
 * Pieni apufunktio sarakenimen siistimiseen 
 */
export function format_column_name(column) {
    const replaced = column.replace(/_/g, ' ');
    return replaced.charAt(0).toUpperCase() + replaced.slice(1);
}

/**
 * Lähettää kerralla kortin päivittyneet sarake-arvot palvelimelle.
 * Käyttää yksitellen 'id + column + value' -formaattia.
 */
export async function sendCardUpdates(table_name, rowId, updatedData) {
    if (IS_DEV_MODE) console.log(`[${table_name}] Lähetetään kortin uudet arvot, rowId=${rowId}`, updatedData);

    const entries = Object.entries(updatedData).filter(([column]) => column !== 'id');
    const successfulFields = [];
    const failedFields = [];

    for (let index = 0; index < entries.length; index += 1) {
        const [column, value] = entries[index];
        const transportValue = normalizeCardUpdateTransportValue(value);
        if (!transportValue.valid) {
            failedFields.push({
                column,
                error: new TypeError('Article field value must be a scalar.'),
                attempted: false,
            });
            continue;
        }
        const normalizedValue = isTicketStatusField(table_name, column)
            ? normalizeTicketStatusForDb(transportValue.value)
            : transportValue.value;
        const payload = {
            id: rowId,
            column: column,
            value: normalizedValue
        };

        try {
            await endpoint_router('updateRow', {
                method: 'POST',
                url_params: `?dataset=${table_name}`,
                body_data: payload,
            });
            successfulFields.push(column);
        } catch (err) {
            failedFields.push({ column, error: err, attempted: true });
            if (isServiceUnavailableError(err)) {
                entries.slice(index + 1).forEach(([pendingColumn]) => {
                    failedFields.push({ column: pendingColumn, error: err, attempted: false });
                });
                break;
            }
        }
    }

    const result = { successfulFields, failedFields };
    if (failedFields.length === 0) {
        return result;
    }

    const error = new Error('One or more article fields could not be saved.');
    error.name = 'CardUpdateError';
    error.isCardUpdateFailure = true;
    error.successfulFields = successfulFields;
    error.failedFields = failedFields;
    error.isServiceUnavailable = failedFields.some(({ error: fieldError }) => (
        isServiceUnavailableError(fieldError)
    ));
    if (error.isServiceUnavailable) {
        error.status = 503;
        error.isRetryable = true;
    }
    throw error;
}

// normalizeCardUpdateTransportValue unwraps selection-shaped UI values without
// serializing arbitrary objects into scalar database columns. Unsupported values
// stay in the editor draft and are reported before any update request is sent.
export function normalizeCardUpdateTransportValue(value) {
    if (value === null || ['string', 'number', 'boolean'].includes(typeof value)) {
        return { valid: true, value };
    }
    if (!value || typeof value !== 'object' || Array.isArray(value)) {
        return { valid: false, value: null };
    }
    for (const key of ['value', 'id', 'slug', 'key']) {
        const candidate = value[key];
        if (candidate === null || ['string', 'number', 'boolean'].includes(typeof candidate)) {
            return { valid: true, value: candidate };
        }
    }
    return { valid: false, value: null };
}

/**
 * Korvaa tekstisisällöt <input>- tai <textarea>-kentillä,
 * mutta vain, jos rakenteessa editable_in_ui on true kyseiselle sarakkeelle ja taululle.
 * @param {HTMLElement} container
 * @param {string} table_name
 * @param {Object<string, {data_type?: string, editable_in_ui?: any, is_multilingual?: any}>} dataTypes
 *        The per-column description the dataset response carried; editing
 *        depends on it entirely.
 */
export function enableEditing(container, table_name, dataTypes) {
    if (IS_DEV_MODE) console.log('enabling editing... table= ' + table_name);
    container.dataset.cardEditTable = table_name;
    const userPermissions = readCachedUserPermissions();

    // The schema comes from the response this row was rendered with, so a column
    // added moments ago is editable at once and there is no second, separately
    // cached description of the same dataset to fall behind.
    const columnInfoMap = buildColumnInfoMapFromDataTypes(dataTypes);

    // Käydään läpi kaikki elementit, joissa data-column-attribuutti
    const textFields = container.querySelectorAll('[data-column]');
    textFields.forEach((fieldElem) => {
        const columnName = fieldElem.getAttribute('data-column');
        if (columnName === 'id') {
            if (IS_DEV_MODE) console.log(`[${table_name}] primary key id stays read-only in article editing.`);
            return;
        }
        if (!columnInfoMap[columnName]) {
            if (IS_DEV_MODE) console.log(`[${table_name}] sarakkeelle ${columnName} ei löydy columnInfoMap:ia => ei muokata.`);
            return;
        }

        const isEditable = columnInfoMap[columnName].editable_in_ui;
        const dataType = columnInfoMap[columnName].data_type;

        // Some article-view renderers intentionally expose a readable field without
        // offering a lossless editor for its stored structure. In particular,
        // multilingual keywords are split into individual tags for display, while
        // the database value is one language-keyed object. Editing a tag as an
        // ordinary text field would overwrite that object and lose translations.
        if (fieldElem.dataset.articleEditReadonly === 'true') {
            if (IS_DEV_MODE) console.log(`[${table_name}] sarake: ${columnName}, article editor keeps the structured value read-only.`);
            return;
        }

        // Jos sisällä on <details>, ohitetaan
        if (fieldElem.querySelector('details')) {
            if (IS_DEV_MODE) console.log(`[${table_name}] sarake: ${columnName}, sis. <details>, jätetään ennalleen.`);
            return;
        }

        // Jos editable_in_ui ei ole true, jätetään kenttä lukutilaan
        if (!isEditable) {
            if (IS_DEV_MODE) console.log(`[${table_name}] sarake: ${columnName}, editable_in_ui=false => ei muokata.`);
            return;
        }

        if (!canEditServiceCatalogColumn(table_name, columnName, userPermissions)) {
            if (IS_DEV_MODE) console.log(`[${table_name}] sarake: ${columnName}, service moderation column stays read-only for this actor.`);
            return;
        }

        // data-raw-value — may be a multilingual JSON string like {"en":"...","fi":"..."}
        const rawValueAttr = fieldElem.getAttribute('data-raw-value');
        let originalText = (rawValueAttr !== null)
            ? rawValueAttr
            : fieldElem.textContent.trim();

        // Detect multilingual column: prefer metadata flag, fall back to heuristic
        const isMultilingualMeta = columnInfoMap[columnName]?.is_multilingual;
        const multiLangResult = resolveMultilingualValue(
            originalText, isMultilingualMeta, getLanguageWithBrowserFallback()
        );
        if (multiLangResult) {
            originalText = multiLangResult.displayText;
            // Store the full JSON so disableEditing can reconstruct it
            fieldElem.setAttribute('data-multilang-json', JSON.stringify(multiLangResult.multiLangObj));
            fieldElem.setAttribute('data-multilang-edit-lang', multiLangResult.editLang);
        }

        const temporalKind = getTemporalValueKind(dataType);
        const originalDisplayText = fieldElem.textContent.trim();
        const normalizedOriginalText = isTicketStatusField(table_name, columnName)
            ? normalizeTicketStatusForClient(originalText)
            : (temporalKind && fieldElem.dataset.titleLangKey !== 'unknown' ? originalDisplayText : originalText);

        fieldElem.setAttribute('data-original-text', normalizedOriginalText);
        if (temporalKind) {
            fieldElem.setAttribute('data-edit-data-type', dataType);
        }
        fieldElem.textContent = ''; // tyhjennetään

        if (isTicketStatusField(table_name, columnName)) {
            const statusSelect = document.createElement('select');
            statusSelect.classList.add('ticket_status_select');
            const statusOptions = getTicketStatusOptions(originalText);
            const currentValue = normalizeTicketStatusForClient(originalText);

            statusOptions.forEach(({ value, label }) => {
                const option = document.createElement('option');
                option.value = value;
                option.textContent = label;
                statusSelect.appendChild(option);
            });

            statusSelect.value = currentValue || statusOptions[0]?.value || '';
            fieldElem.appendChild(statusSelect);
            return;
        }

        // Päätellään syötekomponentti dataType:n perusteella
        const { type: inputType } = resolveInputType(dataType, originalText.length);
        if (IS_DEV_MODE) console.log(`[${table_name}] sarake: ${columnName}, data_type=${dataType} => <input type="${inputType}">.`);

        if (inputType === 'checkbox') {
            const checkbox = document.createElement('input');
            checkbox.type = 'checkbox';
            checkbox.checked = (originalText.toLowerCase() === 'true' || originalText === '1');
            fieldElem.appendChild(checkbox);

        } else if (inputType === 'date') {
            const dateInput = document.createElement('input');
            dateInput.type = 'date';
            dateInput.value = formatTemporalValueForInput(originalText, dataType);
            fieldElem.setAttribute('data-original-input-value', dateInput.value);
            fieldElem.appendChild(dateInput);

        } else if (inputType === 'datetime-local') {
            const dtInput = document.createElement('input');
            dtInput.type = 'datetime-local';
            dtInput.value = formatTemporalValueForInput(originalText, dataType);
            fieldElem.setAttribute('data-original-input-value', dtInput.value);
            fieldElem.appendChild(dtInput);

        } else if (inputType === 'number') {
            const numberInput = document.createElement('input');
            numberInput.type = 'number';
            applyNumberInputStep(numberInput, dataType);
            numberInput.value = originalText || '';
            fieldElem.appendChild(numberInput);

        } else if (inputType === 'textarea' || (fieldElem.dataset.httpLinkList && /[\r\n]/u.test(originalText))) {
            const textarea = document.createElement('textarea');
            textarea.value = originalText;
            textarea.style.width = '100%';
            textarea.rows = 4;
            fieldElem.appendChild(textarea);

        } else {
            const input = document.createElement('input');
            input.type = 'text';
            input.value = originalText;
            input.style.width = '100%';
            fieldElem.appendChild(input);
        }
    });

    const multiLangFields = Array.from(container.querySelectorAll('[data-multilang-json]'));
    attachRowArticleHeadingHints(container, dataTypes);
    const availableLanguages = new Set();

    multiLangFields.forEach((fieldElem) => {
        const multiLangJson = fieldElem.getAttribute('data-multilang-json');
        if (!multiLangJson) return;

        try {
            const langObj = JSON.parse(multiLangJson);
            if (langObj && typeof langObj === 'object' && !Array.isArray(langObj)) {
                Object.keys(langObj).forEach((langKey) => availableLanguages.add(langKey));
            }
        } catch (_e) { /* ignore invalid JSON */ }
    });

    if (availableLanguages.size === 0) {
        return;
    }

    const sortedLanguages = Array.from(availableLanguages).sort();
    const browserLang = getLanguageWithBrowserFallback();
    const activeLanguage = availableLanguages.has(browserLang)
        ? browserLang
        : sortedLanguages[0];

    const selectorDiv = document.createElement('div');
    selectorDiv.className = 'multilang-selector';

    const selectorHeading = document.createElement('div');
    selectorHeading.className = 'multilang-selector__heading';
    selectorHeading.textContent = '🌐';
    selectorDiv.appendChild(selectorHeading);

    sortedLanguages.forEach((langCode) => {
        const label = document.createElement('label');
        label.className = 'multilang-selector__option';

        const checkbox = document.createElement('input');
        checkbox.type = 'checkbox';
        checkbox.value = langCode;
        checkbox.setAttribute('data-multilang-selector', '');
        checkbox.checked = (langCode === activeLanguage);

        label.appendChild(checkbox);
        label.appendChild(document.createTextNode(` ${langCode}`));
        selectorDiv.appendChild(label);
    });

    multiLangFields.forEach((fieldElem) => {
        const inputEl = fieldElem.querySelector('input, textarea');
        const multiLangJson = fieldElem.getAttribute('data-multilang-json');
        if (!inputEl || !multiLangJson) return;

        try {
            const langObj = JSON.parse(multiLangJson);
            if (!langObj || typeof langObj !== 'object' || Array.isArray(langObj)) return;

            inputEl.value = langObj[activeLanguage] || '';
            fieldElem.setAttribute('data-multilang-edit-lang', activeLanguage);
        } catch (_e) { /* ignore invalid JSON */ }
    });

    selectorDiv.addEventListener('change', (e) => {
        const target = e.target;
        if (!target || target.type !== 'checkbox') return;

        if (!target.checked) {
            if (!selectorDiv.querySelector('input[type="checkbox"]:checked')) {
                target.checked = true;
            }
            return;
        }

        const newLang = target.value;

        selectorDiv.querySelectorAll('input[type="checkbox"]').forEach((checkbox) => {
            if (checkbox !== target) {
                checkbox.checked = false;
            }
        });

        if (!selectorDiv.querySelector('input[type="checkbox"]:checked')) {
            target.checked = true;
        }

        container.querySelectorAll('[data-multilang-json]').forEach((fieldElem) => {
            const multiLangJson = fieldElem.getAttribute('data-multilang-json');
            const prevLang = fieldElem.getAttribute('data-multilang-edit-lang');
            const inputEl = fieldElem.querySelector('input, textarea');
            if (!multiLangJson || !inputEl) return;

            try {
                const langObj = JSON.parse(multiLangJson);
                if (!langObj || typeof langObj !== 'object' || Array.isArray(langObj)) return;

                if (prevLang) {
                    langObj[prevLang] = inputEl.value;
                }
                fieldElem.setAttribute('data-multilang-json', JSON.stringify(langObj));
                inputEl.value = langObj[newLang] || '';
                fieldElem.setAttribute('data-multilang-edit-lang', newLang);
            } catch (_e) { /* ignore invalid JSON */ }
        });
    });

    container.prepend(selectorDiv);
}

export function createTicketStatusBadge(status) {
    const normalizedStatus = normalizeTicketStatusForClient(status);
    const badge = document.createElement('span');
    badge.classList.add('ticket_status_badge');
    badge.dataset.statusTone = getTicketStatusTone(normalizedStatus);
    badge.textContent = normalizedStatus;
    badge.title = normalizedStatus;
    return badge;
}
