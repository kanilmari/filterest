// dataset_search_component_builder.test.js
// Verifies accessible naming for the current dataset search control builder.
// Bridges the live filterbar search DOM factory with jsdom assertions for input and button labels.
// Exists to keep icon-only search controls from regressing into unnamed interactive elements.
// @vitest-environment jsdom

import { beforeEach, describe, expect, test, vi } from "vitest";
import { acceptSessionIdentity, getSessionGeneration } from '../../auth/session_generation_store.js';
import { TAB_ONLY_KEY_PREFIXES } from '../../state_stores/browser_data_policy.js';
import { writeDatasetSearchTabState, readDatasetSearchTabState } from './dataset_search_tab_state.js';

const { doIntelligentSearchMock, searchGroupsMock } = vi.hoisted(() => ({
    doIntelligentSearchMock: vi.fn(),
    searchGroupsMock: vi.fn(),
}));

const getParamsMock = vi.fn(() => ({}));
const getAddressSearchMock = vi.fn(() => undefined);
const setParamsMock = vi.fn();
const updateURLMock = vi.fn();
const renderActiveFiltersMock = vi.fn();
const registerComponentMock = vi.fn();
const unregisterStateMock = vi.fn();
const unregisterLocationStateMock = vi.fn();
const datasetSearchRegistryMock = new Map();
const clearCommittedDatasetSearchMock = vi.fn();
const hasCommittedDatasetSearchMock = vi.fn();
const notifyCommittedDatasetSearchChangedMock = vi.fn();
let stateSubscriber = null;

const datasetSearchStateMock = {
    initialize: vi.fn((tableName, value) => value),
    subscribe: vi.fn((_tableName, callback) => {
        stateSubscriber = callback;
        return unregisterStateMock;
    }),
    get: vi.fn(() => ""),
    set: vi.fn(),
};

const datasetSearchLocationStateMock = {
    initialize: vi.fn((_tableName, value) => value),
    subscribe: vi.fn(() => unregisterLocationStateMock),
    get: vi.fn(() => false),
    set: vi.fn(),
};

vi.mock("../../endpoints/endpoint_router.js", () => ({
    get_endpoint_url: () => "/api/getIntelligentResults",
}));

vi.mock("../../navigation/nav_engine/query_params.js", () => ({
    DATASET_PREFIX: "/",
    getParams: getParamsMock,
    getAddressDatasetSearch: getAddressSearchMock,
    setParams: setParamsMock,
    updateURL: updateURLMock,
}));

vi.mock("../filter_list/active_filter_tag_printer.js", () => ({
    renderActiveFilters: renderActiveFiltersMock,
}));

vi.mock("../../navigation/nav_engine/dataset_access_registry.js", () => ({
    canReadDatasetFromRegistry: () => true,
    subscribeDatasetAccessRegistry: () => () => {},
    resolveDataset: ({ name }) => ({ status: "found", dataset: { dataset_name: name } }),
}));

vi.mock("./dataset_search_state_reader.js", () => ({
    datasetSearchRegistry: datasetSearchRegistryMock,
    datasetSearchLocationState: datasetSearchLocationStateMock,
    datasetSearchState: datasetSearchStateMock,
    generateDatasetSearchIdPrefix: (tableName, variant) => `${tableName}_${variant}`,
    normalizeVariantName: (variant) => variant,
    registerDatasetSearchComponent: (tableName, component) => {
        registerComponentMock(tableName, component);
        if (!datasetSearchRegistryMock.has(tableName)) {
            datasetSearchRegistryMock.set(tableName, new Set());
        }
        datasetSearchRegistryMock.get(tableName).add(component);
    },
    shouldRenderLocationCheckbox: () => true,
}));

vi.mock("./dataset_search_location_handler.js", () => ({
    requestGpsPosition: vi.fn().mockResolvedValue({ lat: 60.17, lon: 24.94 }),
}));

vi.mock("./dataset_search_executor.js", () => ({
    do_intelligent_search: doIntelligentSearchMock,
    getSearchGroupsForViewRebuild: searchGroupsMock,
}));

vi.mock("./dataset_search_clearer.js", () => ({
    clearCommittedDatasetSearch: clearCommittedDatasetSearchMock,
    DATASET_COMMITTED_SEARCH_CHANGED_EVENT: "dataset-committed-search-changed",
    hasCommittedDatasetSearch: hasCommittedDatasetSearchMock,
    notifyCommittedDatasetSearchChanged: notifyCommittedDatasetSearchChangedMock,
}));

