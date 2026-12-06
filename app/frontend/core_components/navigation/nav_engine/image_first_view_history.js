// image_first_view_history.js
// Owns the single active image-first article's browser-history identity.
// Bridges the shared URL writer, navigation permission pipeline and modal lifecycle.
// Exists so Back leaves this view and Forward restores its selected row and image.

import { recordApplicationAddressWrite } from "./address_write_revision.js";
import { requireArticleViewAccess } from '../../table_views/card_view/article_view_access.js';
import { HISTORY_ENTRY_ID, ensureHistoryEntryId, writeHistoryEntry, retainHistoryEntryAddress, isHistoryEntryAddressRetained } from "./history_entry_state.js";
import { articlePresentation } from "../../../shared/article_presentations/contract_reader.js";
import { IMAGE_FIRST_VIEW_KEY, CARD_VIEW_KEY, ARTICLE_VIEW_KEY, isRenderableDatasetView } from "../../table_views/dataset_view_registry.js";
import { subscribeDatasetAccessRegistry, hasDatasetAccessSnapshot, canReadDatasetFromRegistry } from "./dataset_access_registry.js";
import { acquire, release } from "../../../reusable_components/background_media_hold.js";
import { isAddressOfRow } from "./row_address_path.js";
import { announceImageFirstArticle } from "./image_first_article_presence.js";

export const IMAGE_FIRST_HISTORY_KEY = "imageFirstView";
let generation = 0;
// The newest opening that has begun. A close also moves `generation` on, so that
// alone cannot tell "a newer opening took over" from "this opening was closed".
let latestOpening = 0;
let activeView = null;
let closingReturn = null;
let pendingTableName = null;
let landingClaim = null;

function opensInImageModal(viewKey) {
    return articlePresentation(viewKey)?.host === "image_modal";
}

export function isImageFirstViewURL() {
    return opensInImageModal(new URL(location.href).searchParams.get("view"));
}

function currentIdentity() {
    return { entryId: history.state?.[HISTORY_ENTRY_ID] ?? null, url: location.href };
}

function identityMatches(identity) {
    return identity?.url === location.href
        && identity.entryId === (history.state?.[HISTORY_ENTRY_ID] ?? null);
}

// A link landing on an image-first article holds the listing's pictures and the
// section cover behind it (background_media_hold.js) until the article closes.
const LINKED_ARTICLE_LANDING_HOLD = "linked_article_landing";
const IMAGE_FIRST_ARTICLE_OPEN_CLASS = "image-first-article-open";
let landingHoldsListing = false;

/**
 * Holds the background media of the listing a linked image-first article opens over.
 * Returns the landing's own release: it lets go only when no article ended up open,
 * because an open one releases the hold as it closes.
 */
export function holdListingBehindLinkedArticle() {
    acquire(LINKED_ARTICLE_LANDING_HOLD);
    landingHoldsListing = true;
    return () => {
        if (!activeView) releaseLandingListingHold();
    };
}

function releaseLandingListingHold() {
    if (!landingHoldsListing) return;
    landingHoldsListing = false;
    release(LINKED_ARTICLE_LANDING_HOLD);
}

/**
 * Claims the entry an image-first article is about to open on, before the list
 * behind it loads. A row address need not name the view (a shared link, a search
 * result), so the address alone cannot say that the article owns it.
 *
 * The entry gets its identity here: the list's own controls would otherwise give
 * it one later, and the opening compares the identity it started with.
 * The claim ends when it is released, and by itself as soon as the entry or its
 * address is no longer the claimed one.
 *
 * @returns {() => void} Releases this claim; a newer claim is left alone.
 */
export function claimImageFirstViewEntry() {
    ensureHistoryEntryId();
    const claim = currentIdentity();
    landingClaim = claim;
    return () => {
        if (landingClaim === claim) landingClaim = null;
    };
}

/**
 * Tells whether an image-first article owns the current history entry: it is
 * landing on it or is open on it. The dataset behind the article keeps working,
 * but its address writers must not replace this entry's address with the list's.
 * This is a recorded fact, not a reading of the address: a kept, refused address
 * that names the view is not owned, and a plain row address being opened is.
 */
