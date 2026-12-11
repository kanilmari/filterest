// @vitest-environment jsdom
// Proves the article index inside the application (owner K66, K67): taking over the server's list,
// paging and links in place, Back/Forward, leaving, the language change, the dataset choice, and
// that a dataset named "articles" or a failed fetch leaves the address to the browser.

import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

const h = vi.hoisted(() => ({
    language: { value: "fi" },
    navigate: vi.fn(),
    writeHistoryEntry: vi.fn(),
    updateTitle: vi.fn(async () => {}),
    imageFirst: vi.fn(async () => {}),
    openFilters: vi.fn(async () => ({ abort: false })),
    showNavbar: vi.fn(() => true),
    syncMenu: vi.fn(),
}));

vi.mock("../state_stores/lang_preference_reader.js", () => ({ getLanguageWithBrowserFallback: () => h.language.value }));
vi.mock("../lang/translation_handler.js", () => ({ getTranslationForKey: vi.fn(key => key) }));
vi.mock("../navigation/menu_button/navbar_visibility_handler.js", () => ({
    showNavbarVisibility: h.showNavbar, syncNavbarMenuButtonAccessibility: h.syncMenu,
}));
vi.mock("../navigation/nav_engine/filters_arrival_request.js", () => ({
    requestFiltersOnArrival: vi.fn(), settleFiltersArrivalRequest: vi.fn(), cancelFiltersArrivalRequest: vi.fn(),
}));
vi.mock("../navigation/main_tabs/main_tab_printer.js", () => ({ openNavTab: vi.fn() }));
vi.mock("../table_views/card_view/row_article_page_topbar.js", async importOriginal => ({
    ...(await importOriginal()), openDatasetFiltersAfterPage: h.openFilters,
}));
vi.mock("../navigation/nav_engine/navigation_handler.js", () => ({ handle_all_navigation: (...args) => h.navigate(...args) }));
vi.mock("../navigation/admin_and_user_tools/custom_view_reader.js", () => ({ custom_views: [] }));
vi.mock("../navigation/nav_engine/history_entry_state.js", () => ({ writeHistoryEntry: h.writeHistoryEntry }));
vi.mock("../navigation/nav_engine/browser_tab_title_writer.js", () => ({ updateBrowserTabTitle: h.updateTitle }));
vi.mock("../navigation/nav_engine/image_first_view_history.js", () => ({ handleImageFirstViewHistory: h.imageFirst }));
vi.mock("../lang/ui_language_catalog.js", () => ({ getUiLanguageOptions: () => [{ value: "fi" }, { value: "en" }] }));

import {
    isPublicArticlesLanding, isPublicArticlesPath, openPublicArticles, openPublicArticlesLanding, publicArticlesRouteIsOurs,
    restorePublicArticlesFromHistory, withPublicArticlesLanguage,
} from "./public_articles_navigation.js";
import { PUBLIC_ARTICLES_CONTAINER_ID, PUBLIC_ARTICLES_VIEW, renderPublicArticlesView } from "./public_articles_view.js";
import { publicArticlesOwnsEntry, readPublicArticlesTitle } from "./public_articles_state.js";
import { VIEW_DEACTIVATE_EVENT } from "../../reusable_components/view_lifecycle_events.js";
import { refreshLocalizedDatasetValues } from "../table_views/dataset_value_localizer.js";
import { clearDatasetAccessRegistry, primeDatasetAccessRegistry } from "../navigation/nav_engine/dataset_access_registry.js";

const DATASETS = [
    { dataset_name: "uutiset", table_uid: 4 },
    { dataset_name: "tiketit", table_uid: 5 },
];

function listMarkup({ heading = "Kaikki artikkelit", sections = [["uutiset", "Uutiset"], ["tiketit", "Tiketit"]], next = "" } = {}) {
    const parts = sections.map(([name, title]) => `<section><h2><a href="/articles/${name}">${title}</a></h2>`
        + `<ul><li><a href="/${name}/1">Ensimmäinen</a></li></ul></section>`).join("");
    const paging = next ? `<nav class="public-articles-paging"><a rel="next" href="${next}">Seuraava</a></nav>` : "";
    return `<h1>${heading}</h1>${parts}${paging}<p><a href="/feed.xml">RSS</a> <a href="https://muu.test/">Muu</a> <a href="/">Koe</a></p>`;
}

