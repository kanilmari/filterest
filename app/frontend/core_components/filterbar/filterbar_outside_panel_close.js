// filterbar_outside_panel_close.js
// Closes the narrow-screen filterbar panel when the person clicks outside it.
// Bridges the panel, its toggle, the shared top bar and body-mounted action menus they own.
// Kept apart from filterbar_runtime_controller.js so the dismissal target test stays separate
// from state and memory ownership, and can be tested without the whole runtime.

import { registerDrawer, isPlainPrimaryActivation } from "../../reusable_components/dark_overlay/drawer_backdrop.js";
import { readAnchoredActionMenuOwner } from "../../reusable_components/action_menu/anchored_action_menu.js";

/** Whether a click target belongs to the panel, its toggle or the shared top bar. */
export function isInsideFilterbarSurface(target, { panel, fixedToggleButton, sharedTopBar }) {
    const surfaces = [panel, fixedToggleButton, sharedTopBar].filter(Boolean);
    if (surfaces.some((surface) => surface.contains(target))) return true;
    // A choice in a menu mounted on <body> (for example the view picker's
    // Article presentations) belongs to the control that owns the menu.
    const menuOwner = readAnchoredActionMenuOwner(target);
    return Boolean(menuOwner) && surfaces.some((surface) => surface.contains(menuOwner));
}

const otherControls = [
    '#navbar', '#showMenuButton', '[data-navbar-menu-button="true"]', '[data-site-identity="true"]',
    '.front-page-site-icon', '.front-page-site-name', '.dataset-shared-topbar__site-identity',
    '.morphing-title__site-name', '.filterbar-fixed-toggle', '.hide_filter_bar_button',
].join(', ');

/** Register the drawer and retain ownership checks for body-mounted controls. */
export function wireOutsidePanelClose({ tableName, panel, fixedToggleButton, sharedTopBar, isNarrowScreen, isHidden, onClose, signal }) {
    registerDrawer(panel, {
        isOpen: () => isNarrowScreen() && !isHidden(),
        close: onClose,
        focusToggle: () => fixedToggleButton?.focus({ preventScroll: true }),
    }, signal);

    // Snapshot only picker-dialog clicks before their close handler removes
    // the content. The bubbling listener keeps ordinary outside-click timing.
    const pickerDialogClicks = new WeakSet();
    document.addEventListener('click', event => {
        const overlay = event.composedPath().find(node => node.classList?.contains('image_first_view_overlay'));
        const dialog = overlay?.querySelector('.modal_body > .image_first_view:last-child');
        if (tableName && dialog?.dataset.rowPresentationOwner === tableName) pickerDialogClicks.add(event);
    }, { capture: true, signal });
    document.addEventListener('click', event => {
        // The backdrop owns physical page gestures. Retain the existing policy
        // for portalled presentations and non-pointer activation outside the bar.
        if (!isNarrowScreen() || isHidden() || !isPlainPrimaryActivation(event)) return;
        if (panel.closest('.hidden, [hidden]')) return;
        if (event.composedPath().some(node => node.matches?.(otherControls))) return;
        if (event.detail && !event.composedPath().some(node => node.matches?.('.modal_overlay, .image_first_view_overlay'))) return;
        if (isInsideFilterbarSurface(event.target, { panel, fixedToggleButton, sharedTopBar })) return;
        if (pickerDialogClicks.has(event)) return;
        onClose();
    }, { signal });
}
