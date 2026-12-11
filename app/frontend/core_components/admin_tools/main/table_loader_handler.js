// table_loader_handler.js
// Loads admin-visible tables and coordinates the initial admin navigation state.
// Bridges table metadata, navigation helpers, and redirect/session state during admin tool startup.
// Exists to keep admin table-loading and first-open behavior out of generic navigation modules.

import { resolveRowAddress, rowBackingCollection } from "../../navigation/nav_engine/row_address_presentation.js";
import { recordApplicationAddressWrite, trackApplicationVisit } from "../../navigation/nav_engine/address_write_revision.js";
import { articlePresentation } from '../../../shared/article_presentations/contract_reader.js';
import { canOpenArticleView, requireArticleViewAccess } from '../../table_views/card_view/article_view_access.js';
import { isRenderableDatasetView, resolveDatasetViewSelectionTarget } from "../../table_views/dataset_view_registry.js";
import { claimImageFirstViewEntry, getImageFirstViewBackingView, handleImageFirstViewHistory, holdListingBehindLinkedArticle } from "../../navigation/nav_engine/image_first_view_history.js";
import { create_navigation_buttons } from '../../navigation/database_tree/nav_builder.js';
import {
    custom_views,
    ensure_private_custom_views_loaded,
} from '../../navigation/admin_and_user_tools/custom_view_reader.js';
import { initTabs, openNavTab } from '../../navigation/main_tabs/main_tab_printer.js';
import { endpoint_router } from '../../endpoints/endpoint_router.js';
import { DATASET_PREFIX, normalizePath } from '../../navigation/nav_engine/query_params.js';
import {
    primeDatasetAccessRegistry, beginDatasetAccessRefresh, isCurrentDatasetAccessRefresh,
    getDatasetAccessResponseGeneration, isAcceptedDatasetAccessSnapshot, subscribeDatasetAccessRegistry,
} from '../../navigation/nav_engine/dataset_access_registry.js';
import { getDatasetCatalogueRecoverySignal } from '../../pipeline/dataset_catalogue_transport.js';
import { setUnifiedTableState } from '../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js';
import { forgetOpenRow } from '../../state_stores/table_state_store.js';
import {
    forgetChosenDatasetView,
    getChosenDatasetView,
    setChosenDatasetView,
} from '../../state_stores/dataset_view_choice_saver.js';
import {
    setRedirectNotice,
    clearDatasetSelectionState,
    setSelectedDataset,
    getSelectedDataset,
} from '../../state_stores/dataset_selection_saver.js';
import { parseDeepLink, resolveTableName } from './table_loader_handler_helpers.js';
import { retainHistoryEntryAddress } from '../../navigation/nav_engine/history_entry_state.js';
import { isSeparateFrontPageEnabled, openFrontPage } from '../../front_page/front_page_navigation.js';
import { isPublicArticlesDocument } from '../../public_articles/public_articles_state.js';

// The page's first load forgets earlier visits; later loads in the same page --
// the one after signing in -- must keep what this visit has chosen.
let earlierVisitsForgotten = false;
let cancelPendingStart = null;

// If bootstrap fell back to static tabs after a 429, resume the requested view
// once from the recovered catalogue. Do not reopen it after navigation or logout.
function resumeStartWhenCatalogueReturns(forceReload, address, visit) {
    const recovery = getDatasetCatalogueRecoverySignal();
    if (!recovery || visit.signal.aborted || address !== window.location.href) return false;
    const stopView = subscribeDatasetAccessRegistry(response => {
        if (!response) return;
        visit.abort();
        if (address !== window.location.href) return;
        void load_tables({ forceReload, recoveredCatalogue: response }).then(loaded => {
            if (loaded && isCurrentDatasetAccessRefresh(getDatasetAccessResponseGeneration(loaded))) {
                return initTabs({ dataAlreadyLoaded: true, preloadedContentTablesResponse: loaded });
            }
        }).catch(error => console.warn('Could not restore dataset tabs:', error));
    });
    const cancel = () => visit.abort();
    visit.signal.addEventListener('abort', () => {
        stopView();
        recovery.removeEventListener('abort', cancel);
        cancelPendingStart = null;
    }, { once: true });
    recovery.addEventListener('abort', cancel);
    cancelPendingStart = cancel;
    return true;
}

