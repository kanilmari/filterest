// main_tab_printer.js
// Generates and manages the main navigation tabs for the application.
// Bridges navigation events, permission checks, and dataset state to render the top tab bar.
// Exists to centralise tab rendering so every navigation event updates the tab bar through a single entry point.

import { handle_all_navigation } from "../nav_engine/navigation_handler.js";
import { custom_views } from "../admin_and_user_tools/custom_view_reader.js";
import { handleLoginShellEntry } from "../../auth/login_shell_entry.js";
import { requestLoginRedirect } from "../../auth/login_redirect_handler.js";
import { showRequestFailureNotice } from "../../error_and_status_handling/request_failure_notice.js";
import {
    navigateToPostLogoutPath,
    performSpaLogoutReset,
    navigateToSignOut,
} from "../../auth/logout_shell_reset.js";
import { getButtonState, setAuthModes } from "../../admin_tools/auth_mode_handler.js";
import {
    applyPermission,
    hasDatasetPermission,
    primeMultipleDatasetPermissions,
} from "../../route_permission_checker.js";
import { getSelectedDataset, clearSelectedDataset } from "../../state_stores/dataset_selection_saver.js";
import { endpoint_router } from "../../endpoints/endpoint_router.js";
import { canReadDatasetFromRegistry } from "../nav_engine/dataset_access_registry.js";
import { asksBrowserToOpenElsewhere, bindLiveLinkAddress, withAddressLanguage } from "../nav_engine/live_link_address.js";
import { DATASET_PREFIX, useStorageParams, useUrlParams } from "../nav_engine/query_params.js";
import { buildDatasetPath } from "../nav_engine/dataset_aliases.js";
import { fetchProjectTabs, acceptMainDatasetTabs, AUTH_ACTION_TAB_IDS } from "./main_dataset_tabs.js";
import { SIDE_MENU_RENDERED_ATTRIBUTE, syncSideMenuTabShape } from "./side_menu_tab_shape.js";
import { renderNavbarAllArticlesLink } from "../navbar/navbar_all_articles_link.js";
import { mountNavbarSiteArticleLinks } from "../navbar/navbar_site_article_links.js";
import { loadSiteArticleButtons } from "../site_article_buttons/site_article_buttons_store.js";
import { getTabIconPath } from "./tab_icon_library.js";
import { buildTabOutlinePresentation } from "./tab_presentation_builder.js";
import {
    applyMainTabActiveState,
    refreshMainTabPresentation,
} from "./main_tab_active_state.js";
import { updateBrowserTabTitle } from "../nav_engine/browser_tab_title_writer.js";
import { closeOverlayNavbarOnNavigation, NAVBAR_VISIBILITY_CHANGED_EVENT } from "../menu_button/navbar_visibility_handler.js";
import { resolveFilterBarElement } from "../../filterbar/filterbar_engine/filterbar_visibility_handler.js";
import { createSymbolMaskElement } from "../../../reusable_components/symbol_asset_resolver.js";
import { isSeparateFrontPageEnabled, openFrontPage } from "../../front_page/front_page_navigation.js";
import { renderNavbarFrontPage } from "../../front_page/navbar_front_page.js";
import { publicArticlesOwnsEntry } from "../../public_articles/public_articles_state.js";

/** User friendly tabs **/
// Imports and SVG paths defined already...

// Staattiset välilehdet (login, register, logout, user, users)
const MULTILINE_TAB_TEXT_CLASS = "tab_button_text--multiline";
let _tabTextLayoutFrame = 0;
let _tabTextObserver = null;
let _observedTabContainer = null;
let _tabRenderGeneration = 0;
let _tabSvgDefinitionId = 0;

