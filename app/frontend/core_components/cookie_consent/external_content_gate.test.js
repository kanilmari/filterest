// external_content_gate.test.js
// Verifies that an embedded Google map loads only after the visitor allows external content.
// Connects the placeholder's "Show map" button and the banner's choices with the embed.
// Keeps the provider's address out of the page until consent, and removes it when consent is withdrawn.
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

vi.mock('../lang/translation_handler.js', () => ({
    currentChosenLang: 'en',
    getTranslationForKey: (_key, { fallback } = {}) => fallback,
}));

import { COOKIE_CONSENT_TRANSLATION_FALLBACKS as copy } from './cookie_consent_copy.js';
import { acceptAllCookies, acceptEssentialCookiesOnly, readCookieConsent, resetCookieConsentStateForTests } from './cookie_consent_store.js';
import { createConsentGatedMap, renderConsentGate, resetExternalContentGateForTests } from './external_content_gate.js';

const SRC = 'https://maps.google.com/maps?q=Eteläranta%201&z=15&output=embed';

beforeEach(() => {
    localStorage.clear();
    document.body.innerHTML = '';
});
afterEach(() => {
    resetCookieConsentStateForTests();
    resetExternalContentGateForTests();
});

describe('consent-gated map', () => {
    test('shows a placeholder and no Google address before consent', () => {
        const gate = createConsentGatedMap({ src: SRC });
        document.body.append(gate);
        expect(gate.querySelector('iframe')).toBeNull();
        // The address waits in a data attribute; nothing loads or links to it yet.
        expect(document.querySelector('[src], [href]')).toBeNull();
        const placeholder = gate.querySelector('[data-testid="consent-gate-placeholder"]');
        expect(placeholder.getAttribute('role')).toBe('group');
        expect(document.getElementById(placeholder.getAttribute('aria-labelledby')).textContent).toBe(copy.cookie_consent_map_title.en);
        expect(gate.querySelector('[data-testid="consent-gate-show"]').textContent).toBe(copy.cookie_consent_map_show.en);
        expect(gate.querySelector('[data-cookie-settings-open]')).not.toBeNull();
    });

    test('"Show map" remembers consent, loads every map and keeps the visitor in place', () => {
        const first = createConsentGatedMap({ src: SRC, height: 300 });
        const second = createConsentGatedMap({ src: SRC });
        document.body.append(first, second);
        first.querySelector('[data-testid="consent-gate-show"]').click();
        expect(readCookieConsent().categories.external_content).toBe(true);
        const frame = first.querySelector('iframe');
        expect(frame.getAttribute('src')).toBe(SRC);
        expect(frame.getAttribute('height')).toBe('300');
        expect(frame.referrerPolicy).toBe('no-referrer');
        expect(frame.title).toBe(copy.cookie_consent_map_frame_title.en);
        expect(second.querySelector('iframe')).not.toBeNull();
    });

    test('consent from the banner loads the map, and withdrawing it removes the map', () => {
        const gate = createConsentGatedMap({ src: SRC });
        document.body.append(gate);
        acceptAllCookies();
        expect(gate.querySelector('iframe')).not.toBeNull();
        acceptEssentialCookiesOnly();
        expect(gate.querySelector('iframe')).toBeNull();
        expect(gate.querySelector('[data-testid="consent-gate-placeholder"]')).not.toBeNull();
    });

    test('a map built off screen loads only after it is mounted, with consent checked again', () => {
        acceptAllCookies();
        const gate = createConsentGatedMap({ src: SRC });
        // Off screen there is never an iframe: entering the page would start loading it.
        expect(gate.querySelector('iframe')).toBeNull();
        document.body.append(gate);
        renderConsentGate(gate);
        expect(gate.querySelector('iframe')?.getAttribute('src')).toBe(SRC);
    });

    test('consent withdrawn while a card is off screen keeps its map from loading on mount', () => {
        acceptAllCookies();
        const card = document.createElement('div');
        const gate = createConsentGatedMap({ src: SRC });
        card.append(gate);
        acceptEssentialCookiesOnly();
        document.body.append(card);
        renderConsentGate(gate);
        expect(gate.querySelector('iframe')).toBeNull();
    });

    test('a withdrawal from another tab removes the map after a failed and then a working save', () => {
        const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('full'); });
        acceptEssentialCookiesOnly();
        setItem.mockRestore();
        acceptAllCookies();
        const gate = createConsentGatedMap({ src: SRC });
        document.body.append(gate);
        renderConsentGate(gate);
        expect(gate.querySelector('iframe')).not.toBeNull();
        localStorage.setItem('filterest_cookie_consent_v1', JSON.stringify({ policy: 1, decided_at: Date.now(), categories: { external_content: false } }));
        window.dispatchEvent(new StorageEvent('storage', { key: 'filterest_cookie_consent_v1' }));
        expect(gate.querySelector('iframe')).toBeNull();
    });

    test('withdrawal reaches a mounted map that was later taken off the page', () => {
        acceptAllCookies();
        const gate = createConsentGatedMap({ src: SRC });
        document.body.append(gate);
        renderConsentGate(gate);
        gate.remove();
        acceptEssentialCookiesOnly();
        expect(gate.querySelector('iframe')).toBeNull();
        document.body.append(gate);
        expect(gate.querySelector('iframe')).toBeNull();
    });
});
