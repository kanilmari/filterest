// site_search_scope.js
// States once what the cross-dataset site search covers and when it starts.
// Shared by Home's runner and every field that opens its results panel (K101).
// Dependency-free, so test doubles of the runner never hide these rules.

/** Typing this many characters (after trimming) starts a search round. */
export const SITE_SEARCH_MIN_CHARACTERS = 2;

/**
 * Only content (`app_`) datasets are searched, and only their pages offer the
 * results panel; system and administration datasets keep their listing search.
 */
export function isSiteSearchDataset(dataset) {
    return String(dataset || '').startsWith('app_');
}
