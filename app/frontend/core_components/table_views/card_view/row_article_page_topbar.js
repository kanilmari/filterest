// row_article_page_topbar.js
// Builds the Page article's own top bar: menu, dataset symbol and name, close and the filter-bar opener.
// Bridges the image modal with the shared top-bar pieces and the navbar and filter-bar actions.
// Exists because the Page covers the whole application, its top bar included (owner K65, 4.12.2026).
// The article index (/articles) builds the same bar without a close (buildPageTopBar, owner K66).
//
// The bar is the first child of the Page shell and sticks to the top of the modal's
// own scrolling sheet, so it takes its height once, at the top of the article, and
// never changes the article's layout afterwards. Scrolling the sheet down slides it
// up out of view and scrolling up brings it back (owner K65b); only a transform
// moves it, so the text below never jumps. On phones the buttons are edge-to-edge
// cells of the bar, like the application's own phone bar (owner 4.12.2026).

import { buildSharedTopBarDatasetTitle, createDatasetTitleIcon, resolveDatasetHeaderTitleOverride,
    resolveDatasetIconKey } from "../../filterbar/filterbar_heading_builder.js";
import { datasetCornerControlLabels } from "../../filterbar/dataset_corner_controls.js";
import { createMaskIconSpan } from "../../../icons/icon_mask_builder.js";
import { getTableSpec } from "../../state_stores/table_specs_reader.js";
import { resolveDataset } from "../../navigation/nav_engine/dataset_access_registry.js";
import { getTranslationForKey } from "../../lang/translation_handler.js";
import { showNavbarVisibility } from "../../navigation/menu_button/navbar_visibility_handler.js";
import { isSharedTopBarHostActive } from "../../filterbar/shared_topbar_builder.js";
import { cancelFiltersArrivalRequest, requestFiltersOnArrival, settleFiltersArrivalRequest }
    from "../../navigation/nav_engine/filters_arrival_request.js";

// Scrolling less than this in one frame neither hides nor shows the bar, so a
// trembling finger or a trackpad's tail does not make it flicker.
export const PAGE_TOPBAR_SCROLL_THRESHOLD_PX = 8;
export const PAGE_TOPBAR_HIDDEN_CLASS = "row_article_page_topbar--hidden";

/**
 * After the Page has closed: opens the dataset's filter bar. Over the dataset's own
 * list (or article) its bar takes the request at once; over another page, such as
 * Home, the dataset's list opens with its filters, as Home's Filter results link does.
 * A request no bar takes ends here, so it never opens the filters on a later visit.
 */
export async function openDatasetFiltersAfterPage(tableName) {
    const panel = document.getElementById(`${tableName}_filterBar_panel`);
    const token = requestFiltersOnArrival(tableName);
    if (panel && typeof panel.__syncSharedTopBar === "function" && isSharedTopBarHostActive(panel)) {
        panel.__syncSharedTopBar();
        settleFiltersArrivalRequest(token);
        return;
    }
    try {
        const { openNavTab } = await import("../../navigation/main_tabs/main_tab_printer.js");
        if ((await openNavTab(tableName, { forceReload: true }))?.abort) cancelFiltersArrivalRequest(token);
        else settleFiltersArrivalRequest(token);
    } catch (error) {
        cancelFiltersArrivalRequest(token);
        console.warn("Page filter bar opening failed:", error?.message || error);
    }
}

/**
 * What the bar shows of the dataset. The navigation catalogue that draws the
 * dataset's tab gives its symbol to every reader, visitors included; an
 * administrator's loaded table settings, when present, take precedence.
 */
function readDatasetSpec(tableName) {
    const entry = resolveDataset({ name: tableName });
    return { ...(entry.status === "found" ? entry.dataset : {}), ...(getTableSpec(tableName) || {}) };
}

function buildButton(classNames, testId, onActivate, { stopPropagation = false } = {}) {
    const button = document.createElement("button");
    button.type = "button";
    button.classList.add(...classNames);
    button.dataset.testid = testId;
    button.addEventListener("click", (event) => {
        // The navbar closes on a click outside it on narrow screens; the menu
        // this click asks for must not count as such a click.
        if (stopPropagation) event.stopPropagation();
        onActivate();
    });
    return button;
}

function setLabel(button, label) {
    button.title = label;
    button.setAttribute("aria-label", label);
}

/** The dataset's symbol and localized name, as its navigation tab shows them. */
function buildDatasetIdentity(tableName) {
    const tableSpec = readDatasetSpec(tableName);
    const identity = document.createElement("div");
    identity.classList.add("row_article_page_topbar__identity");
    const icon = createDatasetTitleIcon(resolveDatasetIconKey(tableName, tableSpec),
        ["filterbar-dataset-title-icon", "row_article_page_topbar__icon"]);
    if (icon) identity.append(icon);
    const title = buildSharedTopBarDatasetTitle(tableName, resolveDatasetHeaderTitleOverride(tableName, tableSpec));
    title.classList.add("row_article_page_topbar__title");
    identity.append(title);
    return identity;
}

