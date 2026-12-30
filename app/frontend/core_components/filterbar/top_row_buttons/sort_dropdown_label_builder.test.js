// sort_dropdown_label_builder.test.js
// Checks generated names and directions for sortable column types.
// Connects metadata and translated names to the menu label parts.
// Keeps years in column names independent of temporal direction copy.

import { describe, expect, test, vi } from "vitest";

vi.mock("../../lang/translation_handler.js", () => ({
    getTranslationForKey: (key, { fallback } = {}) => fallback || key,
}));
vi.mock("../../state_stores/lang_preference_reader.js", () => ({
    getLanguageWithBrowserFallback: () => "fi",
}));

import {
    buildColumnSortLabel,
    buildSortDirectionExample,
    resolveSortColumnKind,
} from "./sort_dropdown_label_builder.js";

describe("sort_dropdown_label_builder", () => {
    test("classifies numeric, date and text types without assuming missing metadata is text", () => {
        expect(resolveSortColumnKind({ data_type: "integer" })).toBe("numeric");
        expect(resolveSortColumnKind("numeric(10,2)")).toBe("numeric");
        expect(resolveSortColumnKind({ data_type: "timestamp with time zone" })).toBe("time");
        expect(resolveSortColumnKind({ data_type: "text" })).toBe("text");
        expect(resolveSortColumnKind({ sco_number: 1 })).toBe("unknown");
        expect(resolveSortColumnKind(undefined)).toBe("unknown");
    });

    test("builds Finnish Latin, numeric and unknown examples", () => {
        expect(buildSortDirectionExample("text", "ASC", { language: "fi" })).toBe("a → z");
        expect(buildSortDirectionExample("text", "DESC", { language: "fi" })).toBe("z → a");
        expect(buildSortDirectionExample("numeric", "ASC")).toBe("0 → 9");
        expect(buildSortDirectionExample("numeric", "DESC")).toBe("9 → 0");
        expect(buildSortDirectionExample("unknown", "ASC", { language: "fi" })).toBe("Ascending");
    });

    test("uses natural ascending wording for Japanese and Chinese text sorts", () => {
        expect(buildSortDirectionExample("text", "ASC", { language: "ja" })).toBe("Ascending");
        expect(buildSortDirectionExample("text", "DESC", { language: "zh-CN" })).toBe("Descending");
    });

    test("joins the localized column name with the direction example", () => {
        expect(buildColumnSortLabel("title", "ASC", { data_type: "text" }, {
            columnLabels: { title: "Otsikko" },
            language: "fi",
        })).toEqual({
            name: "Otsikko",
            directionExample: "a → z",
            label: "Otsikko a → z",
            directionJoined: false,
        });
    });
});

test.each(["date", "timestamp", "timestamptz", "timestamp(3) with time zone", "timestamp without time zone"])(
    "%s uses time directions", (type) => {
        expect(resolveSortColumnKind(type)).toBe("time");
        for (const direction of ["ASC", "DESC"]) {
            const parts = buildColumnSortLabel("Budget 2026", direction, type);
            expect(parts.label).toContain("Budget 2026");
            expect(parts.directionExample).not.toMatch(/→|\d{4}/);
        }
    },
);

test("time punctuation joins directly to the name", () => {
    expect(resolveSortColumnKind("")).toBe("unknown");
    expect(buildColumnSortLabel("reviewed", "DESC", "date", {
        columnLabels: { reviewed: "Tarkastettu" }, language: "fi",
    })).toEqual({
        name: "Tarkastettu", directionExample: ", uusimmat ensin",
        label: "Tarkastettu, uusimmat ensin", directionJoined: true,
    });
});