function serverPage({ title = "Kaikki artikkelit · Koe", lang = "fi", canonical = "https://koe.test/articles", list = listMarkup() } = {}) {
    return `<!DOCTYPE html><html lang="${lang}"><head><title>${title}</title>`
        + `<meta name="description" content="${title}"><link rel="canonical" href="${canonical}"></head>`
        + `<body><main data-server-article data-public-articles>${list}</main></body></html>`;
}

function answer(body, { ok = true, status = 200, url = "" } = {}) {
    return { ok, status, url, text: async () => body };
}

// The navigation engine's part: the view it leaves is told so and hidden, the new view is drawn and shown.
function engineEntersView() {
    for (const container of document.querySelectorAll("#tabs_container > .content_div:not(.hidden)")) {
        if (container.id === PUBLIC_ARTICLES_CONTAINER_ID) continue;
        container.dispatchEvent(new CustomEvent(VIEW_DEACTIVATE_EVENT));
        container.classList.add("hidden");
    }
    renderPublicArticlesView();
    document.getElementById(PUBLIC_ARTICLES_CONTAINER_ID).classList.remove("hidden");
    return { abort: false };
}

function engineLeavesView() {
    const container = document.getElementById(PUBLIC_ARTICLES_CONTAINER_ID);
    container.dispatchEvent(new CustomEvent(VIEW_DEACTIVATE_EVENT));
    container.classList.add("hidden");
}

const view = () => document.getElementById(PUBLIC_ARTICLES_CONTAINER_ID);
const shownList = () => view().querySelector('[data-testid="public-articles-list"]');
const flush = () => new Promise(resolve => setTimeout(resolve, 0));
let superseded = false;

function setUpDocument(address, { landing = true } = {}) {
    window.history.replaceState(null, "", address);
    document.head.innerHTML = '<title>Kaikki artikkelit · Koe</title><link rel="canonical" href="https://koe.test/articles">';
    document.title = "Kaikki artikkelit · Koe";
    document.body.innerHTML = `${landing ? `<main data-server-article data-public-articles>${listMarkup()}</main>` : ""}`
        + '<div id="tabs_container"><div id="home_container" class="content_div"></div></div>';
}

async function landOnIndex() {
    setUpDocument("/articles");
    primeDatasetAccessRegistry({ datasets: DATASETS });
    window.__filterestShellBoot = { articlesAdopted: vi.fn() };
    expect(isPublicArticlesLanding()).toBe(true);
    await openPublicArticlesLanding();
}

beforeEach(() => {
    clearDatasetAccessRegistry();
    h.language.value = "fi";
    h.navigate.mockReset().mockImplementation(async () => engineEntersView());
    h.writeHistoryEntry.mockReset().mockImplementation((address, state, { replace = false } = {}) => {
        if (replace) window.history.replaceState(state, "", address);
        else window.history.pushState(state, "", address);
    });
    h.updateTitle.mockClear();
    h.imageFirst.mockClear();
    h.openFilters.mockClear();
});

afterEach(() => {
    if (view() && !view().classList.contains("hidden")) engineLeavesView();
    vi.unstubAllGlobals();
    delete window.__filterestShellBoot;
});

describe("addresses and route ownership", () => {
    test.each([
        ["/articles", true], ["/articles/", true], ["/articles/uutiset", true],
        ["/articles/uutiset/1", false], ["/articlesx", false], ["/uutiset", false], ["/", false],
    ])("%s is an index address: %s", (path, expected) => {
        expect(isPublicArticlesPath(path)).toBe(expected);
    });

    test("the index owns /articles unless a readable dataset or alias answers to that name", () => {
        expect(publicArticlesRouteIsOurs()).toBeNull();
        primeDatasetAccessRegistry({ datasets: DATASETS });
        expect(publicArticlesRouteIsOurs()).toBe(true);
        primeDatasetAccessRegistry({ datasets: [...DATASETS, { dataset_name: "artikkelit", table_uid: 6, names: ["articles"] }] });
        expect(publicArticlesRouteIsOurs()).toBe(false);
    });

    test("a language gets its own address only when the site publishes it", () => {
        window.history.replaceState(null, "", "/articles");
        expect(withPublicArticlesLanguage("/articles/uutiset?page=2", "en")).toBe("/articles/uutiset?page=2&lang=en");
        expect(withPublicArticlesLanguage("/articles?lang=en", "fi")).toBe("/articles?lang=fi");
        expect(withPublicArticlesLanguage("/articles", "sv")).toBe("/articles");
    });
});

