// @vitest-environment jsdom
// Proves the Page article's own top bar: its parts, what its buttons ask for and when,
// and how it hides on scrolling down and returns on scrolling up (owner K65, K65b).

import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

const { language, showNavbarVisibility, filtersRequest, openNavTab } = vi.hoisted(() => ({
    language: { value: "fi" },
    showNavbarVisibility: vi.fn(() => true),
    filtersRequest: { request: vi.fn(() => 7), settle: vi.fn(), cancel: vi.fn() },
    openNavTab: vi.fn(async () => ({ abort: false })),
}));

vi.mock("../../state_stores/lang_preference_reader.js", () => ({
    getLanguageWithBrowserFallback: () => language.value,
}));
vi.mock("../../lang/translation_handler.js", () => ({
    getTranslationForKey: vi.fn(key => (key === "close" ? (language.value === "fi" ? "Sulje" : "Close") : key)),
}));
vi.mock("../../navigation/menu_button/navbar_visibility_handler.js", () => ({ showNavbarVisibility }));
vi.mock("../../navigation/nav_engine/filters_arrival_request.js", () => ({
    requestFiltersOnArrival: filtersRequest.request,
    settleFiltersArrivalRequest: filtersRequest.settle,
    cancelFiltersArrivalRequest: filtersRequest.cancel,
}));
vi.mock("../../navigation/main_tabs/main_tab_printer.js", () => ({ openNavTab }));

import { buildRowArticlePageTopBar, openDatasetFiltersAfterPage, PAGE_TOPBAR_HIDDEN_CLASS } from "./row_article_page_topbar.js";
import { setAllSpecs } from "../../state_stores/table_specs_reader.js";
import { clearDatasetAccessRegistry, primeDatasetAccessRegistry } from "../../navigation/nav_engine/dataset_access_registry.js";

function build(overrides = {}) {
    const onClose = vi.fn();
    const onLeave = vi.fn();
    const bar = buildRowArticlePageTopBar({ tableName: "uutiset", onClose, onLeave, ...overrides });
    document.body.append(bar.element);
    return { bar, onClose, onLeave };
}

beforeEach(() => {
    document.body.replaceChildren();
    language.value = "fi";
    setAllSpecs({ uutiset: { icon_key: "article", display_name: "Uutiset" } });
    showNavbarVisibility.mockClear();
    Object.values(filtersRequest).forEach(mock => mock.mockClear());
    openNavTab.mockReset().mockResolvedValue({ abort: false });
});

describe("Page top bar", () => {
    test("shows menu, dataset symbol and name, close and the filter bar button in that order", () => {
        const { bar } = build();
        const parts = [...bar.element.querySelectorAll("button, .row_article_page_topbar__title")];
        expect(parts.map(part => part.dataset.testid || part.className.split(" ")[0])).toEqual([
            "row-article-page-topbar-menu", "dataset-shared-topbar__dataset-title",
            "row-article-page-topbar-close", "row-article-page-topbar-filters",
        ]);
        const title = bar.element.querySelector(".row_article_page_topbar__title");
        // The dataset's own name, kept up to date by the translations like the application's bar.
        expect(title.textContent).toBe("Uutiset");
        expect(title.dataset.langKey).toBe("uutiset");
        expect(bar.element.querySelector(".row_article_page_topbar__icon")).not.toBeNull();
        // The application's own control looks, not a second design.
        expect(bar.element.querySelector(".dataset-shared-topbar__menu-button")).not.toBeNull();
        expect(bar.element.querySelector(".filterbar-fixed-toggle.filterbar-fixed-toggle--hosted .filterbar-fixed-toggle-icon")).not.toBeNull();
        bar.destroy();
    });

    test("a visitor sees the symbol the navigation catalogue gives the dataset's tab", () => {
        setAllSpecs({});
        primeDatasetAccessRegistry({ datasets: [{ dataset_name: "uutiset", table_uid: 4, icon_key: "article" }] });
        const { bar } = build();
        expect(bar.element.querySelector(".row_article_page_topbar__icon")).not.toBeNull();
        bar.destroy();
        clearDatasetAccessRegistry();
    });

    test("a dataset without a symbol shows its name alone, as its navigation tab does", () => {
        setAllSpecs({ uutiset: {} });
        const { bar } = build();
        expect(bar.element.querySelector(".row_article_page_topbar__icon")).toBeNull();
        expect(bar.element.querySelector(".row_article_page_topbar__title").textContent).toBe("Uutiset");
        bar.destroy();
    });

    test("labels its buttons in the reading language and follows a language change", async () => {
        const { bar } = build();
        const label = id => bar.element.querySelector(`[data-testid="row-article-page-topbar-${id}"]`).getAttribute("aria-label");
        expect([label("menu"), label("close"), label("filters")]).toEqual(["Näytä päävalikko", "Sulje", "Näytä suodatuspalkki"]);
        language.value = "en";
        document.documentElement.setAttribute("lang", "en");
        await vi.waitFor(() => expect(label("menu")).toBe("Show main menu"));
        expect([label("close"), label("filters")]).toEqual(["Close", "Show filter toolbar"]);
        bar.destroy();
        language.value = "fi";
        document.documentElement.setAttribute("lang", "fi");
        await new Promise(resolve => setTimeout(resolve, 0));
        expect(label("menu")).toBe("Show main menu");
    });

    test("close closes; menu and filter ask to leave first and act only afterwards", () => {
        const { bar, onClose, onLeave } = build();
        const outside = vi.fn();
        document.addEventListener("click", outside);
        bar.element.querySelector('[data-testid="row-article-page-topbar-close"]').click();
        expect(onClose).toHaveBeenCalledTimes(1);
        expect(onLeave).not.toHaveBeenCalled();

        bar.element.querySelector('[data-testid="row-article-page-topbar-menu"]').click();
        expect(onLeave).toHaveBeenCalledTimes(1);
        // Nothing opens under the Page: the menu waits for the action to be run.
        expect(showNavbarVisibility).not.toHaveBeenCalled();
        onLeave.mock.calls[0][0]();
        expect(showNavbarVisibility).toHaveBeenCalledTimes(1);
        // The narrow navbar closes on clicks outside it; the menu's own click never reaches that rule.
        expect(outside).toHaveBeenCalledTimes(1);

        bar.element.querySelector('[data-testid="row-article-page-topbar-filters"]').click();
        expect(onLeave).toHaveBeenCalledTimes(2);
        expect(filtersRequest.request).not.toHaveBeenCalled();
        document.removeEventListener("click", outside);
        bar.destroy();
    });
});

