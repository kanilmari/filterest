// @vitest-environment jsdom
// history_navigation_handler.test.js
// Verifies browser-history restoration around row article URLs.
// Bridges mocked navigation state with the real popstate listener side effects.
// Exists to keep article-close history from losing the originating dataset view.

import { setFrontPageAvailability } from '../../front_page/front_page_availability.js';
import { openHomeSearchHistory } from '../../front_page/front_page_search_history.js';
import { ensureHistoryEntryId } from './history_entry_state.js';
import { beforeEach, describe, expect, test, vi } from "vitest";
import { getChosenDatasetView, setChosenDatasetView } from "../../state_stores/dataset_view_choice_saver.js";

const {
    closeRowArticleMock,
    handleAllNavigationMock,
    parseTableQueryStringMock,
    setParamsMock,
    setUnifiedTableStateMock,
    tableStates,
} = vi.hoisted(() => ({
    closeRowArticleMock: vi.fn(),
    handleAllNavigationMock: vi.fn(),
    parseTableQueryStringMock: vi.fn(() => ({
        filters: {},
        sort: { column: null, direction: null },
        offset: 0,
    })),
    setParamsMock: vi.fn(),
    setUnifiedTableStateMock: vi.fn(),
    tableStates: new Map(),
}));

// The real dataset address owner runs in this file, so the query cache behaves
// like a cache: what the handler stores is what the owner reads back.
const datasetParamsStore = vi.hoisted(() => new Map());

const browserTabTitle = vi.hoisted(() => ({ update: vi.fn(async () => true) }));
vi.mock("./browser_tab_title_writer.js", () => ({
    updateBrowserTabTitle: browserTabTitle.update,
}));

const ifavHistory = vi.hoisted(() => ({ handle: vi.fn(async () => false) }));
const customRootHistory = vi.hoisted(() => ({ load: vi.fn(() => false), hydrated: true }));
vi.mock('../../front_page/custom_root_navigation.js', async importOriginal => ({
    ...await importOriginal(), loadCustomRootFromHistory: customRootHistory.load,
}));
vi.mock("./image_first_view_history.js", () => ({
    // No image-first article lands or is open in these cases.
    imageFirstViewOwnsEntry: () => false,
    handleImageFirstViewHistory: ifavHistory.handle,
    isImageFirstViewURL: () => new URL(location.href).searchParams.get("view") === "image_first_view",
}));

vi.mock("../admin_and_user_tools/custom_view_reader.js", () => ({
    custom_views: [],
}));

vi.mock("./query_params.js", () => ({
    DATASET_PREFIX: "/",
    parseTableQueryString: parseTableQueryStringMock,
    normalizePath: (pathname) => (
        pathname !== "/" && pathname.endsWith("/") ? pathname.slice(0, -1) : pathname
    ),
    getParams: (dataset) => ({ ...(datasetParamsStore.get(dataset) || {}) }),
    setParams: (dataset, params) => {
        datasetParamsStore.set(dataset, { ...params });
        return setParamsMock(dataset, params);
    },
}));

vi.mock("./dataset_aliases.js", () => ({
    buildDatasetPath: (datasetName, prefix = "/") => `${prefix}${datasetName}`,
    getInternalDatasetName: (datasetName) => datasetName,
}));

vi.mock("../../state_stores/table_state_store.js", () => ({
    getUnifiedTableState: (tableName) => tableStates.get(tableName) || {
        articleView: { collapsed: false, expandedId: null },
    },
    setUnifiedTableState: setUnifiedTableStateMock,
}));

vi.mock("./navigation_handler.js", () => ({
    handle_all_navigation: handleAllNavigationMock,
}));

vi.mock("../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js", () => ({
    getUnifiedTableState: (tableName) => tableStates.get(tableName) || {
        articleView: {
            collapsed: false,
            expandedId: null,
        },
    },
    setUnifiedTableState: setUnifiedTableStateMock,
    invalidateTableRefresh: vi.fn(),
}));

