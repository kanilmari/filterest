// dataset_search_notice_copy.test.js
// Proves the search's stage messages stay in the reader's language without a database row.
// Uses the real page translator and catalogue, which once showed the bare key as English words.
// @vitest-environment jsdom
import { expect, test } from "vitest";
import { DATASET_SEARCH_NOTICE_FALLBACKS } from "./dataset_search_notice_copy.js";
import { LOCAL_TRANSLATION_FALLBACKS } from "../../lang/local_translation_fallback_catalog.js";
import { getTranslation } from "../../lang/translation_handler.js";

test.each(Object.keys(DATASET_SEARCH_NOTICE_FALLBACKS))("%s reaches the page translator in every shipped language", key => {
    expect(LOCAL_TRANSLATION_FALLBACKS[key]).toBe(DATASET_SEARCH_NOTICE_FALLBACKS[key]);
    for (const [language, column] of [["fi", "fi"], ["en", "en"], ["ch", "ch"], ["yue", "yue"]]) {
        const copy = DATASET_SEARCH_NOTICE_FALLBACKS[key][column];
        expect(copy).toBeTruthy();
        expect(getTranslation(key, {}, language)).toBe(copy);
    }
});