describe("taking over the server's list", () => {
    test("the landing shows a copy of the server's list in the view without a request or a history entry", async () => {
        const fetchMock = vi.fn();
        vi.stubGlobal("fetch", fetchMock);
        await landOnIndex();
        expect(h.navigate).toHaveBeenCalledWith(PUBLIC_ARTICLES_VIEW, [], expect.objectContaining({ skipUrlUpdate: true, forceReload: true }));
        expect(fetchMock).not.toHaveBeenCalled();
        expect(h.writeHistoryEntry).not.toHaveBeenCalled();
        expect(shownList().querySelectorAll("a[href]")).toHaveLength(7);
        expect(view().querySelector(".row_article_page_topbar__title").textContent).toBe("Kaikki artikkelit");
        // The server's own block stays in the document; the startup guard is told the view is on screen.
        expect(document.querySelector("main[data-server-article]")).not.toBeNull();
        expect(window.__filterestShellBoot.articlesAdopted).toHaveBeenCalledOnce();
        expect(publicArticlesOwnsEntry()).toBe(true);
        expect(readPublicArticlesTitle()).toBe("Kaikki artikkelit · Koe");
        expect(document.querySelector('link[rel="canonical"]').getAttribute("href")).toBe("https://koe.test/articles");
    });

    test("the startup guard is not told when the navigation does not show the view", async () => {
        setUpDocument("/articles");
        primeDatasetAccessRegistry({ datasets: DATASETS });
        window.__filterestShellBoot = { articlesAdopted: vi.fn() };
        h.navigate.mockResolvedValueOnce({ abort: true });
        await openPublicArticlesLanding();
        expect(window.__filterestShellBoot.articlesAdopted).not.toHaveBeenCalled();
        expect(publicArticlesOwnsEntry()).toBe(false);
    });
});

describe("links in the list", () => {
    test("a paging link fetches the server's next page and shows it in place with its own search fields", async () => {
        await landOnIndex();
        h.navigate.mockClear();
        const fetchMock = vi.fn(async () => answer(serverPage({
            title: "Sivu 2 — Uutiset · Koe", canonical: "https://koe.test/articles/uutiset?page=2",
            list: listMarkup({ heading: "Uutiset", sections: [["uutiset", "Uutiset"]] }),
        }), { url: "https://koe.test/articles/uutiset?page=2" }));
        vi.stubGlobal("fetch", fetchMock);
        const link = document.createElement("a");
        link.href = "/articles/uutiset?page=2";
        shownList().append(link);
        const click = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0 });
        link.dispatchEvent(click);
        expect(click.defaultPrevented).toBe(true);
        await flush(); await flush();
        expect(fetchMock).toHaveBeenCalledWith("/articles/uutiset?page=2", expect.anything());
        expect(h.navigate).not.toHaveBeenCalled();
        expect(h.writeHistoryEntry).toHaveBeenCalledWith("/articles/uutiset?page=2", {}, { replace: false });
        expect(view().querySelector(".row_article_page_topbar__title").textContent).toBe("Uutiset");
        expect(document.querySelector('link[rel="canonical"]').getAttribute("href")).toBe("https://koe.test/articles/uutiset?page=2");
        expect(readPublicArticlesTitle()).toBe("Sivu 2 — Uutiset · Koe");
    });

    test("an article opens through the application's own history restoration", async () => {
        await landOnIndex();
        const popstate = vi.fn();
        window.addEventListener("popstate", popstate, { once: true });
        const click = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0 });
        shownList().querySelector('a[href="/uutiset/1"]').dispatchEvent(click);
        expect(click.defaultPrevented).toBe(true);
        expect(h.writeHistoryEntry).toHaveBeenCalledWith("/uutiset/1", {});
        expect(popstate).toHaveBeenCalledOnce();
    });

    test.each([
        ["the feed", "/feed.xml"],
        ["another site", "https://muu.test/"],
        ["the site root, whose page the site's Home settings decide", "/"],
    ])("%s is left to the browser", async (_name, href) => {
        await landOnIndex();
        const click = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0 });
        shownList().querySelector(`a[href="${href}"]`).dispatchEvent(click);
        expect(click.defaultPrevented).toBe(false);
        expect(h.writeHistoryEntry).not.toHaveBeenCalled();
    });

    test("a modified click opens the link the browser's way", async () => {
        await landOnIndex();
        const click = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0, ctrlKey: true });
        shownList().querySelector('a[href="/articles/uutiset"]').dispatchEvent(click);
        expect(click.defaultPrevented).toBe(false);
    });

    test("index links are left to the browser when a dataset named \"articles\" owns those addresses", async () => {
        await landOnIndex();
        primeDatasetAccessRegistry({ datasets: [...DATASETS, { dataset_name: "articles", table_uid: 6 }] });
        const click = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0 });
        shownList().querySelector('a[href="/articles/uutiset"]').dispatchEvent(click);
        expect(click.defaultPrevented).toBe(false);
    });
});

