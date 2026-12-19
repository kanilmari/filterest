// browser_data_policy.js
// States what this browser keeps of a reader, for how long, and how it is cleared (owner decision K114).
// Shared by sign-out (logout_shell_reset.js), an ended session (session_end_reset.js), the
// bootstrap check (auth_mode_handler.js) and every owner of a tab-only value.
// Import-free, so the clearing it describes can run synchronously from any of them.

/*
 * K114, owner 7.12.2026: search history, an unfinished search, the AI chat's
 * copy and location are kept only while the tab is open. Search terms, filters
 * and recently viewed tabs persist, but everything of the reader is cleared
 * when the session ends, exactly as on sign-out. The development call counter
 * is gone. Device settings that describe the browser rather than the reader
 * survive every clear.
 */

/** Values kept in the tab's session storage only (tab_session_storage.js); key = prefix + dataset. */
export const TAB_ONLY_KEY_PREFIXES = Object.freeze({
    searchState: 'filterest.dataset-search.v1',
    searchHistory: 'int_search_history_',
    searchDraft: 'int_search_draft_',
    searchLocationChoice: 'int_search_use_location_',
    searchLocation: 'int_search_gps_',
    chatConversation: 'gptChatConversation_',
});

/** Removed features whose leftovers earlier versions left in local storage. */
const RETIRED_LOCAL_KEYS = Object.freeze(['function_counts']);

export const BAR_SURFACE_STORAGE_KEY = 'filterest_experimental_bar_surface_v1';
export const SIDE_MENU_TAB_SHAPE_STORAGE_KEY = 'side_menu_tab_shape';
// Storing the cookie choice itself is necessary for honouring it, so it needs no consent.
export const COOKIE_CONSENT_STORAGE_KEY = 'filterest_cookie_consent_v1';

/** Settings of this browser, not of its reader or of what they may read; every clear keeps them. */
export const DEVICE_PREFERENCE_KEYS = Object.freeze([
    'theme',
    'chosen_language',
    'navVisibleWide',
    'navVisibleNarrow',
    'filterest_public_presentation_v1', // Old public cache may survive a cutover.
    'filterest_public_presentation_v2', // Public site appearance only; no user or authorization state.
    BAR_SURFACE_STORAGE_KEY, // This browser's frosted-bars choice survives sign-out (WL182).
    // The side menu's last tab shape, used until the next catalogue decides (owner 2026-11-22).
    // One rounded/box choice; no dataset names or rights.
    SIDE_MENU_TAB_SHAPE_STORAGE_KEY,
    // The visitor's cookie choice belongs to this browser, not to the account
    // that signed out; no user data, only the categories and the decision time.
    COOKIE_CONSENT_STORAGE_KEY,
]);

/**
 * The server's session lifetime, `SignInLifetime` in
 * app/backend/core_components/sessions/auth_cookie_identity.go (a contract test
 * holds the two equal). Guests' sessions are renewed at each page load, signed-in
 * ones on every request, so for a guest a longer gap means the session ended.
 */
export const SESSION_LIFETIME_MS = 7 * 24 * 60 * 60 * 1000;
const SESSION_USED_AT_KEY = 'filterest_session_used_at';
/** This tab's own record that it was signed in; another tab's clear cannot erase it. */
const TAB_SIGNED_IN_KEY = 'filterest_tab_signed_in';
let clears = 0;
/** The cross-tab report that this browser's session ended (auth broadcast `session-invalidated`). */
export const SESSION_ENDED_REASON = 'session-ended';
/** Dispatched on window after every clear, for controls that hold the reader's data in memory. */
export const BROWSER_DATA_CLEARED_EVENT = 'filterest:browser-data-cleared';

function localStore() {
    try { return globalThis.localStorage ?? null; } catch { return null; }
}
function sessionStore() {
    try { return globalThis.sessionStorage ?? null; } catch { return null; }
}

/**
 * Clears what this browser holds of its reader, as sign-out does: all local
 * storage except device settings, all session storage and the Cache Storage.
 * The shell is marked signed out at once. Storage is cleared synchronously; the
 * returned promise covers the Cache Storage and rejects, after it, when a
 * storage refused.
 *
 * @returns {Promise<void>}
 */
