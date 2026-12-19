// @vitest-environment node
// card_list_stylesheet_order.test.js
// Guards the load order of the four card-list stylesheets in imports.css.
// Connects the shared import list with the helper that CSS contract tests read.
// Exists so the split card styles keep the cascade order of the former single cards.css.

import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, test } from "vitest";
import { CARD_LIST_STYLESHEETS } from "./card_list_css_test_helpers.js";

const CURRENT_DIR = dirname(fileURLToPath(import.meta.url));
const IMPORTS = readFileSync(resolve(CURRENT_DIR, "../../../styles/imports.css"), "utf8");

describe("card-list stylesheet order", () => {
    test("imports.css loads the four card-list stylesheets once, consecutively and in order", () => {
        const expected = CARD_LIST_STYLESHEETS
            .map(fileName => `@import url("../core_components/table_views/card_view/${fileName}");`)
            .join("\n");
        const lines = IMPORTS.split("\n");
        for (const fileName of CARD_LIST_STYLESHEETS) {
            expect(lines.filter(line => line.includes(`card_view/${fileName}"`)), fileName).toHaveLength(1);
        }
        expect(IMPORTS.indexOf('card_heading_fit.css')).toBeGreaterThan(IMPORTS.indexOf('mobile_friendliness.css'));
        expect(IMPORTS).toContain(expected);
    });
});
