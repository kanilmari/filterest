// dataset_search_runtime_state.js
// Owns intelligent-search cache identity, filter context, view hosts, and result counters.
// Bridges the streaming executor with row-group metadata and the active dataset view.
// Exists so search-generation safety stays cohesive without overloading the stream parser.

import { getParams } from "../../navigation/nav_engine/query_params.js";
import { datasetAppearanceState } from '../../table_views/dataset_appearance_state.js';
import { getUnifiedTableState } from "../../state_stores/table_state_store.js";
import { getChosenDatasetView } from "../../state_stores/dataset_view_choice_saver.js";
import { getDatasetViewContainerId, resolveDatasetViewSelectionTarget } from "../../table_views/dataset_view_registry.js";
import { setResultsCount, setSearchAiResultsCount, withdrawSearchAiResultsCount } from "../../../reusable_components/results_count/results_count_printer.js";
import { hasDatasetAiSearchPermission } from "./dataset_search_permission_reader.js";
import { ROW_GROUP_FILTER_KEY, ROW_GROUP_MODE_KEY } from "../filter_list/row_group_filter_contract.js";
import { getActiveFiltersSnapshot, RESERVED_PARAM_KEYS } from "./dataset_search_state_reader.js";
import { subscribeToSearchSessionReset } from './dataset_search_tab_state.js';
import {
    countVisibleRows,
    filterRows,
    sortRows,
    initSearchCache,
} from "./dataset_search_executor_helpers.js";

export const ongoingSearchResultsStore = {};

subscribeToSearchSessionReset(() => {
    for (const [tableName, cache] of Object.entries(ongoingSearchResultsStore)) {
        if (!cache) continue;
        delete ongoingSearchResultsStore[tableName];
        cache.abortController?.abort();
        cache.supplemental?.destroy();
    }
});

export function isCurrentSearchCache(tableName, expectedCache) {
    return !expectedCache || (ongoingSearchResultsStore[tableName] === expectedCache
        && datasetAppearanceState.isCurrent(expectedCache.appearanceToken)
        && (!expectedCache.callerIsCurrent || expectedCache.callerIsCurrent()));
}

export function getSearchFilterContext(tableName) {
    const activeFilters = { ...(getActiveFiltersSnapshot(tableName) || {}) };
    for (const key of Object.keys(activeFilters)) {
        if (RESERVED_PARAM_KEYS.has(key.toLowerCase())) delete activeFilters[key];
    }
    const rowGroupMode = String(activeFilters[ROW_GROUP_MODE_KEY] ?? "").trim();
    const rowGroupSlug = String(activeFilters[ROW_GROUP_FILTER_KEY] ?? "").trim();
    // Row-group membership is server-side metadata, not a field carried by
    // streamed rows. The backend applies it before ranking/LIMIT; the cache
    // must therefore evaluate only ordinary row fields.
    delete activeFilters[ROW_GROUP_FILTER_KEY];
    delete activeFilters[ROW_GROUP_MODE_KEY];
    // The page language stays out: the first load sets <html lang> while a linked search may already be running,
    // and a changed signature makes that search's answer look stale (see getDatasetListingSignature).
    const signature = JSON.stringify(Object.entries({ ...activeFilters, rowGroupSlug, rowGroupMode }).sort(([a], [b]) => a.localeCompare(b)));
    return { clientFilters: activeFilters, rowGroupSlug, rowGroupMode, signature };
}

/** A changed sort needs a fresh listing even while the same question is running. */
export function getSearchExecutionSignature(tableName, context, options = {}) {
    return `${context.signature}\n${JSON.stringify(getUnifiedTableState(tableName).sort || {})}\n${JSON.stringify(options)}`;
}

/** Adopt an authoritative selection without replacing this search or asking again. */
export function adoptResolvedSearchRowGroupSelection(tableName, previousContext) {
    const cache = ongoingSearchResultsStore[tableName];
    if (!cache || cache.filterSignature !== previousContext.signature) return;
    const context = getSearchFilterContext(tableName);
    cache.filterSignature = context.signature;
    cache.executionSignature = getSearchExecutionSignature(tableName, context, cache.searchOptions);
    // The executor holds this same object while awaiting the listing. Updating
    // it makes the subsequent AI request use the resolved selection as well.
    if (cache.requestContext) Object.assign(cache.requestContext, context);
    cache.filters = context.clientFilters;
}

export function getCurrentSearchView(tableName) {
    return resolveDatasetViewSelectionTarget(getChosenDatasetView(tableName) || "table");
}

export function getSearchViewContainer(
    tableName,
    currentView = getCurrentSearchView(tableName)
) {
    return document.getElementById(getDatasetViewContainerId(currentView, tableName));
}

export function getSearchStageContainer(
    tableName,
    currentView = getCurrentSearchView(tableName)
) {
    if (["card", "article_view"].includes(currentView)) {
        return getSearchViewContainer(tableName, currentView)?.querySelector(".card_sidebar_panel") || null;
    }

    return getSearchViewContainer(tableName, currentView);
}

export function getPrimaryCardContainer(tableName) {
    const container = getSearchViewContainer(tableName);
    return (
        container?.querySelector(".card_sidebar_panel > .card_container") ||
        container?.querySelector(".card_container") ||
        null
    );
}