vi.mock("../../table_views/card_view/row_article_ui_handler.js", () => ({
    closeRowArticle: closeRowArticleMock,
}));

vi.mock("../../table_views/dataset_view_registry.js", async importOriginal => ({
    ...await importOriginal(),
    ARTICLE_VIEW_KEY: "article_view",
    resolveDatasetViewSelectionTarget: (viewKey) => (
        viewKey === "article" ? "article_view" : viewKey
    ),
    isArticleDatasetView: (viewKey) => (
        (viewKey === "article" ? "article_view" : viewKey) === "article_view"
    ),
}));

vi.mock("./history_navigation_handler_helpers.js", () => ({
    buildParamsFromParsed: (parsed) => ({
        ...(parsed.filters || {}),
        ...(parsed.search ? { search: parsed.search } : {}),
        ...(parsed.view ? { view: parsed.view } : {}),
        ...(parsed.chart_x !== undefined ? { chart_x: parsed.chart_x } : {}),
        ...(parsed.chart_y !== undefined ? { chart_y: parsed.chart_y } : {}),
    }),
    getPrefixFromPathname: (pathname, datasetPrefix) => (
        pathname === "/" || pathname.startsWith("/api/") || pathname.startsWith("/frontend/")
            ? null
            : datasetPrefix
    ),
    isDatasetBasePath: (pathname, datasetPrefix, expectedDatasetName) => (
        pathname === `${datasetPrefix}${expectedDatasetName}`
    ),
    parseDeepLink: (name) => {
        const [datasetName, rowPath] = name.split("/");
        return {
            name: datasetName,
            deepLinkedRowId: rowPath ? rowPath.split("-")[0] : null,
        };
    },
}));

vi.mock('./dataset_access_registry.js', () => ({
    hasDatasetAccessSnapshot: () => customRootHistory.hydrated,
    subscribeDatasetAccessRegistry: () => () => {},
}));

vi.mock("../../table_views/dataset_appearance_state.js", async importOriginal => {
    const actual = await importOriginal();
    return { ...actual, datasetAppearanceState: { ...actual.datasetAppearanceState,
        savedRowDefaults: () => ({ site: 'article_view' }),
    } };
});
await import("./history_navigation_handler.js");

