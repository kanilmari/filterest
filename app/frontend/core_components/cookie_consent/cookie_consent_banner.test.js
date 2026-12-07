// cookie_consent_banner.test.js
// Verifies the cookie banner's views, decisions, keyboard behaviour and "Cookie settings" links.
// Connects the site setting and the stored choice with what the visitor sees and can reach.
// Keeps refusing as easy as accepting, and the page underneath free of overlays.
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

vi.mock('../lang/translation_handler.js', () => ({
    currentChosenLang: 'fi',
    getTranslationForKey: (_key, { fallback } = {}) => fallback,
}));

import { COOKIE_CONSENT_TRANSLATION_FALLBACKS as copy } from './cookie_consent_copy.js';
import { readCookieConsent, resetCookieConsentStateForTests, acceptEssentialCookiesOnly } from './cookie_consent_store.js';
import { resetCookieConsentSiteSettingsForTests, setCookieConsentSiteSettings } from './cookie_consent_site_settings.js';
import { openCookieConsentSettings, resetCookieConsentBannerForTests, startCookieConsent } from './cookie_consent_banner.js';

const ON = { enabled: true, privacy_notice_url: '/system_about/4-tietosuojaseloste' };
const banner = () => document.getElementById('cookie-consent-banner');
const action = name => banner()?.querySelector(`[data-cookie-consent-action="${name}"]:not([hidden] *)`);

beforeEach(() => {
    vi.useFakeTimers();
    localStorage.clear();
    document.body.innerHTML = `
        <a id="before" href="#x">before</a>
        <div class="navbar-cookie-settings" data-cookie-settings-slot hidden>
            <button type="button" id="menu-link" data-cookie-settings-open>Evästeasetukset</button>
        </div>`;
});
afterEach(() => {
    resetCookieConsentBannerForTests();
    resetCookieConsentStateForTests();
    resetCookieConsentSiteSettingsForTests();
    vi.useRealTimers();
});

