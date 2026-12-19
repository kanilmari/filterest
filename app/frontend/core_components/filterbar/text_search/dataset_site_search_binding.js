// dataset_site_search_binding.js
// Gives a dataset page's own search fields Home's cross-dataset results panel (K101).
// Connects one field to the shared panel, the dataset's committed-search event and focus order.
// The top bar adds its own toggled-field rules through `onClose`; the inline hero uses the defaults.

import { DATASET_COMMITTED_SEARCH_CHANGED_EVENT } from './dataset_search_clearer.js';
import { createSiteSearchPanel, focusableWithin, hasSiteSearchQuery } from './site_search_panel.js';
import { PHONE_BREAKPOINT_PX } from '../../../ui_config.js';
import { subscribeToSearchSessionReset } from './dataset_search_tab_state.js';

// Fields focused by code, not by the reader, must not reopen their results.
const quietFocus = new WeakSet();
function focusWithoutResults(node) {
    quietFocus.add(node);
    try { node.focus({ preventScroll: true }); } finally { quietFocus.delete(node); }
}
function canTakeFocus(node) {
    return Boolean(node?.isConnected && !node.disabled && node.getClientRects().length
        && !node.closest('[hidden], [inert], [aria-hidden="true"]'));
}
// A laid-out control can still be scrolled away; a landing after scrolling needs one in view.
function inViewport(node) {
    const box = node.getBoundingClientRect();
    return box.bottom > 0 && box.top < window.innerHeight;
}

/**
 * Typing two characters, or focusing a field that holds them, opens the panel;
 * fewer than two close it. Enter keeps filtering this dataset: its committed
 * search closes the panel. Escape returns to the field; an outside click
 * leaves focus where it landed. Tab runs field → results → the next control.
 * A field that hides, scrolls out of view or changes between the phone sheet
 * and the floating layout gives its results up; focus inside them lands on the
 * first control still showing (`focusLanding`).
 *
 * @param {object} options
 * @param {string} options.dataset Dataset whose committed search closes the panel.
 * @param {HTMLInputElement} options.input The search field.
 * @param {Element} options.row The field row the panel opens below.
 * @param {Element} options.root The search component; its controls count as inside.
 * @param {string} options.id Panel id.
 * @param {() => boolean} [options.isAvailable] The field is showing and may open results.
 * @param {() => boolean} [options.isSheet] Phone sheet layout; default: phone viewport.
 * @param {() => number} [options.getSheetTop] Default: the field row's bottom edge.
 * @param {() => {left: number, right: number}} [options.getBounds] Default: the viewport.
 * @param {() => 'start'|'end'} [options.getAlign]
 * @param {(target: EventTarget) => boolean} [options.contains] Further owner controls.
 * @param {Element} [options.tabScope] Where the control after the field is looked up.
 * @param {(restore: boolean, reason: string, api: object) => boolean} [options.onClose]
 *     Owner hook; return true when it has placed focus itself.
 * @returns {{ panel: object, focusField(): void, focusLanding(preferred?: Element[]): void, destroy(): void }}
 */