function syncNavTabTextLineClasses(container = document.getElementById("navmenu")) {
    if (!(container instanceof HTMLElement)) {
        return;
    }

    const textNodes = container.querySelectorAll(".tab_button_text");
    textNodes.forEach((textNode) => {
        if (!(textNode instanceof HTMLElement)) {
            return;
        }

        // Measure with the base font size first so the multiline class is stable.
        textNode.classList.remove(MULTILINE_TAB_TEXT_CLASS);

        const computed = window.getComputedStyle(textNode);
        const fontSize = Number.parseFloat(computed.fontSize) || 16;
        const lineHeightValue = Number.parseFloat(computed.lineHeight);
        const lineHeight = Number.isFinite(lineHeightValue)
            ? lineHeightValue
            : fontSize * 1.2;
        const lineCount = Math.round(textNode.scrollHeight / lineHeight);

        textNode.classList.toggle(MULTILINE_TAB_TEXT_CLASS, lineCount > 1);
    });
}

function scheduleNavTabTextLineClassSync(container = document.getElementById("navmenu")) {
    if (_tabTextLayoutFrame) {
        cancelAnimationFrame(_tabTextLayoutFrame);
    }

    _tabTextLayoutFrame = requestAnimationFrame(() => {
        _tabTextLayoutFrame = 0;
        syncNavTabTextLineClasses(container);
    });
}

function ensureNavTabTextLayoutObserver(container) {
    if (!(container instanceof HTMLElement)) {
        return;
    }

    if (_observedTabContainer === container && _tabTextObserver) {
        return;
    }

    if (_tabTextObserver) {
        _tabTextObserver.disconnect();
    }

    _observedTabContainer = container;
    _tabTextObserver = new MutationObserver(() => {
        scheduleNavTabTextLineClassSync(container);
    });
    _tabTextObserver.observe(container, {
        childList: true,
        characterData: true,
        subtree: true,
    });
}

function hasExplicitAuthShellEntry() {
    const params = new URLSearchParams(window.location.search);
    return params.get("login-entry") === "1" || params.get("register-entry") === "1";
}

