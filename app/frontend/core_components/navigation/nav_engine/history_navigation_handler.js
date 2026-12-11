// history_navigation_handler.js
// Responds to browser popstate events and restores the correct table or view state.
// Bridges the History API with the navigation engine (handle_all_navigation, setUnifiedTableState).
// Exists to decouple history restoration logic from the main navigation entry point.

import { resolveRowAddress, rowBackingCollection } from "./row_address_presentation.js";
import { articlePresentation } from '../../../shared/article_presentations/contract_reader.js';
import { requireArticleViewAccess } from '../../table_views/card_view/article_view_access.js';
import { hasDatasetAccessSnapshot, subscribeDatasetAccessRegistry } from './dataset_access_registry.js';
import { handleImageFirstViewHistory } from "./image_first_view_history.js";
import { HISTORY_ENTRY_ID, ensureHistoryEntryId, getHistoryDatasetView, retainHistoryEntryAddress, releaseHistoryEntryAddress } from "./history_entry_state.js";
import { canRestoreCardArticleReturn, restoreCardArticleReturn, getCardArticleReturnToken, refreshCardArticleReturnViewport } from "./card_article_return_state.js";
import { custom_views } from '../admin_and_user_tools/custom_view_reader.js';
import { setParams, DATASET_PREFIX, parseTableQueryString } from './query_params.js';
import { handle_all_navigation } from './navigation_handler.js';
import {
    getUnifiedTableState,
    invalidateTableRefresh,
    setUnifiedTableState,
} from '../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js';
import { closeRowArticle } from '../../table_views/card_view/row_article_ui_handler.js';
import { setChosenDatasetView } from '../../state_stores/dataset_view_choice_saver.js';
import {
    ARTICLE_VIEW_KEY,
    resolveDatasetViewSelectionTarget,
    isRenderableDatasetView,
} from '../../table_views/dataset_view_registry.js';
import {
    getPrefixFromPathname,
    parseDeepLink,
    buildParamsFromParsed,
    isDatasetBasePath,
} from './history_navigation_handler_helpers.js';
import { updateBrowserTabTitle } from './browser_tab_title_writer.js';
import { updateDatasetAddress } from './dataset_address_writer.js';
import { isSeparateFrontPageEnabled, openFrontPage } from '../../front_page/front_page_navigation.js';
import { loadCustomRootFromHistory } from '../../front_page/custom_root_navigation.js';
import { consumeHomeSearchHistoryNavigation } from '../../front_page/front_page_search_history.js';
import { isPublicArticlesPath } from '../../public_articles/public_articles_state.js';

function getTargetView(datasetName, parsed) {
    const view = parsed.view || getHistoryDatasetView(datasetName);
    return view ? resolveDatasetViewSelectionTarget(view) : null;
}

function targetViewNeedsRender(datasetName, parsed) {
    const targetView = getTargetView(datasetName, parsed);
    // Same-view chart entries can select different axes or restore saved defaults.
    // Rebuild through the chart configuration owner rather than retaining old axes.
    if (targetView === 'price_chart') return true;
    const renderedView = document.getElementById(`${datasetName}_container`)
        ?.querySelector('.tab_parts_container')?.dataset.view;
    return Boolean(targetView && targetView !== renderedView);
}

function applyParsedUrlState(datasetName, parsed) {
    const params = buildParamsFromParsed(parsed);
    setParams(datasetName, params);

    const targetView = getTargetView(datasetName, parsed);
    if (targetView) setChosenDatasetView(datasetName, targetView);

    return params;
}

function clearClosedArticleState(datasetName) {
    setUnifiedTableState(datasetName, {
        articleView: {
            collapsed: false,
            expandedId: null,
            pendingAutoOpenFirstRenderedResult: false,
            pendingAutoOpenFirstSearchResult: false,
        },
    });
}

