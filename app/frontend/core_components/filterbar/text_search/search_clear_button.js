// search_clear_button.js
// Builds the one clear control shared by Home's search and every dataset search field.
// Connects a search input to its translated label, visibility and clearing behaviour.
// Exists so both searches show the same larger control beside the search button (K101).

import { getTranslationForKey } from "../../lang/translation_handler.js";

const LABEL_KEY = "clear_text_search";

/**
 * Create the clear control. The owner places it last inside its input shell,
 * where the shared style puts it at the inline end, next to the search button.
 * The page translator keeps the label current through the lang-key attributes.
 *
 * @param {object} [options]
 * @param {string} [options.testid] Test hook; dataset variants add their suffix.
 * @returns {HTMLButtonElement}
 */
export function createSearchClearButton({ testid = "dataset-search-clear" } = {}) {
    const button = document.createElement("button");
    button.type = "button";
    // Positioned inside the input. It deliberately does not inherit a shared
    // button primitive whose pressed-state transform could move it.
    button.className = "dataset-search-clear-button";
    button.dataset.testid = testid;
    button.dataset.titleLangKey = LABEL_KEY;
    button.dataset.ariaLabelLangKey = LABEL_KEY;
    // No inline fallback: a missing site row resolves through the local catalogue
    // in the reader's language (dataset_search_notice_copy.js).
    const label = getTranslationForKey(LABEL_KEY, { countUsage: false });
    button.title = label;
    button.setAttribute("aria-label", label);
    // The circled cross is drawn by the shared style, the same size on every surface.
    const icon = document.createElement("span");
    icon.className = "dataset-search-clear-icon";
    icon.setAttribute("aria-hidden", "true");
    button.append(icon);
    return button;
}

/**
 * Show the control whenever there is something to clear: typed text, or a
 * search the owner still applies. Clicking empties the field through an
 * ordinary input event, so each owner's existing input handling decides what
 * clearing means; focus then stays in the field.
 *
 * @param {HTMLButtonElement} button From createSearchClearButton.
 * @param {HTMLInputElement} input The field the control clears.
 * @param {object} [options]
 * @param {() => boolean} [options.hasAppliedSearch] A search is still in effect.
 * @returns {{ sync(): void, destroy(): void }} Call sync after setting the value in code.
 */
export function bindSearchClearButton(button, input, { hasAppliedSearch = () => false } = {}) {
    function sync() {
        button.hidden = input.value.length === 0 && !hasAppliedSearch();
    }
    function clear() {
        input.value = "";
        input.dispatchEvent(new Event("input", { bubbles: true }));
        sync();
        input.focus({ preventScroll: true });
    }
    input.addEventListener("input", sync);
    button.addEventListener("click", clear);
    sync();
    return {
        sync,
        destroy() {
            input.removeEventListener("input", sync);
            button.removeEventListener("click", clear);
        },
    };
}
