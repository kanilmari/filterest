// Both surfaces consume the same validated items. Never parse authored labels as HTML.
import { renderAllowedHtml, containsAllowedHtml } from '../dom_container_builder.js';
import { linkifyHttpTextNodes, createExternalLink } from '../http_text_linkifier.js';
import { describeHttpLinkList, parseHttpLinkList } from './http_link_list_parser.js';

// Card details share the same sanitized inline markup across all layouts.
export function appendCompactCardValue(container, text, clickable) {
    if (containsAllowedHtml(text)) {
        container.append(renderAllowedHtml(text, { inlineOnly: true, clickable }));
        linkifyHttpTextNodes(container, clickable);
        return true;
    }
    return appendHttpLinkList(container, text, 'compact', clickable);
}

export function appendHttpLinkList(container, text, presentation, clickable = presentation !== 'compact') {
    const items = parseHttpLinkList(text);
    if (!items) return false;
    const compact = presentation === 'compact';
    const list = document.createElement('ul');
    list.className = 'http-link-list';
    if (compact) {
        list.classList.add('http-link-list--compact');
        list.setAttribute('role', 'list');
        container.title = describeHttpLinkList(items);
    }
    for (const { href, label, host } of items) {
        const row = document.createElement('li');
        row.className = 'http-link-list__item';
        const link = clickable ? createExternalLink(href) : document.createElement('span');
        link.textContent = label;
        link.title = compact ? label + ' — ' + host : href;
        row.append(link);
        if (!compact) {
            const domain = document.createElement('span');
            domain.className = 'http-link-list__host';
            domain.textContent = host;
            row.append(' ', domain);
        }
        list.append(row);
    }
    container.append(list);
    if (compact && typeof ResizeObserver !== 'undefined') {
        // Keep the full list in flow so widening a card restores its links.
        const rows = Array.from(list.children);
        const fit = () => {
            const box = container.getBoundingClientRect();
            const clipped = rows.map(row => {
                const rect = row.firstElementChild.getBoundingClientRect();
                return !rect.width || rect.bottom > box.bottom + 0.5 || rect.right > box.right + 0.5;
            });
            rows.forEach((row, i) => { row.inert = clipped[i]; });
        };
        rows.forEach(row => { row.inert = true; });
        new ResizeObserver(fit).observe(container);
        document.fonts?.ready.then(fit);
    }
    return true;
}
