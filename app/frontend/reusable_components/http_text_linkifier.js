// http_text_linkifier.js
// Turns absolute HTTP(S) addresses inside user-facing text into safe links.
// Bridges plain-text card/article renderers with shared URL validation.
// Exists so links work consistently without using innerHTML or trusting unsafe schemes.

import { resolveSafeExternalHttpUrl } from "./safe_external_http_url.js";

const HTTP_URL_PATTERN = /https?:\/\/[^\s<>"']+/giu;
const SIMPLE_TRAILING_PUNCTUATION = new Set([".", ",", ";", ":", "!", "?", "…"]);

export function splitTrailingPunctuation(candidate) {
    let urlText = candidate;
    let trailing = "";

    while (urlText && SIMPLE_TRAILING_PUNCTUATION.has(urlText.at(-1))) {
        trailing = `${urlText.at(-1)}${trailing}`;
        urlText = urlText.slice(0, -1);
    }

    for (const [opening, closing] of [["(", ")"], ["[", "]"], ["{", "}"]]) {
        while (
            urlText.endsWith(closing)
            && urlText.split(closing).length > urlText.split(opening).length
        ) {
            trailing = `${closing}${trailing}`;
            urlText = urlText.slice(0, -1);
        }
    }

    return { urlText, trailing };
}

/** Builds an anchor from an already validated href with the shared browsing policy. */
export function createExternalLink(safeHref) {
    const link = document.createElement("a");
    link.href = safeHref;
    link.target = "_blank";
    link.rel = "noopener noreferrer";
    return link;
}

// Only explicit booleans override the effective dataset/site value.
export function cardLinksClickable(column, { viewKey, datasetValue } = {}) {
    if (viewKey === 'article_view') return true;
    return typeof column?.card_links_clickable === 'boolean'
        ? column.card_links_clickable : datasetValue === true;
}

export function appendTextWithHttpLinks(container, value, clickable = true) {
    const text = String(value ?? "");
    let cursor = 0;

    for (const match of text.matchAll(HTTP_URL_PATTERN)) {
        const matchIndex = match.index ?? 0;
        if (matchIndex > cursor) {
            container.appendChild(document.createTextNode(text.slice(cursor, matchIndex)));
        }

        const originalCandidate = match[0];
        const { urlText, trailing } = splitTrailingPunctuation(originalCandidate);
        const safeHref = resolveSafeExternalHttpUrl(urlText);
        if (safeHref) {
            const link = clickable ? createExternalLink(safeHref) : document.createElement('span');
            if (clickable) link.classList.add("auto-http-link");
            link.textContent = urlText;
            container.appendChild(link);
        } else {
            container.appendChild(document.createTextNode(urlText));
        }
        if (trailing) {
            container.appendChild(document.createTextNode(trailing));
        }
        cursor = matchIndex + originalCandidate.length;
    }

    if (cursor < text.length) {
        container.appendChild(document.createTextNode(text.slice(cursor)));
    }
}

export function linkifyHttpTextNodes(root, clickable = true) {
    if (!(root instanceof HTMLElement)) return;

    const textNodes = [];
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    let node = walker.nextNode();
    while (node) {
        const parent = node.parentElement;
        if (
            parent
            && !parent.closest("a, button, input, textarea, select, option, script, style")
            && /https?:\/\//iu.test(node.nodeValue || "")
        ) {
            textNodes.push(node);
        }
        node = walker.nextNode();
    }

    for (const textNode of textNodes) {
        const fragment = document.createDocumentFragment();
        appendTextWithHttpLinks(fragment, textNode.nodeValue || "", clickable);
        textNode.replaceWith(fragment);
    }
}
