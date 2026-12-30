// @vitest-environment jsdom
// Verifies configured column sorts appear in sco_number order with descriptive labels.
// Connects realistic dataset metadata to the shared Järjestä dropdown options.
// Exists because missing sco_number in column metadata hid every per-column sort.

import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { readFileSync } from "node:fs";
import { resolve, dirname } from "node:path";
import { fileURLToPath } from "node:url";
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
const selection = vi.hoisted(() => ({ value: "__newest:DESC", notify: null }));
vi.mock("./sort_sync_state.js", () => ({
    getDatasetSortSelection: () => selection.value,
    emitDatasetSortSelection: vi.fn(),
    subscribeDatasetSortSelection: (_name, callback) => {
        selection.notify = callback;
        callback(selection.value);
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

import { refreshTableUnified } from "../../general_tables/gt_1_row_crud/gt_1_2_row_read/table_refresh_unified.js";
import { emitDatasetSortSelection } from "./sort_sync_state.js";

const columns = ["id", "reviewed", "title", "happened", "amount", "notes", "created", "updated"];
const dataTypes = {
    reviewed: { data_type: "date", sco_number: null },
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
    vi.clearAllMocks();
    selection.value = "__newest:DESC";
    localStorage.clear();
    window.translationPromises = {
        fi: Promise.resolve({
            search_relevance: "Osuvuus",
            sort_images_first: "Kuvalliset ensin",
            sort_newest: "Uusimmat ensin",
            sort_oldest: "Vanhimmat ensin",
            reviewed: "Tarkastettu",
            sort_column_newest_first: "{column}, uusimmat ensin",
            sort_column_oldest_first: "{column}, vanhimmat ensin",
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
            reviewed: "Reviewed",
            sort_column_newest_first: "{column}, newest first",
            sort_column_oldest_first: "{column}, oldest first",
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
    delete window.translationPromises;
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
        "Muokattu, uusimmat ensin",
        "Muokattu, vanhimmat ensin",
        "Otsikko a → z",
        "Otsikko z → a",
        "Ajankohta, uusimmat ensin",
        "Ajankohta, vanhimmat ensin",
        "Määrä 0 → 9",
        "Määrä 9 → 0",
    ]);
    const rows = [...document.querySelectorAll(".sort-dropdown-menu .vdw-option-label")];
    expect(new Set(rows.map(row => row.textContent)).size).toBe(rows.length);
    expect(rows.map(row => row.dataset.value)).toEqual([
        "", "__images_first:DESC", "__newest:DESC", "__newest:ASC", "updated:DESC", "updated:ASC",
        "title:ASC", "title:DESC", "happened:DESC", "happened:ASC", "amount:ASC", "amount:DESC",
    ]);
    const title = rows[6];
    expect(title.childNodes).toHaveLength(3);
    expect(title.firstChild.className).toBe("sort-option-name");
    expect(title.childNodes[1].nodeValue).toBe(" ");
    expect(title.lastChild.className).toBe("sort-option-direction");
    const updated = rows[4];
    expect(updated.childNodes).toHaveLength(2);
    expect(updated.firstChild.className).toBe("sort-option-name");
    expect(updated.lastChild.classList.contains("sort-option-direction--joined")).toBe(true);
    expect(sort.querySelector("input").title).toBe("Uusimmat ensin");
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

test("a transient time selection stays translated and selected without repeating the sort", async () => {
    selection.value = "reviewed:ASC";
    localStorage.setItem("chosen_language", "fi");
    sort = createSortDropdown("catalog", columns, dataTypes);
    document.body.append(sort);
    await translatePage("fi");
    const input = sort.querySelector(".vdw-dropdown-input");
    expect(input.value).toBe("Tarkastettu, vanhimmat ensin");
    expect(input.title).toBe(input.value);
    input.click();
    localStorage.setItem("chosen_language", "en");
    await translatePage("en");
    expect(input.value).toBe("Reviewed, oldest first");
    expect(input.title).toBe(input.value);
    const rows = document.querySelectorAll('.sort-dropdown-menu [data-value="reviewed:ASC"]');
    expect(rows).toHaveLength(1);
    expect(rows[0].textContent).toBe(input.value);
    expect(rows[0].closest(".vdw-selected")).toBeTruthy();
    expect(refreshTableUnified).not.toHaveBeenCalled();
    expect(emitDatasetSortSelection).not.toHaveBeenCalled();
});

test("each selection notification and language switch replaces open rows once", async () => {
    sort = createSortDropdown("catalog", columns, dataTypes);
    document.body.append(sort);
    localStorage.setItem("chosen_language", "fi");
    await translatePage("fi");
    sort.querySelector("input").click();
    let rebuilds = 0;
    const observer = new MutationObserver(records => {
        for (const record of records) {
            if ([...record.removedNodes].some(node => node.matches?.(".vdw-option"))) rebuilds++;
        }
    });
    observer.observe(document.querySelector(".sort-dropdown-menu"), { childList: true, subtree: true });
    try {
        selection.notify("reviewed:ASC");
        await Promise.resolve();
        expect(rebuilds).toBe(1);
        localStorage.setItem("chosen_language", "en");
        await translatePage("en");
        expect(rebuilds).toBe(2);
    } finally {
        observer.disconnect();
    }
});

test.each(["fi", "en"])("long names leave the joined %s direction intact in both themes", async language => {
    const style = document.createElement("style");
    style.textContent = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), "sort_dropdown.css"), "utf8");
    document.head.append(style);
    try {
        const happened = "Long column name ".repeat(10).trim();
        sort = createSortDropdown("catalog", columns, dataTypes, { columnLabels: { happened } });
        document.body.append(sort);
        localStorage.setItem("chosen_language", language);
        await translatePage(language);
        sort.querySelector("input").click();
        for (const theme of ["light-mode", "dark-mode"]) {
            document.body.className = theme;
            const suffixes = language === "fi"
                ? [", uusimmat ensin", ", vanhimmat ensin"]
                : [", newest first", ", oldest first"];
            const dates = document.querySelectorAll('[data-value^="happened:"]');
            expect([...dates].map(row => row.lastChild.textContent)).toEqual(suffixes);
            for (const row of dates) {
                expect(row.firstChild.textContent).toBe(happened);
                expect(getComputedStyle(row.firstChild).textOverflow).toBe("ellipsis");
                const direction = getComputedStyle(row.lastChild);
                expect(direction.marginInlineStart).toMatch(/^0(px)?$/);
                expect(direction.flexShrink).toBe("0");
                expect(direction.whiteSpace).toBe("pre");
            }
            const text = document.querySelector('[data-value="title:ASC"] .sort-option-direction');
            expect(getComputedStyle(text).marginInlineStart).toBe("0.35rem");
        }
    } finally {
        style.remove();
        document.body.classList.remove("light-mode", "dark-mode");
    }
});