export async function initTabs({ dataAlreadyLoaded = false, preloadedContentTablesResponse = null } = {}) {
    const renderGeneration = ++_tabRenderGeneration;
    const container = document.getElementById("navmenu");

    // Tarkistetaan löytyikö container
    if (!container) {
        console.warn("container not found 🤔");
        return;
    }

    container.replaceChildren();
    // Until this rebuild has rendered its buttons they do not decide the menu's tab shape.
    container.setAttribute(SIDE_MENU_RENDERED_ATTRIBUTE, "false");
    // New SVG buttons start rectangular. A preloaded admin view can return
    // before openNavTab recomputes the shape, so clear the old rounded overlap
    // along with its buttons. Normal dataset activation restores its own offset.
    container.style.right = "0px";
    ensureNavTabTextLayoutObserver(container);

    // Determine auth state: "login" means user is NOT logged in
    let isLoggedIn = false;
    try {
        isLoggedIn = getButtonState() === 'logout';
    } catch (_) { /* not set yet — treat as not logged in */ }
    renderNavbarAuthActions({ isLoggedIn });
    renderNavbarFrontPage({ isLoggedIn });

    // For guests: try fetching datasets (works when login_to_browse=false and guest
    // has permissions). suppressAuthRedirect prevents navigating away on 401/403 —
    // the catch block falls back to static tabs instead.
    const tabResult = await fetchProjectTabs({
        preloadedContentTablesResponse,
        suppressAuthRedirect: !isLoggedIn,
    });

    // Authentication, bootstrap, and tree-refresh paths can request a rebuild
    // concurrently. Only the newest request may append buttons; otherwise an
    // older response can finish later and add a second Users tab to the new bar.
    if (renderGeneration !== _tabRenderGeneration || !acceptMainDatasetTabs(tabResult, isLoggedIn)) {
        return;
    }

    const allTabs = tabResult.tabs;
    const datasetPermissionFallbackRequests = allTabs
        .filter((tabData) => tabData.dataset && tabData.route)
        .filter((tabData) => canReadDatasetFromRegistry(tabData.dataset) === null)
        .map((tabData) => ({
            dataset: tabData.dataset,
            routes: [tabData.route],
        }));
    const datasetPermissionFallbackPromise = datasetPermissionFallbackRequests.length > 0
        ? primeMultipleDatasetPermissions(datasetPermissionFallbackRequests)
        : Promise.resolve(new Map());

    // A dataset can appear twice in an older tab-order payload even though it
    // has only one database registration. Render each stable tab identifier
    // once so both buttons cannot target and activate the same dataset.
    const renderedTabIds = new Set();
    allTabs.forEach((tabData) => {
        if (AUTH_ACTION_TAB_IDS.has(tabData.id)) return;
        if (renderedTabIds.has(tabData.id)) return;

        // Filter by auth state: nonUserContent tabs only for anon, userContent only for logged-in
        if (tabData.nonUserContent && isLoggedIn) return;
        if (tabData.userContent && !isLoggedIn) return;

        // Hide register tab when registration is disabled in system_config
        if (tabData.id === 'register') {
            const regEnabled = localStorage.getItem('registration_enabled');
            if (regEnabled !== 'true') return;
        }

        renderedTabIds.add(tabData.id);

        // A dataset's entry is a real link to the dataset's own address: search
        // engines follow it, and a person can open it in a new tab or copy it.
        // The application still opens it in place (attachFastTabOpenHandlers).
        // Entries that are not a dataset (signing in, registration) stay buttons.
        const datasetAddress = tabData.dataset && tabData.route
            ? buildDatasetPath(tabData.dataset, DATASET_PREFIX) : null;
        const tabButton = document.createElement(datasetAddress ? "a" : "button");
        if (datasetAddress) {
            // Kept on the dataset's current public name and the page's address
            // language while the menu stays on the page (live_link_address.js).
            bindLiveLinkAddress(tabButton, () => withAddressLanguage(buildDatasetPath(tabData.dataset, DATASET_PREFIX)));
            tabButton.dataset.linkDataset = tabData.dataset;
            // A link is draggable by default; only an administrator's reordering
            // makes a tab draggable (tab_reorder_handler.js).
            tabButton.draggable = false;
        }
        tabButton.classList.add("navtablinks");
        tabButton.setAttribute("data-id", tabData.id);
        tabButton.dataset.testid = `tab-${tabData.id}`;
        if (tabData.langKey) {
            tabButton.dataset.langKey = tabData.langKey;
        }
        attachFastTabOpenHandlers(tabButton, tabData.id);

        createSVGTabButton(tabButton, tabData.text, tabData.svgPath, tabData.iconKey);
        /* Skip permission checks for public-facing tabs (login, register) —
           anonymous users have no cached permissions so applyPermission
           would incorrectly hide them.
           Also skip for core auth-UI tabs (logout, user/account) — these are
           not data-access endpoints; visibility is already controlled by
           userContent: true (only shown when logged in). Every logged-in user
           must be able to log out and access their account regardless of role. */
        if (tabData.nonUserContent) {
            // Always visible for non-logged-in users; no permission gate needed
        } else if (tabData.id === 'logout' || tabData.id === 'user') {
            // Auth-UI tabs: visible to all logged-in users, no permission gate needed
        } else if (tabData.dataset && tabData.route) {
            const canReadDataset = canReadDatasetFromRegistry(tabData.dataset);
            if (canReadDataset === false) {
                tabButton.style.display = 'none';
            } else if (canReadDataset === true) {
                // /api/datasets already confirmed the dataset is readable.
            } else {
                tabButton.style.display = 'none';
                datasetPermissionFallbackPromise.then(() =>
                    hasDatasetPermission(tabData.route, tabData.dataset)
                ).then((allowed) => {
                    if (!allowed) return;
                    tabButton.style.display = '';
                    // A tab revealed late joins the set that decides the menu's shape.
                    syncSideMenuTabShape();
                });
            }
        } else if (tabData.route) {
            applyPermission(tabButton, tabData.route);
        }
        container.appendChild(tabButton);
    });

    scheduleNavTabTextLineClassSync(container);
    // The menu's link to the plain article index follows the datasets it shows.
    renderNavbarAllArticlesLink({
        tabs: allTabs.filter((tabData) => tabData.dataset && canReadDatasetFromRegistry(tabData.dataset) !== false),
    });

    const mayBrowse = isLoggedIn || localStorage.getItem('login_required_for_browse') !== 'true';
    // The site's every-page article buttons follow this viewer: a rebuild after a
    // sign-in or sign-out reads them again. A visitor who must sign in reads none.
    mountNavbarSiteArticleLinks();
    if (mayBrowse) void loadSiteArticleButtons({ force: true });
    const opensHome = isSeparateFrontPageEnabled() && window.location.pathname === '/' && mayBrowse;
    // The rendered buttons decide the menu's shape (side_menu_tab_shape.js) and take it at once, without a
    // morph: an already shown Home opens without another refresh, and no view changes the shape later.
    container.setAttribute(SIDE_MENU_RENDERED_ATTRIBUTE, "true");
    syncSideMenuTabShape(container);
    refreshMainTabPresentation("", { instant: true });

    if (!isLoggedIn && hasExplicitAuthShellEntry()) {
        return;
    }

    if (opensHome) {
        await openFrontPage({ replace: true });
        return;
    }
    // The article index the startup took over (K66) stays: no tab opens over it.
    if (publicArticlesOwnsEntry()) {
        return;
    }

    // Determine which tab to auto-open.
    // Key invariant: skipNavigation is ONLY used when dataAlreadyLoaded is true
    // (i.e. load_tables() already rendered content). This prevents the empty-page
    // bug where stale sessionStorage caused skipNavigation on a page with no content.
    const selectedDataset = getSelectedDataset();
    const matchingTab = selectedDataset
        ? container.querySelector(`.navtablinks[data-id="${selectedDataset}"]`)
        : null;

    if (matchingTab) {
        // Tab exists in the current bar — navigate only if data wasn't loaded yet
        openNavTab(selectedDataset, { skipNavigation: dataAlreadyLoaded });
    } else {
        // load_tables() can preload datasets or custom views that are not present
        // in the top tab bar. Preserve that selection instead of clearing storage
        // or highlighting an unrelated first tab.
        if (selectedDataset && dataAlreadyLoaded) {
            return;
        }

        // No matching tab — clear stale selection that survived from a previous session
        if (selectedDataset) {
            clearSelectedDataset();
        }

        const firstTab = container.querySelector(".navtablinks");
        if (firstTab?.dataset?.id) {
            // For guests: try to open the first content tab. If none exist,
            // leave the shell as-is; login must only open from an explicit
            // user action on the login button.
            if (!isLoggedIn) {
                const contentTab = container.querySelector(
                    '.navtablinks:not([data-id="login"]):not([data-id="register"])'
                );
                if (contentTab?.dataset?.id) {
                    openNavTab(contentTab.dataset.id);
                }
            } else {
                // Logged-in but stored dataset gone — navigate to load content
                openNavTab(firstTab.dataset.id, { skipNavigation: dataAlreadyLoaded });
            }
        }
    }
}