describe("history_navigation_handler", () => {
    beforeEach(() => {
        customRootHistory.load.mockReset().mockReturnValue(false);
        customRootHistory.hydrated = true;
        ifavHistory.handle.mockReset().mockResolvedValue(false);
        browserTabTitle.update.mockClear();
        closeRowArticleMock.mockClear();
        vi.mocked(canRestoreCardArticleReturn).mockReturnValue(false);
        handleAllNavigationMock.mockClear();
        parseTableQueryStringMock.mockClear();
        setParamsMock.mockClear();
        setUnifiedTableStateMock.mockClear();
        tableStates.clear();
        datasetParamsStore.clear();
        localStorage.clear(); setFrontPageAvailability({});
        sessionStorage.clear();
        sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/article_view']));
        document.body.innerHTML = "";
        window.__bigCardClosing = false;
        window.history.replaceState({}, "", "/events");
    });

    test('Back onto a missing row preserves the entry and clears the row while restoring its collection', async () => {
        const dispatcher = await import('../../table_views/row_presentation/row_presentation_dispatcher.js');
        const decision = vi.spyOn(dispatcher, 'resolveRowOpening').mockResolvedValueOnce({ status: 'failed' });
        sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/card']));
        history.replaceState({}, '', '/events/7');
        try {
            window.dispatchEvent(new PopStateEvent('popstate'));
            await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
            expect(decision).toHaveBeenCalledOnce();
            expect(handleAllNavigationMock).toHaveBeenCalledWith('events', [], expect.objectContaining({
                skipUrlUpdate: true, forceReload: true, replacementParams: { view: 'card' },
            }));
            expect(setUnifiedTableStateMock).toHaveBeenCalledWith('events', expect.objectContaining({
                articleView: expect.objectContaining({ expandedId: null, collapsed: false }),
            }));
            expect(location.pathname).toBe('/events/7');
            expect(document.querySelector('[data-lang-key="article_view_permission_missing"]')).toBeNull();
        } finally { decision.mockRestore(); }
    });
    test('retained Home search state is ignored before hydration, custom root or view restoration', async () => {
        history.replaceState({ homeSearch: true }, '', '/');
        window.dispatchEvent(new PopStateEvent('popstate'));
        await Promise.resolve();
        expect(customRootHistory.load).not.toHaveBeenCalled();
        expect(ifavHistory.handle).not.toHaveBeenCalled();
        expect(handleAllNavigationMock).not.toHaveBeenCalled();
        expect(browserTabTitle.update).not.toHaveBeenCalled();
    });

    test('Back from Home search closes without restoring Home or writing its address again', async () => {
        history.replaceState({}, '', '/'); ensureHistoryEntryId();
        const parent = { ...history.state };
        const closed = vi.fn(); openHomeSearchHistory(closed);
        history.replaceState(parent, '', '/');
        window.dispatchEvent(new PopStateEvent('popstate'));
        await Promise.resolve();
        expect(closed).toHaveBeenCalledOnce();
        expect(customRootHistory.load).not.toHaveBeenCalled();
        expect(ifavHistory.handle).not.toHaveBeenCalled();
        expect(handleAllNavigationMock).not.toHaveBeenCalled();
        expect(browserTabTitle.update).not.toHaveBeenCalled();
    });

    test.each([false, true])('custom root history loads the document before any hydration or article restoration, hydrated=%s', async hydrated => {
        customRootHistory.hydrated = hydrated;
        customRootHistory.load.mockReturnValue(true);
        window.history.replaceState({}, '', '/');
        window.dispatchEvent(new PopStateEvent('popstate'));
        await Promise.resolve();
        expect(customRootHistory.load).toHaveBeenCalledOnce();
        expect(ifavHistory.handle).not.toHaveBeenCalled();
        expect(handleAllNavigationMock).not.toHaveBeenCalled();
        expect(closeRowArticleMock).not.toHaveBeenCalled();
        expect(setParamsMock).not.toHaveBeenCalled();
        expect(browserTabTitle.update).not.toHaveBeenCalled();
    });

    test.each([
        { articleOpen: false, closing: false },
        { articleOpen: true, closing: false },
        { articleOpen: false, closing: true },
    ])('restores Home on Back and Close (open=$articleOpen, closing=$closing)', async ({ articleOpen, closing }) => {
        setFrontPageAvailability({ separate_front_page: true });
        window.__bigCardClosing = closing;
        if (articleOpen) document.body.innerHTML = `
            <div class="card_view_wrapper big-card-open" data-table-name="events">
                <div class="card_container"></div><article class="active_row_article"></article>
            </div>`;
        history.replaceState({}, '', '/');
        window.dispatchEvent(new PopStateEvent('popstate'));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledWith(
            'front_page', expect.any(Array), expect.objectContaining({ skipUrlUpdate: true })
        ));
        expect(closeRowArticleMock).toHaveBeenCalledTimes(articleOpen ? 1 : 0);
        expect(window.__bigCardClosing).toBe(false);
        expect(location.pathname).toBe('/');
    });

    test('setting-off Back to root keeps its existing no-navigation behavior', async () => {
        history.replaceState({}, '', '/');
        window.dispatchEvent(new PopStateEvent('popstate'));
        await vi.waitFor(() => expect(browserTabTitle.update).toHaveBeenCalled());
        expect(handleAllNavigationMock).not.toHaveBeenCalled();
    });

    test.each([true, false])('history never renders /front_page, enabled=%s', async enabled => {
        setFrontPageAvailability({ separate_front_page: enabled });
        history.replaceState({}, '', '/front_page');
        window.dispatchEvent(new PopStateEvent('popstate'));
        await vi.waitFor(() => expect(browserTabTitle.update).toHaveBeenCalled());
        expect(handleAllNavigationMock).not.toHaveBeenCalled();
    });

    test("retitles the browser tab even when an early return skips navigation", async () => {
        // The image-first history path answers the entry itself and returns
        // before any navigation runs; the tab must still describe where the
        // person landed.
        ifavHistory.handle.mockResolvedValue(true);

        window.dispatchEvent(new PopStateEvent("popstate", { state: {} }));
        await vi.waitFor(() => expect(browserTabTitle.update).toHaveBeenCalledTimes(1));

        expect(handleAllNavigationMock).not.toHaveBeenCalled();
    });

    test("restores calendar view when browser Back closes a calendar-opened article", async () => {
        tableStates.set("events", {
            articleView: {
                collapsed: true,
                expandedId: 7,
                returnView: "calendar",
            },
        });
        setChosenDatasetView("events", "card");
        document.body.innerHTML = `
            <div class="card_view_wrapper big-card-open" data-table-name="events">
                <div class="card_container"></div>
                <article class="active_row_article"></article>
            </div>
        `;

        window.dispatchEvent(new PopStateEvent("popstate", { state: {} }));

        await vi.waitFor(() => {
            expect(handleAllNavigationMock).toHaveBeenCalledWith("events", [], {
                skipUrlUpdate: true,
                forceReload: true,
                isCurrentNavigation: expect.any(Function),
            });
        });

        const wrapper = document.querySelector(".card_view_wrapper");
        const cardContainer = document.querySelector(".card_container");
        const activeArticle = document.querySelector(".active_row_article");
        expect(closeRowArticleMock).toHaveBeenCalledWith(
            wrapper,
            cardContainer,
            activeArticle,
            null,
            "events",
            true
        );
        expect(sessionStorage.getItem("events_view")).toBe("calendar");
        expect(setUnifiedTableStateMock).toHaveBeenCalledWith("events", {
            articleView: {
                collapsed: false,
                expandedId: null,
                returnView: null,
            },
        });
    });

    test("browser Back from an article restores the previous URL view and search", async () => {
        parseTableQueryStringMock.mockReturnValue({
            filters: {},
            sort: { column: null, direction: null },
            offset: 0,
            search: "firefox",
            view: "table",
        });
        setChosenDatasetView("events", "card");
        document.body.innerHTML = `
            <div class="card_view_wrapper big-card-open" data-table-name="events">
                <div class="card_container"></div>
                <article class="active_row_article"></article>
            </div>
        `;
        window.history.replaceState({}, "", "/events?search=firefox&view=table");

        window.dispatchEvent(new PopStateEvent("popstate", { state: {} }));

        await vi.waitFor(() => {
            expect(handleAllNavigationMock).toHaveBeenCalledWith("events", [], {
                skipUrlUpdate: true,
                forceReload: true,
                isCurrentNavigation: expect.any(Function),
            });
        });

        expect(setParamsMock).toHaveBeenCalledWith("events", {
            search: "firefox",
            view: "table",
        });
        expect(sessionStorage.getItem("events_view")).toBe("table");
        expect(setUnifiedTableStateMock).toHaveBeenCalledWith("events", {
            articleView: {
                collapsed: false,
                expandedId: null,
                pendingAutoOpenFirstRenderedResult: false,
                pendingAutoOpenFirstSearchResult: false,
            },
        });
    });
    test("Back defers article teardown until the permission-gated mounted commit", async () => {
        canRestoreCardArticleReturn.mockReturnValue(true);
        document.body.innerHTML = '<div id="events_article_view_container"><div class="card_view_wrapper big-card-open"><div class="card_container"></div><article class="active_row_article"></article></div></div>';
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        expect(closeRowArticleMock).not.toHaveBeenCalled();
        const options = handleAllNavigationMock.mock.calls[0][2];
        expect(options.restoreMountedView.isCurrent()).toBe(true);
        options.restoreMountedView.commit();
        expect(closeRowArticleMock).toHaveBeenCalledWith(expect.anything(), expect.anything(), expect.anything(), null, "events", true, { restoreScroll: false });
        expect(restoreCardArticleReturn).toHaveBeenCalledWith("events");
    });


    test.each(["card", "table", "calendar"])("repairs an old collection-article return to its recorded %s view", async (returnView) => {
        tableStates.set("events", { articleView: { collapsed: true, expandedId: 7, returnView } });
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0, view: "article_view", search: "harbour" });
        document.body.innerHTML = '<div id="events_container"><div class="tab_parts_container" data-view="article_view"></div><div class="card_view_wrapper big-card-open" data-table-name="events"><div class="card_container"></div><article class="active_row_article"></article></div></div>';
        history.replaceState({ __filterestEntryId: "old-return", unrelated: "keep" }, "", "/events?view=article_view&search=harbour");
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        expect(sessionStorage.getItem("events_view")).toBe(returnView);
        expect(handleAllNavigationMock.mock.calls[0][2].forceReload).toBe(true);
        expect(new URL(location.href).searchParams.get("view")).toBe(returnView);
        expect(new URL(location.href).searchParams.get("search")).toBe("harbour");
        expect(history.state).toMatchObject({ __filterestEntryId: "old-return", unrelated: "keep" });
    });


    test("an old collection return records the effective permission fallback view", async () => {
        tableStates.set("events", { articleView: { collapsed: true, expandedId: 7, returnView: "calendar" } });
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0, view: "article_view", search: "harbour" });
        document.body.innerHTML = '<div class="card_view_wrapper big-card-open" data-table-name="events"><div class="card_container"></div><article class="active_row_article"></article></div>';
        history.replaceState({}, "", "/events?view=article_view&search=harbour");
        handleAllNavigationMock.mockImplementationOnce(async () => {
            setChosenDatasetView("events", "card");
            return {};
        });
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(new URL(location.href).searchParams.get("view")).toBe("card"));
        expect(setParamsMock).toHaveBeenLastCalledWith("events", { view: "card", search: "harbour" });
    });

    test("a row address whose article view is not permitted settles on the permitted view", async () => {
        // The person opened a bookmarked row, but the renderer may only give
        // them the table. The address has to describe the table, without the row.
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0, view: "article_view", search: "harbour" });
        history.replaceState({ __filterestEntryId: "deep-row" }, "", "/events/7-title?view=article_view&search=harbour");
        handleAllNavigationMock.mockImplementationOnce(async () => {
            setChosenDatasetView("events", "table");
            return {};
        });
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        await vi.waitFor(() => expect(location.pathname + location.search).toBe("/events?search=harbour&view=table"));
        expect(setParamsMock).toHaveBeenLastCalledWith("events", { view: "table", search: "harbour" });
    });

    test("a collection article without a recorded return stays an article, not an invented card default", async () => {
        tableStates.set("events", { articleView: { collapsed: true, expandedId: 7 } });
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0, view: "article_view" });
        document.body.innerHTML = '<div class="card_view_wrapper big-card-open" data-table-name="events"><div class="card_container"></div><article class="active_row_article"></article></div>';
        history.replaceState({}, "", "/events?view=article_view");
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        expect(sessionStorage.getItem("events_view")).toBe("article_view");
        expect(location.search).toBe("?view=article_view");
        expect(handleAllNavigationMock.mock.calls[0][2].forceReload).toBe(true);
    });

    test("an old collection return cannot replace a newer Forward URL after navigation awaits", async () => {
        let resolve;
        handleAllNavigationMock.mockReturnValueOnce(new Promise(done => { resolve = done; }));
        tableStates.set("events", { articleView: { collapsed: true, expandedId: 7, returnView: "card" } });
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0, view: "article_view" });
        document.body.innerHTML = '<div class="card_view_wrapper big-card-open" data-table-name="events"><div class="card_container"></div><article class="active_row_article"></article></div>';
        history.replaceState({ __filterestEntryId: "old" }, "", "/events?view=article_view");
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        history.replaceState({ __filterestEntryId: "new" }, "", "/events/9?view=article_view");
        resolve({});
        await new Promise(done => setTimeout(done, 0));
        expect(location.pathname).toBe("/events/9");
        expect(history.state.__filterestEntryId).toBe("new");
    });

    test("authorized history intent follows entry identity through address repairs independently of cache eligibility", async () => {
        canRestoreCardArticleReturn.mockReturnValue(true);
        history.replaceState({ __filterestEntryId: "back-entry" }, "", "/events?search=harbour&view=card");
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        const { isCurrentNavigation } = handleAllNavigationMock.mock.calls[0][2];
        expect(isCurrentNavigation()).toBe(true);
        history.replaceState({ __filterestEntryId: "back-entry" }, "", "/events/3?search=harbour&view=article_view");
        expect(isCurrentNavigation()).toBe(true);
        history.replaceState({ __filterestEntryId: "forward-entry" }, "", "/events?search=harbour&view=card");
        expect(isCurrentNavigation()).toBe(false);
        window.dispatchEvent(new PopStateEvent("popstate"));
        history.replaceState({ __filterestEntryId: "back-entry" }, "", "/events?search=harbour&view=card");
        expect(isCurrentNavigation()).toBe(false);
    });

    test.each(["card", "table"])("Back to a no-view %s entry restores its own renderer and says so in the address", async view => {
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0 });
        document.body.innerHTML = '<div id="events_container"><div class="tab_parts_container" data-view="calendar"></div></div>';
        setChosenDatasetView("events", "calendar");
        history.replaceState({ __filterestEntryId: "origin", __filterestDatasetView: { dataset: "events", path: "/events", view } }, "", "/events");
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        expect(sessionStorage.getItem("events_view")).toBe(view);
        expect(handleAllNavigationMock.mock.calls[0][2].forceReload).toBe(true);
        // The entry remembered its renderer in history state alone, so a reload
        // of the same address lost it. The address owner now writes the restored
        // view into the address itself, which survives a reload and a copied link.
        await vi.waitFor(() => expect(location.pathname + location.search).toBe(`/events?view=${view}`));
    });

    test("explicit URL view takes precedence and Forward reloads a different rendered view", async () => {
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0, view: "calendar" });
        document.body.innerHTML = '<div id="events_container"><div class="tab_parts_container" data-view="card"></div></div>';
        history.replaceState({ __filterestDatasetView: { dataset: "events", path: "/events", view: "table" } }, "", "/events?view=calendar");
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        expect(sessionStorage.getItem("events_view")).toBe("calendar");
        expect(handleAllNavigationMock.mock.calls[0][2].forceReload).toBe(true);
    });

    test("same chart history entries rebuild their axes", async () => {
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0,
            view: "price_chart", chart_x: "clock", chart_y: "id" });
        document.body.innerHTML = '<div id="events_container"><div class="tab_parts_container" data-view="price_chart"></div></div>';
        history.replaceState({}, "", "/events?view=price_chart&chart_x=clock&chart_y=id");
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        expect(handleAllNavigationMock.mock.calls[0][2].forceReload).toBe(true);
        expect(setParamsMock).toHaveBeenCalledWith("events", expect.objectContaining({ chart_x: "clock", chart_y: "id" }));
    });

    test.each(["other dataset", "other path", "same renderer"])("%s entry metadata does not force an unrelated reload or card default", async reason => {
        parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0 });
        document.body.innerHTML = '<div id="events_container"><div class="tab_parts_container" data-view="table"></div></div>';
        setChosenDatasetView("events", "table");
        history.replaceState({ __filterestDatasetView: { dataset: reason === "other dataset" ? "other" : "events", path: reason === "other path" ? "/admin/events" : "/events", view: "table" } }, "", "/events");
        window.dispatchEvent(new PopStateEvent("popstate"));
        await vi.waitFor(() => expect(handleAllNavigationMock).toHaveBeenCalledOnce());
        expect(sessionStorage.getItem("events_view")).toBe("table");
        expect(handleAllNavigationMock.mock.calls[0][2].forceReload).toBe(false);
    });

});