describe("opening the filter bar after the Page", () => {
    function mountPanel({ hidden = false } = {}) {
        const host = document.createElement("div");
        host.className = hidden ? "content_div hidden" : "content_div";
        const panel = document.createElement("div");
        panel.id = "uutiset_filterBar_panel";
        panel.__syncSharedTopBar = vi.fn();
        host.append(panel);
        document.body.append(host);
        return panel;
    }

    test("over the dataset's own list its bar takes the request at once", async () => {
        const panel = mountPanel();
        await openDatasetFiltersAfterPage("uutiset");
        expect(filtersRequest.request).toHaveBeenCalledExactlyOnceWith("uutiset");
        expect(panel.__syncSharedTopBar).toHaveBeenCalledTimes(1);
        // A request the bar did not take ends here instead of opening the filters on a later visit.
        expect(filtersRequest.settle).toHaveBeenCalledExactlyOnceWith(7);
        expect(openNavTab).not.toHaveBeenCalled();
    });

    test.each([["over another page", false], ["over a dataset left behind", true]])("%s the list opens with its filters", async (_, leftBehind) => {
        const panel = leftBehind ? mountPanel({ hidden: true }) : null;
        await openDatasetFiltersAfterPage("uutiset");
        if (panel) expect(panel.__syncSharedTopBar).not.toHaveBeenCalled();
        expect(openNavTab).toHaveBeenCalledExactlyOnceWith("uutiset", { forceReload: true });
        expect(filtersRequest.settle).toHaveBeenCalledExactlyOnceWith(7);
        expect(filtersRequest.cancel).not.toHaveBeenCalled();
    });

    test("a refused or failed list opening ends the request", async () => {
        openNavTab.mockResolvedValueOnce({ abort: true });
        await openDatasetFiltersAfterPage("uutiset");
        const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
        openNavTab.mockRejectedValueOnce(new Error("offline"));
        await openDatasetFiltersAfterPage("uutiset");
        expect(filtersRequest.cancel.mock.calls).toEqual([[7], [7]]);
        expect(filtersRequest.settle).not.toHaveBeenCalled();
        warn.mockRestore();
    });
});

describe("hiding on scroll", () => {
    let sheet;
    let bar;
    beforeEach(() => {
        // Each scroll is drawn in its own frame; a synchronous frame has no id left to wait for.
        vi.stubGlobal("requestAnimationFrame", (callback) => { callback(); return 0; });
        vi.stubGlobal("cancelAnimationFrame", () => {});
        sheet = document.createElement("div");
        document.body.append(sheet);
        ({ bar } = build());
        sheet.prepend(bar.element);
        Object.defineProperty(bar.element, "offsetHeight", { configurable: true, value: 48 });
        bar.bindScroll(sheet);
    });
    afterEach(() => {
        bar.destroy();
        vi.unstubAllGlobals();
    });
    const scrollTo = (top) => {
        sheet.scrollTop = top;
        sheet.dispatchEvent(new Event("scroll"));
    };
    const hidden = () => bar.element.classList.contains(PAGE_TOPBAR_HIDDEN_CLASS);

    test("slides away when scrolling down and returns at once when scrolling up", () => {
        scrollTo(30);
        expect(hidden()).toBe(false);
        scrollTo(300);
        expect(hidden()).toBe(true);
        scrollTo(260);
        expect(hidden()).toBe(false);
        scrollTo(600);
        expect(hidden()).toBe(true);
        // Near the top it always shows, however it got there.
        scrollTo(40);
        expect(hidden()).toBe(false);
    });

    test("ignores trembling below the threshold but adds small moves up", () => {
        scrollTo(300);
        expect(hidden()).toBe(true);
        scrollTo(295);
        expect(hidden()).toBe(true);
        scrollTo(291);
        expect(hidden()).toBe(false);
        scrollTo(296);
        scrollTo(298);
        expect(hidden()).toBe(false);
    });

    test("stays while keyboard focus is in it and comes back when focus enters it", async () => {
        // jsdom caches :focus-visible between DOM changes; answer it as a browser does
        // after keyboard focus. The browser proof checks the real rule.
        const query = bar.element.querySelector.bind(bar.element);
        vi.spyOn(bar.element, "querySelector").mockImplementation(selector => (selector === ":focus-visible"
            ? (bar.element.contains(document.activeElement) ? document.activeElement : null) : query(selector)));
        scrollTo(300);
        expect(hidden()).toBe(true);
        query("button").focus();
        await Promise.resolve();
        expect(hidden()).toBe(false);
        scrollTo(600);
        expect(hidden()).toBe(false);
        document.activeElement.blur();
        scrollTo(900);
        expect(hidden()).toBe(true);
    });

    test("stops following the sheet once destroyed", () => {
        bar.destroy();
        scrollTo(300);
        expect(hidden()).toBe(false);
    });
});
