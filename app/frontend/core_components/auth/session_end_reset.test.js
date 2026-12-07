// @vitest-environment jsdom
// session_end_reset.test.js
// Proves that a session ending without a sign-out runs sign-out's clearing (owner decision K114).
// Connects the 'expiry' reason, auth-modes answers, the stream's confirmation and other tabs' reports.
// Guests' refusals (also 401s) and unconfirmed stream events must leave the data alone.
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

const mocks = vi.hoisted(() => ({
    resetSignedOutPageMemory: vi.fn(),
    endpoint: vi.fn(),
    published: [],
    broadcastSubscribers: [],
}));
vi.mock('./logout_shell_reset.js', () => ({ resetSignedOutPageMemory: mocks.resetSignedOutPageMemory }));
vi.mock('../endpoints/endpoint_router.js', () => ({ endpoint_router: mocks.endpoint }));
vi.mock('./auth_broadcast.js', () => ({
    publishAuthInvalidation: detail => mocks.published.push(detail),
    subscribeToAuthBroadcast: handler => { mocks.broadcastSubscribers.push(handler); return () => {}; },
}));
import { invalidateSessionGeneration } from './session_generation_store.js';
import {
    confirmSessionEndWithServer, noteAuthModesAnswer, resetAfterSessionEnd, SESSION_ENDED_REASON,
} from './session_end_reset.js';

const DAY = 24 * 60 * 60 * 1000;
function seedReader(buttonState) {
    localStorage.setItem('button_state', buttonState);
    localStorage.setItem('theme', 'dark');
    localStorage.setItem('recently_viewed_tabs', '["app_travel"]');
    sessionStorage.setItem('int_search_draft_app_travel', 'nik');
}
const readerCleared = () => localStorage.getItem('recently_viewed_tabs') === null
    && sessionStorage.getItem('int_search_draft_app_travel') === null;

beforeEach(() => {
    mocks.resetSignedOutPageMemory.mockClear();
    mocks.endpoint.mockReset();
    mocks.published.length = 0;
});
afterEach(async () => {
    // Let any deferred memory reset finish before the next test seeds storage.
    await new Promise(resolve => setTimeout(resolve, 5));
    localStorage.clear();
    sessionStorage.clear();
});

test('an expiry seen by a signed-in page clears storage at once, tells other tabs, then resets memory', async () => {
    seedReader('logout');
    invalidateSessionGeneration({ reason: 'expiry' });
    expect(readerCleared()).toBe(true);
    expect(localStorage.getItem('theme')).toBe('dark');
    expect(localStorage.getItem('button_state')).toBe('login');
    expect(mocks.published).toEqual([{ reason: SESSION_ENDED_REASON }]);
    await vi.waitFor(() => expect(mocks.resetSignedOutPageMemory).toHaveBeenCalledOnce());
});

test.each([
    ['a guest\'s refused request', 'login', 'expiry'],
    ['an ordinary focus change', 'logout', 'focus'],
])('%s leaves the data alone', async (_label, buttonState, reason) => {
    seedReader(buttonState);
    invalidateSessionGeneration({ reason });
    await new Promise(resolve => setTimeout(resolve, 0));
    expect(readerCleared()).toBe(false);
    expect(mocks.resetSignedOutPageMemory).not.toHaveBeenCalled();
});

test('a tab keeps its own record of a sign-in after another tab already cleared the shared state', async () => {
    seedReader('logout');
    noteAuthModesAnswer('logout');
    // The first tab cleared the shared storage and told the others.
    localStorage.setItem('button_state', 'login');
    localStorage.removeItem('recently_viewed_tabs');
    for (const handler of mocks.broadcastSubscribers) {
        handler({ type: 'session-invalidated', detail: { reason: SESSION_ENDED_REASON } });
    }
    expect(sessionStorage.getItem('int_search_draft_app_travel')).toBeNull();
    // This tab does not report the end back to the others.
    expect(mocks.published).toEqual([]);
    await vi.waitFor(() => expect(mocks.resetSignedOutPageMemory).toHaveBeenCalledOnce());
});