function renderNavbarAuthActions({ isLoggedIn }) {
    const container = document.getElementById("navbarAuthActions");
    if (!(container instanceof HTMLElement)) {
        return;
    }

    container.replaceChildren();

    const actions = isLoggedIn
        ? [
            {
                id: "user",
                text: "Account",
                langKey: "account",
                iconPath: getTabIconPath("person"),
            },
            {
                id: "logout",
                text: "Logout",
                langKey: "logout",
                iconPath: getTabIconPath("logout"),
            },
        ]
        : [
            {
                id: "login",
                text: "Login",
                langKey: "login",
                iconPath: getTabIconPath("login"),
            },
        ];

    // Hiding the public entry does not hide account/logout controls or disable /login.
    if (!isLoggedIn && localStorage.getItem('show_login_button') === 'false') {
        actions.length = 0;
    }
    container.hidden = actions.length === 0;
    container.classList.toggle("navbar-auth-actions--solo", actions.length === 1);

    actions.forEach((action) => {
        container.appendChild(createNavbarAuthActionButton(action));
    });
}

function createNavbarAuthActionButton({ id, text, langKey, iconPath }) {
    const button = document.createElement("button");
    button.type = "button";
    button.classList.add("navbar-auth-action");
    button.setAttribute("data-id", id);
    button.setAttribute("aria-label", text);
    if (langKey) {
        // The visible label and the announced name follow the page language together.
        button.dataset.ariaLabelLangKey = langKey;
    }
    button.dataset.testid = `navbar-auth-${id}`;
    button.addEventListener("click", () => {
        void openNavTab(id);
    });

    button.appendChild(createNavbarAuthActionIcon(iconPath));

    const textSpan = document.createElement("span");
    textSpan.classList.add("navbar-auth-action-text");
    textSpan.textContent = text;
    if (langKey) {
        textSpan.dataset.langKey = langKey;
    }
    button.appendChild(textSpan);

    return button;
}