export function imageFirstViewOwnsEntry() {
    return identityMatches(landingClaim)
        || (activeView !== null && activeView.entryId === (history.state?.[HISTORY_ENTRY_ID] ?? null));
}

function validOrigin(origin) {
    if (!origin || typeof origin.url !== "string") return null;
    try {
        return new URL(origin.url).origin === location.origin ? origin : null;
    } catch {
        return null;
    }
}

function readTarget(tableName, rowId, viewKey) {
    if (!opensInImageModal(viewKey) || !tableName || !/^\d+$/.test(String(rowId))) return null;
    const saved = history.state?.[IMAGE_FIRST_HISTORY_KEY];
    const matches = saved?.dataset === tableName && String(saved.rowId) === String(rowId);
    return {
        dataset: tableName, rowId: String(rowId),
        image: new URLSearchParams(location.hash.slice(1)).get("image") || "",
        origin: matches ? validOrigin(saved.origin) : null,
        scroll: matches && Number.isFinite(saved.scroll) ? Math.max(0, saved.scroll) : 0,
        // A standalone address without history state can name a text-only
        // choice. Existing state must match this row; another row's mark never
        // turns a photo-click restoration into a text-only presentation.
        presentationChoice: matches ? saved.presentationChoice === true
            : !saved && !new URLSearchParams(location.hash.slice(1)).has("image"),
    };
}

function captureOrigin(tableName) {
    const root = document.getElementById(tableName + "_container");
    return {
        ...currentIdentity(),
        view: root?.querySelector(".tab_parts_container")?.dataset.view || null,
    };
}

/** Uses the existing permission and dirty stages without navigating the backing dataset. */
export async function authorizeImageFirstView(tableName, isCurrent, onAccessDenied, viewKey = IMAGE_FIRST_VIEW_KEY) {
    const { runNavigationPipeline } = await import("../../pipeline/navigation_pipeline.js");
    if (!isCurrent()) return false;
    // Page's presentation right follows its catalogue scope (production: tableless, granted globally), which the
    // viewer's route list already answers here. The dataset boundary is the server's: get_results checks the same
    // shared rule plus /api/get-results, so no dataset-scoped client call can disagree with it.
    if (!requireArticleViewAccess(viewKey)) {
        onAccessDenied?.();
        return false;
    }
    const result = await runNavigationPipeline({
        // This view owns its own address, including its row and image; only the
        // permission and dirty stages are borrowed here.
        name: tableName, skip: ["urlUpdate", "datasetAddress"], isCurrentNavigation: isCurrent,
        canRestoreMountedView: () => true, _performNavigationCore: () => {},
    });
    return !result?.abort && isCurrent();
}

/**
 * Captures an opening intent; asynchronous media/row work cannot outlive its URL.
 * `presentationChoice` marks an open chosen in the view picker's split button; the
 * mark is kept in the entry's history state so reload and Forward keep it.
 */
