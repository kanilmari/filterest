// public_articles_navigation.js
// Opens the article index inside the application: from its own address, the menu, its links and Back/Forward (K66).
// Bridges the navigation engine, the history entry owner, the image-first history and the index view.
// A dataset or alias named "articles" keeps its addresses; anything the application cannot open loads as a page.

import { handle_all_navigation } from "../navigation/nav_engine/navigation_handler.js";
import { custom_views } from "../navigation/admin_and_user_tools/custom_view_reader.js";
import { writeHistoryEntry } from "../navigation/nav_engine/history_entry_state.js";
import { updateBrowserTabTitle } from "../navigation/nav_engine/browser_tab_title_writer.js";
import { resolveDataset } from "../navigation/nav_engine/dataset_access_registry.js";
import { handleImageFirstViewHistory } from "../navigation/nav_engine/image_first_view_history.js";
import { articleIndexAddress } from "../navigation/navbar/navbar_all_articles_link.js";
import { fetchPublicArticlesPage, createPublicArticlesHead } from "./public_articles_document.js";
import {
    currentPublicArticlesAddress, isPublicArticlesDocument, isPublicArticlesPath, publicArticlesOwnsEntry, setPublicArticlesShown,
} from "./public_articles_state.js";
import {
    PUBLIC_ARTICLES_CONTAINER_ID, PUBLIC_ARTICLES_VIEW, configurePublicArticlesView, isPublicArticlesViewShown,
    setPublicArticlesPageToRender, showPublicArticlesPage,
} from "./public_articles_view.js";

// A list that has not answered by then loads as an ordinary page instead.
export const PUBLIC_ARTICLES_FETCH_TIMEOUT_MS = 10000;

let openGeneration = 0;
let head = null;
let entering = false;

export { isPublicArticlesPath };

/**
 * Whether the article index owns /articles here: false when a dataset or alias the
 * visitor can read answers to "articles" (it keeps its addresses, as on the server),
 * null while the catalogue is not known yet.
 */
export function publicArticlesRouteIsOurs() {
    const entry = resolveDataset({ name: "articles" });
    if (entry.status === "not_ready") return null;
    return entry.status !== "found";
}

/** The same list in `language`, when that language has addresses of its own (the menu link's rule, articleIndexAddress). */
export function withPublicArticlesLanguage(address, language) {
    const url = new URL(address, window.location.origin);
    const own = new URL(articleIndexAddress(language), window.location.origin).searchParams.get("lang");
    if (own) url.searchParams.set("lang", own);
    return url.pathname + url.search;
}

function withTimeout(promise, controller) {
    const timer = setTimeout(() => controller.abort(), PUBLIC_ARTICLES_FETCH_TIMEOUT_MS);
    return promise.finally(() => clearTimeout(timer));
}

/**
 * Shows `page`: in place while the view is on screen (paging, language), otherwise
 * through the navigation engine with the page already fetched, so the screen is
 * never left empty while the list loads. `history` is "push", "replace" or "none".
 */
async function show(page, { history, direct = false, isCurrent = () => true }) {
    const container = document.getElementById(PUBLIC_ARTICLES_CONTAINER_ID);
    if (container && isPublicArticlesViewShown() && !direct) {
        showPublicArticlesPage(container, page);
    } else {
        // Taken before the navigation hides the view the reader comes from.
        head = head || createPublicArticlesHead({ direct });
        setPublicArticlesPageToRender(page);
        entering = true;
        let result;
        try {
            result = await handle_all_navigation(PUBLIC_ARTICLES_VIEW, custom_views, {
                skipUrlUpdate: true, forceReload: true, isCurrentNavigation: isCurrent,
            });
        } finally {
            entering = false;
        }
        if (result?.abort || !isPublicArticlesViewShown()) return result || { abort: true };
    }
    if (!isCurrent()) return { abort: true };
    // The same address again replaces its entry, so Back never steps through an identical list.
    if (history !== "none") {
        writeHistoryEntry(page.address, {}, { replace: history === "replace" || page.address === currentPublicArticlesAddress() });
    }
    if (!direct) head?.apply(page.head);
    setPublicArticlesShown({ address: page.address, title: page.title });
    void updateBrowserTabTitle();
    return { abort: false };
}