describe("fetch failures and Back/Forward", () => {
    test("a list that does not come leaves the screen as it is and lets the browser load the address", async () => {
        await landOnIndex();
        h.navigate.mockClear();
        vi.stubGlobal("fetch", vi.fn(async () => answer("", { ok: false, status: 503 })));
        const result = await openPublicArticles("/articles/uutiset");
        expect(result).toEqual({ abort: true });
        expect(h.navigate).not.toHaveBeenCalled();
        expect(h.writeHistoryEntry).not.toHaveBeenCalled();
        expect(shownList().querySelectorAll("a[href]")).toHaveLength(7);
    });

    test("Back to an index address closes an image-first article and shows the list without a new entry", async () => {
        setUpDocument("/articles/uutiset", { landing: false });
        primeDatasetAccessRegistry({ datasets: DATASETS });
        vi.stubGlobal("fetch", vi.fn(async () => answer(serverPage({ list: listMarkup({ heading: "Uutiset" }) }),
            { url: "https://koe.test/articles/uutiset" })));
        expect(await restorePublicArticlesFromHistory()).toBe(true);
        expect(h.imageFirst).toHaveBeenCalledOnce();
        expect(h.navigate).toHaveBeenCalledOnce();
        expect(h.writeHistoryEntry).not.toHaveBeenCalled();
        expect(view().querySelector(".row_article_page_topbar__title").textContent).toBe("Uutiset");
    });

    test("Back to the list it stays mounted behind closes an image-first article opened from it", async () => {
        await landOnIndex();
        h.navigate.mockClear();
        const fetchMock = vi.fn();
        vi.stubGlobal("fetch", fetchMock);
        expect(await restorePublicArticlesFromHistory()).toBe(true);
        expect(h.imageFirst).toHaveBeenCalledOnce();
        expect(fetchMock).not.toHaveBeenCalled();
        expect(h.navigate).not.toHaveBeenCalled();
    });

    test.each([
        ["the reader goes to another entry", () => window.history.pushState(null, "", "/uutiset/1")],
        ["the history restoration is superseded", () => { superseded = true; }],
    ])("a list that answers after %s changes nothing", async (_why, leave) => {
        await landOnIndex();
        let respond;
        vi.stubGlobal("fetch", vi.fn(() => new Promise(resolve => { respond = resolve; })));
        superseded = false;
        const pending = openPublicArticles("/articles/uutiset", { isCurrentNavigation: () => !superseded });
        await flush();
        leave();
        respond(answer(serverPage({ list: listMarkup({ heading: "Uutiset" }) }), { url: "https://koe.test/articles/uutiset" }));
        expect(await pending).toEqual({ abort: true });
        expect(h.writeHistoryEntry).not.toHaveBeenCalled();
        expect(view().querySelector(".row_article_page_topbar__title").textContent).toBe("Kaikki artikkelit");
    });

    test("asking again for the list on screen drops an open still on its way for another list", async () => {
        await landOnIndex();
        let respond;
        vi.stubGlobal("fetch", vi.fn(() => new Promise(resolve => { respond = resolve; })));
        const pending = openPublicArticles("/articles/uutiset");
        await flush();
        expect(await openPublicArticles("/articles")).toEqual({ abort: false });
        respond(answer(serverPage({ list: listMarkup({ heading: "Uutiset" }) }), { url: "https://koe.test/articles/uutiset" }));
        expect(await pending).toEqual({ abort: true });
        expect(h.writeHistoryEntry).not.toHaveBeenCalled();
        expect(view().querySelector(".row_article_page_topbar__title").textContent).toBe("Kaikki artikkelit");
    });

    test("the list on screen asked for again fetches nothing and adds no entry", async () => {
        await landOnIndex();
        const fetchMock = vi.fn();
        vi.stubGlobal("fetch", fetchMock);
        expect(await openPublicArticles("/articles")).toEqual({ abort: false });
        expect(fetchMock).not.toHaveBeenCalled();
        expect(h.writeHistoryEntry).not.toHaveBeenCalled();
    });

    test("an answer for the address already shown replaces its entry instead of adding one", async () => {
        await landOnIndex();
        vi.stubGlobal("fetch", vi.fn(async () => answer(serverPage(), { url: "https://koe.test/articles" })));
        await openPublicArticles("/articles?from=menu");
        expect(h.writeHistoryEntry).toHaveBeenCalledWith("/articles", {}, { replace: true });
    });

    test("Back to an address a dataset named \"articles\" owns is restored as that dataset", async () => {
        setUpDocument("/articles", { landing: false });
        primeDatasetAccessRegistry({ datasets: [...DATASETS, { dataset_name: "articles", table_uid: 6 }] });
        expect(await restorePublicArticlesFromHistory()).toBe(false);
        expect(h.navigate).not.toHaveBeenCalled();
    });

    test("entering from another view puts that view's search fields back on leaving", async () => {
        setUpDocument("/uutiset", { landing: false });
        document.head.innerHTML = '<link rel="canonical" href="https://koe.test/uutiset">';
        document.getElementById("home_container").classList.add("hidden");
        primeDatasetAccessRegistry({ datasets: DATASETS });
        vi.stubGlobal("fetch", vi.fn(async () => answer(serverPage(), { url: "https://koe.test/articles" })));
        await openPublicArticles("/articles");
        expect(document.querySelector('link[rel="canonical"]').getAttribute("href")).toBe("https://koe.test/articles");
        expect(window.location.pathname).toBe("/articles");
        engineLeavesView();
        expect(document.querySelector('link[rel="canonical"]').getAttribute("href")).toBe("https://koe.test/uutiset");
        expect(publicArticlesOwnsEntry()).toBe(false);
    });
});