export function beginImageFirstViewOpen({ tableName, rowId, listPath, restoring = false, isCurrent = () => true,
    viewKey = IMAGE_FIRST_VIEW_KEY, presentationChoice = false, search }) {
    const initial = currentIdentity();
    const ownGeneration = ++generation;
    latestOpening = ownGeneration;
    pendingTableName = tableName;
    const target = restoring ? readTarget(tableName, rowId, viewKey) : null;
    const chosen = Boolean(presentationChoice || target?.presentationChoice);
    const origin = restoring ? target?.origin : (isImageFirstViewURL()
        ? validOrigin(history.state?.[IMAGE_FIRST_HISTORY_KEY]?.origin)
        : captureOrigin(tableName));
    // Once the open view's close has begun, nothing begun on its own entry may take
    // it over: a record still loading (Escape during Next) or one asked for during
    // the exit would otherwise be handed over into a view that is leaving. The
    // close's end then ends these openings for good (imageFirstViewDidClose). An
    // opening on another entry (Back to an earlier article during the exit) is the
    // reader's next step and still opens, as a fresh view (card_image_modal.js).
    const takesOverClosingView = () => activeView?.isClosing?.() === true
        && activeView.entryId === initial.entryId;
    const canCommit = () => generation === ownGeneration && !takesOverClosingView()
        && identityMatches(initial) && isCurrent();
    let committedView = null;
    return {
        isCurrent: canCommit,
        // After commit: this opening's own view is still the open one. A record
        // handoff keeps the history entry but replaces the view, so the entry
        // identity alone cannot tell the two records apart.
        isOpen: () => committedView !== null && activeView === committedView,
        // No newer opening has started since this one; its address writes would
        // otherwise invalidate that pending opening's captured identity.
        isLatest: () => generation === ownGeneration,
        image: target?.image || "",
        presentationChoice: chosen,
        commit(image) {
            if (!canCommit() || !/^\d+$/.test(String(rowId))) return null;
            // This is the last pending-request check. The following synchronous
            // writes finish this opening; do not recheck its revision afterward.
            // They still invalidate every other pending activation in this tab.
            // Assign the source's identity only after authorization/media work
            // succeeds; even an ID-only replace would mutate a denied restore.
            if (origin && !origin.entryId && identityMatches(origin)) origin.entryId = ensureHistoryEntryId();
            // A landing or a restored entry keeps the readable address it already has
            // ("/{dataset}/{id}-{words}"): that is the address the site publishes, and a
            // reload of it needs no redirect. A new opening builds the row's plain address.
            const datasetPath = listPath.replace(/\/$/, "");
            const keepsOwnPath = restoring && isAddressOfRow(location.pathname, datasetPath, rowId);
            const url = new URL(keepsOwnPath ? location.pathname : datasetPath + "/" + rowId, location.origin);
            url.search = search ?? location.search;
            url.searchParams.set("view", viewKey);
            if (image) url.hash = new URLSearchParams({ image }).toString();
            const saved = { dataset: tableName, rowId: String(rowId), viewKey, backingView: getImageFirstViewBackingView(), image: image || "", origin, scroll: target?.scroll || 0,
                ...(chosen ? { presentationChoice: true } : {}) };
            const entryId = writeHistoryEntry(url.pathname + url.search + url.hash,
                { [IMAGE_FIRST_HISTORY_KEY]: saved }, { replace: restoring || isImageFirstViewURL() });
            activeView?.cleanup?.();
            pendingTableName = null;
            closingReturn = null;
            const holdsBackground = articlePresentation(viewKey)?.background_media_hold === true;
            let cleaned = false;
            if (holdsBackground) acquire('cifav');
            const root = document.getElementById(tableName + "_container");
            // An image-first row change replaces the overlay, but keeps its original article.
            let sourceArticle = null;
            if (origin?.view === ARTICLE_VIEW_KEY) {
                sourceArticle = activeView?.root === root && activeView?.origin?.entryId === origin.entryId
                    ? activeView.sourceArticle : root?.querySelector(".active_row_article");
            }
            // The article's title is the page's only main heading while it covers
            // the listing: the section hero behind it is hidden (filterbar_layout.css).
            root?.classList.add(IMAGE_FIRST_ARTICLE_OPEN_CLASS);
            activeView = {
                entryId, origin, tableName, root, sourceArticle,
                close: null, modal: null,
                // Close can be followed by navigation cleanup for the same entry.
                cleanup() {
                    if (cleaned) return;
                    cleaned = true;
                    root?.classList.remove(IMAGE_FIRST_ARTICLE_OPEN_CLASS);
                    if (holdsBackground) release('cifav');
                },
            };
            committedView = activeView;
            return entryId;
        },
    };
}