/**
 * A fresh page shows what its address asks for -- a row or a view -- and
 * otherwise each dataset's own default view. Nothing carries over from an
 * earlier visit in this tab: the stored view also recorded that an article had
 * been left open, so such an article reopened on every later visit whatever
 * the dataset's default said. Within a visit the stored view still carries the
 * person's current choice from one render to the next, and the address keeps
 * it across a reload.
 *
 * Only this tab's own memory is forgotten (owner decision K143). The chosen
 * views and open rows live in the tab's session storage, so a tab opened beside
 * another never erases what that tab shows, and the sorting, filters and paging
 * that every tab shares stay as they are. The view in the cached address
 * parameters needs no forgetting: it lives only in the page's memory
 * (query_params.js), so a new page starts with none.
 *
 * A reload of an open article's own address is that reading continuing: when
 * `reloadedArticle` names the row this tab had open, the article's related tab
 * and scroll position are kept (forgetOpenRow in table_state_store.js).
 *
 * @param {Iterable<string>} datasetNames
 * @param {{datasetName: string, rowId: string}|null} [reloadedArticle]
 */
function forgetViewsFromEarlierVisits(datasetNames, reloadedArticle = null) {
    if (earlierVisitsForgotten) {
        return;
    }
    earlierVisitsForgotten = true;
    for (const datasetName of datasetNames) {
        forgetChosenDatasetView(datasetName);
        forgetOpenRow(datasetName, datasetName === reloadedArticle?.datasetName ? reloadedArticle.rowId : null);
    }
}

export function resetEarlierVisitForgettingForTests() {
    earlierVisitsForgotten = false;
}

/**
 * Lataa taululistan, luo navigointipainikkeet ja avaa oikean näkymän.
 * 1) Jos tullaan URL:lla /{taulu}, se voittaa kaiken muun.
 * 2) Muuten katsotaan localStorage.
 * 3) Ellei kumpikaan tuota tulosta, avataan oletustaulu.
 */
