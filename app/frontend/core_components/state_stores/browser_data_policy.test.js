// @vitest-environment jsdom
// browser_data_policy.test.js
// Proves what the browser keeps of a reader, and how it is cleared (owner decision K114).
// Connects the policy to the server's session lifetime and to the clearing that sign-out runs.
// Bootstrap and expiry wiring are covered by auth_mode_handler and session_end_reset tests.
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterEach, expect, test, vi } from 'vitest';
import {
    BROWSER_DATA_CLEARED_EVENT, browserDataClearCount, clearUserBrowserData, DEVICE_PREFERENCE_KEYS, purgeRetiredBrowserData, recordSessionUse,
    rememberSignInState, sessionEndedSinceLastVisit, SESSION_LIFETIME_MS, TAB_ONLY_KEY_PREFIXES, wasSignedInHere,
} from './browser_data_policy.js';

const DAY = 24 * 60 * 60 * 1000;
afterEach(() => { localStorage.clear(); sessionStorage.clear(); });

test('the browser assumes exactly the server\'s session lifetime', () => {
    const directory = dirname(fileURLToPath(import.meta.url));
    const source = readFileSync(resolve(directory, '../../../backend/core_components/sessions/auth_cookie_identity.go'), 'utf8');
    const match = /const SignInLifetime = (\d+) \* (\d+) \* time\.Hour/.exec(source);
    expect(match, 'SignInLifetime keeps its days * hours form').not.toBeNull();
    expect(SESSION_LIFETIME_MS).toBe(Number(match[1]) * Number(match[2]) * 60 * 60 * 1000);
});

test('clearing keeps device settings only and marks the shell signed out', async () => {
    for (const key of DEVICE_PREFERENCE_KEYS) localStorage.setItem(key, `kept-${key}`);
    localStorage.setItem('recently_viewed_tabs', '["app_travel"]');
    localStorage.setItem('app_travel_open_filters', '{}');
    localStorage.setItem('button_state', 'logout');
    sessionStorage.setItem(`${TAB_ONLY_KEY_PREFIXES.searchHistory}app_travel`, '["nikko"]');
    const clearsBefore = browserDataClearCount();
    await clearUserBrowserData();
    expect(browserDataClearCount()).toBe(clearsBefore + 1);
    for (const key of DEVICE_PREFERENCE_KEYS) expect(localStorage.getItem(key)).toBe(`kept-${key}`);
    expect(localStorage.getItem('recently_viewed_tabs')).toBeNull();
    expect(localStorage.getItem('app_travel_open_filters')).toBeNull();
    expect(localStorage.getItem('button_state')).toBe('login');
    expect(sessionStorage.length).toBe(0);
    expect(localStorage.length).toBe(DEVICE_PREFERENCE_KEYS.length + 1);
});

test('purging removes only tab-only leftovers and retired keys from local storage', () => {
    for (const prefix of Object.values(TAB_ONLY_KEY_PREFIXES)) localStorage.setItem(`${prefix}app_travel`, 'old');
    localStorage.setItem('function_counts', '{}');
    localStorage.setItem('recently_viewed_tabs', '[]');
    localStorage.setItem('theme', 'dark');
    sessionStorage.setItem(`${TAB_ONLY_KEY_PREFIXES.searchDraft}app_travel`, 'now');
    purgeRetiredBrowserData();
    expect(Object.keys(localStorage).sort()).toEqual(['recently_viewed_tabs', 'theme']);
    expect(sessionStorage.getItem(`${TAB_ONLY_KEY_PREFIXES.searchDraft}app_travel`)).toBe('now');
});

test('a session counts as ended after a lost sign-in or a guest gap longer than its lifetime', () => {
    const now = 100 * DAY;
    expect(sessionEndedSinceLastVisit({ signedInBefore: true, nextButtonState: 'login', now })).toBe(true);
    expect(sessionEndedSinceLastVisit({ signedInBefore: true, nextButtonState: 'logout', now })).toBe(false);
    // A first visit has no record and nothing to clear.
    expect(sessionEndedSinceLastVisit({ signedInBefore: false, nextButtonState: 'login', now })).toBe(false);
    recordSessionUse(now - SESSION_LIFETIME_MS);
    expect(sessionEndedSinceLastVisit({ signedInBefore: false, nextButtonState: 'login', now })).toBe(false);
    recordSessionUse(now - SESSION_LIFETIME_MS - 1);
    expect(sessionEndedSinceLastVisit({ signedInBefore: false, nextButtonState: 'login', now })).toBe(true);
    // A signed-in session is renewed by every request; only the server's answer ends it.
    expect(sessionEndedSinceLastVisit({ signedInBefore: true, nextButtonState: 'logout', now })).toBe(false);
});

test('a tab remembers its own sign-in; the shared state stands in when it has no record', () => {
    expect(wasSignedInHere()).toBe(false);
    localStorage.setItem('button_state', 'logout');
    expect(wasSignedInHere()).toBe(true);
    localStorage.setItem('button_state', 'login');
    rememberSignInState(true);
    // Another tab marked the shared state signed out; this tab still knows it was signed in.
    expect(wasSignedInHere()).toBe(true);
    rememberSignInState(false);
    expect(wasSignedInHere()).toBe(false);
});

test('a refusing session storage still lets local storage clear and device settings return, then reports it', async () => {
    localStorage.setItem('theme', 'dark');
    localStorage.setItem('recently_viewed_tabs', '["app_travel"]');
    const cleared = vi.fn();
    window.addEventListener(BROWSER_DATA_CLEARED_EVENT, cleared, { once: true });
    const deleted = [];
    vi.stubGlobal('caches', { keys: async () => ['k114-cache'], delete: async name => { deleted.push(name); return true; } });
    const refuse = vi.spyOn(Storage.prototype, 'clear').mockImplementation(function () {
        if (this === sessionStorage) throw new DOMException('refused', 'SecurityError');
        for (const key of Object.keys(this)) this.removeItem(key);
    });
    let outcome;
    try {
        outcome = clearUserBrowserData();
    } finally {
        refuse.mockRestore();
    }
    // Reported only after the Cache Storage is empty, so a fallback cannot outrun it.
    await expect(outcome).rejects.toThrow('refused');
    expect(deleted).toEqual(['k114-cache']);
    expect(localStorage.getItem('recently_viewed_tabs')).toBeNull();
    expect(localStorage.getItem('theme')).toBe('dark');
    expect(localStorage.getItem('button_state')).toBe('login');
    expect(cleared).toHaveBeenCalledOnce();
    vi.unstubAllGlobals();
});
