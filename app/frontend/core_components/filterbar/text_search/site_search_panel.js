// site_search_panel.js
// Opens the nonmodal results panel below a top-bar search field, on Home and on dataset pages.
// Connects one field to Home's search runner, translated header, placement and dismissal.
// Owners keep their own triggers and focus order; Home's phone sheet stays a separate modal.

import { getTranslationForKey } from '../../lang/translation_handler.js';
import { bindDatasetLanguageRenderer } from '../../table_views/dataset_value_localizer.js';
import { createFrontPageSearchRunner } from '../../front_page/front_page_search_runner.js';
import { SITE_SEARCH_MIN_CHARACTERS } from '../../front_page/site_search_scope.js';

const FOCUSABLE = 'input, button, a[href], [tabindex]:not([tabindex="-1"])';
const GUTTER = 16;
const MAX_WIDTH = 640;

/** Rendered, enabled keyboard stops inside one root, in document order. */
export function focusableWithin(root) {
    return [...root.querySelectorAll(FOCUSABLE)].filter(node => !node.disabled
        && !node.closest('[hidden], [inert]') && node.getClientRects().length);
}

/**
 * One panel per field. `open` builds it on body and starts a runner on the
 * field; `close` disposes both. A sheet layout (phones) spans the viewport
 * under `getSheetTop()` without a header, as Home's phone results do; the
 * floating layout sits 8 px below `getAnchor()`, at most 640 px wide and
 * clamped to 16 px gutters inside `getBounds()`.
 *
 * @param {object} options
 * @param {HTMLInputElement} options.input Field whose text drives the runner.
 * @param {string} options.id Panel id, referenced by `controls`' aria-controls.
 * @param {Element[]} [options.controls] Elements that announce the panel's state.
 * @param {() => Element} options.getAnchor The field row the floating panel opens below.
 * @param {() => {left: number, right: number}} options.getBounds Clamp box for the floating panel.
 * @param {() => 'start'|'end'} [options.getAlign] Which field edge the floating panel follows.
 * @param {() => boolean} [options.isSheet] True while the phone sheet layout applies.
 * @param {() => number} [options.getSheetTop] Viewport y where the sheet starts.
 * @param {(target: EventTarget) => boolean} [options.contains] Owner controls that count as inside.
 * @param {(restore: boolean, reason: string) => void} [options.onClose] Runs after disposal;
 *     restores owner state/focus. Reasons from the panel itself: 'dismiss' (Escape, close
 *     button, outside click or backdrop), 'focus' (keyboard focus left) and 'link' (a result
 *     or Show all was followed); owners pass their own to `close`.
 * @param {(event: KeyboardEvent, api: object) => void} [options.onTab] Owner's Tab order around the panel.
 * @param {boolean} [options.restoreOnOutsideClick] Home returns focus to its trigger after an
 *     outside click; a dataset page leaves it on what was clicked, such as a filter field.
 */