export async function load_tables(options = {}) {
    cancelPendingStart?.();
    const { forceReload = false, recoveredCatalogue } = options;

    const accessGeneration = recoveredCatalogue
        ? getDatasetAccessResponseGeneration(recoveredCatalogue) : beginDatasetAccessRefresh();
    if (recoveredCatalogue && !isAcceptedDatasetAccessSnapshot(accessGeneration)) return null;
    const startAddress = window.location.href;
    const visit = trackApplicationVisit();
    let awaitingRecovery = false;
    let releaseLanding = null;
    let releaseListMedia = null;
    try {
        // Haetaan taululista palvelimelta
        const result_from_server = recoveredCatalogue || await endpoint_router('fetchContentTables');
        const array_of_grouped_tables = result_from_server?.datasets || []; // esim. [{ dataset_name: 'users' }, ...]
        if (!recoveredCatalogue && !primeDatasetAccessRegistry(result_from_server, accessGeneration)) return null;
        await ensure_private_custom_views_loaded();
        if (!isCurrentDatasetAccessRefresh(accessGeneration)) return null;

        // Luodaan sovelluksen "näkymä"-painikkeet (await: admin_tools-puu renderöidään async)
        await create_navigation_buttons(custom_views);
        if (!isCurrentDatasetAccessRefresh(accessGeneration)) return null;

        // Koonti: kaikki taulut + custom-näkymät samaan joukkoon
        const set_of_every_table_and_view_name = new Set();
        custom_views.forEach((view) => {
            if (view.name !== 'front_page') set_of_every_table_and_view_name.add(view.name);
        });
        array_of_grouped_tables.forEach((table) =>
            table.dataset_name !== 'front_page' && set_of_every_table_and_view_name.add(table.dataset_name)
        );

        // The server answered with its article index (K66): the application takes that list over.
        if (isPublicArticlesDocument()) {
            const articleIndex = await import('../../public_articles/public_articles_navigation.js');
            if (articleIndex.isPublicArticlesLanding()) {
                await articleIndex.openPublicArticlesLanding({ isCurrentNavigation: () => isCurrentDatasetAccessRefresh(accessGeneration) });
                return result_from_server;
            }
        }

        /* ----------------------------------------------------------
           1) Tarkistetaan, tultiinko deep-linkillä /{taulu} tai /{taulu}/{id}
        ---------------------------------------------------------- */
        const current_pathname = normalizePath(window.location.pathname);
        const isLandingOnFrontpage = current_pathname === '/' || current_pathname === '';

        const deepLink = parseDeepLink(current_pathname, DATASET_PREFIX);
        let deepLinkedName = deepLink.tableName;
        let deepLinkedRowId = deepLink.rowId;
        if (/^\/(?:admin\/)?front_page(?:\/|$)/.test(current_pathname)) {
            deepLinkedName = 'front_page';
        }

        // Validate deep-linked row ID against available tables
        if (deepLinkedRowId && deepLinkedName && deepLinkedName !== 'front_page' && !set_of_every_table_and_view_name.has(deepLinkedName)) {
            deepLinkedRowId = null;
            deepLinkedName = null;
        }

        const resolution = resolveTableName({
            deepLinkedName,
            storedName: getSelectedDataset(),
            availableNames: set_of_every_table_and_view_name,
            tables: array_of_grouped_tables,
            customViews: custom_views,
            isLandingOnFrontpage,
            tabOrder: result_from_server?.tab_order || [],
            separateFrontPage: isSeparateFrontPageEnabled(),
        });

        let resolved_table_name = resolution.resolvedName;

        if (resolution.deepLinkInvalid) {
            try {
                setRedirectNotice({ datasetName: deepLink.tableName, reason: 'missing' });
            } catch (storageError) {
                console.warn('dataset redirect notice storage failed', storageError);
            }
            try {
                clearDatasetSelectionState();
            } catch (storageError) {
                console.warn('dataset redirect storage cleanup failed', storageError);
            }
            if (!isLandingOnFrontpage) {
                recordApplicationAddressWrite();
                window.history.replaceState({}, '', '/');
            }
        }

        if (resolved_table_name === 'front_page') {
            forgetViewsFromEarlierVisits(set_of_every_table_and_view_name);
            await openFrontPage({ replace: true, forceReload,
                isCurrentNavigation: () => isCurrentDatasetAccessRefresh(accessGeneration) });
            return result_from_server;
        }

        // The image-first route owns its row and never restored the ordinary
        // article's reading position, so only an ordinary article row counts.
        const requestedArticleView = resolveDatasetViewSelectionTarget(new URLSearchParams(location.search).get('view'));
        const initialAddress = window.location.href;
        const isLandingCurrent = () => isCurrentDatasetAccessRefresh(accessGeneration) && window.location.href === initialAddress;
        const rowChoice = deepLinkedRowId
            ? await resolveRowAddress(resolved_table_name, deepLinkedRowId, requestedArticleView, isLandingCurrent) : null;
        if (!isLandingCurrent()) return result_from_server;
        const rowUnavailable = ["failed", "stale", "not_found"].includes(rowChoice?.status);
        const articleDenied = rowChoice ? rowChoice.status === "denied"
            : Boolean(articlePresentation(requestedArticleView)) && !canOpenArticleView(requestedArticleView);
        const keepRowAddress = articleDenied || rowUnavailable;
        if (keepRowAddress) {
            retainHistoryEntryAddress();
            if (articleDenied && !rowChoice) requireArticleViewAccess(requestedArticleView);
            // A restored address may not replace a mounted collection. A cold
            // bookmark still loads its ordinary collection, with the notice above.
            const mountedRoot = document.getElementById(getSelectedDataset() + '_container');
            if (articleDenied && mountedRoot?.querySelector('.tab-content-body') && !mountedRoot.classList.contains('hidden')) return result_from_server;
            deepLinkedRowId = null;
        }
        if (resolved_table_name) {
            setSelectedDataset(resolved_table_name);
        } else if (!isLandingOnFrontpage) {
            // no-op: stored name was invalid, resolution handled it
        } else {
            clearDatasetSelectionState();
        }

        const opensImageFirst = Boolean(deepLinkedRowId) && articlePresentation(rowChoice?.viewKey)?.host === "image_modal";
        const reloadedArticle = resolved_table_name && deepLinkedRowId && !opensImageFirst
            ? { datasetName: resolved_table_name, rowId: deepLinkedRowId }
            : null;
        forgetViewsFromEarlierVisits(set_of_every_table_and_view_name, reloadedArticle);

        /* ----------------------------------------------------------
           Lopuksi avataan oikea välilehti
        ---------------------------------------------------------- */
        if (resolved_table_name) {
            // If a deep-linked row ID is present, pre-set cardView state
            // so table_refresh_unified auto-opens the big card after data loads
            if (deepLinkedRowId && !opensImageFirst) {
                setChosenDatasetView(resolved_table_name, "article_view");
                setUnifiedTableState(resolved_table_name, {
                    articleView: { collapsed: true, expandedId: deepLinkedRowId,
                        returnView: requestedArticleView !== "article_view" && isRenderableDatasetView(requestedArticleView) ? requestedArticleView : "card" }
                });
            }
            // A row its dataset opens image-first owns the entry it lands on, also
            // when the address does not name that view (a shared link, a search
            // result). The list behind it loads and settles as usual, but leaves
            // this address alone until the article has opened or given up.
            releaseLanding = opensImageFirst ? claimImageFirstViewEntry() : null;
            // The image-first route owns its row. The backing dataset must not
            // also auto-open the ordinary article or overwrite the IFAV URL.
            const targetURL = window.location.href;
            const initialParams = new URLSearchParams(window.location.search);
            if (keepRowAddress) {
                const backing = rowBackingCollection(resolved_table_name, requestedArticleView);
                if (!backing) return result_from_server;
                setChosenDatasetView(resolved_table_name, backing);
                initialParams.set("view", backing);
                setUnifiedTableState(resolved_table_name, {
                    articleView: { collapsed: false, expandedId: null,
                        pendingAutoOpenFirstRenderedResult: false, pendingAutoOpenFirstSearchResult: false },
                });
            } else if (!deepLinkedRowId) {
                const requestedView = initialParams.get("view");
                const explicitView = resolveDatasetViewSelectionTarget(requestedView);
                if (!articleDenied && requestedView && isRenderableDatasetView(explicitView)
                    && getChosenDatasetView(resolved_table_name) !== explicitView) {
                    setChosenDatasetView(resolved_table_name, explicitView);
                }
            }
            if (opensImageFirst) {
                const backingView = getImageFirstViewBackingView();
                setChosenDatasetView(resolved_table_name, backingView);
                initialParams.set("view", backingView);
            }
            // An image-first article covers the whole list it opens over: the list's
            // pictures and cover wait until it closes (background_media_hold.js).
            releaseListMedia = opensImageFirst ? holdListingBehindLinkedArticle() : null;
            // The landing (or an access refresh) describes the entry the browser already shows: replace it, so Back
            // gains no extra step and the Forward entries survive (G5: Back to a dataset, then Forward).
            const navigation = await openNavTab(resolved_table_name, {
                skipUrlUpdate: keepRowAddress || isLandingOnFrontpage || Boolean(deepLinkedRowId),
                forceReload: forceReload || rowUnavailable,
                replaceUrl: true,
                ...((opensImageFirst || keepRowAddress) ? { replacementParams: Object.fromEntries(initialParams) } : {}),
            });
            if (opensImageFirst && !navigation?.abort && isCurrentDatasetAccessRefresh(accessGeneration)
                && window.location.href === targetURL) {
                await handleImageFirstViewHistory({
                    tableName: resolved_table_name, rowId: deepLinkedRowId, viewKey: rowChoice.viewKey,
                    isCurrentNavigation: () => isCurrentDatasetAccessRefresh(accessGeneration)
                        && window.location.href === targetURL,
                });
            }
        }

        return result_from_server;
    } catch (error) {
        if (error?.isRateLimited && isCurrentDatasetAccessRefresh(accessGeneration) && !recoveredCatalogue) {
            awaitingRecovery = resumeStartWhenCatalogueReturns(forceReload, startAddress, visit);
        }
        console.warn("Error in load_tables:", error);
        return null;
    } finally {
        // An opened article owns its entry by being open; nothing else keeps the claim.
        releaseLanding?.();
        // Without an open article nothing covers the list; an open one releases on close.
        releaseListMedia?.();
        if (!awaitingRecovery) visit.abort();
    }
}
