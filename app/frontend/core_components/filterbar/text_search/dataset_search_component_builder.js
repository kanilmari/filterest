// dataset_search_component_builder.js
// Builds dataset-search UI components and composes their panel structures.
// Bridges component events with shared search state, URL synchronisation, and location/execution helpers.
// Exists to isolate DOM construction from shared state and streaming implementation details.

import {
    DATASET_PREFIX,
    getParams,
    setParams,
    updateURL,
} from "../../navigation/nav_engine/query_params.js";
import { isDatasetRowPath } from "../../navigation/nav_engine/history_navigation_handler_helpers.js";
import { renderActiveFilters } from "../filter_list/active_filter_tag_printer.js";
import { canReadDatasetFromRegistry, subscribeDatasetAccessRegistry } from "../../navigation/nav_engine/dataset_access_registry.js";
import { hasDatasetAiSearchPermission } from "./dataset_search_permission_reader.js";
import {
    datasetSearchRegistry,
    datasetSearchLocationState,
    datasetSearchState,
    generateDatasetSearchIdPrefix,
    normalizeVariantName,
    registerDatasetSearchComponent,
    shouldRenderLocationCheckbox,
} from "./dataset_search_state_reader.js";
import {
    getStoredGpsCoords,
    requestGpsPosition,
} from "./dataset_search_location_handler.js";
import { do_intelligent_search, getSearchGroupsForViewRebuild } from "./dataset_search_executor.js";
import {
    clearCommittedDatasetSearch,
    DATASET_COMMITTED_SEARCH_CHANGED_EVENT,
    hasCommittedDatasetSearch,
    notifyCommittedDatasetSearchChanged,
} from "./dataset_search_clearer.js";
import { bindSearchClearButton, createSearchClearButton } from "./search_clear_button.js";
import { bindDatasetSiteSearch } from "./dataset_site_search_binding.js";
import {
    BROWSER_DATA_CLEARED_EVENT, browserDataClearCount, TAB_ONLY_KEY_PREFIXES,
} from "../../state_stores/browser_data_policy.js";
import { readTabSessionValue, removeTabSessionValue, writeTabSessionValue } from "../../state_stores/tab_session_storage.js";
import { isSiteSearchDataset } from "../../front_page/site_search_scope.js";

export const DEFAULT_SEARCH_CLASSES = {
    wrapper: ["dataset-search-row"],
    fields: ["dataset-search-fields"],
    inputRow: ["dataset-search-input-row"],
    input: ["dataset-search-input"],
    locationRow: ["dataset-search-location-row"],
    button: ["dataset-search-submit-button", "fw-btn"],
};

function applyVisuallyHiddenStyles(element) {
    Object.assign(element.style, {
        position: "absolute",
        width: "1px",
        height: "1px",
        padding: "0",
        margin: "-1px",
        overflow: "hidden",
        clipPath: "inset(50%)",
        whiteSpace: "nowrap",
        border: "0",
    });
}

export function resolveClassList(option, defaults) {
    if (!option && option !== "") return [...defaults];
    if (Array.isArray(option)) {
        return option.filter(Boolean);
    }
    return [option];
}

/**
 * Build one dataset-search control set and wire it to shared search state.
 * Between filterbar/search-only callers and the shared dataset-search stores.
 * Exists so every dataset-search surface can reuse the same DOM + state contract.
 */