export function bindDatasetSiteSearch({
    dataset, input, row, root, id,
    isAvailable = () => !root.hidden && root.getClientRects().length > 0,
    isSheet = () => window.innerWidth <= PHONE_BREAKPOINT_PX,
    getSheetTop = () => row.getBoundingClientRect().bottom,
    getBounds = () => ({ left: 0, right: window.innerWidth }),
    getAlign = () => 'end',
    contains = () => false,
    tabScope = document.body,
    onClose = () => false,
}) {
    const lifetime = new AbortController();
    const { signal } = lifetime;
    let sheetAtOpen = false;
    const fieldStops = () => focusableWithin(root);

    function focusField() {
        focusWithoutResults(input);
    }
    // After the results leave with focus inside them: the preferred controls,
    // this field, then any other showing search field of the same dataset. When
    // this field itself went out of sight, only fields in the viewport qualify.
    function focusLanding(preferred = [], { fieldGone = false } = {}) {
        const others = [...document.querySelectorAll('input[data-dataset-search-input]')]
            .filter(node => node !== input && node.dataset.datasetSearchInput === dataset);
        const target = fieldGone
            ? others.find(node => canTakeFocus(node) && inViewport(node))
            : [...preferred, input, ...others].find(canTakeFocus);
        if (target) focusWithoutResults(target);
    }
    function closeKeepingFocus(reason) {
        const hadFocus = Boolean(panel.element?.contains(document.activeElement));
        panel.close(false, reason);
        if (hadFocus) focusLanding([], { fieldGone: reason === 'hidden' });
    }
    function handleClose(restore, reason) {
        if (onClose(restore, reason, api)) return;
        if (restore) focusField();
    }
    // Tab runs field → clear → search button → results → the control after the field.
    function onTab(event, { element }) {
        const stops = focusableWithin(element);
        const lastField = fieldStops().at(-1);
        if (!event.shiftKey && event.target === lastField && stops.length) {
            event.preventDefault(); stops[0].focus();
        } else if (event.shiftKey && event.target === stops[0]) {
            event.preventDefault(); lastField?.focus();
        } else if (!event.shiftKey && event.target === stops.at(-1)) {
            const scope = focusableWithin(tabScope).filter(node => !element.contains(node));
            const next = scope[scope.indexOf(lastField) + 1];
            event.preventDefault();
            panel.close(false, 'tab');
            if (next?.isConnected) next.focus({ preventScroll: true });
            else focusField();
        }
    }
    const panel = createSiteSearchPanel({
        input, id, getAnchor: () => row, getBounds, getAlign, isSheet, getSheetTop,
        contains: target => root.contains(target) || contains(target),
        restoreOnOutsideClick: false, onClose: handleClose, onTab,
    });
    // As on Home's field, typing opens a dialog of results: a combobox.
    input.setAttribute('role', 'combobox');
    input.setAttribute('aria-haspopup', 'dialog');

    function open({ restart = false } = {}) {
        if (panel.isOpen() || !isAvailable() || input.disabled) return;
        sheetAtOpen = isSheet();
        panel.open();
        // A field that already holds text starts its search at once, as Home's does.
        if (restart) input.dispatchEvent(new Event('input', { bubbles: true }));
    }
    function inView() {
        const box = row.getBoundingClientRect();
        return isAvailable() && row.getClientRects().length > 0
            && box.bottom >= 0 && box.top <= window.innerHeight;
    }
    // Results follow their field; crossing the sheet/floating boundary or losing
    // the field closes them, as crossing a mode boundary does on Home.
    function follow() {
        if (!panel.isOpen()) return;
        if (isSheet() !== sheetAtOpen) closeKeepingFocus('mode');
        else if (!inView()) closeKeepingFocus('hidden');
        else panel.place();
    }
    // Hiding without scrolling or resizing (a closed panel, a cached dataset) and
    // clipping by a scrolling container are seen here, where the viewport check
    // above cannot; browsers without IntersectionObserver keep that check alone.
    const visibility = typeof IntersectionObserver === 'function'
        ? new IntersectionObserver(entries => {
            if (panel.isOpen() && entries.at(-1)?.isIntersecting === false) closeKeepingFocus('hidden');
        }) : null;
    visibility?.observe(row);
    // Capture on the row runs before the runner's own input listener, so the first
    // qualifying keystroke also reaches the newly started runner (as on Home).
    row.addEventListener('input', event => {
        if (event.target !== input) return;
        if (hasSiteSearchQuery(input)) open();
        else panel.close(false, 'empty');
    }, { capture: true, signal });
    input.addEventListener('focus', () => {
        if (!quietFocus.has(input) && hasSiteSearchQuery(input)) open({ restart: true });
    }, { signal });
    window.addEventListener(DATASET_COMMITTED_SEARCH_CHANGED_EVENT, event => {
        if (event.detail?.dataset === dataset && event.detail.committed) panel.close(false, 'commit');
    }, { signal });
    window.addEventListener('popstate', () => panel.close(false, 'navigation'), { signal });
    window.addEventListener('resize', follow, { signal });
    document.addEventListener('scroll', follow, { capture: true, passive: true, signal });
    const unsubscribeSearchReset = subscribeToSearchSessionReset(() => panel.close(false, 'session-reset'));

    const api = {
        panel,
        focusField,
        focusLanding,
        destroy() {
            panel.close(false, 'destroy');
            visibility?.disconnect();
            unsubscribeSearchReset();
            lifetime.abort();
        },
    };
    return api;
}