export function attachImageFirstView(entryId, modalResult) {
    if (activeView?.entryId !== entryId) return;
    activeView.close = modalResult?.close;
    activeView.modal = modalResult?.modal;
    activeView.isClosing = modalResult?.isClosing;
    const body = modalResult?.modal?.querySelector(":scope > .modal_body");
    if (!body) return;
    const savedScroll = history.state?.[IMAGE_FIRST_HISTORY_KEY]?.scroll || 0;
    let restoringScroll = savedScroll > 0;
    let restoreFrame = null;
    body.scrollTop = savedScroll;
    const rememberScroll = () => {
        if (restoringScroll || isHistoryEntryAddressRetained() || activeView?.entryId !== entryId || history.state?.[HISTORY_ENTRY_ID] !== entryId) return;
        recordApplicationAddressWrite();
        history.replaceState({ ...history.state, [IMAGE_FIRST_HISTORY_KEY]: {
            ...history.state[IMAGE_FIRST_HISTORY_KEY], scroll: body.scrollTop,
        } }, "", location.href);
    };
    body.addEventListener("scroll", rememberScroll, { passive: true });
    const cancelScrollRestore = () => {
        restoringScroll = false;
        if (restoreFrame !== null) cancelAnimationFrame(restoreFrame);
    };
    const inputEvents = ["wheel", "touchstart", "pointerdown", "keydown"];
    inputEvents.forEach(type => body.addEventListener(type, cancelScrollRestore, { passive: true }));
    if (restoringScroll) {
        // The entrance transform temporarily reduces scrollable overflow.
        // Restore once it finishes; ignore its transient clamp, not user input.
        Promise.resolve(modalResult.whenReady).then(() => {
            if (!restoringScroll || isHistoryEntryAddressRetained() || activeView?.entryId !== entryId) return;
            restoreFrame = requestAnimationFrame(() => {
                if (!restoringScroll || isHistoryEntryAddressRetained() || activeView?.entryId !== entryId
                    || history.state?.[HISTORY_ENTRY_ID] !== entryId) return;
                body.scrollTop = savedScroll;
                restoringScroll = false;
                rememberScroll();
            });
        });
    }
    const cleanup = activeView.cleanup;
    activeView.cleanup = () => {
        cleanup();
        cancelScrollRestore();
        body.removeEventListener("scroll", rememberScroll);
        inputEvents.forEach(type => body.removeEventListener(type, cancelScrollRestore));
    };
}

export function updateImageFirstViewImage(entryId, image) {
    if (activeView?.entryId !== entryId || history.state?.[HISTORY_ENTRY_ID] !== entryId || !isImageFirstViewURL()) return;
    const saved = history.state[IMAGE_FIRST_HISTORY_KEY];
    const url = new URL(location.href);
    url.hash = image ? new URLSearchParams({ image }).toString() : "";
    writeHistoryEntry(url.pathname + url.search + url.hash,
        { [IMAGE_FIRST_HISTORY_KEY]: { ...saved, image: image || "" } }, { replace: true });
}

/**
 * Called after any user modal close (button, Escape or backdrop). Says whether
 * this was the view's own close: false when a navigation (Back, another record,
 * access taken away) had already taken the view over and closed it, or when the
 * reader has meanwhile moved to another history entry whose restoration is still
 * pending (Back to an earlier row during the exit).
 */
export function imageFirstViewDidClose(entryId) {
    if (activeView?.entryId !== entryId) return false;
    // The listing behind a linked article may show its pictures now.
    releaseLandingListingHold();
    const closed = activeView;
    closed.cleanup?.();
    closingReturn = closed;
    activeView = null;
    generation += 1;
    if (history.state?.[HISTORY_ENTRY_ID] !== entryId || !isImageFirstViewURL()) return false;
    if (closed.origin?.entryId) {
        history.back();
    } else {
        // A standalone bookmark has no in-app source entry to traverse.
        const url = new URL(location.href);
        url.pathname = url.pathname.replace(/\/\d+(?:-[^/]*)?\/?$/, "");
        url.searchParams.set("view", getImageFirstViewBackingView());
        url.hash = "";
        writeHistoryEntry(url.pathname + url.search, {}, { replace: true });
        window.dispatchEvent(new PopStateEvent("popstate", { state: history.state }));
    }
    return true;
}

function closeForNavigation() {
    releaseLandingListingHold();
    const previous = activeView || closingReturn;
    activeView = null;
    closingReturn = null;
    pendingTableName = null;
    generation += 1;
    previous?.cleanup?.();
    previous?.close?.({ immediate: true });
    previous?.modal?.querySelectorAll(".image_first_view").forEach(node => node.remove());
    // Not every such close ends in a history restoration (access taken away, for one),
    // so whoever names the article on screen is told here.
    if (previous) announceImageFirstArticle(previous.tableName);
    return previous;
}

