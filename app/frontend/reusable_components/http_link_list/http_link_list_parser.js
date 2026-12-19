// Recognize complete lists, leaving ordinary text to the existing inline linkifier.
import { containsAllowedHtml } from '../dom_container_builder_helpers.js';
import { splitTrailingPunctuation } from '../http_text_linkifier.js';
import { resolveSafeExternalHttpUrl } from '../safe_external_http_url.js';

function shortName(host, pathname) {
    const path = pathname === '/' ? '' : pathname;
    if (host.length + path.length <= 60) return host + path;
    return host + '/…/' + path.slice(-Math.max(1, 57 - host.length)).replace(/^\/+/, '');
}

function parseLine(line) {
    const text = line.replace(/^(?:[-*•]|\d+[.)])\s+/u, '').trim();
    const markdown = text.match(/^\[([^\]\n]+)\]\((https?:\/\/[^\s<>"']+)\)$/iu);
    let label = '', strong = false, candidate;
    if (markdown) {
        label = markdown[1].trim();
        if (!label) return null;
        candidate = markdown[2];
        strong = true;
    } else {
        const start = text.search(/https?:\/\//iu);
        if (start < 0) return null;
        if (start) {
            const prefix = text.slice(0, start);
            const separator = prefix.match(/(?:[·•|–—]\s*|\s-\s+|:\s+)$/u);
            if (!separator) return null;
            label = prefix.slice(0, separator.index).trim();
            if (!label) return null;
            strong = /^[·•|–—]/u.test(separator[0]);
        }
        candidate = splitTrailingPunctuation(text.slice(start)).urlText;
    }
    if (/[\s<>"'\\\p{Cc}]/u.test(candidate) || /https?:\/\//iu.test(label)) return null;
    const href = resolveSafeExternalHttpUrl(candidate);
    if (!href) return null;
    const url = new URL(href);
    if (url.username || url.password) return null;
    const host = url.hostname.toLowerCase().replace(/^www\./, '');
    return { strong, item: { href, host, label: label || shortName(host, url.pathname) } };
}

export function parseHttpLinkList(text) {
    if (typeof text !== 'string' || text.length > 8000 || containsAllowedHtml(text)) return null;
    const items = [];
    let strong = false;
    for (const line of text.split(/\r\n?|\n/u)) {
        if (!line.trim()) continue;
        const parsed = parseLine(line.trim());
        if (!parsed) return null;
        strong = parsed.strong;
        items.push(parsed.item);
    }
    return items.length > 1 || strong ? items : null;
}

export function describeHttpLinkList(items) {
    return items.map(({ label, host }) => label + ' — ' + host).join(' · ');
}
