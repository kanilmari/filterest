// card_list_css_test_helpers.js
// Reads the card-list styles that imports.css loads as four consecutive stylesheets.
// Connects CSS contract tests with the files that together replace the former single cards.css.
// Keeps those tests reading the whole card-list cascade in the order the application loads it.
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const CARD_VIEW_DIRECTORY = dirname(fileURLToPath(import.meta.url));

/** The card-list stylesheets in the order imports.css loads them. */
export const CARD_LIST_STYLESHEETS = Object.freeze([
    "cards_container_and_modern_card.css",
    "cards.css",
    "cards_detail_rows_and_status_badges.css",
    "cards_reading_pane_and_small_cards.css",
]);

/** Returns the card-list stylesheets joined in load order. */
export function readCardListCss() {
    return CARD_LIST_STYLESHEETS
        .map(fileName => readFileSync(resolve(CARD_VIEW_DIRECTORY, fileName), "utf8"))
        .join("\n");
}
