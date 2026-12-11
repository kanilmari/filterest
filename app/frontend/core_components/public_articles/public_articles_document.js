// public_articles_document.js
// Reads an article index page from the server and keeps the head's search fields in step with the list shown.
// Bridges /articles (public_articles_page.go, one list builder with visitor rights) and the index view.
// The server's HTML is the only source: the application builds no second list and asks no other interface.

// The head fields a plain article page writes (public_articles_shell.go).
const SEARCH_FIELD_SELECTOR = 'link[rel="canonical"], meta[name="description"], link[rel="alternate"]';
const ROBOTS_SELECTOR = 'meta[name="robots"]';

/**
 * Fetches an index or dataset list as the server answers it and takes its list.
 * Rejects when the answer is not an article index (a dataset owns the address, a
 * missing page, a server error), so the caller can let the browser load it.
 * @param {string} address - path and query
 * @param {{ signal?: AbortSignal }} [options]
 * @returns {Promise<{ address: string, title: string, lang: string, list: HTMLElement, head: Element[] }>}
 */
export async function fetchPublicArticlesPage(address, { signal } = {}) {
    const response = await fetch(address, { credentials: "same-origin", headers: { Accept: "text/html" }, signal });
    if (!response.ok) throw new Error(`article index answered ${response.status}`);
    const page = new DOMParser().parseFromString(withoutInlineCode(await response.text()), "text/html");
    const list = page.querySelector("[data-public-articles]");
    if (!list) throw new Error("not an article index");
    // An alias of a dataset answers with a permanent redirect to its preferred address.
    const finalAddress = response.url ? new URL(response.url).pathname + new URL(response.url).search : address;
    return { address: finalAddress, title: page.title, lang: page.documentElement.lang || "", list, head: readSearchFields(page) };
}

// The answer is the whole application page. Its inline style and script blocks carry
// that answer's own nonce, which this page's security policy would refuse (and report)
// even in a detached document; the list and the head fields need neither.
function withoutInlineCode(html) {
    return html.replace(/<(script|style)\b[^>]*>[\s\S]*?<\/\1\s*>/gi, "");
}

function readSearchFields(page) {
    return [...page.head.querySelectorAll(`${SEARCH_FIELD_SELECTOR}, ${ROBOTS_SELECTOR}`)];
}

/**
 * Keeps the head's search fields in step with the list shown. The page loaded at an
 * index address ("direct") already has the server's fields; entering from another
 * view first keeps that view's fields to put back on leaving. Robots is never removed
 * or loosened in the browser: a page that may not be indexed stays so.
 */
export function createPublicArticlesHead({ direct }) {
    let saved = direct ? null : [...document.head.querySelectorAll(SEARCH_FIELD_SELECTOR)].map(node => node.cloneNode(true));
    function replaceSearchFields(nodes) {
        document.head.querySelectorAll(SEARCH_FIELD_SELECTOR).forEach(node => node.remove());
        document.head.append(...nodes.map(node => document.importNode(node, true)));
    }
    return {
        /** Writes the fields the server wrote for `fields` (from fetchPublicArticlesPage). */
        apply(fields) {
            replaceSearchFields(fields.filter(node => node.matches(SEARCH_FIELD_SELECTOR)));
            if (fields.some(node => node.matches(ROBOTS_SELECTOR)) && !document.head.querySelector(ROBOTS_SELECTOR)) {
                document.head.append(document.importNode(fields.find(node => node.matches(ROBOTS_SELECTOR)), true));
            }
        },
        /** On leaving: the earlier view's fields come back; after a direct load the list's fields go. */
        leave() {
            if (saved) replaceSearchFields(saved);
            else document.head.querySelectorAll(SEARCH_FIELD_SELECTOR).forEach(node => node.remove());
            saved = null;
        },
    };
}
