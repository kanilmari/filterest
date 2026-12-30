// @vitest-environment jsdom
// sort_dropdown_time_label_fallback.test.js
// Exercises time labels with real component dictionaries and the shared translator.
// Guards site copy and regional Chinese fallbacks when keys are missing or blank.

import { afterEach, expect, test, vi } from "vitest";
import { globalMissingKeys, loadTranslationsForLanguage } from "../../lang/translation_handler.js";
import { buildColumnSortLabel } from "./sort_dropdown_label_builder.js";

vi.mock("../../endpoints/endpoint_router.js", () => ({ endpoint_router: vi.fn(async () => ({})) }));
vi.mock("../../lang/dev_lang_key_editor.js", () => ({ initDevLangKeyEditor: vi.fn() }));

afterEach(() => { delete window.translationPromises; });

const key = "sort_column_newest_first";
const seed = "{column}, newest first";
const custom = "{column} – latest on top";
const finnish = "Tarkastettu, uusimmat ensin";

test.each([
    ["zh-TW", undefined, undefined, "審閱，最新優先", true],
    ["zh-CN", undefined, undefined, "審閱，最新优先", true],
    ["zh-HK", undefined, undefined, "審閱，最新先", true],
    ["en", undefined, undefined, "Reviewed, newest first", true],
    ["fi", undefined, undefined, finnish, true],
    ["fi", "  ", seed, finnish, true],
    ["fi", undefined, seed, finnish, true],
    ["fi", undefined, custom, "Tarkastettu – latest on top", true],
    ["fi", custom, custom, "Tarkastettu – latest on top", true],
    ["fi", seed, custom, finnish, true],
    ["fi", "Uusin {column}", seed, "Uusin Tarkastettu", false],
    ["fi", "uusin ensin", seed, "Tarkastettu uusin ensin", false],
])("resolves %s template %s with English %s", async (language, local, english, label, directionJoined) => {
    const dictionary = (value) => Promise.resolve(value === undefined ? {} : { [key]: value });
    window.translationPromises = { en: dictionary(english), [language]: dictionary(local) };
    await loadTranslationsForLanguage("en");
    await loadTranslationsForLanguage(language);
    const reviewed = { en: "Reviewed", fi: "Tarkastettu" }[language] || "審閱";
    const parts = buildColumnSortLabel("reviewed", "DESC", { data_type: "date" }, {
        columnLabels: { reviewed }, language,
    });
    expect(parts).toMatchObject({ label, directionJoined });
    expect(globalMissingKeys).not.toContain(key);
});
