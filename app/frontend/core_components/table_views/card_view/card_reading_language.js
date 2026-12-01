// card_reading_language.js
// Declares the reading language of result-card values and names for hyphenation.
// Connects the card builders to the app-wide reading_hyphenation engine.
// Exists so every card layout applies one language rule and one preview budget.

import { setReadingLanguage } from '../../../reusable_components/reading_hyphenation/reading_hyphenation.js';

// A card shows only the start of its text: at most twelve description lines
// (card_description_lines.css) and two lines of any other value.
export const CARD_READING_LIMITS = Object.freeze({ description: 1200, value: 300 });

/**
 * Mark one card value for hyphenation.
 *
 * @param {HTMLElement} valueElement
 * @param {string|null} language - the stored language of the shown text, '' when
 *   unknown (never hyphenated), or null for a translation key, whose text follows the page language
 * @param {"description"|"value"} [kind]
 */
export function markCardReadingValue(valueElement, language, kind = 'value') {
    const limit = CARD_READING_LIMITS[kind];
    if (language !== null) {
        setReadingLanguage(valueElement, language, { limit });
        return;
    }
    valueElement.classList.add('reading-hyphenate');
    valueElement.dataset.readingLimit = String(limit);
}

// The element a card list scrolls in (infinite_scroll_handler.js observes the same one).
const CARD_LIST_SCROLLER = '.scrollable_content';

/** A long list pays for a card's breaks when the card comes near the screen. */
export function deferCardReading(card) {
    card.dataset.readingNear = CARD_LIST_SCROLLER;
}

/** A field's name is a translated UI string, so it follows the page language. */
export function markCardReadingLabel(labelElement) {
    labelElement?.classList.add('reading-hyphenate');
}

/** Mark the name and the value that createKeyValueElement built, and return the pair. */
export function markCardReadingPair(wrapper, language, kind) {
    markCardReadingLabel(wrapper.querySelector('.kv_label'));
    const valueElement = wrapper.querySelector('[data-column]');
    if (valueElement) markCardReadingValue(valueElement, language, kind);
    return wrapper;
}