describe("language", () => {
    test("showing a list does not fetch it again in the stored language; a later change does, in the same entry", async () => {
        h.language.value = "en";
        const fetchMock = vi.fn(async () => answer(serverPage({ lang: "en", list: listMarkup({ heading: "All articles" }) }),
            { url: "https://koe.test/articles?lang=en" }));
        vi.stubGlobal("fetch", fetchMock);
        await landOnIndex();
        expect(fetchMock).not.toHaveBeenCalled();
        await refreshLocalizedDatasetValues("en");
        await flush(); await flush();
        expect(fetchMock).toHaveBeenCalledWith("/articles?lang=en", expect.anything());
        expect(h.writeHistoryEntry).toHaveBeenCalledWith("/articles?lang=en", {}, { replace: true });
        expect(view().querySelector(".row_article_page_topbar__title").textContent).toBe("All articles");
    });

    test("a language without addresses of its own fetches nothing", async () => {
        const fetchMock = vi.fn();
        vi.stubGlobal("fetch", fetchMock);
        await landOnIndex();
        await refreshLocalizedDatasetValues("sv");
        await flush();
        expect(fetchMock).not.toHaveBeenCalled();
    });
});

describe("the application's floating menu button", () => {
    const source = () => document.getElementById("showMenuButton");

    test("gives way to the bar's menu cell while the list is shown and comes back when it leaves", async () => {
        await landOnIndex();
        document.body.insertAdjacentHTML("afterbegin", '<button id="showMenuButton" type="button">☰</button>');
        // The next page shown (paging, a dataset list) takes it, as the first one does.
        vi.stubGlobal("fetch", vi.fn(async () => answer(serverPage(), { url: "https://koe.test/articles?page=2" })));
        await openPublicArticles("/articles?page=2");
        expect(source().classList.contains("shared-topbar-menu-source-hidden")).toBe(true);
        h.syncMenu.mockClear();
        engineLeavesView();
        expect(source().classList.contains("shared-topbar-menu-source-hidden")).toBe(false);
        // The menu buttons' state and the search offset follow, as with the dataset bar.
        expect(h.syncMenu).toHaveBeenCalledOnce();
    });

    test("is not shown again over a bar that has taken it since", async () => {
        await landOnIndex();
        document.body.insertAdjacentHTML("afterbegin", '<button id="showMenuButton" type="button">☰</button>');
        vi.stubGlobal("fetch", vi.fn(async () => answer(serverPage(), { url: "https://koe.test/articles?page=2" })));
        await openPublicArticles("/articles?page=2");
        // A dataset bar takes the button over before the list's leave arrives.
        source().__sharedTopbarMenuOwner = {};
        engineLeavesView();
        expect(source().classList.contains("shared-topbar-menu-source-hidden")).toBe(true);
    });
});