// Access invalidation must release protected hidden modal contents, not just references.
subscribeDatasetAccessRegistry(() => {
    const dataset = pendingTableName || activeView?.tableName;
    if (!hasDatasetAccessSnapshot()
        || (dataset && canReadDatasetFromRegistry(dataset) !== true)) {
        closeForNavigation();
    }
});

export function getImageFirstViewBackingView() {
    const saved = history.state?.[IMAGE_FIRST_HISTORY_KEY];
    const view = validOrigin(saved?.origin)?.view || saved?.backingView || new URL(location.href).searchParams.get("view");
    return view !== ARTICLE_VIEW_KEY && isRenderableDatasetView(view) ? view : CARD_VIEW_KEY;
}

function returnFromUnavailableImageFirstView(target) {
    closeForNavigation();
    const url = target.origin ? new URL(target.origin.url) : new URL(location.href);
    if (!target.origin) {
        url.pathname = url.pathname.replace(/\/\d+(?:-[^/]*)?\/?$/, "");
        url.searchParams.set("view", getImageFirstViewBackingView());
        url.hash = "";
    }
    writeHistoryEntry(url.pathname + url.search + url.hash, {}, { replace: true });
    window.dispatchEvent(new PopStateEvent("popstate", { state: history.state }));
}

/** Returns a denial result, or true when IFAV fully owns this transition. */
export async function handleImageFirstViewHistory({ tableName, rowId, isCurrentNavigation = () => true,
    viewKey = new URL(location.href).searchParams.get("view") } = {}) {
    const target = readTarget(tableName, rowId, viewKey);
    if (target) {
        if (!isCurrentNavigation()) return true;
        if (!requireArticleViewAccess(viewKey)) {
            retainHistoryEntryAddress();
            return { articleAccessDenied: true };
        }
        const expected = currentIdentity();
        const { openImageFirstView } = await import("../../table_views/card_view/image_first_view_opener.js");
        const isCurrent = () => identityMatches(expected) && isCurrentNavigation();
        if (!isCurrent()) return true;
        let articleAccessDenied = false;
        // Only this handler's own opening may conclude that the row cannot be shown.
        // When the person opens another record while this one is loading (a click on
        // a card behind a slow landing), that newer opening decides what is shown;
        // returning to the list here would cancel it as well.
        let isNewestOpening = () => true;
        try {
            const opening = openImageFirstView({
                tableName, rowItem: { id: target.rowId }, restoringHistory: true, isCurrent, presentationChoice: target.presentationChoice,
                viewKey,
                onAccessDenied: () => {
                    if (!isCurrent()) return;
                    articleAccessDenied = true;
                    retainHistoryEntryAddress();
                },
            });
            // The opener begins its opening before its first wait.
            const ownOpening = latestOpening;
            isNewestOpening = () => latestOpening === ownOpening;
            const result = await opening;
            if (articleAccessDenied) return { articleAccessDenied: true };
            if (!result && isNewestOpening() && isCurrent()) returnFromUnavailableImageFirstView(target);
        } catch (error) {
            if (isNewestOpening() && isCurrent()) returnFromUnavailableImageFirstView(target);
            console.warn("image-first history restore unavailable", error?.message || error);
        }
        return true;
    }
    const previous = closeForNavigation();
    if (!previous || !identityMatches(previous.origin)) return false;
    const root = previous.root;
    const retained = root?.isConnected && !root.classList.contains("hidden")
        && root === document.getElementById(previous.tableName + "_container")
        && root.querySelector(".tab_parts_container")?.dataset.view === previous.origin.view;
    if (!retained || previous.origin.view !== ARTICLE_VIEW_KEY || viewKey !== ARTICLE_VIEW_KEY
        || tableName !== previous.tableName || rowId == null) return Boolean(retained);
    const article = previous.sourceArticle;
    if (!article || root.querySelector(".active_row_article") !== article
        || article._table_name !== tableName || String(article._row?.id) !== String(rowId)) return false;
    const stillHere = () => isCurrentNavigation() && identityMatches(previous.origin)
        && root.isConnected && root.contains(article) && !root.classList.contains("hidden")
        && canReadDatasetFromRegistry(tableName) === true;
    if (stillHere()) await article._resumeInlineImages?.(stillHere);
    return true;
}
