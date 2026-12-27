// @vitest-environment jsdom
// Verifies configured column sorts appear in sco_number order with descriptive labels.
// Connects realistic dataset metadata to the shared Järjestä dropdown options.
// Exists because missing sco_number in column metadata hid every per-column sort.

import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { translatePage } from "../../lang/translation_handler.js";

vi.mock("../../endpoints/endpoint_router.js", () => ({ endpoint_router: vi.fn(async () => ({})) }));
vi.mock("../../lang/dev_lang_key_editor.js", () => ({ initDevLangKeyEditor: vi.fn() }));
vi.mock("../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js", () => ({
    getUnifiedTableState: vi.fn(() => ({ sort: { column: "__newest", direction: "DESC" } })),
    setUnifiedTableState: vi.fn(),
    refreshTableUnified: vi.fn(),
}));
vi.mock("../../navigation/nav_engine/query_params.js", () => ({
    getParams: vi.fn(() => ({})),
    setParams: vi.fn(),
    updateURL: vi.fn(),
}));
vi.mock("./sort_sync_state.js", () => ({
    getDatasetSortSelection: () => "__newest:DESC",
    emitDatasetSortSelection: vi.fn(),
    subscribeDatasetSortSelection: (_name, callback) => {
        callback("__newest:DESC");
        return () => {};
    },
}));
vi.mock("../text_search/dataset_search_executor.js", () => ({
    hasCachedSearchResults: vi.fn(() => false),
    sortCachedSearchResults: vi.fn(),
}));
vi.mock("./dataset_sort_default_controller.js", () => ({
    applyDatasetSortDefault: vi.fn(),
    createDatasetSortDefaultAction: vi.fn(() => null),
    subscribeDatasetSortDefaultDisplay: vi.fn(() => () => {}),
}));

import { createSortDropdown } from "./sort_dropdown_builder.js";

const columns = ["id", "title", "happened", "amount", "notes", "created", "updated"];
const dataTypes = {
    id: { data_type: "integer", sco_number: null },
    title: { data_type: "text", sco_number: 0 },
    happened: { data_type: "timestamp with time zone", sco_number: 1 },
    amount: { data_type: "numeric(10,2)", sco_number: 2 },
    notes: { data_type: "text", sco_number: null },
    created: { data_type: "timestamp with time zone", sco_number: 3 },
    updated: { data_type: "timestamp with time zone", sco_number: 4 },
};

let sort;

beforeEach(() => {
    document.body.replaceChildren();
    localStorage.clear();
    window.translationPromises = {
        fi: Promise.resolve({
            search_relevance: "Osuvuus",
            sort_images_first: "Kuvalliset ensin",
            sort_newest: "Uusimmat ensin",
            sort_oldest: "Vanhimmat ensin",
            title: "Otsikko",
            happened: "Ajankohta",
            amount: "Määrä",
            notes: "Muistiinpanot",
            updated: "Muokattu",
            sort_text_ascending: "a → z",
            sort_text_descending: "z → a",
        }),
        en: Promise.resolve({
            search_relevance: "Relevance",
            sort_images_first: "Rows with images first",
            sort_newest: "Newest first",
            sort_oldest: "Oldest first",
            title: "Title",
            happened: "When",
            amount: "Amount",
            notes: "Notes",
            updated: "Updated",
            sort_text_ascending: "a → z",
            sort_text_descending: "z → a",
        }),
    };
});

afterEach(() => {
    sort?.destroy();
    sort = null;
    document.body.replaceChildren();
});

function optionValues(dropdownHost) {
    dropdownHost.querySelector(".vdw-dropdown-input").click();
    return [...document.body.querySelectorAll(".vdw-option")].map((option) => option.textContent.replace(/\s+/g, " ").trim());
}

test("configured columns appear in sco_number order and omit unconfigured or duplicated created fields", async () => {
    sort = createSortDropdown("catalog", columns, dataTypes);
    document.body.append(sort);
    localStorage.setItem("chosen_language", "fi");
    await translatePage("fi");

    const labels = optionValues(sort);
    expect(labels).toEqual([
        "Osuvuus",
        "Kuvalliset ensin",
        "Uusimmat ensin✓",
        "Vanhimmat ensin",
        `Muokattu ${new Date().getFullYear()} → ${new Date().getFullYear() - 6}`,
        `Muokattu ${new Date().getFullYear() - 6} → ${new Date().getFullYear()}`,
        "Otsikko a → z",
        "Otsikko z → a",
        `Ajankohta ${new Date().getFullYear() - 6} → ${new Date().getFullYear()}`,
        `Ajankohta ${new Date().getFullYear()} → ${new Date().getFullYear() - 6}`,
        "Määrä 0 → 9",
        "Määrä 9 → 0",
    ]);
    expect(labels.join(" ")).not.toMatch(/[↑↓]/);
    expect(labels.some((label) => label.includes("Muistiinpanot") || label.includes("Notes"))).toBe(false);
    expect(labels.filter((label) => label.includes("Uusimmat") || label.includes("Vanhimmat"))).toHaveLength(2);
});

test("an API allowlist still hides configured columns that the surface cannot sort", async () => {
    sort = createSortDropdown("catalog", columns, dataTypes, {
        allowPersistentDefault: false,
        allowedSortColumns: ["__newest", "title"],
    });
    document.body.append(sort);
    localStorage.setItem("chosen_language", "en");
    await translatePage("en");

    const labels = optionValues(sort);
    expect(labels).toEqual([
        "Newest first✓",
        "Oldest first",
        "Title a → z",
        "Title z → a",
    ]);
});

test("Finnish and English column labels keep the direction example visible", async () => {
    sort = createSortDropdown("catalog", columns, dataTypes);
    document.body.append(sort);

    localStorage.setItem("chosen_language", "fi");
    await translatePage("fi");
    expect(optionValues(sort)).toEqual(expect.arrayContaining(["Otsikko a → z", "Määrä 0 → 9"]));
    sort.querySelector(".vdw-dropdown-input").click();

    localStorage.setItem("chosen_language", "en");
    await translatePage("en");
    expect(sort.querySelector(".vdw-dropdown-input").value).toBe("Newest first");
    expect(optionValues(sort)).toEqual(expect.arrayContaining(["Title a → z", "Amount 0 → 9"]));
});