function attachFastTabOpenHandlers(button, tabId) {
    let suppressClickAfterMouseDown = false;

    button.addEventListener("mousedown", (event) => {
        // An administrator's press may become a native drag. Opening its
        // dataset here tears down Home and moves the navbar before the drop.
        // Draggable tabs navigate on click, after the drag handler's guard.
        if (event.defaultPrevented || event.button !== 0 || button.draggable
            || asksBrowserToOpenElsewhere(event, button)) {
            return;
        }
        suppressClickAfterMouseDown = true;
        closeOverlayNavbarOnNavigation(event);
        void openNavTab(tabId);
    });

    button.addEventListener("mouseleave", () => {
        suppressClickAfterMouseDown = false;
    });

    button.addEventListener("click", (event) => {
        if (suppressClickAfterMouseDown) {
            suppressClickAfterMouseDown = false;
            event.preventDefault();
            return;
        }
        if (asksBrowserToOpenElsewhere(event, button)) return;
        // A dataset's link is opened by the application, not by loading a new page.
        event.preventDefault();
        closeOverlayNavbarOnNavigation(event);
        void openNavTab(tabId);
    });
}

function createNavbarAuthActionIcon(iconPathD) {
    const svgNS = "http://www.w3.org/2000/svg";
    const icon = document.createElementNS(svgNS, "svg");
    icon.classList.add("navbar-auth-action-icon");
    icon.setAttribute("aria-hidden", "true");
    icon.setAttribute("width", "24");
    icon.setAttribute("height", "24");
    icon.setAttribute("viewBox", "0 -960 960 960");

    const iconPath = document.createElementNS(svgNS, "path");
    iconPath.setAttribute("d", iconPathD);
    icon.appendChild(iconPath);

    return icon;
}