/**
 * Builds the Page's bar. `onClose` closes the Page. `onLeave(action)` closes it and runs
 * `action` once it has closed: the menu then opens the navbar, the filter button
 * the dataset's filter bar, so neither opens underneath the Page.
 * @returns {{ element: HTMLElement, bindScroll: (sheet: HTMLElement) => void, destroy: () => void }}
 */
export function buildRowArticlePageTopBar({ tableName, onClose, onLeave }) {
    return buildPageTopBar({
        identity: buildDatasetIdentity(tableName),
        onMenu: () => onLeave(() => showNavbarVisibility()),
        onFilters: () => onLeave(() => openDatasetFiltersAfterPage(tableName)),
        onClose,
    });
}

/**
 * Builds the bar for a page of its own: the menu, `identity` (the page's name) and,
 * at the end, a close when `onClose` is given and the filter button. The article
 * index (/articles) uses it without a close (owner K66).
 * @returns {{ element: HTMLElement, filters: HTMLButtonElement, bindScroll: (sheet: HTMLElement) => void, destroy: () => void }}
 */
export function buildPageTopBar({ identity, onMenu, onFilters, onClose = null }) {
    const element = document.createElement("div");
    element.classList.add("row_article_page_topbar");
    element.dataset.testid = "row-article-page-topbar";

    // The look comes from the application's own bar controls; the cell layout is this bar's.
    const menu = buildButton(["dataset-shared-topbar__menu-button", "row_article_page_topbar__cell",
        "row_article_page_topbar__menu"], "row-article-page-topbar-menu", onMenu, { stopPropagation: true });
    menu.textContent = "☰";

    const end = document.createElement("div");
    end.classList.add("row_article_page_topbar__end");
    const close = onClose ? buildButton(["dataset-shared-topbar__article-close", "row_article_page_topbar__cell",
        "row_article_page_topbar__close"], "row-article-page-topbar-close", onClose) : null;
    if (close) close.textContent = "×";
    const filters = buildButton(["filterbar-fixed-toggle", "filterbar-fixed-toggle--hosted",
        "filterbar-fixed-toggle--exposed", "row_article_page_topbar__cell", "row_article_page_topbar__filters"],
    "row-article-page-topbar-filters", onFilters);
    filters.append(createMaskIconSpan("/frontend/icons/general/filterbar-toggle-icon.svg", ["filterbar-fixed-toggle-icon"]));
    end.append(...(close ? [close] : []), filters);
    element.append(menu, identity, end);

    const refreshLabels = () => {
        const labels = datasetCornerControlLabels();
        setLabel(menu, labels.menu);
        setLabel(filters, labels.show);
        if (close) setLabel(close, getTranslationForKey("close", { countUsage: false }) || "Close");
    };
    refreshLabels();
    const languageObserver = new MutationObserver(refreshLabels);
    languageObserver.observe(document.documentElement, { attributes: true, attributeFilter: ["lang"] });

    let unbindScroll = () => {};
    const show = () => element.classList.remove(PAGE_TOPBAR_HIDDEN_CLASS);
    // Keyboard focus in the bar keeps it in sight; the dialog's own initial focus
    // (the first button, without a visible focus ring) does not.
    const keyboardFocusInside = () => element.querySelector(":focus-visible") !== null;
    // Read once the focus has settled: what the focus ring shows is decided as focus moves.
    const onFocusIn = () => queueMicrotask(() => { if (keyboardFocusInside()) show(); });
    element.addEventListener("focusin", onFocusIn);

    /** Hides the bar while the sheet is scrolled down and brings it back on scrolling up. */
    function bindScroll(sheet) {
        unbindScroll();
        if (!(sheet instanceof HTMLElement)) return;
        let lastTop = sheet.scrollTop;
        let frame = 0;
        const update = () => {
            frame = 0;
            const top = sheet.scrollTop;
            const delta = top - lastTop;
            // Near the top the bar always shows: there it covers nothing.
            if (top <= element.offsetHeight) show();
            else if (delta > PAGE_TOPBAR_SCROLL_THRESHOLD_PX && !keyboardFocusInside()) element.classList.add(PAGE_TOPBAR_HIDDEN_CLASS);
            else if (delta < -PAGE_TOPBAR_SCROLL_THRESHOLD_PX) show();
            // Small movements accumulate until they pass the threshold in one direction.
            if (Math.abs(delta) > PAGE_TOPBAR_SCROLL_THRESHOLD_PX || top <= element.offsetHeight) lastTop = top;
        };
        const onScroll = () => { if (!frame) frame = requestAnimationFrame(update); };
        sheet.addEventListener("scroll", onScroll, { passive: true });
        unbindScroll = () => {
            sheet.removeEventListener("scroll", onScroll);
            if (frame) cancelAnimationFrame(frame);
            frame = 0;
            unbindScroll = () => {};
        };
    }

    function destroy() {
        unbindScroll();
        languageObserver.disconnect();
        element.removeEventListener("focusin", onFocusIn);
    }

    return { element, filters, bindScroll, destroy };
}
