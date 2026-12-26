// dataset_search_component_builder.js
// Builds dataset-search UI components and composes their panel structures.
// Bridges component events with shared search state, URL synchronisation, and location/execution helpers.
// Exists to isolate DOM construction from shared state and streaming implementation details.

import {
    DATASET_PREFIX,
    getAddressDatasetSearch,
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
    requestGpsPosition,
} from "./dataset_search_location_handler.js";
import { parseGpsCoordString } from "./dataset_search_location_handler_helpers.js";
import { do_intelligent_search, getSearchGroupsForViewRebuild } from "./dataset_search_executor.js";
import {
    clearCommittedDatasetSearch,
    DATASET_COMMITTED_SEARCH_CHANGED_EVENT,
    hasCommittedDatasetSearch,
    notifyCommittedDatasetSearchChanged,
} from "./dataset_search_clearer.js";
import { bindSearchClearButton, createSearchClearButton } from "./search_clear_button.js";
import { bindDatasetSiteSearch } from "./dataset_site_search_binding.js";
import { getSessionGeneration, getVerifiedSessionIdentity, revalidateSessionIdentity,
    subscribeToSessionGeneration, subscribeToVerifiedSessionIdentity } from "../../auth/session_generation_store.js";
import { getSearchSessionRevision, readDatasetSearchTabState, subscribeToSearchSessionReset,
    writeDatasetSearchTabState } from "./dataset_search_tab_state.js";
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
    if (!options.hideDecorativeSearchIcon) {
        const searchGlass = document.createElement("span");
        searchGlass.className = "dataset-search-field-icon";
        searchGlass.setAttribute("aria-hidden", "true");
        inputShell.appendChild(searchGlass);
    }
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

    let searchHistory = [];
    let historyIndex = null;
    let currentDraft = "";
    let searchViewer = null;
    let placeholderFadeTimer = 0;
    let placeholderFadeElement = null;
    setSearchVerificationPending(true);

    function setSearchVerificationPending(pending) {
        globalSearchInput.disabled = pending;
        globalSearchButton.disabled = pending;
        useLocationCheckbox.disabled = pending;
    }

    function searchFieldValue({ draft, history }, addressSearch) {
        if (addressSearch !== undefined) return addressSearch;
        if (typeof draft === 'string') return draft;
        return (Array.isArray(history) ? history.filter(term => typeof term === 'string').at(-1) : null) ?? '';
    }

    function showVerifiedSearch(viewerID) {
        if (searchViewer === viewerID) return;
        searchViewer = viewerID;
        const saved = readDatasetSearchTabState(tableName);
        const addressSearch = getAddressDatasetSearch(tableName);
        globalSearchInput.value = datasetSearchState.initialize(tableName, searchFieldValue(saved, addressSearch));
        useLocationCheckbox.checked = datasetSearchLocationState.initialize(tableName, saved.useLocation === true);
        setSearchVerificationPending(false);
        syncCommittedSearchControls();
        // A metadata rebuild joins the search already owning the explicit URL query.
        if (addressSearch && !getSearchGroupsForViewRebuild(tableName, { query: addressSearch })) {
            const revision = getSearchSessionRevision();
            const urlAtRestore = window.location.href;
            queueMicrotask(() => {
                if (revision === getSearchSessionRevision() && window.location.href === urlAtRestore
                    && datasetSearchState.get(tableName) === addressSearch) {
                    void commitSearch({ replaceUrl: true, explicitAddress: true });
                }
            });
        }
    }

    function verifySearchViewer() {
        const viewerID = getVerifiedSessionIdentity();
        if (viewerID !== null) showVerifiedSearch(viewerID);
        else void revalidateSessionIdentity({ requireIdentity: true }).catch(() => {
            // A later focus or authentication event may retry verification.
        });
    }

    function resetSearchControls() {
        searchViewer = null;
        searchHistory = [];
        historyIndex = null;
        currentDraft = "";
        setSearchVerificationPending(true);
        globalSearchInput.value = "";
        useLocationCheckbox.checked = false;
        clearPlaceholderFade();
        syncCommittedSearchControls();
    }

    listenerCleanups.push(subscribeToSearchSessionReset(resetSearchControls));
    listenerCleanups.push(subscribeToVerifiedSessionIdentity(showVerifiedSearch));
    listenerCleanups.push(subscribeToSessionGeneration(reason => {
        if (['focus', 'resume', 'restore', 'login', 'session-invalidated', 'session-change'].includes(reason)) {
            verifySearchViewer();
        }
    }));

    async function withVerifiedViewer(run) {
        if (destroyed) return;
        const generation = getSessionGeneration();
        const revision = getSearchSessionRevision();
        const previousViewer = searchViewer;
        if (getVerifiedSessionIdentity() === null) {
            try { await revalidateSessionIdentity({ requireIdentity: true }); } catch { return; }
        }
        const viewerID = getVerifiedSessionIdentity();
        if (destroyed || viewerID === null || generation !== getSessionGeneration()
            || revision !== getSearchSessionRevision() || (previousViewer !== null && previousViewer !== viewerID)) return;
        showVerifiedSearch(viewerID);
        return run(revision, viewerID);
    }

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

    async function ensureGpsIfNeeded(revision, viewerID) {
        if (!useLocationCheckbox.checked) return null;
        const cached = parseGpsCoordString(readDatasetSearchTabState(tableName).gps);
        if (cached) return cached;
        const isCurrent = () => !destroyed && getSearchSessionRevision() === revision
            && getVerifiedSessionIdentity() === viewerID && useLocationCheckbox.checked;
        try {
            const { lat, lon } = await requestGpsPosition();
            if (!isCurrent()) return null;
            writeDatasetSearchTabState(tableName, { gps: `${lat},${lon}` });
            return { lat, lon };
        } catch (err) {
            if (!isCurrent()) return null;
            console.warn("GPS-kysely epäonnistui:", err);
            useLocationCheckbox.checked = false;
            writeDatasetSearchTabState(tableName, { useLocation: false, gps: null });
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
            const nextValue = searchViewer === null ? "" : value ?? "";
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
            useLocationCheckbox.checked = searchViewer !== null && checked;
        }
    );

    function getCommitSearchUrlOptions({ replaceUrl = false } = {}) {
        const urlOptions = {};
        if (replaceUrl) {
            urlOptions.replace = true;
        }
        if (isDatasetRowPath(window.location.pathname, DATASET_PREFIX, tableName)) {
            urlOptions.pathOverride = window.location.pathname;
            urlOptions.state = window.history.state || {};
        }
        return urlOptions;
    }

    function commitSearch(options = {}) {
        return withVerifiedViewer((revision, viewerID) => runSearch(options, revision, viewerID));
    }

    async function runSearch(options, revision, viewerID) {
        if (canReadDatasetFromRegistry(tableName) !== true) return;
        const query = datasetSearchState.get(tableName).trim();
        if (!query) return;
        const useLocation = hasDatasetAiSearchPermission()
            ? datasetSearchLocationState.get(tableName)
            : false;
        const draftAtSubmit = readDatasetSearchTabState(tableName).draft;
        const gpsCoords = useLocation ? await ensureGpsIfNeeded(revision, viewerID) : null;
        if (destroyed || getSearchSessionRevision() !== revision || getVerifiedSessionIdentity() !== viewerID) return;
        if (!options.explicitAddress) {
            const saved = readDatasetSearchTabState(tableName);
            searchHistory = saved.history ?? [];
            if (!Array.isArray(searchHistory)) searchHistory = [];
            if (searchHistory.at(-1) !== query) searchHistory = [...searchHistory, query].slice(-50);
            writeDatasetSearchTabState(tableName, { history: searchHistory,
                ...(saved.draft === draftAtSubmit ? { draft: null } : {}) });
            historyIndex = null;
        }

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
        const value = globalSearchInput.value;
        if (getVerifiedSessionIdentity() === null) globalSearchInput.value = '';
        void withVerifiedViewer(() => syncSearchInput(value));
    }

    function syncSearchInput(value) {
        globalSearchInput.value = value;
        datasetSearchState.set(tableName, value, componentId);
        writeDatasetSearchTabState(tableName, { draft: value });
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
        addManagedListener(useLocationCheckbox, "change", () => {
            const nextChecked = useLocationCheckbox.checked;
            if (getVerifiedSessionIdentity() === null) useLocationCheckbox.checked = false;
            void withVerifiedViewer((revision, viewerID) => {
                useLocationCheckbox.checked = nextChecked;
                datasetSearchLocationState.set(tableName, nextChecked, componentId);
                writeDatasetSearchTabState(tableName, { useLocation: nextChecked, ...(nextChecked ? {} : { gps: null }) });
                if (nextChecked) return ensureGpsIfNeeded(revision, viewerID);
            });
        });
    }

    function handleQueryParamSync(e) {
        if (destroyed || searchViewer === null || getVerifiedSessionIdentity() !== searchViewer) return;
        if (e.detail.dataset !== tableName) return;
        const addressSearch = getAddressDatasetSearch(tableName);
        const saved = readDatasetSearchTabState(tableName);
        const newVal = searchFieldValue(saved, addressSearch);
        datasetSearchState.set(tableName, newVal, "query-param-sync");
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

    addManagedListener(globalSearchButton, "click", () => commitSearch());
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
        if (searchViewer === null || getVerifiedSessionIdentity() !== searchViewer) return;
        if (e.key === "ArrowUp") {
            if (historyIndex === null) {
                const { history } = readDatasetSearchTabState(tableName);
                searchHistory = Array.isArray(history) ? history.filter(term => typeof term === 'string').slice(-50) : [];
            }
            if (!searchHistory.length) return;
            if (historyIndex === null) {
                currentDraft = globalSearchInput.value;
                historyIndex = searchHistory.length - 1;
            } else if (historyIndex > 0) {
                historyIndex -= 1;
            }
            globalSearchInput.value = searchHistory[historyIndex];
            globalSearchInput.dispatchEvent(
                new Event("input", { bubbles: true })
            );
            e.preventDefault();
        } else if (e.key === "ArrowDown") {
            if (historyIndex === null) return;
            if (historyIndex < searchHistory.length - 1) {
                historyIndex += 1;
                globalSearchInput.value = searchHistory[historyIndex];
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
    verifySearchViewer();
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
