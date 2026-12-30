// sort_dropdown_builder.js
// Builds the filterbar sorting dropdown and wires it to unified table state.
// Bridges sortable column metadata with URL params, table refreshes, and dropdown UI behavior.
// Exists to keep sort-control construction separate from broader filterbar layout assembly.

import { createVanillaDropdown } from "../../../reusable_components/vanilla_dropdown/vanilla_dropdown_builder.js";
import { getTranslationForKey } from "../../lang/translation_handler.js";
import { bindDatasetLanguageRenderer } from "../../table_views/dataset_value_localizer.js";
import { getLanguageWithBrowserFallback } from "../../state_stores/lang_preference_reader.js";
import {
    getUnifiedTableState,
    setUnifiedTableState,
    refreshTableUnified,
} from "../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js";
import { getParams, setParams, updateURL } from "../../navigation/nav_engine/query_params.js";
import {
    emitDatasetSortSelection,
    getDatasetSortSelection,
    subscribeDatasetSortSelection,
} from "./sort_sync_state.js";
import {
    filterSortableColumns,
    buildSortOptions,
    normalizeSortSelection,
    NEWEST_SORT_VALUE,
} from "./sort_dropdown_builder_helpers.js";
import { buildColumnSortLabel, resolveSortColumnKind } from "./sort_dropdown_label_builder.js";
import {
    hasCachedSearchResults,
    sortCachedSearchResults,
} from "../text_search/dataset_search_executor.js";
import {
    applyDatasetSortDefault,
    createDatasetSortDefaultAction,
    subscribeDatasetSortDefaultDisplay,
} from "./dataset_sort_default_controller.js";

function currentSortLabelOptions(columnLabels) {
    return {
        columnLabels,
        language: getLanguageWithBrowserFallback(),
        resolveSortColumnKind,
    };
}

function paintSortOptionLabel(option, labelElement, optionText) {
    labelElement.dataset.value = option.value;
    if (option.labelName && option.labelDirection) {
        const name = document.createElement("span");
        name.classList.add("sort-option-name");
        name.textContent = option.labelName;
        const direction = document.createElement("span");
        direction.classList.add("sort-option-direction");
        direction.textContent = option.labelDirection;
        if (option.labelJoined) {
            direction.classList.add("sort-option-direction--joined");
            labelElement.replaceChildren(name, direction);
        } else {
            labelElement.replaceChildren(name, document.createTextNode(" "), direction);
        }
        return;
    }
    labelElement.textContent = optionText;
}

