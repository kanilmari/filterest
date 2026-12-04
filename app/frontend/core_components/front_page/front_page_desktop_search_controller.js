// front_page_desktop_search_controller.js
// Opens Home's button-mode field over the site name, with nonmodal results below.
// Connects the existing tab row to the phone search runner and translated copy.
// Keeps desktop focus and disposal independent of the phone's history owner.

import { getTranslationForKey } from '../lang/translation_handler.js';
import { bindDatasetLanguageRenderer } from '../table_views/dataset_value_localizer.js';
import { createFrontPageSearchRunner } from './front_page_search_runner.js';
import { LAYOUT_BREAKPOINTS } from '../../ui_config.js';

const PANEL_ID = 'front-page-desktop-search-panel';
const FOCUSABLE = 'input, button, a[href], [tabindex]:not([tabindex="-1"])';
const GUTTER = 16;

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
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'front-page-desktop-search__button';
    function icon() {
        const node = document.createElement('span');
        node.className = 'dataset-search-submit-icon';
        node.setAttribute('aria-hidden', 'true');
        return node;
    }
    field.append(icon(), input);
    button.append(icon());
    host.append(field, button);
    // The field opens the results dialog as the reader types, so it is a combobox:
    // aria-expanded is valid only with that role, not on a plain search field.
    input.setAttribute('role', 'combobox');
    for (const control of [input, button]) {
        control.setAttribute('aria-controls', PANEL_ID);
        control.setAttribute('aria-haspopup', 'dialog');
        control.setAttribute('aria-expanded', 'false');
    }
    bindDatasetLanguageRenderer(host, () => {
        const title = getTranslationForKey('front_page_search_title', { countUsage: false });
        input.setAttribute('aria-label', title);
        input.placeholder = title;
        button.setAttribute('aria-label', getTranslationForKey('front_page_search_site', { countUsage: false }));
    });
    let mode;
    let panel;
    let closeButton;
    let groups;
    let runner;
    let restoringFocus = false;
    let outsidePointer = false;
    let unrendered = null;
    let destroyed = false;
    let focusFrame = 0;
    let coveredName;
    let nameAriaHidden;
    const trigger = () => mode === 'field' ? input : button;
    const containsSearch = target => host.contains(target) || field.contains(target) || panel?.contains(target);

    // The nonmodal panel lives on body; inherit the current visit’s spacing at open and on palette preview.
    function syncPresentation() {
        for (const property of ['--home-box-heading-gap', '--home-box-row-gap']) {
            panel?.style.setProperty(property, home.style.getPropertyValue(property));
        }
    }
    function place() {
        if (!panel) return;
        const bounds = home.getBoundingClientRect();
        if (coveredName) {
            // Visibility keeps the name's natural width stable while it is covered.
            field.style.left = `${coveredName.offsetLeft}px`;
            field.style.width = `${coveredName.getBoundingClientRect().width}px`;
        }
        const anchor = field.getBoundingClientRect();
        const leftEdge = Math.max(GUTTER, bounds.left + GUTTER);
        const rightEdge = Math.min(view.innerWidth - GUTTER, bounds.right - GUTTER);
        const width = Math.max(0, Math.min(640, rightEdge - leftEdge));
        const top = anchor.bottom + 8;
        const left = mode === 'field' ? anchor.right - width : anchor.left;
        panel.style.width = `${width}px`;
        panel.style.left = `${Math.max(leftEdge, Math.min(left, rightEdge - width))}px`;
        panel.style.top = `${top}px`;
        panel.style.maxHeight = `${Math.max(0, Math.min(view.innerHeight * 0.8, view.innerHeight - top - GUTTER))}px`;
    }
    function restoreFocus() {
        restoringFocus = true;
        trigger().focus({ preventScroll: true });
        restoringFocus = false;
    }
    function close(restore = true) {
        if (!panel) return;
        runner.destroy();
        runner = null;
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
        panel.remove();
        panel = null;
        for (const control of [input, button]) control.setAttribute('aria-expanded', 'false');
        document.removeEventListener('keydown', onKeydown, true);
        document.removeEventListener('click', onOutsideClick, true);
        document.removeEventListener('pointerdown', onPointerDown, true);
        document.removeEventListener('pointercancel', onPointerCancel, true);
        document.removeEventListener('focusin', onOutsideFocus, true);
        outsidePointer = false;
        if (restore && host.isConnected) restoreFocus();
    }
    function onOutsideClick(event) {
        if (!containsSearch(event.target)) close();
        outsidePointer = false;
    }
    function onPointerDown(event) {
        outsidePointer = !containsSearch(event.target);
    }
    function onPointerCancel() {
        if (outsidePointer) close(false);
        outsidePointer = false;
    }
    function onOutsideFocus(event) {
        // A pointer click finishes at click, after the browser focuses its target;
        // keyboard focus leaving remains free to continue through the page.
        if (!outsidePointer && !containsSearch(event.target)) close(false);
    }
    // A breakpoint can stop rendering the focused control before resize reaches syncMode;
    // focus is on body by then. A control the user left stays rendered and doesn't count.
    function onFocusOut(event) {
        unrendered = !event.relatedTarget && !event.target.getClientRects().length ? event.target : null;
    }
    function focusable(root) {
        return [...root.querySelectorAll(FOCUSABLE)].filter(node => !node.disabled
            && !node.closest('[hidden], [inert]') && node.getClientRects().length);
    }
    function onKeydown(event) {
        if (event.key === 'Escape') {
            event.preventDefault();
            event.stopImmediatePropagation();
            close();
        } else if (event.key === 'ArrowDown' && event.target === input) {
            const first = groups.querySelector('a[href][data-row-id]');
            if (first) { event.preventDefault(); first.focus(); }
        } else if (event.key === 'Tab') {
            const nodes = focusable(panel);
            if (!event.shiftKey && event.target === input) {
                event.preventDefault(); closeButton.focus();
            } else if (event.shiftKey && event.target === closeButton) {
                event.preventDefault(); input.focus();
            } else if (mode === 'button' && event.shiftKey && event.target === input) {
                event.preventDefault(); close();
            } else if (!event.shiftKey && event.target === nodes.at(-1)) {
                const controls = focusable(home);
                const next = controls[controls.indexOf(trigger()) + 1];
                if (next) { event.preventDefault(); close(false); next.focus(); }
                else close(false);
            }
        }
    }
    function open(restart = true) {
        if (destroyed || mode === 'phone' || panel) return;
        panel = document.createElement('section');
        panel.id = PANEL_ID;
        panel.className = 'front-page-desktop-search-panel';
        syncPresentation();
        panel.setAttribute('role', 'dialog');
        panel.setAttribute('aria-modal', 'false');
        const header = document.createElement('div');
        header.className = 'front-page-desktop-search-panel__header';
        const title = document.createElement('p');
        title.className = 'front-page-desktop-search-panel__title';
        closeButton = document.createElement('button');
        closeButton.type = 'button';
        closeButton.className = 'front-page-desktop-search-panel__close';
        const cross = document.createElement('span');
        cross.textContent = '×';
        cross.setAttribute('aria-hidden', 'true');
        closeButton.append(cross);
        if (mode === 'button') {
            coveredName = row.querySelector('.front-page-site-name');
            nameAriaHidden = coveredName.getAttribute('aria-hidden');
            coveredName.setAttribute('aria-hidden', 'true');
            coveredName.classList.add('front-page-desktop-search__covered-name');
            field.hidden = false;
            field.classList.add('front-page-desktop-search__over-name');
            coveredName.parentElement.append(field);
        }
        header.append(title);
        header.append(closeButton);
        bindDatasetLanguageRenderer(panel, () => {
            const label = getTranslationForKey('front_page_search_title', { countUsage: false });
            panel.setAttribute('aria-label', label);
            title.textContent = label;
            input.setAttribute('aria-label', label);
            input.placeholder = label;
            closeButton.setAttribute('aria-label', getTranslationForKey('front_page_search_close', { countUsage: false }));
        });
        const results = document.createElement('div');
        results.className = 'front-page-desktop-search-panel__results';
        const status = document.createElement('p');
        status.setAttribute('role', 'status');
        status.setAttribute('aria-live', 'polite');
        groups = document.createElement('div');
        results.append(status, groups);
        panel.append(header, results);
        document.body.append(panel);
        runner = createFrontPageSearchRunner(input, groups, status);
        for (const control of [input, button]) control.setAttribute('aria-expanded', 'true');
        closeButton.addEventListener('click', () => close());
        // The shared links keep their real navigation handlers and query addresses.
        groups.addEventListener('click', event => {
            if (event.target.closest('a[href]')) close(false);
        }, true);
        document.addEventListener('keydown', onKeydown, true);
        document.addEventListener('click', onOutsideClick, true);
        document.addEventListener('pointerdown', onPointerDown, true);
        document.addEventListener('pointercancel', onPointerCancel, true);
        document.addEventListener('focusin', onOutsideFocus, true);
        place();
        input.focus({ preventScroll: true });
        if (restart && input.value) input.dispatchEvent(new Event('input', { bubbles: true }));
    }
    // Capture on the field runs before the runner's target listener, so the first
    // qualifying keystroke also reaches the newly bound shared debounce owner.
    function onInput() {
        if (Array.from(input.value.trim()).length >= 2) open(false);
    }
    function onInputFocus() {
        if (!restoringFocus && Array.from(input.value.trim()).length >= 2) open();
    }
    function onButtonClick() { if (panel) close(); else open(); }
    function onNavigation() { close(false); }
    function syncMode() {
        const remembered = unrendered;
        unrendered = null;
        const next = getFrontPageSearchMode(view.innerWidth);
        if (mode === next) { place(); return; }
        const focused = document.activeElement;
        const active = focused && focused !== document.body ? focused : remembered;
        const returnFocus = Boolean(panel || host.contains(active)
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