describe('cookie banner', () => {
    test('stays away while the site has it off, and the settings link stays hidden', () => {
        startCookieConsent({ settings: { enabled: false } });
        expect(banner()).toBeNull();
        expect(document.querySelector('[data-cookie-settings-slot]').hidden).toBe(true);
    });

    test('appears first in the document as a labelled region, without covering the page', () => {
        startCookieConsent({ settings: ON });
        const root = banner();
        expect(document.body.firstElementChild).toBe(root);
        expect(root.tagName).toBe('SECTION');
        expect(root.getAttribute('aria-labelledby')).toBe('cookie-consent-title');
        expect(root.querySelector('#cookie-consent-title').textContent).toBe(copy.cookie_consent_title.fi);
        expect(root.querySelector('[data-testid="cookie-consent-body"]').textContent).toBe(copy.cookie_consent_body.fi);
        expect(root.querySelector('.cookie-consent__privacy-link').getAttribute('href')).toBe(ON.privacy_notice_url);
        expect(root.getAttribute('aria-modal')).toBeNull();
        expect(root.getAttribute('role')).toBeNull();
        expect(document.activeElement).not.toBe(root);
        expect(document.querySelector('[data-cookie-settings-slot]').hidden).toBe(false);
        // EV2: both decisions are equal primary buttons; "Choose" opens the categories.
        expect(action('accept_all').className).toBe(action('essential_only').className);
        expect(action('choose').getAttribute('aria-expanded')).toBe('false');
        for (const button of root.querySelectorAll('button')) expect(button.type).toBe('button');
    });

    test('accept all stores the choice, removes the banner and announces it', () => {
        // Focus returns to where the visitor was when the banner appeared.
        document.getElementById('before').focus();
        startCookieConsent({ settings: ON });
        action('accept_all').focus();
        action('accept_all').click();
        expect(banner()).toBeNull();
        expect(readCookieConsent().categories.external_content).toBe(true);
        expect(document.activeElement).toBe(document.getElementById('before'));
        vi.runAllTimers();
        expect(document.getElementById('cookie-consent-status').textContent).toBe(copy.cookie_consent_saved.fi);
        expect(document.getElementById('cookie-consent-status').getAttribute('role')).toBe('status');
    });

    test('essential only keeps optional content off and does not come back', () => {
        startCookieConsent({ settings: ON });
        action('essential_only').focus();
        action('essential_only').click();
        // Nothing was focused when the banner appeared, so focus leaves the removed banner.
        expect(document.activeElement).toBe(document.body);
        expect(readCookieConsent()).toEqual(expect.objectContaining({ decided: true, categories: { external_content: false } }));
        setCookieConsentSiteSettings(ON);
        expect(banner()).toBeNull();
    });

    test('choose shows every category with essential locked on, and saves the switches', () => {
        startCookieConsent({ settings: ON });
        action('choose').click();
        const root = banner();
        expect(root.dataset.view).toBe('choices');
        expect(root.getAttribute('aria-labelledby')).toBe('cookie-consent-choices-title');
        expect(document.activeElement).toBe(root.querySelector('#cookie-consent-choices-title'));
        const essential = root.querySelector('#cookie-consent-category-essential');
        const external = root.querySelector('#cookie-consent-category-external_content');
        expect(essential.checked && essential.disabled).toBe(true);
        expect(essential.getAttribute('role')).toBe('switch');
        expect(essential.getAttribute('aria-describedby')).toContain('cookie-consent-category-essential-always-on');
        expect(root.querySelector('label[for="cookie-consent-category-external_content"]').textContent).toBe(copy.cookie_consent_category_external.fi);
        expect(external.checked).toBe(false);
        external.click();
        action('save').click();
        expect(readCookieConsent().categories.external_content).toBe(true);
        expect(banner()).toBeNull();
    });

    test('Escape in the first choices view returns to the notice; the banner stays until a choice', () => {
        startCookieConsent({ settings: ON });
        action('choose').click();
        banner().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
        expect(banner().dataset.view).toBe('notice');
        expect(document.activeElement).toBe(action('choose'));
        expect(readCookieConsent().decided).toBe(false);
    });

    test('"Cookie settings" reopens the choices with the stored state; Escape closes and returns focus', () => {
        startCookieConsent({ settings: ON });
        action('accept_all').click();
        const link = document.getElementById('menu-link');
        link.focus();
        link.click();
        expect(banner().dataset.view).toBe('choices');
        expect(banner().querySelector('#cookie-consent-category-external_content').checked).toBe(true);
        banner().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
        expect(banner()).toBeNull();
        expect(document.activeElement).toBe(link);
        expect(readCookieConsent().categories.external_content).toBe(true);
    });

    test('withdrawing consent from the settings returns focus to the link', () => {
        startCookieConsent({ settings: ON });
        action('accept_all').click();
        const link = document.getElementById('menu-link');
        link.click();
        banner().querySelector('#cookie-consent-category-external_content').click();
        action('save').click();
        expect(readCookieConsent().categories.external_content).toBe(false);
        expect(document.activeElement).toBe(link);
    });

    test('settings open even when the site banner is off, without a broken notice link', () => {
        startCookieConsent({ settings: { enabled: false } });
        openCookieConsentSettings();
        expect(banner().dataset.view).toBe('choices');
        expect(banner().querySelector('.cookie-consent__privacy-link')).toBeNull();
    });

    test('a site text replaces the default text in its language only', () => {
        startCookieConsent({ settings: { ...ON, texts: { fi: 'Sivuston oma teksti.', en: 'Own text.' } } });
        const body = banner().querySelector('[data-testid="cookie-consent-body"]');
        expect(body.textContent).toBe('Sivuston oma teksti.');
        expect(body.dataset.langKey).toBeUndefined();
    });

    test('a choice made in another tab removes the banner here', () => {
        startCookieConsent({ settings: ON });
        expect(banner()).not.toBeNull();
        acceptEssentialCookiesOnly();
        expect(banner()).toBeNull();
    });

    test('every banner word has a translation in each bootstrap language', () => {
        for (const [key, texts] of Object.entries(copy)) {
            for (const language of ['fi', 'en', 'ch', 'yue']) {
                expect(texts[language], `${key}.${language}`).toBeTruthy();
            }
        }
    });
});