export function createSortDropdown(tableName, columns, dataTypes, { allowPersistentDefault = true, allowedSortColumns = null, columnLabels = {} } = {}) {
    const wrapper = document.createElement("div");
    wrapper.classList.add("sort-dropdown-wrapper");

    const label = document.createElement("div");
    label.dataset.langKey = "sort_by";
    label.textContent = "Sort by";
    wrapper.appendChild(label);

    const dropdownContainer = document.createElement("div");
    dropdownContainer.dataset.testid = 'sort-dropdown';
    wrapper.appendChild(dropdownContainer);

    const sortableColumns = filterSortableColumns(columns, dataTypes);
    const rebuildOptions = () => buildSortOptions(
        sortableColumns,
        columns,
        dataTypes,
        { ...currentSortLabelOptions(columnLabels), buildColumnSortLabel },
    )
        .filter((option) => !allowedSortColumns || allowedSortColumns.includes(option.value.split(':')[0]))
        .map((option) => {
            const [column, direction] = option.value.split(':');
            if (!columnLabels[column] || !direction) return option;
            const parts = buildColumnSortLabel(column, direction, dataTypes[column], currentSortLabelOptions(columnLabels));
            return { ...option, label: parts.label, labelName: parts.name, labelDirection: parts.directionExample, labelJoined: parts.directionJoined, langKey: undefined };
        });

    // An API-backed surface advertises the sorts it can actually execute, so its
    // own list still decides there; ordinary datasets keep every option. A surface
    // whose search ranks the way a dataset's does lists "" to offer search relevance.
    let options = rebuildOptions();
    // Relevance stays selectable whether or not a search is running: without a
    // search it is the dataset's ordinary order, and with one it ranks by how
    // well each row matches. A dataset without meaning vectors simply ranks by
    // the text score alone.
    const contextualOptions = () => options;
    const availableValues = new Set(options.map((option) => option.value));
    const representableValues = new Set(availableValues);
    columns.forEach((column) => {
        representableValues.add(`${column}:ASC`);
        representableValues.add(`${column}:DESC`);
    });

    const currentSelection = getDatasetSortSelection(tableName);
    const normalizedSelection = normalizeSortSelection(currentSelection, representableValues);
    if (normalizedSelection !== currentSelection) {
        const st = getUnifiedTableState(tableName);
        const params = getParams(tableName);
        const [column, direction] = normalizedSelection.split(":");
        st.sort = { column, direction };
        params.sort_column = column;
        params.sort_order = direction;
        setUnifiedTableState(tableName, st);
        setParams(tableName, params);
        updateURL(tableName, params, undefined, { replace: true });
        emitDatasetSortSelection(tableName, normalizedSelection);
        queueMicrotask(() => {
            void refreshTableUnified(tableName, { skipUrlParams: true });
        });
    }

    async function applySortSelection(value) {
        if (!value && !String(getParams(tableName).search || "").trim()) value = NEWEST_SORT_VALUE;
        const st = getUnifiedTableState(tableName);
        if (!st.sort) st.sort = { column: null, direction: null };
        const params = getParams(tableName);

        if (!value) {
            if (st.sort.column && st.sort.direction) st.lastNonSearchSort = { ...st.sort };
            st.sort.column = null;
            st.sort.direction = null;
            delete params.sort_column;
            delete params.sort_order;
        } else {
            const [col, dir] = value.split(":");
            st.sort.column = col;
            st.sort.direction = dir;
            params.sort_column = col;
            params.sort_order = dir;
            st.lastNonSearchSort = { ...st.sort };
        }

        st.sortSelectionExplicit = true;
        setUnifiedTableState(tableName, st);
        setParams(tableName, params);
        updateURL(tableName, params, undefined, { replace: true });
        emitDatasetSortSelection(tableName, value || "");

        if (String(params.search || "").trim() && hasCachedSearchResults(tableName)) {
            await sortCachedSearchResults(tableName, {
                sortColumn: st.sort.column,
                sortOrder: st.sort.direction,
            });
            return;
        }

        await refreshTableUnified(tableName, { skipUrlParams: true });
    }

    let dropdown;
    function addTransientSelectedOption(value) {
        if (!value || availableValues.has(value) || !representableValues.has(value)) return;
        const [column, direction] = value.split(":");
        const parts = buildColumnSortLabel(column, direction, dataTypes[column], currentSortLabelOptions(columnLabels));
        options.push({
            value,
            label: parts.label,
            labelName: parts.name,
            labelDirection: parts.directionExample,
            labelJoined: parts.directionJoined,
            langKey: undefined,
            group: column,
            transient: true,
        });
        availableValues.add(value);
    }

    function syncSortInputTitle() {
        if (!inputEl) return;
        if (inputEl.value) inputEl.title = inputEl.value;
        else inputEl.removeAttribute("title");
    }

    const refreshOpenSortCopy = () => {
        const currentValue = dropdown.getValue();
        options = rebuildOptions();
        availableValues.clear();
        options.forEach((option) => availableValues.add(option.value));
        addTransientSelectedOption(currentValue);
        dropdown.setOptions(contextualOptions());
        dropdown.setValue(currentValue || "", false);
        syncSortInputTitle();
    };

    dropdown = createVanillaDropdown({
        containerElement: dropdownContainer,
        translate: (key) => getTranslationForKey(key, {
            fallback: options.find(option => option.langKey === key)?.label || "",
            countUsage: false,
        }),
        options: contextualOptions(),
        placeholder: "Select...",
        showClearButton: false,
        useSearch: false,
        menuMaxWidth: 440,
        menuClassName: "sort-dropdown-menu",
        showSelectedCheck: true,
        groupOptions: true,
        renderOptionLabel: paintSortOptionLabel,
        shouldKeepOpenOnOutsideClick: () => false,
        renderOptionTrailingAction: (option) => {
            if (!allowPersistentDefault) return null;
            const control = createDatasetSortDefaultAction(tableName, option, {
                refreshDefaultStars: () => dropdown.refreshLabels?.(),
            });
            return control;
        },
        onChange: applySortSelection,
    });

    const inputEl = dropdownContainer.querySelector(".vdw-dropdown-input");
    if (inputEl) inputEl.dataset.langKey = "sort_select_placeholder";

    const unsubscribeSortSelection = subscribeDatasetSortSelection(tableName, (value) => {
        addTransientSelectedOption(value);
        dropdown.setOptions(contextualOptions());
        dropdown.setValue(value || "");
        syncSortInputTitle();
    });
    const unsubscribeDefaultDisplay = allowPersistentDefault
        ? subscribeDatasetSortDefaultDisplay(tableName, () => dropdown.refreshLabels?.())
        : () => {};

    if (allowPersistentDefault) void applyDatasetSortDefault(
        tableName,
        dropdown,
        availableValues
    );

    // The page translator updates input placeholders. Rebuild generated labels
    // so both the closed value and an open list follow a live language switch.
    bindDatasetLanguageRenderer(wrapper, () => {
        refreshOpenSortCopy();
    });

    wrapper.destroy = () => {
        unsubscribeSortSelection();
        unsubscribeDefaultDisplay();
        dropdown.destroy?.();
    };

    return wrapper;
}