async function restoreDatasetBasePathState(datasetName, isCurrentNavigation) {
    if (!isCurrentNavigation()) return true;
    const parsed = parseTableQueryString(window.location.search);
    applyParsedUrlState(datasetName, parsed);

    const targetView = getTargetView(datasetName, parsed);
    if (!targetView && await restoreArticleReturnView(datasetName, isCurrentNavigation)) {
        return true;
    }

    if (!isCurrentNavigation()) return true;
    if (targetView === ARTICLE_VIEW_KEY) {
        // Older entries can describe a collection article after its selected
        // row closes. Its full-size summaries are not a card presentation.
        // Restore only the actual recorded return view; otherwise reopen the
        // literal article view (its first row replaces this same entry).
        const returnView = getArticleReturnView(datasetName);
        const nextView = returnView || ARTICLE_VIEW_KEY;
        setChosenDatasetView(datasetName, nextView);
        setParams(datasetName, { ...buildParamsFromParsed(parsed), view: nextView });
        clearClosedArticleState(datasetName);
        // Permission and capability checks may still select a fallback below.
        // The address owner describes whichever view actually rendered, and
        // writes the cached parameters with it, once this restoration settles.
        await handle_all_navigation(datasetName, custom_views, {
            skipUrlUpdate: true, isCurrentNavigation, forceReload: true,
        });
        return true;
    }
    clearClosedArticleState(datasetName);
    if (targetView && targetView !== ARTICLE_VIEW_KEY) {
        await handle_all_navigation(datasetName, custom_views, {
            skipUrlUpdate: true,
            isCurrentNavigation,
            forceReload: targetViewNeedsRender(datasetName, parsed),
        });
        return true;
    }

    return false;
}

function getArticleReturnView(datasetName) {
    const returnView = getUnifiedTableState(datasetName)?.articleView?.returnView;
    return typeof returnView === 'string' && returnView && returnView !== ARTICLE_VIEW_KEY
        ? returnView
        : null;
}

async function restoreArticleReturnView(datasetName, isCurrentNavigation) {
    if (!isCurrentNavigation()) return true;
    const returnView = getArticleReturnView(datasetName);
    if (!returnView) {
        return false;
    }

    setChosenDatasetView(datasetName, returnView);
    setUnifiedTableState(datasetName, {
        articleView: {
            collapsed: false,
            expandedId: null,
            returnView: null,
        },
    });
    await handle_all_navigation(datasetName, custom_views, {
        skipUrlUpdate: true,
        isCurrentNavigation,
        forceReload: true,
    });
    return true;
}