export function createDatasetSearchComponent(tableName, options = {}) {
    const listenerCleanups = [];
    let destroyed = false;
    function addManagedListener(target, type, handler, options) {
        target.addEventListener(type, handler, options);
        listenerCleanups.push(() => {
            target.removeEventListener(type, handler, options);
        });
    }
    const variant = normalizeVariantName(options.variant || "filterbar");
    const idPrefix = generateDatasetSearchIdPrefix(
        tableName,
        variant,
        options.idPrefix
    );
    const componentId = `${idPrefix}_component`;
    const classConfig = {
        wrapper: resolveClassList(
            options.wrapperClasses,
            DEFAULT_SEARCH_CLASSES.wrapper
        ),
        fields: resolveClassList(
            options.fieldsClasses,
            DEFAULT_SEARCH_CLASSES.fields
        ),
        inputRow: resolveClassList(
            options.inputRowClasses,
            DEFAULT_SEARCH_CLASSES.inputRow
        ),
        input: resolveClassList(
            options.inputClasses,
            DEFAULT_SEARCH_CLASSES.input
        ),
        locationRow: resolveClassList(
            options.locationRowClasses,
            DEFAULT_SEARCH_CLASSES.locationRow
        ),
        button: resolveClassList(
            options.buttonClasses,
            DEFAULT_SEARCH_CLASSES.button
        ),
    };
    const wrapper = document.createElement("div");
    wrapper.classList.add(...classConfig.wrapper);
    wrapper.dataset.datasetSearch = tableName;
    wrapper.dataset.datasetSearchVariant = variant;
    wrapper.dataset.testid =
        variant === "filterbar"
            ? "dataset-search-panel"
            : `dataset-search-panel-${variant}`;
    // The catalogue uses the same GetResults read right as the row listing.
    // Guest route caches contain UI routes only, so they cannot decide this.
    const syncReadAccess = () => {
        wrapper.hidden = canReadDatasetFromRegistry(tableName) !== true;
        wrapper.style.display = wrapper.hidden ? "none" : "";
    };
    syncReadAccess();
    listenerCleanups.push(subscribeDatasetAccessRegistry(syncReadAccess));

    const leftColumn = document.createElement("div");
    leftColumn.classList.add(...classConfig.fields);
    const searchRow = document.createElement("div");
    searchRow.classList.add(...classConfig.inputRow);
    const inputShell = document.createElement("div");
    inputShell.classList.add("dataset-search-input-shell");
    const globalSearchInput = document.createElement("input");
    globalSearchInput.type = "text";
    if (!options.placeholder) {
        globalSearchInput.dataset.langKey = `search_for_${tableName}`;
    }
    globalSearchInput.placeholder =
        options.placeholder || `Search for ${tableName}...`;
    globalSearchInput.id = `${idPrefix}_input`;
    globalSearchInput.classList.add(...classConfig.input);
    globalSearchInput.dataset.datasetSearchInput = tableName;
    globalSearchInput.dataset.datasetSearchVariant = variant;
    globalSearchInput.dataset.testid =
        variant === "filterbar"
            ? "dataset-search-input"
            : `dataset-search-input-${variant}`;
    const globalSearchLabel = document.createElement("label");
    globalSearchLabel.setAttribute("for", globalSearchInput.id);
    globalSearchLabel.dataset.langKey = `search_for_${tableName}`;
    globalSearchLabel.textContent =
        options.placeholder || `Search for ${tableName}...`;
    applyVisuallyHiddenStyles(globalSearchLabel);
    searchRow.appendChild(globalSearchLabel);
    inputShell.appendChild(globalSearchInput);
    const searchGlass = document.createElement("span");
    searchGlass.className = "dataset-search-field-icon";
    searchGlass.setAttribute("aria-hidden", "true");
    inputShell.appendChild(searchGlass);
    searchRow.appendChild(inputShell);

    const locationRow = document.createElement("div");
    locationRow.classList.add(...classConfig.locationRow);
    locationRow.id = `${idPrefix}_location_row`;
    locationRow.dataset.datasetSearch = tableName;
    locationRow.dataset.datasetSearchVariant = variant;
    const locationRowDisplay = options.locationRowDisplay || "flex";
    const useLocationCheckbox = document.createElement("input");
    useLocationCheckbox.type = "checkbox";
    useLocationCheckbox.id = `${idPrefix}_use_location_checkbox`;
    useLocationCheckbox.dataset.testid =
        variant === "filterbar"
            ? "dataset-search-location-toggle"
            : `dataset-search-location-toggle-${variant}`;
    const useLocationLabel = document.createElement("label");
    useLocationLabel.setAttribute("for", useLocationCheckbox.id);
    useLocationLabel.textContent =
        options.locationLabelText || "Use my location";
    locationRow.appendChild(useLocationCheckbox);
    locationRow.appendChild(useLocationLabel);
    const showLocationCheckbox =
        hasDatasetAiSearchPermission() && (options.showLocationCheckbox ?? shouldRenderLocationCheckbox(tableName));
    if (!showLocationCheckbox) {
        locationRow.style.display = "none";
    } else {
        locationRow.style.display = locationRowDisplay;
    }

    const globalSearchButton = document.createElement("button");
    globalSearchButton.type = "button";
    globalSearchButton.classList.add(...classConfig.button);
    globalSearchButton.title = options.buttonTitle || "Hae";
    globalSearchButton.dataset.testid =
        variant === "filterbar"
            ? "dataset-search-submit"
            : `dataset-search-submit-${variant}`;
    if (options.buttonInnerHTML) {
        globalSearchButton.innerHTML = options.buttonInnerHTML;
        globalSearchButton.setAttribute(
            "aria-label",
            options.buttonAriaLabel || options.buttonLabelText || "Search"
        );
    } else {
        const buttonIcon = document.createElement("span");
        buttonIcon.setAttribute("aria-hidden", "true");
        buttonIcon.classList.add("dataset-search-submit-icon");
        const buttonLabel = document.createElement("span");
        buttonLabel.dataset.langKey = "search";
        buttonLabel.textContent = options.buttonLabelText || "Search";
        applyVisuallyHiddenStyles(buttonLabel);
        globalSearchButton.append(buttonIcon, buttonLabel);
    }

    // Home's search builds the same control (K101): one look, beside the button.
    const clearSearchButton = createSearchClearButton({
        testid: variant === "filterbar"
            ? "dataset-search-clear"
            : `dataset-search-clear-${variant}`,
    });
    // Bound once the field has its seeded value; until then nothing can sync it.
    let clearControl = null;

    inputShell.appendChild(clearSearchButton);
    searchRow.appendChild(globalSearchButton);
    leftColumn.appendChild(searchRow);
    leftColumn.appendChild(locationRow);
    wrapper.appendChild(leftColumn);

    // K114: history, the unfinished search and location last only while the tab is open.
    const STORAGE_KEY_HISTORY = `${TAB_ONLY_KEY_PREFIXES.searchHistory}${tableName}`;
    const STORAGE_KEY_DRAFT = `${TAB_ONLY_KEY_PREFIXES.searchDraft}${tableName}`;
    const STORAGE_KEY_LOCATION = `${TAB_ONLY_KEY_PREFIXES.searchLocationChoice}${tableName}`;
    const STORAGE_KEY_GPS = `${TAB_ONLY_KEY_PREFIXES.searchLocation}${tableName}`;
    let history = [];
    let placeholderFadeTimer = 0;
    let placeholderFadeElement = null;
    try {
        history = JSON.parse(readTabSessionValue(STORAGE_KEY_HISTORY)) || [];
    } catch {
        history = [];
    }
    const savedDraft = readTabSessionValue(STORAGE_KEY_DRAFT);
    const urlParams = getParams(tableName);
    if (urlParams.search !== undefined) {
        globalSearchInput.value = urlParams.search;
    } else if (savedDraft !== null) {
        globalSearchInput.value = savedDraft;
    } else if (history.length) {
        globalSearchInput.value = history[history.length - 1];
    }
    const seededValue = datasetSearchState.initialize(
        tableName,
        globalSearchInput.value
    );
    globalSearchInput.value = seededValue;
    if (
        useLocationCheckbox &&
        readTabSessionValue(STORAGE_KEY_LOCATION) !== null
    ) {
        useLocationCheckbox.checked =
            readTabSessionValue(STORAGE_KEY_LOCATION) === "true";
    }
    const seededUseLocation = datasetSearchLocationState.initialize(
        tableName,
        useLocationCheckbox?.checked === true
    );
    if (useLocationCheckbox) {
        useLocationCheckbox.checked = seededUseLocation;
    }
    let historyIndex = null;
    let currentDraft = "";
    // K114: after sign-out or an ended session the recalled searches are gone,
    // so Arrow Up cannot write an earlier reader's term back as a draft.
    addManagedListener(window, BROWSER_DATA_CLEARED_EVENT, () => {
        history = [];
        historyIndex = null;
        currentDraft = "";
        // The field's own text and the shared query it would submit are the
        // earlier reader's too; neither the next edit nor Enter may save them.
        globalSearchInput.value = "";
        datasetSearchState.set(tableName, "", componentId);
        clearControl?.sync();
    });

    function clearPlaceholderFade() {
        clearTimeout(placeholderFadeTimer);
        placeholderFadeTimer = 0;
        placeholderFadeElement?.remove();
        placeholderFadeElement = null;
    }

    function animatePlaceholderFadeForSyncedValue() {
        if (document.activeElement === globalSearchInput) {
            return;
        }
        const placeholderText = globalSearchInput.placeholder || globalSearchLabel.textContent || "";
        if (!placeholderText) {
            return;
        }

        clearPlaceholderFade();
        const placeholderGhost = document.createElement("span");
        placeholderGhost.classList.add("dataset-search-placeholder-fade");
        placeholderGhost.textContent = placeholderText;
        searchRow.appendChild(placeholderGhost);
        placeholderFadeElement = placeholderGhost;
        placeholderFadeTimer = setTimeout(clearPlaceholderFade, 340);
    }

    async function ensureGpsIfNeeded() {
        if (!useLocationCheckbox.checked) return null;
        const cached = getStoredGpsCoords(STORAGE_KEY_GPS);
        if (cached) return cached;
        const clearsBefore = browserDataClearCount();
        try {
            const { lat, lon } = await requestGpsPosition();
            // K114: an answer arriving after sign-out or an ended session is not written back.
            if (destroyed || browserDataClearCount() !== clearsBefore) return null;
            writeTabSessionValue(STORAGE_KEY_GPS, `${lat},${lon}`);
            return { lat, lon };
        } catch (err) {
            console.warn("GPS-kysely epäonnistui:", err);
            useLocationCheckbox.checked = false;
            writeTabSessionValue(STORAGE_KEY_LOCATION, "false");
            datasetSearchLocationState.set(tableName, false, componentId);
            return null;
        }
    }
    const unsubscribeState = datasetSearchState.subscribe(
        tableName,
        (value, sourceId) => {
            if (sourceId === componentId) {
                return;
            }
            const nextValue = value ?? "";
            if (globalSearchInput.value !== nextValue) {
                if (globalSearchInput.value === "" && String(nextValue) !== "") {
                    animatePlaceholderFadeForSyncedValue();
                }
                globalSearchInput.value = nextValue;
                syncCommittedSearchControls();
            }
        }
    );
    const unsubscribeLocationState = datasetSearchLocationState.subscribe(
        tableName,
        (checked, sourceId) => {
            if (!useLocationCheckbox || sourceId === componentId) {
                return;
            }
            if (useLocationCheckbox.checked !== checked) {
                useLocationCheckbox.checked = checked;
            }
        }
    );

    function getCommitSearchUrlOptions({ replaceUrl = false } = {}) {
        const urlOptions = {};
        if (replaceUrl) {
            urlOptions.replace = true;
        }
        if (isDatasetRowPath(window.location.pathname, DATASET_PREFIX, tableName)) {
            urlOptions.pathOverride = window.location.pathname;
            urlOptions.state = history.state || {};
        }
        return urlOptions;
    }

    async function commitSearch(options = {}) {
        if (destroyed || canReadDatasetFromRegistry(tableName) !== true) return;
        const query = datasetSearchState.get(tableName).trim();
        if (!query) return;
        const useLocation = hasDatasetAiSearchPermission() && useLocationCheckbox
            ? datasetSearchLocationState.get(tableName)
            : false;
        const clearsBefore = browserDataClearCount();
        const gpsCoords = useLocation ? await ensureGpsIfNeeded() : null;
        // K114: the reader's data was cleared while the location was awaited
        // (sign-out or an ended session); this search no longer belongs to them.
        if (destroyed || browserDataClearCount() !== clearsBefore) return;
        if (history[history.length - 1] !== query) history.push(query);
        writeTabSessionValue(STORAGE_KEY_HISTORY, JSON.stringify(history.slice(-50)));
        removeTabSessionValue(STORAGE_KEY_DRAFT);
        historyIndex = null;

        const params = getParams(tableName);
        params.search = query;
        setParams(tableName, params);
        updateURL(tableName, params, undefined, getCommitSearchUrlOptions(options));
        renderActiveFilters(tableName);
        notifyCommittedDatasetSearchChanged(tableName);
        // The listing reload reads committed query parameters synchronously
        // before its first await. Store them before starting the executor so
        // the first request carries the same search as every later request.
        void do_intelligent_search(tableName, query, {
            useLocation,
            gps: gpsCoords,
        });
    }

    // The clear control shows for typed text and for a committed search alike.
    function syncCommittedSearchControls() {
        clearControl?.sync();
    }

    function clearCommittedSearch() {
        if (!clearCommittedDatasetSearch(tableName)) return;
        renderActiveFilters(tableName);
        globalSearchInput.focus();
    }

    function handleInput() {
        if (destroyed) return;
        datasetSearchState.set(
            tableName,
            globalSearchInput.value,
            componentId
        );
        writeTabSessionValue(STORAGE_KEY_DRAFT, globalSearchInput.value);
        // Erasing the whole field expresses the same intent as the clear
        // button: the dataset returns to its ordinary results immediately,
        // instead of leaving the previous search's rows on screen.
        if (
            globalSearchInput.value.trim() === "" &&
            hasCommittedDatasetSearch(tableName)
        ) {
            clearCommittedSearch();
        }
    }
    addManagedListener(globalSearchInput, "input", handleInput);

    if (useLocationCheckbox) {
        addManagedListener(useLocationCheckbox, "change", async () => {
            const nextChecked = useLocationCheckbox.checked;
            writeTabSessionValue(STORAGE_KEY_LOCATION, nextChecked);
            datasetSearchLocationState.set(tableName, nextChecked, componentId);
            if (nextChecked) {
                await ensureGpsIfNeeded();
            }
        });
    }

    function handleQueryParamSync(e) {
        if (destroyed) return;
        if (e.detail.dataset !== tableName) return;
        const params = getParams(tableName);
        const newVal = params.search || "";
        datasetSearchState.set(tableName, newVal, "query-param-sync");
        if (newVal === "") {
            removeTabSessionValue(STORAGE_KEY_DRAFT);
        } else {
            writeTabSessionValue(STORAGE_KEY_DRAFT, newVal);
        }
        syncCommittedSearchControls();
    }
    addManagedListener(window, "dataset-query-params-changed", handleQueryParamSync);
    addManagedListener(
        window,
        DATASET_COMMITTED_SEARCH_CHANGED_EVENT,
        (event) => {
            if (event.detail?.dataset === tableName) {
                syncCommittedSearchControls();
            }
        }
    );

    addManagedListener(globalSearchButton, "click", commitSearch);
    // Clearing empties the field through an input event: handleInput above then
    // drops a committed search, exactly as erasing the text by hand does.
    clearControl = bindSearchClearButton(clearSearchButton, globalSearchInput, {
        hasAppliedSearch: () => hasCommittedDatasetSearch(tableName),
    });
    listenerCleanups.push(() => clearControl.destroy());
    // Home's cross-dataset results below the page's own search field (K101): the
    // inline hero opts in here; the top bar binds its own, with Home's phone sheet
    // and toggled field. Fields inside the filter panel keep their listing search.
    if (options.siteSearch === true && isSiteSearchDataset(tableName)) {
        const siteSearch = bindDatasetSiteSearch({
            dataset: tableName,
            input: globalSearchInput,
            row: searchRow,
            root: wrapper,
            id: `${idPrefix}_site_search_panel`,
        });
        listenerCleanups.push(() => siteSearch.destroy());
    }
    addManagedListener(globalSearchInput, "keypress", (e) => {
        if (e.key === "Enter") commitSearch();
    });
    addManagedListener(globalSearchInput, "keydown", (e) => {
        if (e.key === "ArrowUp") {
            if (!history.length) return;
            if (historyIndex === null) {
                currentDraft = globalSearchInput.value;
                historyIndex = history.length - 1;
            } else if (historyIndex > 0) {
                historyIndex -= 1;
            }
            globalSearchInput.value = history[historyIndex];
            globalSearchInput.dispatchEvent(
                new Event("input", { bubbles: true })
            );
            e.preventDefault();
        } else if (e.key === "ArrowDown") {
            if (historyIndex === null) return;
            if (historyIndex < history.length - 1) {
                historyIndex += 1;
                globalSearchInput.value = history[historyIndex];
            } else {
                historyIndex = null;
                globalSearchInput.value = currentDraft;
            }
            globalSearchInput.dispatchEvent(
                new Event("input", { bubbles: true })
            );
            e.preventDefault();
        }
    });
    // A metadata rebuild joins the search already owning this query/selection;
    // restoring it again would replace its options and fetch the listing twice.
    if (urlParams.search && !getSearchGroupsForViewRebuild(tableName, { query: urlParams.search })) {
        const scheduleMicrotask =
            typeof globalThis.queueMicrotask === "function"
                ? globalThis.queueMicrotask.bind(globalThis)
                : (cb) => Promise.resolve().then(cb);
        scheduleMicrotask(() => commitSearch({ replaceUrl: true }));
    }
    syncCommittedSearchControls();

    let component = null;
    component = {
        element: wrapper,
        input: globalSearchInput,
        variant,
        dataset: tableName,
        focusInput: () => globalSearchInput.focus(),
        id: componentId,
        setLocationRowVisible(visible = true) {
            locationRow.style.display = visible && hasDatasetAiSearchPermission() ? locationRowDisplay : "none";
        },
        destroy() {
            if (destroyed) {
                return;
            }
            destroyed = true;
            listenerCleanups.forEach((cleanup) => cleanup());
            listenerCleanups.length = 0;
            clearPlaceholderFade();
            unsubscribeState();
            unsubscribeLocationState();
            const registeredComponents = datasetSearchRegistry.get(tableName);
            if (registeredComponents) {
                registeredComponents.delete(component);
                if (registeredComponents.size === 0) {
                    datasetSearchRegistry.delete(tableName);
                }
            }
        },
    };
    registerDatasetSearchComponent(tableName, component);
    return component;
}

/**
 * Build the dataset-search panel wrapper around the shared search component.
 * Between filterbar callers and the reusable dataset-search component builder.
 * Exists so panel chrome and search teardown stay bundled together.
 */
export function createDatasetSearchPanel(tableName, options = {}) {
    const {
        variant = "filterbar",
        panelClasses = ["dataset-search-panel"],
        searchComponentOptions = {},
        placeholder = undefined,
    } = options;

    const normalizedVariant = normalizeVariantName(variant);

    const searchPanel = document.createElement("div");
    searchPanel.classList.add(...panelClasses.filter(Boolean));
    searchPanel.dataset.datasetSearch = tableName;
    searchPanel.dataset.datasetSearchVariant = normalizedVariant;

    const searchComponent = createDatasetSearchComponent(tableName, {
        placeholder,
        ...searchComponentOptions,
        variant: normalizedVariant,
    });

    searchPanel.appendChild(searchComponent.element);

    return {
        element: searchPanel,
        searchComponent,
        destroy() {
            if (typeof searchComponent.destroy === "function") {
                searchComponent.destroy();
            }
        },
    };
}
