// front_page_desktop_search_controller.js
// Opens Home's button-mode field over the site name, with nonmodal results below.
// Connects the existing tab row to the shared site search panel and translated copy.
// Keeps desktop focus and disposal independent of the phone's history owner.

import { getTranslationForKey } from '../lang/translation_handler.js';
import { bindDatasetLanguageRenderer } from '../table_views/dataset_value_localizer.js';
import { createSiteSearchPanel, focusableWithin, hasSiteSearchQuery } from '../filterbar/text_search/site_search_panel.js';
import { bindSearchClearButton, createSearchClearButton } from '../filterbar/text_search/search_clear_button.js';
import { LAYOUT_BREAKPOINTS } from '../../ui_config.js';

const PANEL_ID = 'front-page-desktop-search-panel';

/** Viewport breakpoints match Home's phone projection, independently of menu width. */
export function getFrontPageSearchMode(width) {
    return width <= LAYOUT_BREAKPOINTS.phone ? 'phone'
        : width <= LAYOUT_BREAKPOINTS.tablet ? 'button' : 'field';
}

/** Mount after the row is connected; its fixed flex sibling reserves the fitter's space. */
export function mountFrontPageDesktopSearch(row, actions) {
    const view = row.ownerDocument.defaultView;
    const phoneMedia = view.matchMedia?.(`(width <= ${LAYOUT_BREAKPOINTS.phone}px)`);
    const home = row.closest('.front-page') || row.parentElement;
    const host = document.createElement('div');
    host.className = 'front-page-desktop-search';
    const field = document.createElement('div');
    field.className = 'dataset-search-input-row';
    const input = document.createElement('input');
    input.type = 'search';
    input.className = 'dataset-search-input';
    // The same clear control as the phone sheet and every dataset field (K101).
    const inputShell = document.createElement('div');
    inputShell.className = 'dataset-search-input-shell';
    const clear = createSearchClearButton();
    inputShell.append(input, clear);
    bindSearchClearButton(clear, input);
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'front-page-desktop-search__button';
    function icon() {
        const node = document.createElement('span');
        node.className = 'dataset-search-submit-icon';
        node.setAttribute('aria-hidden', 'true');
        return node;
    }
    field.append(icon(), inputShell);
    button.append(icon());
    host.append(field, button);
    // The field opens the results dialog as the reader types, so it is a combobox:
    // aria-expanded is valid only with that role, not on a plain search field.
    input.setAttribute('role', 'combobox');
    for (const control of [input, button]) control.setAttribute('aria-haspopup', 'dialog');
    bindDatasetLanguageRenderer(host, () => {
        const title = getTranslationForKey('front_page_search_title', { countUsage: false });
        input.setAttribute('aria-label', title);
        input.placeholder = title;
        button.setAttribute('aria-label', getTranslationForKey('front_page_search_site', { countUsage: false }));
    });
    let mode;
    let restoringFocus = false;
    let unrendered = null;
    let destroyed = false;
    let focusFrame = 0;
    let coveredName;
    let nameAriaHidden;
    const trigger = () => mode === 'field' ? input : button;
    const panel = createSiteSearchPanel({
        input, id: PANEL_ID, controls: [input, button],
        getAnchor: () => field,
        getBounds: () => home.getBoundingClientRect(),
        getAlign: () => mode === 'field' ? 'end' : 'start',
        contains: target => host.contains(target) || field.contains(target),
        onClose: returnField,
        onTab,
    });

    // The nonmodal panel lives on body; inherit the current visit’s spacing at open and on palette preview.
    function syncPresentation() {
        for (const property of ['--home-box-heading-gap', '--home-box-row-gap']) {
            panel.element?.style.setProperty(property, home.style.getPropertyValue(property));
        }
    }
    function place() {
        if (!panel.isOpen()) return;
        if (coveredName) {
            // Visibility keeps the name's natural width stable while it is covered.
            field.style.left = `${coveredName.offsetLeft}px`;
            field.style.width = `${coveredName.getBoundingClientRect().width}px`;
        }
        panel.place();
    }
    function restoreFocus() {
        restoringFocus = true;
        trigger().focus({ preventScroll: true });
        restoringFocus = false;
    }
    function close(restore = true) { panel.close(restore); }
    // Runs after the shared panel has disposed its runner and left the page.
    function returnField(restore) {
        // Return the single field before exposing the name or restoring focus.
        field.hidden = mode !== 'field';
        host.prepend(field);
        field.classList.remove('front-page-desktop-search__over-name');
        field.style.removeProperty('left');
        field.style.removeProperty('width');
        if (coveredName) {
            coveredName.classList.remove('front-page-desktop-search__covered-name');
            if (nameAriaHidden === null) coveredName.removeAttribute('aria-hidden');
            else coveredName.setAttribute('aria-hidden', nameAriaHidden);
            coveredName = null;
        }
        if (restore && host.isConnected) restoreFocus();
    }
    // A breakpoint can stop rendering the focused control before resize reaches syncMode;
    // focus is on body by then. A control the user left stays rendered and doesn't count.
    function onFocusOut(event) {
        unrendered = !event.relatedTarget && !event.target.getClientRects().length ? event.target : null;
    }
    function onTab(event, { element, closeButton }) {
        const nodes = focusableWithin(element);
        // The field's last stop is its clear control while there is text to clear.
        const fieldLast = clear.hidden ? input : clear;
        if (!event.shiftKey && event.target === fieldLast) {
            event.preventDefault(); closeButton.focus();
        } else if (event.shiftKey && event.target === closeButton) {
            event.preventDefault(); fieldLast.focus();
        } else if (mode === 'button' && event.shiftKey && event.target === input) {
            event.preventDefault(); close();
        } else if (!event.shiftKey && event.target === nodes.at(-1)) {
            // Continue after the field's own controls (field mode) or the button.
            const controls = focusableWithin(home);
            const next = controls[controls.indexOf(mode === 'field' ? fieldLast : button) + 1];
            if (next) { event.preventDefault(); close(false); next.focus(); }
            else close(false);
        }
    }
    function open(restart = true) {
        if (destroyed || mode === 'phone' || panel.isOpen()) return;
        if (mode === 'button') {
            coveredName = row.querySelector('.front-page-site-name');
            nameAriaHidden = coveredName.getAttribute('aria-hidden');
            coveredName.setAttribute('aria-hidden', 'true');
            coveredName.classList.add('front-page-desktop-search__covered-name');
            field.hidden = false;
            field.classList.add('front-page-desktop-search__over-name');
            coveredName.parentElement.append(field);
        }
        panel.open();
        syncPresentation();
        place();
        input.focus({ preventScroll: true });
        if (restart && input.value) input.dispatchEvent(new Event('input', { bubbles: true }));
    }
    // Capture on the field runs before the runner's target listener, so the first
    // qualifying keystroke also reaches the newly bound shared debounce owner.
    function onInput() {
        if (hasSiteSearchQuery(input)) open(false);
    }
    function onInputFocus() {
        if (!restoringFocus && hasSiteSearchQuery(input)) open();
    }
    function onButtonClick() { if (panel.isOpen()) close(); else open(); }
    function onNavigation() { close(false); }
    function syncMode() {
        const remembered = unrendered;
        unrendered = null;
        const next = getFrontPageSearchMode(view.innerWidth);
        if (mode === next) { place(); return; }
        const focused = document.activeElement;
        const active = focused && focused !== document.body ? focused : remembered;
        const returnFocus = Boolean(panel.isOpen() || host.contains(active)
            || active?.closest('.front-page-search-button, .front-page-search-sheet'));
        close(false);
        mode = next;
        host.dataset.mode = mode;
        field.hidden = mode !== 'field';
        button.hidden = mode !== 'button';
        if (mode === 'phone') host.remove();
        else actions.before(host);
        if (focusFrame) view.cancelAnimationFrame(focusFrame);
        if (returnFocus) focusFrame = view.requestAnimationFrame(() => {
            focusFrame = 0;
            if (destroyed) return;
            if (mode === 'phone') home.querySelector('.front-page-search-button')?.focus({ preventScroll: true });
            else restoreFocus();
        });
    }
    field.addEventListener('input', onInput, true);
    input.addEventListener('focus', onInputFocus);
    button.addEventListener('click', onButtonClick);
    document.addEventListener('focusout', onFocusOut, true);
    view.addEventListener('resize', syncMode);
    // Registered before the phone projection: retain search focus before its nodes move.
    phoneMedia?.addEventListener('change', syncMode);
    view.addEventListener('popstate', onNavigation);
    home.addEventListener('scroll', place, true);
    const observer = typeof view.ResizeObserver === 'function' ? new view.ResizeObserver(place) : null;
    observer?.observe(row);
    observer?.observe(home);
    syncMode();
    return {
        syncPresentation,
        destroy() {
            destroyed = true;
            close(false);
            observer?.disconnect();
            if (focusFrame) view.cancelAnimationFrame(focusFrame);
            document.removeEventListener('focusout', onFocusOut, true);
            view.removeEventListener('resize', syncMode);
            phoneMedia?.removeEventListener('change', syncMode);
            view.removeEventListener('popstate', onNavigation);
            home.removeEventListener('scroll', place, true);
            field.removeEventListener('input', onInput, true);
            input.removeEventListener('focus', onInputFocus);
            button.removeEventListener('click', onButtonClick);
            host.remove();
        },
    };
}