async function restoreHistoryEntryState(isCurrentNavigation, claimDatasetEntry) {
    if (!isCurrentNavigation()) return;
    const targetPrefix = getPrefixFromPathname(window.location.pathname, DATASET_PREFIX);
    const target = targetPrefix ? parseDeepLink(window.location.pathname.slice(targetPrefix.length)) : null;
    // Denial must use the same URL-over-history precedence as restoration,
    // before closing an article, changing choices or taking address ownership.
    const requestedView = target?.name
        ? getTargetView(target.name, parseTableQueryString(window.location.search)) : null;
    const rowChoice = target?.deepLinkedRowId
        ? await resolveRowAddress(target.name, target.deepLinkedRowId, requestedView, isCurrentNavigation) : null;
    if (!isCurrentNavigation()) return;
    if (["failed", "stale", "not_found"].includes(rowChoice?.status)) {
        retainHistoryEntryAddress();
        // Dispose a previous modal without using the missing row as a fresh request.
        await handleImageFirstViewHistory({ tableName: target.name, rowId: null, isCurrentNavigation });
        if (!isCurrentNavigation()) return;
        const backing = rowBackingCollection(target.name, requestedView);
        if (backing) {
            const params = { ...buildParamsFromParsed(parseTableQueryString(window.location.search)), view: backing };
            setParams(target.name, params);
            setChosenDatasetView(target.name, backing);
            clearClosedArticleState(target.name);
            await handle_all_navigation(target.name, custom_views, {
                skipUrlUpdate: true, isCurrentNavigation, forceReload: true, replacementParams: params,
            });
        }
        return { rowUnavailable: true };
    }
    if (rowChoice?.status === "denied"
        || (!rowChoice && articlePresentation(requestedView)
            && !requireArticleViewAccess(requestedView))) {
        retainHistoryEntryAddress();
        return { articleAccessDenied: true };
    }
    releaseHistoryEntryAddress();
    const imageFirstResult = await handleImageFirstViewHistory({
        tableName: target?.name, rowId: target?.deepLinkedRowId, isCurrentNavigation, viewKey: rowChoice?.viewKey,
    });
    if (imageFirstResult) return imageFirstResult;
    if (!isCurrentNavigation()) return;
    if (target?.name) claimDatasetEntry();
    if (target?.name && !target.deepLinkedRowId && canRestoreCardArticleReturn(target.name)) {
        const datasetName = target.name;
        await handle_all_navigation(datasetName, custom_views, {
            skipUrlUpdate: true,
            isCurrentNavigation,
            forceReload: true,
            restoreMountedView: {
                isCurrent: () => canRestoreCardArticleReturn(datasetName),
                commit: () => {
                    invalidateTableRefresh(datasetName);
                    const wrapper = document.getElementById(datasetName + "_article_view_container")
                        ?.querySelector(".card_view_wrapper.big-card-open");
                    const article = wrapper?.querySelector(".active_row_article, .active_big_card");
                    const cards = wrapper?.querySelector(".card_container");
                    if (article && cards) closeRowArticle(wrapper, cards, article, null, datasetName, true, { restoreScroll: false });
                    window.__bigCardClosing = false;
                    applyParsedUrlState(datasetName, parseTableQueryString(window.location.search));
                    return restoreCardArticleReturn(datasetName);
                },
            },
        });
        return;
    }
    // If a big card is open, close it first to clean up DOM and restore scroll
    const openCardWrapper = document.querySelector('.card_view_wrapper.big-card-open');
    if (openCardWrapper) {
        const activeBigCard = openCardWrapper.querySelector('.active_row_article, .active_big_card');
        const cardContainer = openCardWrapper.querySelector('.card_container');
        const baseDataset =
            openCardWrapper.dataset?.tableName ||
            activeBigCard?._table_name ||
            null;

        if (activeBigCard && cardContainer) {
            // skipHistoryBack avoids an extra history.back() because popstate already moved history
            closeRowArticle(openCardWrapper, cardContainer, activeBigCard, null, baseDataset, true);
        } else {
            // Fallback: ensure wrapper isn't stuck in open state
            openCardWrapper.classList.remove('big-card-open');
        }

        // If we navigated back within the same dataset, no further navigation is needed
        const pathAfterPop = window.location.pathname;
        if (baseDataset && isDatasetBasePath(pathAfterPop, DATASET_PREFIX, baseDataset)) {
            window.__bigCardClosing = false; // ensure flag reset if it was set elsewhere
            if (await restoreDatasetBasePathState(baseDataset, isCurrentNavigation)) {
                return;
            }
            return;
        }
    }
    // Close has already removed the article. Its history entry still decides
    // whether the underlying collection, Home, or another row must be rendered.
    if (window.__bigCardClosing) {
        window.__bigCardClosing = false;
        if (target?.name && isDatasetBasePath(window.location.pathname, DATASET_PREFIX, target.name)
            && await restoreDatasetBasePathState(target.name, isCurrentNavigation)) {
            return;
        }
    }
    const path = window.location.pathname;
    if (path === '/' && isSeparateFrontPageEnabled()) {
        await openFrontPage({ replace: true, isCurrentNavigation });
        return;
    }
    if (/^\/(?:admin\/)?front_page(?:\/|$)/.test(path)) return;
    const prefix = getPrefixFromPathname(path, DATASET_PREFIX);
    if (!prefix) return;

    const rawName = path.slice(prefix.length);
    const { name, deepLinkedRowId } = parseDeepLink(rawName);

    const parsed = parseTableQueryString(window.location.search);
    if (deepLinkedRowId) refreshCardArticleReturnViewport(name);
    applyParsedUrlState(name, parsed);

    const preserveCardReturn = deepLinkedRowId ? getCardArticleReturnToken(name) : null;
    // Pre-set cardView state to auto-open big card after data loads
    if (deepLinkedRowId) {
        setChosenDatasetView(name, ARTICLE_VIEW_KEY);
        setUnifiedTableState(name, {
            articleView: { collapsed: true, expandedId: deepLinkedRowId,
                ...(preserveCardReturn ? { returnView: "card" } : requestedView !== ARTICLE_VIEW_KEY && isRenderableDatasetView(requestedView)
                    ? { returnView: requestedView } : {}) }
        });
    } else {
        clearClosedArticleState(name);
    }

    await handle_all_navigation(name, custom_views, {
        skipUrlUpdate: true,
        isCurrentNavigation,
        forceReload: Boolean(deepLinkedRowId) || targetViewNeedsRender(name, parsed),
        ...(preserveCardReturn ? { preserveCardReturn } : {}),
    });
}