describe("createDatasetSearchComponent", () => {
    beforeEach(() => {
        document.body.innerHTML = "";
        localStorage.clear();
        sessionStorage.clear();
        acceptSessionIdentity(42, getSessionGeneration());
        vi.clearAllMocks();
        searchGroupsMock.mockReturnValue(null);
        getParamsMock.mockReturnValue({});
        getAddressSearchMock.mockImplementation(() => new URLSearchParams(location.search).get('search') ?? undefined);
        datasetSearchStateMock.initialize.mockImplementation((_tableName, value) => value);
        datasetSearchStateMock.get.mockReturnValue("");
        datasetSearchLocationStateMock.get.mockReturnValue(false);
        datasetSearchRegistryMock.clear();
        clearCommittedDatasetSearchMock.mockReset().mockReturnValue(true);
        hasCommittedDatasetSearchMock.mockReset().mockReturnValue(false);
        notifyCommittedDatasetSearchChangedMock.mockReset();
        stateSubscriber = null;
        window.history.replaceState({}, "", "/");
    });

    test("restores an uncommitted per-table search draft after a page reload", async () => {
        writeDatasetSearchTabState("app_users", { draft: "title" });
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("app_users");

        expect(component.input.value).toBe("title");
        expect(datasetSearchStateMock.initialize).toHaveBeenCalledWith(
            "app_users",
            "title"
        );
        window.dispatchEvent(new CustomEvent('dataset-query-params-changed', { detail: { dataset: 'app_users' } }));
        expect(datasetSearchStateMock.set).toHaveBeenLastCalledWith('app_users', 'title', 'query-param-sync');
        expect(readDatasetSearchTabState('app_users').draft).toBe('title');
        component.destroy();
    });

    test("prefers the committed URL search over an older local draft", async () => {
        writeDatasetSearchTabState("app_users", { draft: "older draft" });
        window.history.replaceState({}, '', '/app_users?search=current+title');
        getParamsMock.mockReturnValue({ search: "current title" });
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("app_users");

        expect(component.input.value).toBe("current title");
        component.destroy();
    });

    test("adds accessible labels to the search input and icon-only submit button", async () => {
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("app_users");
        const inputLabel = component.element.querySelector(`label[for="${component.input.id}"]`);
        const submitButton = component.element.querySelector(
            '[data-testid="dataset-search-submit"]'
        );
        const buttonLabel = submitButton.querySelector('span[data-lang-key="search"]');
        const buttonIcon = submitButton.querySelector(".dataset-search-submit-icon");

        expect(inputLabel).not.toBeNull();
        expect(inputLabel.dataset.langKey).toBe("search_for_app_users");
        expect(submitButton).not.toBeNull();
        expect(buttonIcon).not.toBeNull();
        expect(buttonLabel).not.toBeNull();
        expect(buttonLabel.textContent).toBe("Search");
        expect(buttonIcon.getAttribute('aria-hidden')).toBe('true');
        const glass = component.input.parentElement.querySelector('.dataset-search-field-icon');
        expect(glass.getAttribute('aria-hidden')).toBe('true');
        expect(glass.tabIndex).toBe(-1);
        expect(glass.hasAttribute('style')).toBe(false);
        expect(component.input.parentElement.querySelector('input')).toBe(component.input);

        component.destroy();
    });

    test("places a committed-search X inside the field before submit and clears only through the narrow command", async () => {
        hasCommittedDatasetSearchMock.mockReturnValue(true);
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("app_users");
        document.body.appendChild(component.element);
        const clearButton = component.element.querySelector(
            '[data-testid="dataset-search-clear"]'
        );
        const submitButton = component.element.querySelector(
            '[data-testid="dataset-search-submit"]'
        );
        const inputShell = component.element.querySelector(
            ".dataset-search-input-shell"
        );

        expect(clearButton.hidden).toBe(false);
        expect(inputShell.contains(component.input)).toBe(true);
        expect(inputShell.contains(clearButton)).toBe(true);
        expect(inputShell.nextElementSibling).toBe(submitButton);
        expect(clearButton.dataset.titleLangKey).toBe("clear_text_search");
        expect(clearButton.dataset.ariaLabelLangKey).toBe("clear_text_search");
        expect(clearButton.getAttribute("aria-label")).toBe("Clear text search");

        clearButton.click();

        expect(clearCommittedDatasetSearchMock).toHaveBeenCalledWith("app_users");
        expect(renderActiveFiltersMock).toHaveBeenCalledWith("app_users");
        expect(document.activeElement).toBe(component.input);
        component.destroy();
    });

    test("erasing the field returns the dataset to its ordinary results", async () => {
        hasCommittedDatasetSearchMock.mockReturnValue(true);
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("app_users");
        document.body.appendChild(component.element);

        component.input.value = "ap";
        component.input.dispatchEvent(new Event("input"));
        expect(clearCommittedDatasetSearchMock).not.toHaveBeenCalled();

        component.input.value = "  ";
        component.input.dispatchEvent(new Event("input"));

        expect(clearCommittedDatasetSearchMock).toHaveBeenCalledWith("app_users");
        expect(renderActiveFiltersMock).toHaveBeenCalledWith("app_users");
        component.destroy();
    });

    test("an already cleared search is not cleared again while typing", async () => {
        hasCommittedDatasetSearchMock.mockReturnValue(false);
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("app_users");
        component.input.value = "";
        component.input.dispatchEvent(new Event("input"));

        expect(clearCommittedDatasetSearchMock).not.toHaveBeenCalled();
        component.destroy();
    });

    // K114: location lives only in the tab, and a late answer after sign-out or an
    // ended session is not written back into the cleared storage.
    test("a location answer that arrives after the reader's data was cleared is not stored", async () => {
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");
        const { requestGpsPosition } = await import("./dataset_search_location_handler.js");
        const { clearUserBrowserData } = await import("../../state_stores/browser_data_policy.js");
        let answer;
        requestGpsPosition.mockImplementationOnce(() => new Promise(resolve => { answer = resolve; }));
        const component = createDatasetSearchComponent("app_users");
        document.body.appendChild(component.element);
        const checkbox = component.element.querySelector('input[type="checkbox"]');
        checkbox.checked = true;
        checkbox.dispatchEvent(new Event("change"));
        expect(readDatasetSearchTabState("app_users").useLocation).toBe(true);
        await clearUserBrowserData();
        expect(checkbox.checked).toBe(false);
        answer({ lat: 60.17, lon: 24.94 });
        await new Promise(resolve => setTimeout(resolve, 0));
        expect(sessionStorage.getItem(TAB_ONLY_KEY_PREFIXES.searchState)).toBeNull();
        component.destroy();
    });

    test("after the reader's data is cleared, Arrow Up recalls no earlier search", async () => {
        writeDatasetSearchTabState("app_users", { history: ["previous reader"] });
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");
        const { clearUserBrowserData } = await import("../../state_stores/browser_data_policy.js");
        const component = createDatasetSearchComponent("app_users");
        document.body.appendChild(component.element);
        component.input.value = "previous reader";
        await clearUserBrowserData();
        // The field's own text and the query it would submit were the earlier reader's too.
        expect(component.input.value).toBe("");
        expect(component.input.disabled).toBe(true);
        component.input.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowUp" }));
        expect(component.input.value).toBe("");
        expect(sessionStorage.getItem(TAB_ONLY_KEY_PREFIXES.searchState)).toBeNull();
        component.destroy();
    });

    test("keeps the X hidden when no committed search exists", async () => {
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("app_users");

        expect(
            component.element.querySelector('[data-testid="dataset-search-clear"]').hidden
        ).toBe(true);
        component.destroy();
    });

    test("destroy unregisters shared subscriptions and detaches query-param sync listeners", async () => {
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("app_users");
        expect(datasetSearchRegistryMock.get("app_users")?.has(component)).toBe(true);

        datasetSearchStateMock.set.mockClear();
        component.destroy();
        window.dispatchEvent(new CustomEvent("dataset-query-params-changed", {
            detail: { dataset: "app_users" },
        }));

        expect(unregisterStateMock).toHaveBeenCalled();
        expect(unregisterLocationStateMock).toHaveBeenCalled();
        expect(datasetSearchStateMock.set).not.toHaveBeenCalled();
        expect(datasetSearchRegistryMock.has("app_users")).toBe(false);
    });

    test("fades placeholder only when another search surface syncs a value into an empty input", async () => {
        vi.useFakeTimers();
        try {
            const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

            const component = createDatasetSearchComponent("app_users", {
                placeholder: "Search users",
            });
            expect(component.input.value).toBe("");
            expect(stateSubscriber).toEqual(expect.any(Function));

            stateSubscriber("alice", "other-search-component");

            expect(component.input.value).toBe("alice");
            const fadeGhost = component.element.querySelector(".dataset-search-placeholder-fade");
            expect(fadeGhost).not.toBeNull();
            expect(fadeGhost.textContent).toBe("Search users");

            vi.advanceTimersByTime(340);
            expect(component.element.querySelector(".dataset-search-placeholder-fade")).toBeNull();

            component.destroy();
        } finally {
            vi.useRealTimers();
        }
    });

    test("rebuilt controls join the search already owning their restored query", async () => {
        window.history.replaceState({}, '', '/jobs?search=travel');
        getParamsMock.mockReturnValue({ search: "travel" });
        datasetSearchStateMock.get.mockReturnValue("travel");
        searchGroupsMock.mockReturnValue({ isCurrent: () => true });
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");
        const component = createDatasetSearchComponent("jobs");
        await Promise.resolve();
        await Promise.resolve();
        expect(searchGroupsMock).toHaveBeenCalledWith("jobs", { query: "travel" });
        expect(doIntelligentSearchMock).not.toHaveBeenCalled();
        expect(updateURLMock).not.toHaveBeenCalled();
        expect(component.input.value).toBe("travel");
        component.destroy();
    });

    test("URL-seeded search preserves the current row path while syncing params", async () => {
        const historyState = { bigCard: true, dataset: "dev_agent_tasks", rowId: "853" };
        window.history.replaceState(
            historyState,
            "",
            "/dev_agent_tasks/853-filterest-application-platform-component-inventory?search=853&view=article",
        );
        getParamsMock.mockReturnValue({ search: "853", view: "article" });
        datasetSearchStateMock.get.mockReturnValue("853");
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("dev_agent_tasks");
        await Promise.resolve();
        await Promise.resolve();

        expect(updateURLMock).toHaveBeenCalledWith(
            "dev_agent_tasks",
            { search: "853", view: "article" },
            undefined,
            {
                replace: true,
                pathOverride: "/dev_agent_tasks/853-filterest-application-platform-component-inventory",
                state: expect.any(Object),
            },
        );

        component.destroy();
    });

    test("manual search on an article row keeps the row path but still allows a push", async () => {
        const historyState = { bigCard: true, dataset: "dev_agent_tasks", rowId: "853" };
        window.history.replaceState(
            historyState,
            "",
            "/dev_agent_tasks/853-filterest-application-platform-component-inventory?view=article",
        );
        getParamsMock.mockReturnValue({ view: "article" });
        datasetSearchStateMock.get.mockReturnValue("status");
        const { createDatasetSearchComponent } = await import("./dataset_search_component_builder.js");

        const component = createDatasetSearchComponent("dev_agent_tasks");
        component.element.querySelector('[data-testid="dataset-search-submit"]').click();
        await Promise.resolve();

        expect(updateURLMock).toHaveBeenCalledWith(
            "dev_agent_tasks",
            { view: "article", search: "status" },
            undefined,
            {
                pathOverride: "/dev_agent_tasks/853-filterest-application-platform-component-inventory",
                state: expect.any(Object),
            },
        );

        component.destroy();
    });

    test("a first search owns its matching rows and count while an ordinary reload is in flight", async () => {
        const fullDataset = {
            data: [
                { id: 1, title: "Claude.ai Max 5x monthly" },
                { id: 2, title: "Domain renewal" },
                { id: 3, title: "Email" },
                { id: 4, title: "Hosting" },
                { id: 5, title: "Storage" },
            ],
            row_count: 5,
        };
        const domainMatches = {
            data: [{ id: 2, title: "Domain renewal" }],
            row_count: 1,
        };
        let committedParams = {};
        let listingGeneration = 0;
        let visibleAnswer = null;
        let releaseOrdinaryReload;
        let releaseSearchReload;
        let searchRequestParams = null;

        getParamsMock.mockImplementation(() => ({ ...committedParams }));
        setParamsMock.mockImplementation((_tableName, params) => {
            committedParams = { ...params };
        });
        datasetSearchStateMock.get.mockReturnValue("domain");

        const ordinaryReloadGeneration = listingGeneration;
        const ordinaryReload = new Promise(resolve => {
            releaseOrdinaryReload = resolve;
        }).then(answer => {
            if (listingGeneration === ordinaryReloadGeneration) visibleAnswer = answer;
        });

        doIntelligentSearchMock.mockImplementation(() => {
            searchRequestParams = getParamsMock("subscriptions");
            const searchReloadGeneration = ++listingGeneration;
            return new Promise(resolve => {
                releaseSearchReload = resolve;
            }).then(() => {
                if (listingGeneration !== searchReloadGeneration) return;
                visibleAnswer = searchRequestParams.search === "domain"
                    ? domainMatches
                    : fullDataset;
            });
        });

        const { createDatasetSearchComponent } = await import(
            "./dataset_search_component_builder.js"
        );
        const component = createDatasetSearchComponent("subscriptions");
        component.element.querySelector('[data-testid="dataset-search-submit"]').click();

        await vi.waitFor(() => expect(releaseSearchReload).toBeTypeOf("function"));
        releaseSearchReload();
        await vi.waitFor(() => expect(visibleAnswer).not.toBeNull());
        releaseOrdinaryReload(fullDataset);
        await ordinaryReload;

        expect(searchRequestParams).toEqual({ search: "domain" });
        expect(visibleAnswer).toEqual(domainMatches);
        expect(visibleAnswer.row_count).toBe(1);

        component.destroy();
    });
});
