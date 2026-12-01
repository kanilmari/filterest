// dataset_text_match_reader.js
// Reads the first text matches of one dataset through its ordinary row listing.
// Connects the other-datasets group and the phone Home search with one request.
// Needs only that dataset's own read right; AI search has its own route and right.

import { endpoint_router } from "../../endpoints/endpoint_router.js";
import { getLanguageWithBrowserFallback } from "../../state_stores/lang_preference_reader.js";

/** How many matches a short group of another dataset shows. */
export const TEXT_MATCH_ROW_LIMIT = 3;

/**
 * Ask for one dataset's best text matches. No sort is sent, so the listing
 * answers in relevance order. The card projection carries the fields a short
 * preview shows; another view's field set could leave the title out. A refused
 * or failed background request stays silent: it never redirects the reader or
 * shows an error over their page.
 */
export async function readDatasetTextMatches(dataset, query, { signal }) {
    // The listing treats a search of White_Space only as no search and would
    // answer with any rows. String.trim() keeps one such character, U+0085.
    if (!/\P{White_Space}/u.test(query)) return { data: [] };
    const params = new URLSearchParams({
        dataset, search: query, limit: String(TEXT_MATCH_ROW_LIMIT),
        view_key: "card", include_card_support: "1",
        lang: getLanguageWithBrowserFallback(),
    });
    return endpoint_router("getResults", {
        url_params: params.toString(), signal, suppressAuthRedirect: true, suppressErrorToast: true,
    });
}