export function createSiteSearchPanel({
    input, id, controls = [input], getAnchor, getBounds, getAlign = () => 'end',
    isSheet = () => false, getSheetTop = () => 0, contains = () => false,
    onClose = () => {}, onTab = () => {}, restoreOnOutsideClick = true,
}) {
    const view = input.ownerDocument.defaultView;
    let panel = null;
    let closeButton = null;
    let groups = null;
    let runner = null;
    let outsidePointer = false;
    const inside = target => panel?.contains(target) || contains(target);
    for (const control of controls) {
        control.setAttribute('aria-controls', id);
        control.setAttribute('aria-expanded', 'false');
    }

    function place() {
        if (!panel) return;
        const sheet = isSheet();
        panel.classList.toggle('site-search-panel--sheet', sheet);
        if (sheet) {
            // Home's phone sheet geometry: the whole width under the bar, results within.
            const top = getSheetTop();
            panel.style.left = '0px';
            panel.style.top = `${top}px`;
            panel.style.width = `${view.innerWidth}px`;
            panel.style.height = `${Math.max(0, view.innerHeight - top)}px`;
            panel.style.removeProperty('max-height');
            return;
        }
        const bounds = getBounds();
        const anchor = getAnchor().getBoundingClientRect();
        const leftEdge = Math.max(GUTTER, bounds.left + GUTTER);
        const rightEdge = Math.min(view.innerWidth - GUTTER, bounds.right - GUTTER);
        const width = Math.max(0, Math.min(MAX_WIDTH, rightEdge - leftEdge));
        const top = anchor.bottom + 8;
        const left = getAlign() === 'end' ? anchor.right - width : anchor.left;
        panel.style.width = `${width}px`;
        panel.style.left = `${Math.max(leftEdge, Math.min(left, rightEdge - width))}px`;
        panel.style.top = `${top}px`;
        panel.style.removeProperty('height');
        panel.style.maxHeight = `${Math.max(0, Math.min(view.innerHeight * 0.8, view.innerHeight - top - GUTTER))}px`;
    }

    function onOutsideClick(event) {
        if (!inside(event.target)) close(restoreOnOutsideClick, 'dismiss');
        outsidePointer = false;
    }
    function onPointerDown(event) {
        outsidePointer = !inside(event.target);
    }
    function onPointerCancel() {
        if (outsidePointer) close(false, 'dismiss');
        outsidePointer = false;
    }
    function onOutsideFocus(event) {
        // A pointer click finishes at click, after the browser focuses its target;
        // keyboard focus leaving remains free to continue through the page.
        if (!outsidePointer && !inside(event.target)) close(false, 'focus');
    }
    function onKeydown(event) {
        if (event.key === 'Escape') {
            event.preventDefault();
            event.stopImmediatePropagation();
            close(true, 'dismiss');
        } else if (event.key === 'ArrowDown' && event.target === input) {
            const first = groups.querySelector('a[href][data-row-id]');
            // Ahead of the field's own Arrow keys (dataset search history recall).
            if (first) { event.preventDefault(); event.stopPropagation(); first.focus(); }
        } else if (event.key === 'Tab') {
            onTab(event, api);
        }
    }

    function open() {
        if (panel) return;
        panel = document.createElement('section');
        panel.id = id;
        panel.className = 'site-search-panel';
        panel.setAttribute('role', 'dialog');
        panel.setAttribute('aria-modal', 'false');
        const header = document.createElement('div');
        header.className = 'site-search-panel__header';
        const title = document.createElement('p');
        title.className = 'site-search-panel__title';
        closeButton = document.createElement('button');
        closeButton.type = 'button';
        closeButton.className = 'site-search-panel__close';
        const cross = document.createElement('span');
        cross.textContent = '×';
        cross.setAttribute('aria-hidden', 'true');
        closeButton.append(cross);
        header.append(title, closeButton);
        bindDatasetLanguageRenderer(panel, () => {
            const label = getTranslationForKey('front_page_search_title', { countUsage: false });
            panel.setAttribute('aria-label', label);
            title.textContent = label;
            closeButton.setAttribute('aria-label', getTranslationForKey('front_page_search_close', { countUsage: false }));
        });
        const results = document.createElement('div');
        results.className = 'site-search-panel__results site-search-results';
        const status = document.createElement('p');
        status.setAttribute('role', 'status');
        status.setAttribute('aria-live', 'polite');
        groups = document.createElement('div');
        results.append(status, groups);
        panel.append(header, results);
        document.body.append(panel);
        runner = createFrontPageSearchRunner(input, groups, status);
        for (const control of controls) control.setAttribute('aria-expanded', 'true');
        closeButton.addEventListener('click', () => close(true, 'dismiss'));
        // The sheet's empty area below the results dismisses, like Home's phone backdrop.
        panel.addEventListener('click', event => {
            if (event.target === panel) close(restoreOnOutsideClick, 'dismiss');
        });
        // The shared links keep their real navigation handlers and query addresses.
        groups.addEventListener('click', event => {
            if (event.target.closest('a[href]')) close(false, 'link');
        }, true);
        document.addEventListener('keydown', onKeydown, true);
        document.addEventListener('click', onOutsideClick, true);
        document.addEventListener('pointerdown', onPointerDown, true);
        document.addEventListener('pointercancel', onPointerCancel, true);
        document.addEventListener('focusin', onOutsideFocus, true);
        place();
    }

    function close(restore = true, reason = 'dismiss') {
        if (!panel) return;
        runner.destroy();
        runner = null;
        panel.remove();
        panel = null;
        closeButton = null;
        groups = null;
        for (const control of controls) control.setAttribute('aria-expanded', 'false');
        document.removeEventListener('keydown', onKeydown, true);
        document.removeEventListener('click', onOutsideClick, true);
        document.removeEventListener('pointerdown', onPointerDown, true);
        document.removeEventListener('pointercancel', onPointerCancel, true);
        document.removeEventListener('focusin', onOutsideFocus, true);
        outsidePointer = false;
        onClose(restore, reason);
    }

    const api = {
        open,
        close,
        place,
        isOpen: () => Boolean(panel),
        get element() { return panel; },
        get closeButton() { return closeButton; },
    };
    return api;
}

/** The runner's own minimum, shared by every trigger. */
export function hasSiteSearchQuery(input) {
    return Array.from(input.value.trim()).length >= SITE_SEARCH_MIN_CHARACTERS;
}
