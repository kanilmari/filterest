// row_not_found_notice.js
// Tells a reader that the row a link names no longer exists, above the section's listing.
// Between row-address resolution (a landing or Back/Forward) and the next committed listing.
// Exists so an old link to a removed or expired article explains itself instead of "Loading failed".

import { getTranslationForKey } from "../../lang/translation_handler.js";
import { showToast } from "../../../reusable_components/notifications/toast_notification_printer.js";

// Bootstrap copy lives in navigation/reader_navigation_copy.js (the shared fallback catalogue).
export const ROW_NOT_FOUND_KEY = "row_article_not_found";

const datasetsAwaitingRowNotFoundNotice = new Set();

function buildRowNotFoundText(className) {
    const text = document.createElement(className ? "p" : "span");
    if (className) text.className = className;
    text.dataset.langKey = ROW_NOT_FOUND_KEY;
    text.textContent = getTranslationForKey(ROW_NOT_FOUND_KEY);
    return text;
}

/** Ask the dataset's next committed listing to explain that the linked row is gone. */
export function rememberRowNotFoundNotice(tableName) {
    if (tableName) datasetsAwaitingRowNotFoundNotice.add(tableName);
}

/**
 * Put the waiting notice at the top of a just-committed listing, once.
 * The server already answered the address with HTTP 404; this is the reader's explanation.
 */
export function showPendingRowNotFoundNotice(tableName, resultsSurface) {
    if (!datasetsAwaitingRowNotFoundNotice.delete(tableName) || !resultsSurface) return null;
    const notice = buildRowNotFoundText("dataset-row-not-found-notice");
    notice.setAttribute("role", "status");
    resultsSurface.prepend(notice);
    return notice;
}

/** A row opened from a listing vanished in the meantime: the same explanation as a short notice. */
export function showRowNotFoundToast() {
    showToast({ content: buildRowNotFoundText(""), level: "warning" });
}