export function clearUserBrowserData() {
    clears += 1;
    let failure = null;
    // Each storage is cleared on its own, so one refusing storage cannot keep
    // the other from being cleared or the device settings from returning.
    try {
        // Direct access: a storage the browser refuses must count as a failure here.
        const local = globalThis.localStorage;
        const keep = new Map();
        for (const key of DEVICE_PREFERENCE_KEYS) {
            const value = local?.getItem(key);
            if (value !== null && value !== undefined) keep.set(key, value);
        }
        local?.clear();
        for (const [key, value] of keep) local.setItem(key, value);
        // Startup helpers such as dataset alias hydration must not attempt
        // authenticated-only refreshes before auth modes repopulate the guest state.
        local?.setItem('button_state', 'login');
    } catch (error) { failure = error; }
    try { globalThis.sessionStorage?.clear(); } catch (error) { failure ??= error; }
    // Mounted controls drop what they hold in memory (search history, a chat's
    // transcript), so a later keystroke cannot write it back.
    try { globalThis.dispatchEvent?.(new Event(BROWSER_DATA_CLEARED_EVENT)); } catch { /* no window */ }
    // The Cache Storage is emptied whatever the two storages did.
    const cachesCleared = 'caches' in globalThis
        ? caches.keys().then(names => Promise.all(names.map(name => caches.delete(name)))).then(() => {})
        : Promise.resolve();
    // A refusing storage is still reported, as sign-out always has: sign-out then
    // falls back to the full-page sign-out (logout_shell_reset.js), and the
    // session-end callers catch it (session_end_reset.js). The report waits for
    // the Cache Storage, so that fallback cannot unload the page before it is empty.
    if (failure) return cachesCleared.catch(() => {}).then(() => { throw failure; });
    return cachesCleared;
}

/**
 * Counts clears in this page. Code that awaits (a location request, a search)
 * compares it before writing, so a value that arrives after the reader's data
 * was cleared is not written back.
 */
export function browserDataClearCount() {
    return clears;
}

/** Whether this tab's own record says it was signed in. */
export function tabRecordsSignIn() {
    try { return sessionStore()?.getItem(TAB_SIGNED_IN_KEY) === '1'; } catch { return false; }
}

/** Whether the state shared by this browser's tabs says signed in. */
export function sharedStateSignedIn() {
    try { return localStore()?.getItem('button_state') === 'logout'; } catch { return false; }
}

/** Whether this tab, or failing its record the shared state, was signed in. */
export function wasSignedInHere() {
    return tabRecordsSignIn() || sharedStateSignedIn();
}

/** Notes the server's latest answer for this tab: signed in, or a guest. */
export function rememberSignInState(signedIn) {
    try {
        if (signedIn) sessionStore()?.setItem(TAB_SIGNED_IN_KEY, '1');
        else sessionStore()?.removeItem(TAB_SIGNED_IN_KEY);
    } catch { /* Refused: the shared state stands in (wasSignedInHere). */ }
}

/** Removes leftovers that earlier versions kept without end: tab-only values and retired keys. */
export function purgeRetiredBrowserData() {
    const local = localStore();
    if (!local) return;
    const prefixes = Object.values(TAB_ONLY_KEY_PREFIXES);
    try {
        const stale = [];
        for (let index = 0; index < local.length; index += 1) {
            const key = local.key(index);
            if (key && (RETIRED_LOCAL_KEYS.includes(key) || prefixes.some(prefix => key.startsWith(prefix)))) stale.push(key);
        }
        for (const key of stale) local.removeItem(key);
    } catch { /* A refusing storage keeps no leftovers to remove. */ }
}

/**
 * Decides, from one auth-modes answer, whether the reader's session ended since
 * the previous answer. A browser that was signed in and is now answered as a
 * guest lost its sign-in (expired or revoked). A guest whose previous answer is
 * older than the session lifetime lost the guest session, which only an
 * auth-modes answer renews (get_auth_modes.go saves it on every call).
 *
 * @param {object} state
 * @param {boolean} state.signedInBefore From wasSignedInHere(), read before this answer.
 * @param {string} state.nextButtonState The server's answer: 'login' or 'logout'.
 * @param {number} [state.now]
 * @returns {boolean}
 */
export function sessionEndedSinceLastVisit({ signedInBefore, nextButtonState, now = Date.now() }) {
    if (signedInBefore) return nextButtonState === 'login';
    return sessionUseLapsed(now);
}

/** Whether the last recorded auth-modes answer is older than the session lifetime. */
export function sessionUseLapsed(now = Date.now()) {
    let usedAt = 0;
    try { usedAt = Number(localStore()?.getItem(SESSION_USED_AT_KEY)); } catch { /* refused */ }
    return Number.isFinite(usedAt) && usedAt > 0 && now - usedAt > SESSION_LIFETIME_MS;
}

/** Whether an auth-modes answer was recorded at or after `time` (ms since the epoch). */
export function sessionUseRecordedSince(time) {
    let usedAt = 0;
    try { usedAt = Number(localStore()?.getItem(SESSION_USED_AT_KEY)); } catch { /* refused */ }
    return Number.isFinite(usedAt) && usedAt >= time;
}

/** Notes an auth-modes answer, the moment a guest session was last renewed. */
export function recordSessionUse(now = Date.now()) {
    try { localStore()?.setItem(SESSION_USED_AT_KEY, String(now)); } catch { /* storage refused: no record, no clear */ }
}
