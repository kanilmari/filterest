// public_articles_state.js
// Holds the address and title of the article index the application shows (/articles, owner K66).
// Shared by the index view, the startup and history hooks, the dataset address writer and the browser tab title
// writer without import cycles; the hooks load the index's own code only at an index address.
// Holds no list content: the view sets the state when it shows a list and clears it when it leaves.

let shown = null;

/** True for /articles and /articles/{dataset}, the addresses of the article index. */
export function isPublicArticlesPath(pathname) {
    const path = String(pathname || "").replace(/\/+$/, "");
    return path === "/articles" || /^\/articles\/[^/]+$/.test(path);
}

/** True when this document is the server's article index (its list marker at an index address). */
export function isPublicArticlesDocument() {
    return Boolean(document.querySelector("[data-public-articles]")) && isPublicArticlesPath(window.location.pathname);
}

/** The address bar's address without its fragment, the way the index view records its own. */
export function currentPublicArticlesAddress() {
    return window.location.pathname + window.location.search;
}

/**
 * Records the list on screen: `address` (path and query, as the server answered it)
 * and the server's own `title`. `null` clears it when the view leaves.
 * @param {{ address: string, title?: string } | null} state
 */
export function setPublicArticlesShown(state) {
    shown = state ? { address: String(state.address), title: String(state.title || "") } : null;
}

/** True while the article index owns the current history entry: its view is shown at this address. */
export function publicArticlesOwnsEntry() {
    return shown !== null && shown.address === currentPublicArticlesAddress();
}

/** The server's title for the list on screen, or "" when the article index does not own the entry. */
export function readPublicArticlesTitle() {
    return publicArticlesOwnsEntry() ? shown.title : "";
}
