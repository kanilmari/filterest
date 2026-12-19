// dataset_search_clearer.test.js
// Verifies the committed-search clear transition preserves every adjacent dataset state.
// Bridges URL identity, shared search state, cached search artifacts, and table refresh mocks.
// Exists so the narrow X action can never drift into the broader Reset search behavior.
// @vitest-environment jsdom

import { acceptSessionIdentity, getSessionGeneration } from '../../auth/session_generation_store.js';
import { readDatasetSearchTabState } from './dataset_search_tab_state.js';
import { beforeEach, describe, expect, test, vi } from "vitest";

const getParamsMock = vi.fn();
const setParamsMock = vi.fn();
const updateURLMock = vi.fn();
const isDatasetRowPathMock = vi.fn();
const refreshTableUnifiedMock = vi.fn();
const datasetSearchStateSetMock = vi.fn();
const ongoingSearchResultsMock = {};
const updateBrowserTabTitleMock = vi.fn(async () => true);

vi.mock("../../navigation/nav_engine/query_params.js", () => ({
    DATASET_PREFIX: "/",
    getParams: getParamsMock,
    setParams: setParamsMock,
    updateURL: updateURLMock,
}));

vi.mock("../../navigation/nav_engine/history_navigation_handler_helpers.js", () => ({
    isDatasetRowPath: isDatasetRowPathMock,
}));

vi.mock("../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js", () => ({
    refreshTableUnified: refreshTableUnifiedMock,
    getUnifiedTableState: vi.fn(() => ({ sort: { column: null, direction: null }, lastNonSearchSort: { column: "title", direction: "DESC" } })),
    setUnifiedTableState: vi.fn(),
}));

vi.mock("./dataset_search_state_reader.js", () => ({
    datasetSearchState: { set: datasetSearchStateSetMock },
}));

vi.mock("./dataset_search_executor.js", () => ({
    ongoingSearchResults: ongoingSearchResultsMock,
}));

vi.mock("../../navigation/nav_engine/browser_tab_title_writer.js", () => ({
    updateBrowserTabTitle: updateBrowserTabTitleMock,
}));

describe("clearCommittedDatasetSearch", () => {
    beforeEach(() => {
        document.body.innerHTML = "";
        localStorage.clear();
        sessionStorage.clear();
        acceptSessionIdentity(42, getSessionGeneration());
        vi.clearAllMocks();
        Object.keys(ongoingSearchResultsMock).forEach((key) => {
            delete ongoingSearchResultsMock[key];
        });
        isDatasetRowPathMock.mockReturnValue(true);
        window.history.replaceState(
            { bigCard: true, dataset: "tasks", rowId: "473" },
            "",
            "/tasks/473-description?search=urgent&sort_column=name&status=open&view=article"
        );
    });

    test("retitles the browser tab when the committed search changes", async () => {
        getParamsMock.mockReturnValue({ search: "urgent" });
        const { notifyCommittedDatasetSearchChanged } = await import("./dataset_search_clearer.js");

        notifyCommittedDatasetSearchChanged("tasks");

        expect(updateBrowserTabTitleMock).toHaveBeenCalledWith({ dataset: "tasks" });
    });

    test("clears only committed text search and preserves the row-article route", async () => {
        const params = {
            search: "urgent",
            sort_column: "name",
            sort_order: "ASC",
            status: "open",
            view: "article",
        };
        getParamsMock.mockReturnValue(params);
        ongoingSearchResultsMock.tasks = { data: [{ id: 473 }] };
        document.body.innerHTML = `
            <div id="tasks_table_view_container">
                <div id="tasks_search_ai_table"></div>
                <div class="search-stage-notice"></div>
            </div>
            <div id="tasks_card_view_container">
                <div id="tasks_search_ai_cards"></div>
            </div>
        `;
        const { clearCommittedDatasetSearch } = await import(
            "./dataset_search_clearer.js"
        );

        expect(clearCommittedDatasetSearch("tasks")).toBe(true);

        expect(params).toEqual({
            sort_column: "name",
            sort_order: "ASC",
            status: "open",
            view: "article",
        });
        expect(setParamsMock).toHaveBeenCalledWith("tasks", params);
        expect(updateURLMock).toHaveBeenCalledWith(
            "tasks",
            params,
            undefined,
            {
                pathOverride: "/tasks/473-description",
                state: { bigCard: true, dataset: "tasks", rowId: "473" },
            }
        );
        expect(datasetSearchStateSetMock).toHaveBeenCalledWith(
            "tasks",
            "",
            "clear-committed-search"
        );
        expect(readDatasetSearchTabState("tasks").draft).toBe("");
        expect(ongoingSearchResultsMock.tasks).toBeNull();
        expect(document.querySelector("#tasks_search_ai_table")).toBeNull();
        expect(document.querySelector("#tasks_search_ai_cards")).toBeNull();
        expect(document.querySelector(".search-stage-notice")).toBeNull();
        expect(refreshTableUnifiedMock).toHaveBeenCalledWith("tasks", {
            skipUrlParams: true,
        });
    });

    test("clearing a search with an AI group leaves the counter with the dataset's own number", async () => {
        // #1039: the AI group leaves at once while the searched rows stay until
        // the refreshed listing replaces them, so the counter keeps their number.
        getParamsMock.mockReturnValue({ search: "urgent", view: "card" });
        ongoingSearchResultsMock.tasks = { data: [{ id: 473 }] };
        document.body.innerHTML = `
            <div id="tasks_results_count"></div>
            <div data-results-count-for="tasks"></div>
            <div id="tasks_card_view_container"><div id="tasks_search_ai_cards"></div></div>
        `;
        const { setResultsCount, setSearchAiResultsCount } = await import(
            "../../../reusable_components/results_count/results_count_printer.js"
        );
        const aiHost = document.getElementById("tasks_search_ai_cards");
        setSearchAiResultsCount("tasks", 3, { isShown: () => aiHost.isConnected });
        setResultsCount("tasks", 12);
        const primary = document.getElementById("tasks_results_count");
        expect(primary.classList.contains("results-count--search-breakdown")).toBe(true);
        const { clearCommittedDatasetSearch } = await import("./dataset_search_clearer.js");

        expect(clearCommittedDatasetSearch("tasks")).toBe(true);

        expect(document.querySelector("#tasks_search_ai_cards")).toBeNull();
        expect(primary.textContent).toBe("12 results");
        expect(document.querySelector('[data-results-count-for="tasks"]').textContent).toBe("12 results");
    });

    test("does nothing when there is no committed text search", async () => {
        getParamsMock.mockReturnValue({ status: "open", view: "card" });
        const { clearCommittedDatasetSearch } = await import(
            "./dataset_search_clearer.js"
        );

        expect(clearCommittedDatasetSearch("tasks")).toBe(false);
        expect(setParamsMock).not.toHaveBeenCalled();
        expect(updateURLMock).not.toHaveBeenCalled();
        expect(datasetSearchStateSetMock).not.toHaveBeenCalled();
        expect(refreshTableUnifiedMock).not.toHaveBeenCalled();
    });
});

test("clearing relevance restores the prior ordinary sort and retains filters", async () => {
    const params = { search: "cloud", status: "open", view: "card" };
    getParamsMock.mockReturnValue(params);
    const { clearCommittedDatasetSearch } = await import("./dataset_search_clearer.js");
    clearCommittedDatasetSearch("tasks");
    expect(params).toEqual({ status: "open", view: "card", sort_column: "title", sort_order: "DESC" });
});