/**
 * Return the one scroll flow that owns every visible search group.
 * Article and card views scroll inside their primary card list; placing
 * notices or supplemental groups beside that list can shrink it out of view.
 */
export function getSearchResultsFlowContainer(
    tableName,
    currentView = getCurrentSearchView(tableName)
) {
    if (["card", "article_view"].includes(currentView)) {
        return getPrimaryCardContainer(tableName);
    }
    return getSearchStageContainer(tableName, currentView);
}

/**
 * Whether a view shows the search's AI group as a group of its own. Other
 * views show only the dataset's own rows, and the counter says the same.
 */
export function showsSearchAiGroup(currentView) {
    return ["table", "card", "article_view"].includes(currentView);
}

export function getSearchAiHostId(
    tableName,
    currentView = getCurrentSearchView(tableName)
) {
    return currentView === "table"
        ? `${tableName}_search_ai_table`
        : `${tableName}_search_ai_cards`;
}

/**
 * The AI group the active view shows for this dataset, or null. Card and
 * article views give their groups the same id, and the card list kept for an
 * article's return stays in the page while hidden, so only a group inside the
 * active view's own container is the one the reader sees.
 */
export function getShownSearchAiHost(
    tableName,
    currentView = getCurrentSearchView(tableName)
) {
    return getSearchViewContainer(tableName, currentView)
        ?.querySelector(`#${getSearchAiHostId(tableName, currentView)}`) || null;
}

export function removeSearchNotice(tableName, langKey) {
    const currentView = getCurrentSearchView(tableName);
    const stageContainer = getSearchStageContainer(tableName, currentView);
    if (!stageContainer) return;

    const existing = stageContainer.querySelectorAll(
        `.search-stage-notice[data-lang-key="${langKey}"]`
    );
    existing.forEach((element) => {
        const row = element.closest("tr");
        if (row) {
            row.remove();
        } else {
            element.remove();
        }
    });
}

/**
 * Remember how many rows of this dataset the search actually matches.
 * The number comes from the dataset's own listing, which counts every match
 * rather than the handful of rows that happen to be loaded, so the counter can
 * keep telling the truth while the reader scrolls further into the results.
 */
export function setSearchDatasetMatchCount(cache, rowCount) {
    if (!cache) return;
    cache.datasetMatchCount = Number.isFinite(rowCount) ? rowCount : null;
}

export function getVisibleSearchCounts(
    tableName,
    cache = ongoingSearchResultsStore[tableName]
) {
    const searchCache = cache || initSearchCache();
    return {
        // The listing's own count when it is known; otherwise the rows the
        // search itself is holding, which is all there is to report yet.
        textCount: Number.isFinite(searchCache.datasetMatchCount)
            ? searchCache.datasetMatchCount
            : countVisibleRows(
                searchCache.data,
                searchCache.filters,
                tableName,
                searchCache.types
            ),
        // Only a view that shows the AI group counts its rows.
        aiCount: hasDatasetAiSearchPermission() && showsSearchAiGroup(getCurrentSearchView(tableName))
            ? countVisibleRows(
                searchCache.aiData,
                searchCache.filters,
                tableName,
                searchCache.types
            )
            : 0,
    };
}

export function syncSearchResultsCount(
    tableName,
    cache = ongoingSearchResultsStore[tableName]
) {
    const { textCount, aiCount } = getVisibleSearchCounts(tableName, cache);
    // The AI part is tied to the group the active view shows, so a counter
    // written after that group has left, or while another view is showing,
    // never counts its rows (#1039).
    const aiHost = aiCount > 0 ? getShownSearchAiHost(tableName) : null;
    setSearchAiResultsCount(tableName, aiHost ? aiCount : 0, {
        isShown: () => getShownSearchAiHost(tableName) === aiHost,
    });
    setResultsCount(tableName, textCount);
}

/**
 * Withdraw the search's own part of the counter when its AI group leaves the
 * screen or the search ends. The counter is redrawn at once with the dataset's
 * own number, which still describes the rows on screen.
 */
export function clearSearchResultsCount(tableName) {
    return withdrawSearchAiResultsCount(tableName);
}

/**
 * Resolve presentation filters without changing the selected filters or URL.
 * Only the AI result group is filtered in the browser; the dataset's own rows
 * arrive from a listing that already applied the selected filters.
 */
function syncSearchPresentationFilters(tableName, cache) {
    const context = getSearchFilterContext(tableName);
    const serverScopeMatches = cache.serverFiltersApplied && cache.filterSignature === context.signature;
    cache.filters = serverScopeMatches ? {} : context.clientFilters;
    return cache.filters;
}

/** Sort visible rows from their original relevance order using the current selection. */
export function getSearchPresentationRows(tableName, cache, rows) {
    syncSearchPresentationFilters(tableName, cache);
    const params = getParams(tableName);
    const state = getUnifiedTableState(tableName);
    return sortRows(filterRows(rows, cache.filters, tableName, cache.types),
        params.sort_column || state.sort?.column,
        params.sort_order || state.sort?.direction, cache.types);
}