function createSVGTabButton(tabElement, buttonText, iconPathD, iconKey = "") {
    const svgNS = "http://www.w3.org/2000/svg";
    const svg = document.createElementNS(svgNS, "svg");
    const initialOutlinePresentation = buildTabOutlinePresentation({
        isNarrow: false,
        isNavbarOverlay: true,
        isActive: false,
    });
    svg.setAttribute("width", String(initialOutlinePresentation.width));
    svg.setAttribute("height", String(initialOutlinePresentation.height));
    svg.setAttribute("viewBox", initialOutlinePresentation.viewBox);
    svg.setAttribute("preserveAspectRatio", "none");
    svg.classList.add("svg-container");
    svg.setAttribute("aria-hidden", "true");

    _tabSvgDefinitionId += 1;
    const definitionId = `navtab-${_tabSvgDefinitionId}`;
    const glowId = `${definitionId}-glow`;
    const defs = document.createElementNS(svgNS, "defs");
    const glowGradient = document.createElementNS(svgNS, "linearGradient");
    glowGradient.setAttribute("id", glowId);
    glowGradient.setAttribute("x1", "0%");
    glowGradient.setAttribute("x2", "100%");
    glowGradient.setAttribute("y1", "0%");
    glowGradient.setAttribute("y2", "0%");
    [
        ["0%", "1"],
        ["28%", "0.72"],
        ["100%", "0"],
    ].forEach(([offset, opacity]) => {
        const stop = document.createElementNS(svgNS, "stop");
        stop.setAttribute("offset", offset);
        stop.setAttribute("stop-opacity", opacity);
        stop.classList.add("navtab-active-glow-stop");
        glowGradient.appendChild(stop);
    });
    defs.appendChild(glowGradient);
    svg.appendChild(defs);

    const fillPath = document.createElementNS(svgNS, "path");
    fillPath.classList.add("navtab-shape-path", "navtab-fill-path");
    fillPath.setAttribute("d", initialOutlinePresentation.pathD);
    fillPath.setAttribute("fill", initialOutlinePresentation.fill);
    svg.appendChild(fillPath);

    const outlinePath = document.createElementNS(svgNS, "path");
    outlinePath.classList.add("navtab-shape-path", "navtab-stroke-path");
    outlinePath.setAttribute("d", initialOutlinePresentation.pathD);
    outlinePath.setAttribute("stroke", "var(--border_color)");
    outlinePath.setAttribute("stroke-width", initialOutlinePresentation.strokeWidth);
    outlinePath.setAttribute("vector-effect", "non-scaling-stroke");
    outlinePath.setAttribute("fill", "none");
    svg.appendChild(outlinePath);

    const glowPath = document.createElementNS(svgNS, "path");
    glowPath.classList.add("navtab-shape-path", "navtab-active-glow-path");
    glowPath.setAttribute("d", initialOutlinePresentation.pathD);
    glowPath.setAttribute("fill", "none");
    glowPath.setAttribute("stroke", `url(#${glowId})`);
    glowPath.setAttribute("stroke-width", "3");
    glowPath.setAttribute("vector-effect", "non-scaling-stroke");
    svg.appendChild(glowPath);

    tabElement.appendChild(svg);

    // Database-driven icons use reviewed filesystem assets. Static auth controls
    // keep their established inline paths so this metadata slice cannot affect them.
    const icon = iconKey
        ? createSymbolMaskElement(iconKey, "navtab_icon")
        : document.createElementNS(svgNS, "svg");
    if (!iconKey) {
        icon.classList.add("navtab_icon");
        icon.setAttribute("aria-hidden", "true");
        icon.setAttribute("width", "26");
        icon.setAttribute("height", "26");
        icon.setAttribute("viewBox", "0 -960 960 960");
        const iconPath = document.createElementNS(svgNS, "path");
        iconPath.setAttribute("d", iconPathD);
        icon.appendChild(iconPath);
    }
    tabElement.appendChild(icon);

    const textSpan = document.createElement("span");
    textSpan.classList.add("tab_button_text");
    textSpan.innerText = buttonText;
    tabElement.appendChild(textSpan);

    tabElement.dataset.tabPresentation = initialOutlinePresentation.state;
}

/**
 * Avaa nav-välilehden ja päivittää ulkoasun.
 * @param {string}  tableName                 – taulun / näkymän nimi
 * @param {Object}  [options]
 * @param {boolean} [options.skipNavigation]  – ohita varsinainen navigointi
 * @param {boolean} [options.forceReload]     – pakota näkymän sisältö renderöitymään uudelleen
 */
