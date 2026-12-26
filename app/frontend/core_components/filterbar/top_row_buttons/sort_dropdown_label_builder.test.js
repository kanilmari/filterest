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
        expect(resolveSortColumnKind({ data_type: "timestamp with time zone" })).toBe("date");
        expect(resolveSortColumnKind({ data_type: "text" })).toBe("text");
        expect(resolveSortColumnKind({ sco_number: 1 })).toBe("unknown");
        expect(resolveSortColumnKind(undefined)).toBe("unknown");
    });

    test("builds Finnish latin, numeric and year examples without arrows", () => {
        expect(buildSortDirectionExample("text", "ASC", { language: "fi" })).toBe("a → z");
        expect(buildSortDirectionExample("text", "DESC", { language: "fi" })).toBe("z → a");
        expect(buildSortDirectionExample("numeric", "ASC")).toBe("0 → 9");
        expect(buildSortDirectionExample("numeric", "DESC")).toBe("9 → 0");
        expect(buildSortDirectionExample("date", "DESC", { currentYear: 2026 })).toBe("2026 → 2020");
        expect(buildSortDirectionExample("date", "ASC", { currentYear: 2026 })).toBe("2020 → 2026");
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
        });
    });
});
