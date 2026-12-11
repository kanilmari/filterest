// public_articles_view.js
// Draws the article index (/articles, /articles/{dataset}) inside the application (owner K66, 4.12.2026).
// Bridges the server's own list (public_articles_document.js), the shared page bar and Home's filter arrival (K67).
// The list is the server's HTML as it is: real links, the same headings and paging, so nothing is built twice.

import { getOrCreateContainer } from "../../reusable_components/dom_container_builder.js";
import { VIEW_DEACTIVATE_EVENT } from "../../reusable_components/view_lifecycle_events.js";
import { createAnchoredActionMenu } from "../../reusable_components/action_menu/anchored_action_menu.js";
import { buildPageTopBar, openDatasetFiltersAfterPage } from "../table_views/card_view/row_article_page_topbar.js";
import { getTranslationForKey } from "../lang/translation_handler.js";
import { showNavbarVisibility, syncNavbarMenuButtonAccessibility } from "../navigation/menu_button/navbar_visibility_handler.js";
import { resolveDataset } from "../navigation/nav_engine/dataset_access_registry.js";
import { bindDatasetLanguageRenderer } from "../table_views/dataset_value_localizer.js";

// The dataset choice is named like Home's Filter results link and the filter bar's own control.
const CHOICE_LABEL_KEY = "filterbar_filter_results";

export const PUBLIC_ARTICLES_VIEW = "public_articles";
export const PUBLIC_ARTICLES_CONTAINER_ID = "public_articles_container";

// The application's floating menu button gives way to a visible bar's own menu cell, by the
// ownership the dataset bar uses (dataset_corner_controls.js): the owner hides it and only the
// owner shows it again.
const MENU_SOURCE_HIDDEN = "shared-topbar-menu-source-hidden";

function claimMenuSource(state) {
    const source = document.getElementById("showMenuButton");
    if (!source) return;
    source.__sharedTopbarMenuOwner = state;
    source.classList.add(MENU_SOURCE_HIDDEN);
    syncNavbarMenuButtonAccessibility();
}

function releaseMenuSource(state) {
    const source = document.getElementById("showMenuButton");
    if (source?.__sharedTopbarMenuOwner !== state) return;
    source.__sharedTopbarMenuOwner = null;
    source.classList.remove(MENU_SOURCE_HIDDEN);
    syncNavbarMenuButtonAccessibility();
}

let pagePending = null;
let callbacks = { onNavigate: () => false, onLanguage: () => {}, onLeave: () => {} };
const mounted = new WeakMap();

/** The navigation module tells the view what a list link, a language change and leaving do. */
export function configurePublicArticlesView(next) {
    callbacks = { ...callbacks, ...next };
}

/** The page the next load of the view draws (from fetchPublicArticlesPage, or the landing's server list). */
export function setPublicArticlesPageToRender(page) {
    pagePending = page;
}

/** The view's loader (custom_view_reader.js): draws the page set just before navigation. */
export function renderPublicArticlesView() {
    const container = getOrCreateContainer(PUBLIC_ARTICLES_CONTAINER_ID);
    const page = pagePending;
    pagePending = null;
    if (page) showPublicArticlesPage(container, page);
}

/** True while the view is the one on screen. */
export function isPublicArticlesViewShown() {
    const container = document.getElementById(PUBLIC_ARTICLES_CONTAINER_ID);
    return Boolean(container?.isConnected && !container.classList.contains("hidden") && mounted.has(container));
}

