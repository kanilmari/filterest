// cookie_consent_site_settings.test.js
// Verifies how the browser reads the site's cookie banner setting and its privacy notice address.
// Connects the server's canonical object, the sign-in page meta and the shared address examples.
// Keeps the banner off for any missing, damaged or unsafe setting.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { afterEach, describe, expect, test, vi } from 'vitest';
import {
    getCookieConsentSiteSettings,
    isSafeCookieNoticeHref,
    normalizeCookieConsentSiteSettings,
    onCookieConsentSiteSettingsChange,
    readCookieConsentSettingsMeta,
    resetCookieConsentSiteSettingsForTests,
    setCookieConsentSiteSettings,
    siteCookieBannerText,
} from './cookie_consent_site_settings.js';

const contract = JSON.parse(readFileSync(
    resolve(__dirname, '../../../testing/shared_contracts/cookie_consent_settings_examples.json'), 'utf8'));

afterEach(() => {
    resetCookieConsentSiteSettingsForTests();
    document.head.innerHTML = '';
});

describe('privacy notice address', () => {
    // The server twin answers the same file in cookie_consent_settings_test.go.
    test.each(contract.privacy_notice_url_examples.map(example => [example.url, example.accepted, example.why]))(
        '%j accepted=%s (%s)', (url, accepted) => {
            expect(isSafeCookieNoticeHref(url)).toBe(accepted);
        });

    test('the length limit counts characters', () => {
        expect(isSafeCookieNoticeHref('/' + 'a'.repeat(499))).toBe(true);
        expect(isSafeCookieNoticeHref('/' + 'a'.repeat(500))).toBe(false);
    });
});

describe('site setting', () => {
    test('only an enabled setting with a safe address turns the banner on', () => {
        expect(normalizeCookieConsentSiteSettings({ enabled: true, privacy_notice_url: '/p', texts: { FI: 'Oma', en: ' ', de: 1 } }))
            .toEqual({ enabled: true, privacyNoticeUrl: '/p', texts: { fi: 'Oma' } });
        for (const raw of [undefined, null, 'on', [], { enabled: 'true', privacy_notice_url: '/p' },
            { enabled: true }, { enabled: true, privacy_notice_url: 'javascript:x' }, { enabled: false, privacy_notice_url: '/p' }]) {
            expect(normalizeCookieConsentSiteSettings(raw).enabled).toBe(false);
        }
    });

    test('a new setting reaches listeners', () => {
        const listener = vi.fn();
        onCookieConsentSiteSettingsChange(listener);
        setCookieConsentSiteSettings({ enabled: true, privacy_notice_url: '/p' });
        expect(listener).toHaveBeenCalledWith(expect.objectContaining({ enabled: true }));
        expect(getCookieConsentSiteSettings().privacyNoticeUrl).toBe('/p');
        setCookieConsentSiteSettings(undefined);
        expect(getCookieConsentSiteSettings().enabled).toBe(false);
    });

    test('the sign-in page meta is read as the server wrote it', () => {
        document.head.innerHTML = '<meta name="filterest-cookie-consent" content="{&quot;enabled&quot;:true,&quot;privacy_notice_url&quot;:&quot;/p&quot;}">';
        expect(readCookieConsentSettingsMeta()).toEqual({ enabled: true, privacy_notice_url: '/p' });
        document.head.innerHTML = '<meta name="filterest-cookie-consent" content="{broken">';
        expect(readCookieConsentSettingsMeta()).toBeNull();
        document.head.innerHTML = '';
        expect(readCookieConsentSettingsMeta()).toBeNull();
    });

    test('the site text follows the exact language, then its base language', () => {
        const settings = normalizeCookieConsentSiteSettings({ enabled: true, privacy_notice_url: '/p', texts: { fi: 'Suomi', 'en-gb': 'British' } });
        expect(siteCookieBannerText(settings, 'fi')).toBe('Suomi');
        expect(siteCookieBannerText(settings, 'FI-fi')).toBe('Suomi');
        expect(siteCookieBannerText(settings, 'en-GB')).toBe('British');
        expect(siteCookieBannerText(settings, 'en')).toBe('');
        expect(siteCookieBannerText(settings, '')).toBe('');
    });
});