describe("dataset choice (K67)", () => {
    const choice = () => document.querySelector('[data-testid="public-articles-dataset-choice"]');
    const filterButton = () => view().querySelector('[data-testid="row-article-page-topbar-filters"]');

    test("the filter button lists the readable datasets of the list and opens the chosen one with its filter bar", async () => {
        await landOnIndex();
        filterButton().click();
        expect(choice()).not.toBeNull();
        expect(choice().getAttribute("role")).toBe("menu");
        // Named with Home's Filter results key (the test dictionary answers with the key itself).
        expect(choice().getAttribute("aria-label")).toBe("filterbar_filter_results");
        expect(choice().dataset.ariaLabelLangKey).toBe("filterbar_filter_results");
        expect(filterButton().getAttribute("aria-expanded")).toBe("true");
        expect([...choice().querySelectorAll('[role^="menuitem"]')].map(item => item.textContent)).toEqual(["Uutiset", "Tiketit"]);
        expect(document.activeElement).toBe(choice().querySelector('[role^="menuitem"]'));
        document.querySelector('[data-testid="public-articles-dataset-choice-option-tiketit"]').click();
        expect(choice()).toBeNull();
        expect(h.openFilters).toHaveBeenCalledWith("tiketit");
    });

    test("the arrow keys move between datasets; Escape closes and returns to the button, Tab closes", async () => {
        await landOnIndex();
        filterButton().click();
        const items = () => [...choice().querySelectorAll('[role^="menuitem"]')];
        items()[0].dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowDown", bubbles: true }));
        expect(document.activeElement).toBe(items()[1]);
        items()[1].dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
        expect(choice()).toBeNull();
        expect(document.activeElement).toBe(filterButton());
        filterButton().click();
        items()[0].dispatchEvent(new KeyboardEvent("keydown", { key: "Tab", bubbles: true }));
        expect(choice()).toBeNull();
        expect(filterButton().getAttribute("aria-expanded")).toBe("false");
    });

    test("leaving the view closes the choice", async () => {
        await landOnIndex();
        filterButton().click();
        engineLeavesView();
        expect(choice()).toBeNull();
    });

    test("a dataset's own list opens that dataset's filter bar at once", async () => {
        setUpDocument("/articles/uutiset", { landing: false });
        primeDatasetAccessRegistry({ datasets: DATASETS });
        vi.stubGlobal("fetch", vi.fn(async () => answer(serverPage({ list: listMarkup({ heading: "Uutiset", sections: [] }) }),
            { url: "https://koe.test/articles/uutiset" })));
        await openPublicArticles("/articles/uutiset");
        filterButton().click();
        expect(choice()).toBeNull();
        expect(h.openFilters).toHaveBeenCalledWith("uutiset");
    });
});