export async function openNavTab(tableName, options = {}) {

    const { skipNavigation = false, skipUrlUpdate = false, forceReload = false, replacementParams, replaceUrl = false } = options;

    /* --- Special handling: login opens modal, logout does full cleanup --- */
    if (tableName === 'login' && !skipNavigation) {
        await requestLoginRedirect({ userInitiated: true });
        return;
    }
    if (tableName === 'logout' && !skipNavigation) {
        try {
            const logoutResult = await performSpaLogoutReset();
            if (navigateToPostLogoutPath(logoutResult?.postLogoutPath)) {
                return;
            }
            await setAuthModes();
            await initTabs({ dataAlreadyLoaded: false });
            await handleLoginShellEntry();
        } catch (err) {
            console.warn("SPA logout reset failed, falling back to a full sign-out:", err);
            if (!(await navigateToSignOut())) {
                // Nothing reached the server, so nothing signed the person out --
                // and they are not shown a page that pretends otherwise. The
                // sentence is the same one the server uses when it cannot record a
                // sign-out: it could not be confirmed, close the tabs, and sign in
                // and out again once the connection is back.
                showRequestFailureNotice("sign_out_not_recorded_close_tabs");
            }
        }
        return;
    }

    /* 1) Varsinainen navigaatio taulun/välinäkymän sisään ---------------- */
    if (!skipNavigation) {
        useStorageParams();
        const result = await handle_all_navigation(tableName, custom_views, {
            skipUrlUpdate, forceReload, ...(replacementParams === undefined ? {} : { replacementParams }),
            ...(replaceUrl ? { replaceUrl } : {}),
        });
        useUrlParams();
        if (result?.abort) return result;
    }

    /* 2) Päivitetään SVG-tabien aktiivisuus ja visuaalinen tila ---------- */
    applyMainTabActiveState(tableName, { viewDatasetName: tableName });
    // A tab can settle here without the navigation pipeline having run: the site root
    // reopens a tab with skipNavigation when its content is already loaded, so nothing
    // else asks for a retitle. The title owner keeps one title per transition, so
    // asking again after an ordinary navigation writes nothing new.
    void updateBrowserTabTitle({ dataset: tableName });
    scheduleNavTabTextLineClassSync();
    focusPrimaryDatasetSearch(tableName);
    return { abort: false };
}

export async function updateTabPathsForView(datasetName) {
    refreshMainTabPresentation(datasetName);
    scheduleNavTabTextLineClassSync();
}

function focusPrimaryDatasetSearch(datasetName) {
    requestAnimationFrame(() => {
        const filterBar = resolveFilterBarElement(datasetName);
        if (!filterBar) {
            return;
        }

        const tablePartsContainer = document.getElementById(
            `${datasetName}_tab_parts_container`
        );
        if (!tablePartsContainer) {
            return;
        }

        const searchInput = tablePartsContainer.querySelector(
            ".dataset-search-input[data-dataset-search-variant='filterbar']"
        );
        if (!(searchInput instanceof HTMLElement)) {
            return;
        }

        try {
            searchInput.focus({ preventScroll: true });
        } catch (_err) {
            searchInput.focus();
        }
    });
}

// Päivitä välilehdet ruudun koon muuttuessa (debounced 150ms)
let _tabsResizeTimer = null;
window.addEventListener("resize", () => {
    clearTimeout(_tabsResizeTimer);
    _tabsResizeTimer = setTimeout(() => {
        const selectedTable = getSelectedDataset();
        if (selectedTable) {
            updateTabPathsForView(selectedTable);
        } else if (isSeparateFrontPageEnabled()) {
            refreshMainTabPresentation();
        }
    }, 150);
});

window.addEventListener(NAVBAR_VISIBILITY_CHANGED_EVENT, () => {
    const selectedTable = getSelectedDataset();
    if (selectedTable) {
        updateTabPathsForView(selectedTable);
    } else if (isSeparateFrontPageEnabled()) {
        refreshMainTabPresentation();
    }
});