// A pending catalogue cannot canonicalize aliases. Resume from the address the
// person is still on when hydration succeeds, including repeated Back/Forward.
let pendingHistoryRestoration = false;
subscribeDatasetAccessRegistry(response => {
    if (!response || !pendingHistoryRestoration) return;
    pendingHistoryRestoration = false;
    void handleHistoryNavigation();
});

let historyRestorationGeneration = 0;
// Also used after Close pushes a list visit: it needs the same dirty, access,
// retained-view and superseded-navigation checks as a real history traversal.
export async function handleHistoryNavigation() {
    // Capture before the first await. Entry equality alone cannot distinguish
    // Back then Forward to the same entry while an older restoration is pending.
    const ownGeneration = ++historyRestorationGeneration;
    if (consumeHomeSearchHistoryNavigation()) return;
    let landedEntryId = history.state?.[HISTORY_ENTRY_ID] ?? null;
    const landedURL = window.location.href;
    let ownsDatasetEntry = false;
    const isLandedEntry = () => ownGeneration === historyRestorationGeneration
        && (ownsDatasetEntry || window.location.href === landedURL)
        && (history.state?.[HISTORY_ENTRY_ID] ?? null) === landedEntryId;
    // This must precede hydration, article restoration and the finally URL writer.
    if (await loadCustomRootFromHistory()) return;
    if (!isLandedEntry()) return;
    if (!hasDatasetAccessSnapshot()) {
        pendingHistoryRestoration = true;
        return;
    }
    // The article index owns its addresses unless a dataset answers to "articles" (K66).
    if (isPublicArticlesPath(window.location.pathname)) {
        const { restorePublicArticlesFromHistory } = await import('../../public_articles/public_articles_navigation.js');
        if (await restorePublicArticlesFromHistory({ isCurrentNavigation: isLandedEntry })) return;
    }
    // An entry the person has already left again is not ours to rewrite, so the
    // address owner below only speaks for the entry this restoration started on.
    let restoration;
    try {
        restoration = await restoreHistoryEntryState(isLandedEntry, () => {
            // Authorized dataset repairs replace this entry's query, view or
            // row path. Its identity and restoration generation stay current;
            // a newer history move or navigation-owned entry still cancels it.
            // Claim legacy entries before cleanup can assign an ID itself.
            landedEntryId = ensureHistoryEntryId();
            ownsDatasetEntry = true;
        });
    } finally {
        // Several restoration paths return before any navigation runs, including
        // the cached article return and the already-cleaned close. The address
        // and the browser tab still have to describe the entry the person landed
        // on, and the restored view may be a permitted fallback of the one the
        // entry asked for.
        if (!restoration?.articleAccessDenied && !restoration?.rowUnavailable && isLandedEntry()) {
            const wroteAddress = await updateDatasetAddress({ isCurrent: isLandedEntry });
            if (ownGeneration === historyRestorationGeneration && (wroteAddress || isLandedEntry())) {
                await updateBrowserTabTitle();
            }
        }
    }
}

window.addEventListener('popstate', handleHistoryNavigation);
