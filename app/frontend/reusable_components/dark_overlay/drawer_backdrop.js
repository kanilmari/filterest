// drawer_backdrop.js
// Shares one hit target and one dismissal order across the two responsive drawers.
// Each owner supplies its own breakpoint, close operation and focus destination.
// Only a transition into overlay mode adds a drawer to the end of the stack.

import OverlayFilter from './dark_overlay_handler.js';
import { bindModalBackdrop } from '../modal/modal_backdrop.js';

const drawers = new Map();
const open = new Set();
let backdrop;
let generation = 0;

export function isPlainPrimaryActivation(event) {
    return event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;
}

function topDrawer() {
    return Array.from(open).at(-1);
}

export function updateOverlayState() {
    if (!backdrop?.overlayElementReference.isConnected) return;
    const previous = topDrawer();
    for (const [panel, drawer] of drawers) {
        if (panel.isConnected && !panel.closest('.hidden, [hidden]') && drawer.isOpen()) {
            open.add(drawer);
        } else {
            open.delete(drawer);
        }
    }
    if (previous !== topDrawer()) generation++;
    if (open.size) backdrop.showOverlay();
    else backdrop.hideOverlay();
}

function dismiss(restoreFocus) {
    const drawer = topDrawer();
    if (!drawer) return;
    drawer.close();
    updateOverlayState();
    if (restoreFocus) drawer.focusToggle();
}

function hasOpenPopup() {
    const candidates = document.querySelectorAll(
        'dialog[open], [role="dialog"], [role="alertdialog"], .modal_overlay, .modal, ' +
        '[role="menu"], [role="listbox"], .filterbar-calendar, .vdw-dropdown-list, .dropdown-content, .msd-dropdown-list'
    );
    return Array.from(candidates).some(element => {
        if (element.closest('[hidden], .hidden, [aria-hidden="true"]')) return false;
        if (element.checkVisibility) return element.checkVisibility({ visibilityProperty: true });
        for (let node = element; node; node = node.parentElement) {
            const style = getComputedStyle(node);
            if (style.display === 'none' || style.visibility === 'hidden') return false;
        }
        return true;
    });
}

function bindEscape(overlay) {
    // A widget can remove itself at target or document before Escape reaches window.
    const claimed = new WeakSet();
    window.addEventListener('keydown', event => {
        if (event.key !== 'Escape' || !overlay.isConnected || !open.size) return;
        if (event.target.closest?.('input, textarea, select, [contenteditable="true"], [role="combobox"]')
            || hasOpenPopup()) claimed.add(event);
    }, true);
    window.addEventListener('keydown', event => {
        if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing || event.repeat
            || claimed.has(event) || !overlay.isConnected || !open.size) return;
        event.preventDefault();
        dismiss(true);
    });
}

export function ensureFilterOverlay() {
    if (backdrop?.overlayElementReference.isConnected) return backdrop;
    backdrop = new OverlayFilter();
    const overlay = backdrop.overlayElementReference;
    // Keep the hit target until click, including the compatibility mouse events
    // following touch. Stopping propagation must not cancel the browser's click.
    for (const type of ['pointerdown', 'pointerup', 'pointercancel', 'mousedown', 'mouseup',
        'touchstart', 'touchend', 'touchcancel', 'click', 'auxclick']) {
        overlay.addEventListener(type, event => event.stopPropagation());
    }
    overlay.addEventListener('click', event => {
        if (!isPlainPrimaryActivation(event)) event.stopImmediatePropagation();
    }, true);
    bindModalBackdrop(overlay, () => dismiss(false), () => generation);
    bindEscape(overlay);
    return backdrop;
}

export function registerDrawer(panel, drawer, signal) {
    ensureFilterOverlay();
    drawers.set(panel, drawer);
    // Cached datasets stay mounted while another tab or Home is active.
    const host = panel.closest('.content_div');
    const observer = host && new MutationObserver(updateOverlayState);
    observer?.observe(host, { attributes: true, attributeFilter: ['class', 'hidden'] });
    signal?.addEventListener('abort', () => {
        observer?.disconnect();
        drawers.delete(panel);
        if (topDrawer() === drawer) generation++;
        open.delete(drawer);
        updateOverlayState();
    }, { once: true });
    updateOverlayState();
}