/** The datasets a list offers, from its own section links (/articles/{dataset}), as the reader sees them. */
function datasetsOf(page) {
    const fromAddress = page.address.match(/^\/articles\/([^/?#]+)/);
    const named = fromAddress
        ? [{ title: page.list.querySelector("h1")?.textContent?.trim() || "", name: decodeURIComponent(fromAddress[1]) }]
        : [...page.list.querySelectorAll('section > h2 > a[href]')].map(link => ({
            title: link.textContent.trim(),
            name: decodeURIComponent(new URL(link.getAttribute("href"), window.location.href).pathname.replace(/^\/articles\//, "")),
        }));
    return named.map(({ title, name }) => {
        const entry = resolveDataset({ name });
        return entry.status === "found" ? { title, dataset: entry.dataset.dataset_name } : null;
    }).filter(Boolean);
}

/**
 * K67: the filter button opens the dataset's own list with its filter bar, as Home's
 * Filter results link does. With several datasets it first offers them in the
 * application's action menu (keyboard, focus and closing as everywhere else), named
 * with Home's Filter results key; dataset names come from the server's list.
 * Bound again for every page shown, so the choices and the name follow the language.
 */
function bindDatasetChoice(state) {
    state.choice?.dispose();
    state.choice = createAnchoredActionMenu({
        trigger: state.bar.filters,
        owner: state.scroller,
        menuLabel: getTranslationForKey(CHOICE_LABEL_KEY, { fallback: "Filter results" }),
        menuLabelLangKey: CHOICE_LABEL_KEY,
        testid: "public-articles-dataset-choice",
        buildItems: () => {
            const datasets = datasetsOf(state.page);
            // One dataset has nothing to choose: the button opens it (openOnlyDataset).
            return datasets.length > 1 ? datasets.map(({ title, dataset }) => ({ value: dataset, label: title })) : [];
        },
        onSelect: (dataset) => void openDatasetFiltersAfterPage(dataset),
    });
}

/** A dataset's own list, or an index with one dataset, opens that dataset at once. */
function openOnlyDataset(state) {
    const datasets = datasetsOf(state.page);
    if (datasets.length === 1) void openDatasetFiltersAfterPage(datasets[0].dataset);
}

function buildTitle(text) {
    const identity = document.createElement("div");
    identity.className = "row_article_page_topbar__identity";
    const title = document.createElement("div");
    title.className = "dataset-shared-topbar__dataset-title row_article_page_topbar__title";
    title.textContent = text;
    identity.append(title);
    return identity;
}

function mount(container) {
    container.classList.add("public_articles_host");
    const scroller = document.createElement("div");
    scroller.className = "public_articles_view";
    scroller.dataset.testid = "public-articles-view";
    const state = { scroller, page: null, language: "" };
    state.bar = buildPageTopBar({
        identity: buildTitle(""),
        onMenu: () => showNavbarVisibility(),
        onFilters: () => openOnlyDataset(state),
    });
    state.list = document.createElement("main");
    state.list.className = "public_articles_list";
    state.list.dataset.testid = "public-articles-list";
    scroller.append(state.bar.element, state.list);
    container.replaceChildren(scroller);
    state.bar.bindScroll(scroller);
    // Real links stay real: the application takes only the ones it can open itself.
    state.list.addEventListener("click", (event) => {
        if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
        const link = event.target instanceof Element ? event.target.closest("a[href]") : null;
        if (!link || !state.list.contains(link) || link.target) return;
        if (callbacks.onNavigate(new URL(link.href, window.location.href))) event.preventDefault();
    });
    // The action menu closes itself when the view leaves.
    container.addEventListener(VIEW_DEACTIVATE_EVENT, () => {
        releaseMenuSource(state);
        callbacks.onLeave();
    });
    mounted.set(container, state);
    return state;
}

/**
 * Shows `page` in the view: the heading in the bar and the server's list below it.
 * Called by the loader and, for paging and language changes inside the view, in place.
 */
export function showPublicArticlesPage(container, page) {
    const state = mounted.get(container) || mount(container);
    state.page = page;
    bindDatasetChoice(state);
    claimMenuSource(state);
    state.bar.element.querySelector(".row_article_page_topbar__title").textContent =
        page.list.querySelector("h1")?.textContent?.trim() || "";
    // A copy of the server's list, without its fallback marker; the server's own block stays in place.
    state.list.replaceChildren(...[...page.list.children].map(node => document.importNode(node, true)));
    state.list.lang = page.lang || "";
    state.scroller.scrollTop = 0;
    state.language = page.lang;
    // Binding draws once at once with the stored language; the list is already the
    // server's for its address, so only a later language change fetches another one.
    let binding = true;
    bindDatasetLanguageRenderer(state.list, (language) => {
        if (binding || !language || language === state.language) return;
        state.language = language;
        callbacks.onLanguage(language);
    });
    binding = false;
}