/**
 * Opens an index address in the application. The list is the server's own answer for
 * that address; if it does not come, or is no article index, the browser loads the address.
 * An answer that arrives after the reader has gone elsewhere (another history entry, a
 * newer open, `isCurrentNavigation` false) changes nothing.
 */
export async function openPublicArticles(address, { history = "push", isCurrentNavigation = () => true } = {}) {
    // The list on screen asked for again: nothing to fetch and no new entry, and an
    // open still on its way for another list is no longer wanted.
    if (history === "push" && address === currentPublicArticlesAddress() && publicArticlesOwnsEntry() && isPublicArticlesViewShown()) {
        openGeneration += 1;
        return { abort: false };
    }
    const generation = ++openGeneration;
    const startedAt = window.location.href;
    const isCurrent = () => generation === openGeneration && window.location.href === startedAt && isCurrentNavigation();
    const controller = new AbortController();
    let page;
    try {
        page = await withTimeout(fetchPublicArticlesPage(address, { signal: controller.signal }), controller);
    } catch {
        if (isCurrent()) window.location.assign(address);
        return { abort: true };
    }
    if (!isCurrent()) return { abort: true };
    return show(page, { history, isCurrent });
}

/** True when this document is the server's article index (its list marker), which the application takes over. */
export function isPublicArticlesLanding() {
    return isPublicArticlesDocument() && !isPublicArticlesViewShown();
}

/**
 * Takes over the server's list of this document. No request: the list on screen is
 * the one shown. The startup guard keeps the server's list in sight until then
 * (data-shell-boot-article="held") and is told once the view is on screen.
 */
export async function openPublicArticlesLanding({ isCurrentNavigation = () => true } = {}) {
    const list = document.querySelector("[data-public-articles]");
    const page = { address: currentPublicArticlesAddress(), title: document.title, lang: document.documentElement.lang || "", list, head: [] };
    const result = await show(page, { history: "none", direct: true, isCurrent: isCurrentNavigation });
    if (!result?.abort) window.__filterestShellBoot?.articlesAdopted?.();
    return result;
}

/**
 * Back and Forward to an index address. Returns true when the article index owns the
 * address; a dataset named "articles" is restored as a dataset.
 */
export async function restorePublicArticlesFromHistory({ isCurrentNavigation = () => true } = {}) {
    if (!isPublicArticlesPath(window.location.pathname) || publicArticlesRouteIsOurs() !== true) return false;
    // An image-first article opened from the list closes as the list comes back; the
    // list stays mounted behind that article, so this comes before the check below.
    await handleImageFirstViewHistory({ tableName: null, rowId: null, isCurrentNavigation });
    if (!isCurrentNavigation()) return true;
    if (publicArticlesOwnsEntry() && isPublicArticlesViewShown()) return true;
    await openPublicArticles(currentPublicArticlesAddress(), { history: "none", isCurrentNavigation });
    return true;
}

/**
 * A link in the list. Index links open in place; an article or a dataset goes through
 * the application's own history restoration, as Back and Forward do. Returns false for
 * everything else (the site root, the feed, another site), which the browser follows:
 * the root's own page depends on the site's Home settings, which only a load applies.
 */
function navigateFromList(url) {
    if (url.origin !== window.location.origin) return false;
    if (isPublicArticlesPath(url.pathname)) {
        if (publicArticlesRouteIsOurs() !== true) return false;
        void openPublicArticles(url.pathname + url.search);
        return true;
    }
    const first = decodeURIComponent(url.pathname.split("/")[1] || "");
    if (!first || resolveDataset({ name: first }).status !== "found") return false;
    writeHistoryEntry(url.pathname + url.search + url.hash, {});
    window.dispatchEvent(new PopStateEvent("popstate", { state: window.history.state }));
    return true;
}

configurePublicArticlesView({
    onNavigate: navigateFromList,
    onLanguage: (language) => {
        if (!publicArticlesOwnsEntry()) return;
        const address = withPublicArticlesLanguage(currentPublicArticlesAddress(), language);
        // A language without addresses of its own has no other list to fetch.
        if (address === currentPublicArticlesAddress()) return;
        void openPublicArticles(address, { history: "replace" });
    },
    onLeave: () => {
        if (entering) return;
        openGeneration += 1;
        head?.leave();
        head = null;
        setPublicArticlesShown(null);
    },
});
