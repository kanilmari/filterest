// cookie_consent_store.test.js
// Verifies how the visitor's cookie choice is stored, expires and reaches listeners.
// Connects the stored record with the banner and consent-gated content.
// Keeps optional content off for any unknown, outdated or year-old choice.
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';
import {
    acceptAllCookies,
    acceptEssentialCookiesOnly,
    COOKIE_CONSENT_MAX_AGE_MS,
    COOKIE_CONSENT_POLICY_VERSION,
    COOKIE_CONSENT_STORAGE_KEY,
    hasCookieConsent,
    interpretCookieConsentRecord,
    onCookieConsentChange,
    readCookieConsent,
    resetCookieConsentStateForTests,
    saveCookieConsent,
} from './cookie_consent_store.js';

const NOW = Date.UTC(2026, 11, 3, 12);

beforeEach(() => {
    localStorage.clear();
    resetCookieConsentStateForTests();
});
afterEach(() => vi.restoreAllMocks());

describe('cookie consent record', () => {
    test('nothing stored means no choice and optional content off', () => {
        expect(readCookieConsent(NOW)).toEqual({ decided: false, decidedAt: null, categories: { external_content: false } });
        expect(hasCookieConsent('external_content', NOW)).toBe(false);
    });

    test('accept all and essential only store a complete current record', () => {
        acceptAllCookies(NOW);
        expect(JSON.parse(localStorage.getItem(COOKIE_CONSENT_STORAGE_KEY))).toEqual({
            policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: NOW, categories: { external_content: true },
        });
        expect(hasCookieConsent('external_content', NOW)).toBe(true);
        acceptEssentialCookiesOnly(NOW + 1);
        expect(readCookieConsent(NOW + 1)).toEqual({ decided: true, decidedAt: NOW + 1, categories: { external_content: false } });
    });

    test('only known categories are stored, and only an explicit true allows one', () => {
        saveCookieConsent({ external_content: 'yes', analytics: true }, NOW);
        expect(JSON.parse(localStorage.getItem(COOKIE_CONSENT_STORAGE_KEY)).categories).toEqual({ external_content: false });
    });

    test.each([
        ['an older policy', { policy: COOKIE_CONSENT_POLICY_VERSION - 1, decided_at: NOW, categories: { external_content: true } }],
        ['a choice over a year old', { policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: NOW - COOKIE_CONSENT_MAX_AGE_MS - 1, categories: { external_content: true } }],
        ['a choice from the future', { policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: NOW + 3_600_000, categories: { external_content: true } }],
        ['a missing category', { policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: NOW, categories: {} }],
        ['a text category', { policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: NOW, categories: { external_content: 'true' } }],
        ['an array', []],
        ['a number', 1],
    ])('%s counts as not chosen', (_name, record) => {
        expect(interpretCookieConsentRecord(record, NOW).decided).toBe(false);
        expect(interpretCookieConsentRecord(record, NOW).categories.external_content).toBe(false);
    });

    test('a choice exactly a year old still holds', () => {
        const record = { policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: NOW - COOKIE_CONSENT_MAX_AGE_MS, categories: { external_content: true } };
        expect(interpretCookieConsentRecord(record, NOW).decided).toBe(true);
    });

    test('damaged storage counts as not chosen', () => {
        localStorage.setItem(COOKIE_CONSENT_STORAGE_KEY, '{not json');
        expect(readCookieConsent(NOW).decided).toBe(false);
    });

    test('blocked storage keeps the choice for this page', () => {
        vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('blocked'); });
        vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new Error('blocked'); });
        acceptAllCookies(NOW);
        expect(hasCookieConsent('external_content', NOW)).toBe(true);
    });

    test('a withdrawal holds when storage refuses the write, and the old grant is removed', () => {
        acceptAllCookies(NOW);
        const listener = vi.fn();
        onCookieConsentChange(listener);
        vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('full'); });
        acceptEssentialCookiesOnly(NOW + 1);
        expect(hasCookieConsent('external_content', NOW + 1)).toBe(false);
        expect(listener).toHaveBeenLastCalledWith(expect.objectContaining({ categories: { external_content: false } }));
        // A reload cannot bring the earlier grant back.
        expect(localStorage.getItem(COOKIE_CONSENT_STORAGE_KEY)).toBeNull();
    });

    test('after storage works again, another tab\'s withdrawal reaches this page', () => {
        const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('full'); });
        acceptEssentialCookiesOnly(NOW);
        setItem.mockRestore();
        acceptAllCookies(NOW + 1);
        expect(hasCookieConsent('external_content', NOW + 1)).toBe(true);
        // Another tab chooses "Essential only".
        localStorage.setItem(COOKIE_CONSENT_STORAGE_KEY, JSON.stringify({ policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: NOW + 2, categories: { external_content: false } }));
        window.dispatchEvent(new StorageEvent('storage', { key: COOKIE_CONSENT_STORAGE_KEY }));
        expect(hasCookieConsent('external_content', NOW + 2)).toBe(false);
    });

    test.each([
        ['removed', () => localStorage.removeItem(COOKIE_CONSENT_STORAGE_KEY)],
        ['damaged', () => localStorage.setItem(COOKIE_CONSENT_STORAGE_KEY, '{broken')],
        ['cleared', () => localStorage.clear()],
    ])('a record %s elsewhere does not bring back this page\'s earlier grant', (_name, change) => {
        acceptAllCookies(NOW);
        change();
        window.dispatchEvent(new StorageEvent('storage', { key: COOKIE_CONSENT_STORAGE_KEY }));
        expect(readCookieConsent(NOW).decided).toBe(false);
        expect(hasCookieConsent('external_content', NOW)).toBe(false);
    });
});

describe('cookie consent listeners', () => {
    test('a save in this tab and a change in another tab both notify', () => {
        const listener = vi.fn();
        const unsubscribe = onCookieConsentChange(listener);
        acceptAllCookies();
        expect(listener).toHaveBeenLastCalledWith(expect.objectContaining({ decided: true, categories: { external_content: true } }));
        localStorage.setItem(COOKIE_CONSENT_STORAGE_KEY, JSON.stringify({ policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: Date.now(), categories: { external_content: false } }));
        window.dispatchEvent(new StorageEvent('storage', { key: COOKIE_CONSENT_STORAGE_KEY }));
        expect(listener).toHaveBeenLastCalledWith(expect.objectContaining({ categories: { external_content: false } }));
        unsubscribe();
        acceptAllCookies();
        expect(listener).toHaveBeenCalledTimes(2);
    });

    test('a failing listener does not stop the others', () => {
        vi.spyOn(console, 'error').mockImplementation(() => {});
        const second = vi.fn();
        onCookieConsentChange(() => { throw new Error('broken'); });
        onCookieConsentChange(second);
        acceptEssentialCookiesOnly();
        expect(second).toHaveBeenCalledTimes(1);
    });
});