test('auth-modes answers: startup clears storage only, a running page resets, and each answer is recorded', async () => {
    seedReader('logout');
    expect(noteAuthModesAnswer('login')).toBe(true);
    expect(readerCleared()).toBe(true);
    expect(Date.now() - Number(localStorage.getItem('filterest_session_used_at'))).toBeLessThan(1000);
    await new Promise(resolve => setTimeout(resolve, 0));
    expect(mocks.resetSignedOutPageMemory).not.toHaveBeenCalled();

    // A guest tab resumed after the session lifetime: the guest session ended.
    seedReader('login');
    localStorage.setItem('filterest_session_used_at', String(Date.now() - 8 * DAY));
    expect(noteAuthModesAnswer('login', { inPage: true })).toBe(true);
    expect(readerCleared()).toBe(true);
    await vi.waitFor(() => expect(mocks.resetSignedOutPageMemory).toHaveBeenCalledOnce());

    // A resume on day six renews the guest session; the later reload sees the renewal.
    seedReader('login');
    localStorage.setItem('filterest_session_used_at', String(Date.now() - 6 * DAY));
    expect(noteAuthModesAnswer('login', { inPage: true })).toBe(false);
    expect(readerCleared()).toBe(false);
    expect(Date.now() - Number(localStorage.getItem('filterest_session_used_at'))).toBeLessThan(1000);
});

test('the stream\'s session_ended clears only once auth modes confirm it', async () => {
    seedReader('logout');
    sessionStorage.setItem('filterest_tab_signed_in', '1');
    mocks.endpoint.mockRejectedValueOnce(new Error('authentication_policy_unavailable'));
    expect(await confirmSessionEndWithServer()).toBe(false);
    expect(readerCleared()).toBe(false);
    mocks.endpoint.mockResolvedValueOnce({ needs_button: 'logout' });
    expect(await confirmSessionEndWithServer()).toBe(false);
    expect(readerCleared()).toBe(false);
    mocks.endpoint.mockResolvedValueOnce({ needs_button: 'login' });
    expect(await confirmSessionEndWithServer()).toBe(true);
    expect(readerCleared()).toBe(true);
    expect(mocks.endpoint).toHaveBeenLastCalledWith('fetchAuthModes',
        { suppressErrorToast: true, suppressAuthRedirect: true });
});

test('a reset already running is joined, not repeated', async () => {
    seedReader('logout');
    const first = resetAfterSessionEnd();
    expect(resetAfterSessionEnd()).toBe(first);
    await first;
    expect(mocks.resetSignedOutPageMemory).toHaveBeenCalledOnce();
    expect(mocks.published).toHaveLength(1);
});

test('a sign-in that happens before the memory reset keeps its page', async () => {
    seedReader('logout');
    const reset = resetAfterSessionEnd();
    invalidateSessionGeneration({ reason: 'login' });
    await reset;
    expect(mocks.resetSignedOutPageMemory).not.toHaveBeenCalled();
});

test('a tab resumed after the session lifetime asks the server once; a recent one does not ask', async () => {
    seedReader('login');
    localStorage.setItem('filterest_session_used_at', String(Date.now() - DAY));
    invalidateSessionGeneration({ reason: 'resume' });
    await new Promise(resolve => setTimeout(resolve, 0));
    expect(mocks.endpoint).not.toHaveBeenCalled();
    localStorage.setItem('filterest_session_used_at', String(Date.now() - 8 * DAY));
    mocks.endpoint.mockResolvedValue({ needs_button: 'login' });
    invalidateSessionGeneration({ reason: 'resume' });
    invalidateSessionGeneration({ reason: 'focus' });
    await vi.waitFor(() => expect(readerCleared()).toBe(true));
    expect(mocks.endpoint).toHaveBeenCalledOnce();
});

test('an end found at startup is reported to the other tabs; a guest sibling clears its tab storage too', async () => {
    seedReader('logout');
    expect(noteAuthModesAnswer('login')).toBe(true);
    expect(mocks.published).toEqual([{ reason: SESSION_ENDED_REASON }]);
    // A guest sibling (no sign-in record) receives the report.
    seedReader('login');
    for (const handler of mocks.broadcastSubscribers) {
        handler({ type: 'session-invalidated', detail: { reason: SESSION_ENDED_REASON } });
    }
    expect(readerCleared()).toBe(true);
    expect(mocks.published).toHaveLength(1);
    await vi.waitFor(() => expect(mocks.resetSignedOutPageMemory).toHaveBeenCalledOnce());
});

test('an answer requested before a sign-in, here or in another tab, does not clear the new session', async () => {
    seedReader('logout');
    sessionStorage.setItem('filterest_tab_signed_in', '1');
    let answer;
    mocks.endpoint.mockImplementationOnce(() => new Promise(resolve => { answer = resolve; }));
    const confirmation = confirmSessionEndWithServer();
    await vi.waitFor(() => expect(answer).toBeTypeOf('function'));
    // Another tab signs in while the old answer is on its way (optional login sync off).
    for (const handler of mocks.broadcastSubscribers) {
        handler({ type: 'session-invalidated', detail: { reason: 'login' } });
    }
    answer({ needs_button: 'login' });
    expect(await confirmation).toBe(false);
    expect(readerCleared()).toBe(false);
});
