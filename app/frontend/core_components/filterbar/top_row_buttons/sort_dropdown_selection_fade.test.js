// @vitest-environment jsdom
// Exercises real sort synchronization while the portalled dropdown fades.
// Isolates table, navigation and preference effects from the rendered controls.
// Keeps the committed order distinct from temporary feedback for relevance.
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { createSortDropdown } from "./sort_dropdown_builder.js";
import { SELECTION_CLOSE_FADE_MS } from "../../../reusable_components/vanilla_dropdown/vanilla_dropdown_builder.js";

const effects = vi.hoisted(() => ({
    params: {}, state: {}, refresh: vi.fn(), cached: vi.fn(), star: vi.fn(),
}));
vi.mock("../../navigation/nav_engine/query_params.js", () => ({
    getParams: () => effects.params, setParams: vi.fn(), updateURL: vi.fn(),
}));
vi.mock("../../state_stores/table_state_store.js", () => ({ getUnifiedTableState: () => effects.state }));
vi.mock("../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js", () => ({
    getUnifiedTableState: () => effects.state, setUnifiedTableState: vi.fn(), refreshTableUnified: effects.refresh,
}));
vi.mock("../text_search/dataset_search_executor.js", () => ({
    hasCachedSearchResults: () => true, sortCachedSearchResults: effects.cached,
}));
vi.mock("../../lang/translation_handler.js", () => ({ getTranslationForKey: (_, { fallback }) => fallback }));
vi.mock("../../state_stores/lang_preference_reader.js", () => ({ getLanguageWithBrowserFallback: () => "en" }));
vi.mock("../../table_views/dataset_value_localizer.js", () => ({ bindDatasetLanguageRenderer: vi.fn() }));
vi.mock("./dataset_sort_default_controller.js", () => ({
    applyDatasetSortDefault: vi.fn(),
    subscribeDatasetSortDefaultDisplay: () => vi.fn(),
    createDatasetSortDefaultAction: () => {
        const button = document.createElement("button");
        button.addEventListener("click", effects.star);
        return button;
    },
}));

const menus = [];
function mount() {
    const wrapper = createSortDropdown("articles", ["created"], {});
    menus.push(wrapper);
    document.body.append(wrapper);
    const trigger = wrapper.querySelector("input");
    const list = [...document.querySelectorAll(".sort-dropdown-menu")].at(-1);
    const row = suffix => list.querySelector(`[data-testid="sort-dropdown-option-${suffix}"]`);
    return { trigger, list, row };
}

beforeEach(() => {
    vi.useFakeTimers();
    vi.clearAllMocks();
    effects.params = {};
    effects.state = {};
});
afterEach(() => {
    for (const wrapper of menus.splice(0)) wrapper.destroy();
    vi.runOnlyPendingTimers();
    vi.useRealTimers();
    document.body.replaceChildren();
});

test.each([1, 2])("Oldest first repaints %i synchronized menu(s) with one refresh", count => {
    const { trigger, list, row } = mount();
    const peer = count === 2 ? mount() : null;
    trigger.click();
    const original = row("newest-asc");
    original.click();
    expect(original.isConnected).toBe(false);
    expect(effects.refresh).toHaveBeenCalledTimes(1);
    expect(list.classList.contains("vdw-dropdown-list--closing")).toBe(true);
    expect(list.querySelector(".vdw-selected")).toBe(row("newest-asc"));
    expect(row("newest-asc").querySelector(".vdw-option-check").textContent).toBe("✓");
    expect(trigger.value).toBe("Oldest first");
    expect(document.activeElement).toBe(trigger);
    if (peer) {
        expect(peer.trigger.value).toBe(trigger.value);
        expect(peer.list.style.display).toBe("none");
    }
});

test.each([false, true])("relevance acknowledges the click with active search %s", searching => {
    effects.params = { sort_column: "__newest", sort_order: "ASC", search: searching ? "kirja" : "" };
    const { trigger, list, row } = mount();
    trigger.click();
    row("empty").click();
    expect(trigger.value).toBe(searching ? "Search relevance" : "Newest first");
    expect(list.querySelector(".vdw-option--chosen")).toBe(row("empty"));
    const selected = row(searching ? "empty" : "newest-desc");
    expect([...list.querySelectorAll(".vdw-selected")]).toEqual([selected]);
    expect(selected.querySelector(".vdw-option-check").textContent).toBe("✓");
    expect(row("empty").querySelector(".vdw-option-check").textContent).toBe(searching ? "✓" : "");
    expect(effects.cached).toHaveBeenCalledTimes(searching ? 1 : 0);
    expect(effects.refresh).toHaveBeenCalledTimes(searching ? 0 : 1);
    vi.advanceTimersByTime(SELECTION_CLOSE_FADE_MS);
    expect(list.style.display).toBe("none");
    expect(list.querySelector(".vdw-option--chosen")).toBeNull();
    expect(list.querySelector(".vdw-selected")).toBe(selected);
});

test("the default star acts independently", () => {
    const { trigger, list, row } = mount();
    trigger.click();
    row("newest-asc").querySelector("button").click();
    expect(effects.star).toHaveBeenCalledTimes(1);
    expect(effects.refresh).not.toHaveBeenCalled();
    expect(list.style.display).toBe("block");
    expect(list.classList.contains("vdw-dropdown-list--closing")).toBe(false);
});