vi.mock("./card_article_return_state.js", () => ({ canRestoreCardArticleReturn: vi.fn(() => false), restoreCardArticleReturn: vi.fn(() => true), getCardArticleReturnToken: vi.fn(() => null), refreshCardArticleReturnViewport: vi.fn() }));

import { canRestoreCardArticleReturn, restoreCardArticleReturn } from "./card_article_return_state.js";

test("the shared history handler does not navigate the background when IFAV owns the transition", async () => {
    vi.clearAllMocks();
    ifavHistory.handle.mockResolvedValue(true);
    history.replaceState({}, "", "/events/5?view=image_first_view");
    window.dispatchEvent(new PopStateEvent("popstate"));
    await new Promise(resolve => setTimeout(resolve, 0));
    expect(ifavHistory.handle).toHaveBeenCalledWith(expect.objectContaining({ tableName: "events", rowId: "5" }));
    expect(handleAllNavigationMock).not.toHaveBeenCalled();
    ifavHistory.handle.mockResolvedValue(false);
});


describe('denied article address restoration', () => {
    test.each(['article_view', 'image_first_view', 'image_first_page_view'].flatMap(view => ['login', 'logout'].map(mode => [view, mode])))(
        '%s address in %s mode explains and retains the mounted view', async (view, mode) => {
            document.body.innerHTML = '<div id="events_container"><div class="tab_parts_container" data-view="table"><span id="retained">Current rows</span></div></div>';
            sessionStorage.setItem('user_permissions', '[]');
            localStorage.setItem('button_state', mode);
            setChosenDatasetView('events', 'table');
            handleAllNavigationMock.mockClear(); setUnifiedTableStateMock.mockClear(); ifavHistory.handle.mockClear();
            const retained = document.getElementById('retained');
            history.replaceState({}, '', '/events/7?view=' + view);
            window.dispatchEvent(new PopStateEvent('popstate'));
            await vi.waitFor(() => expect(document.querySelector('[data-lang-key="article_view_permission_missing"]')).not.toBeNull());
            expect(document.getElementById('retained')).toBe(retained);
            expect(getChosenDatasetView('events')).toBe('table');
            expect(handleAllNavigationMock).not.toHaveBeenCalled();
            expect(setUnifiedTableStateMock).not.toHaveBeenCalled();
            expect(ifavHistory.handle).not.toHaveBeenCalled();
        }
    );
    test.each([['article_view', 0], ['image_first_view', 0], ['image_first_page_view', 0], ['card', 1], ['unknown', 1]])(
        'a %s address without a row needs the grant only for an article presentation', async (view, restored) => {
            document.body.replaceChildren();
            sessionStorage.setItem('user_permissions', '[]');
            parseTableQueryStringMock.mockReturnValue({ filters: {}, sort: {}, offset: 0, view });
            ifavHistory.handle.mockReset().mockResolvedValue(true);
            const notices = () => document.querySelectorAll('[data-lang-key="article_view_permission_missing"]').length;
            history.replaceState({}, '', '/events?view=' + view);
            window.dispatchEvent(new PopStateEvent('popstate'));
            await vi.waitFor(() => expect(notices() + ifavHistory.handle.mock.calls.length).toBe(1));
            expect(notices()).toBe(1 - restored);
        }
    );
});
