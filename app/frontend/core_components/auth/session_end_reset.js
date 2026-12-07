// session_end_reset.js
// Clears what the browser keeps of a reader when their session ends without a sign-out (owner decision K114).
// Connects every auth-modes answer, the API pipeline's expiry, the live stream's session_ended
// and other tabs' reports to sign-out's clearing (browser_data_policy.js, logout_shell_reset.js).
// The rules themselves live in browser_data_policy.js; this module decides when they run.

import { subscribeToSessionGeneration } from './session_generation_store.js';
import { publishAuthInvalidation, subscribeToAuthBroadcast } from './auth_broadcast.js';
import {
    clearUserBrowserData, recordSessionUse, rememberSignInState, sessionEndedSinceLastVisit, sessionUseLapsed,
    SESSION_ENDED_REASON, wasSignedInHere,
} from '../state_stores/browser_data_policy.js';

export { SESSION_ENDED_REASON };
let pending = null;
let logins = 0;

/** Sign-out's storage clearing, without letting a refusing storage stop the caller. */
function clearStorageQuietly() {
    try {
        return clearUserBrowserData().catch(() => {});
    } catch (error) {
        console.warn('This browser refused to clear its storage after the session ended.', error);
        return Promise.resolve();
    }
}

/**
 * Runs sign-out's clearing for an ended session: storage at once, so a
 * navigation to the sign-in page cannot outrun it, then the in-memory half
 * (dataset state, private appearance, the admin notice stream) once the
 * notification that reported the end has finished. Other tabs are told, so a
 * tab whose own session storage this one cannot reach clears it too.
 *
 * @param {object} [options]
 * @param {boolean} [options.confirmed] The server said so; no signed-in check needed.
 * @param {boolean} [options.tellOtherTabs]
 * @returns {Promise<void>|null} The running reset, or null when nothing ended here.
 */
export function resetAfterSessionEnd({ confirmed = false, tellOtherTabs = true } = {}) {
    if (pending) return pending;
    if (!confirmed && !wasSignedInHere()) return null;
    const loginsBefore = logins;
    const cacheCleared = clearStorageQuietly();
    if (tellOtherTabs) publishAuthInvalidation({ reason: SESSION_ENDED_REASON });
    pending = new Promise(resolve => setTimeout(resolve, 0)).then(async () => {
        // A sign-in that happened meanwhile owns the page now; leave it alone.
        if (logins !== loginsBefore) return;
        // Lazy: sign-out's module loads the shell's heavier modules.
        const { resetSignedOutPageMemory } = await import('./logout_shell_reset.js');
        if (logins === loginsBefore) resetSignedOutPageMemory();
    }).catch(error => {
        console.warn('Resetting the ended session in memory failed; its stored data was cleared.', error);
    }).then(() => cacheCleared).finally(() => { pending = null; });
    return pending;
}

/**
 * Checks one auth-modes answer against what this browser last knew. Startup
 * (`setAuthModes`) clears storage only, before anything is restored; a page
 * already running (`inPage`, e.g. a resumed tab or a confirmed stream event)
 * runs the whole reset. Either way the answer is then recorded.
 *
 * @param {string} nextButtonState The server's answer: 'login' or 'logout'.
 * @param {object} [options]
 * @param {boolean} [options.inPage]
 * @returns {boolean} Whether the session had ended.
 */
export function noteAuthModesAnswer(nextButtonState, { inPage = false, signInsAtRequest = logins } = {}) {
    if (!['login', 'logout'].includes(nextButtonState)) return false;
    // An answer requested before a sign-in describes a session that is already gone.
    if (signInsAtRequest !== logins) return false;
    const ended = sessionEndedSinceLastVisit({ signedInBefore: wasSignedInHere(), nextButtonState });
    if (ended && inPage) void resetAfterSessionEnd({ confirmed: true });
    else if (ended) {
        void clearStorageQuietly();
        // Every tab of this browser shared the session; each clears its own tab storage.
        publishAuthInvalidation({ reason: SESSION_ENDED_REASON });
    }
    recordSessionUse();
    rememberSignInState(nextButtonState === 'logout');
    return ended;
}

/**
 * The live stream also reports `session_ended` when the server could not
 * confirm a sign-in for a moment, so only an auth-modes answer decides.
 *
 * @returns {Promise<boolean>} Whether the server confirmed the end.
 */
export async function confirmSessionEndWithServer() {
    const signInsAtRequest = logins;
    try {
        const { endpoint_router } = await import('../endpoints/endpoint_router.js');
        const modes = await endpoint_router('fetchAuthModes', { suppressErrorToast: true, suppressAuthRedirect: true });
        return noteAuthModesAnswer(modes?.needs_button, { inPage: true, signInsAtRequest });
    } catch {
        return false; // Unconfirmed: the reader's data stays until the server answers.
    }
}

let confirming = null;
subscribeToSessionGeneration(reason => {
    if (reason === 'login') logins += 1;
    // A tab left open past the session lifetime may have lost its session
    // without a reload; ask the server once when the reader comes back to it.
    if (['resume', 'focus', 'restore'].includes(reason) && !confirming && sessionUseLapsed()) {
        confirming = confirmSessionEndWithServer().finally(() => { confirming = null; });
    }
    // The pipeline reports 'expiry' on a 401, an authentication-failure 403 or a
    // data request answered with a page. Only a signed-in page has a sign-in to
    // lose: a guest's 401 is a refusal, not an ended session.
    if (reason === 'expiry' && wasSignedInHere()) void resetAfterSessionEnd();
});

subscribeToAuthBroadcast(event => {
    // A sign-in in another tab, also when optional login sync is off.
    if (event?.type === 'login' || (event?.type === 'session-invalidated' && event.detail?.reason === 'login')) {
        logins += 1;
    }
    // Another tab saw this browser's session end (signed in or a guest's); this
    // tab's session storage is its own, so it clears it too.
    if (event?.type === 'session-invalidated' && event.detail?.reason === SESSION_ENDED_REASON) {
        void resetAfterSessionEnd({ confirmed: true, tellOtherTabs: false });
    }
});
