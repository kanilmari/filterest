// cookie_consent_site_settings.js
// Holds the site's cookie banner setting as the server sent it (system_config cookie_consent_banner).
// Connects the auth bootstrap and the sign-in page with the banner and the settings links.
// Keeps the banner off whenever the setting is missing, malformed or points somewhere unsafe.

const DISABLED = Object.freeze({ enabled: false, privacyNoticeUrl: "", texts: Object.freeze({}) });
// The same grammar as httpsAddressPattern in cookie_consent_settings.go.
const HTTPS_ADDRESS_PATTERN = /^https:\/\/[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*(:([0-9]{1,5}))?([/?#].*)?$/u;
const listeners = new Set();
let current = DISABLED;

/**
 * Accepts a privacy notice address on the same site ("/system_about/4-...") or an
 * https address. Its server twin is ValidPrivacyNoticeURL in
 * backend/core_components/cookie_consent/cookie_consent_settings.go; both answer
 * testing/shared_contracts/cookie_consent_settings_examples.json.
 *
 * @param {unknown} value
 * @returns {boolean}
 */
export function isSafeCookieNoticeHref(value) {
    if (typeof value !== "string" || value === "" || [...value].length > 500) return false;
    for (const character of value) {
        const code = character.codePointAt(0);
        // Whitespace, backslashes and control characters (C0, DEL and C1).
        if (/\s/u.test(character) || character === "\\" || code <= 0x1f || (code >= 0x7f && code <= 0x9f)) return false;
    }
    if (value.startsWith("/")) return !value.startsWith("//");
    const match = HTTPS_ADDRESS_PATTERN.exec(value);
    if (!match) return false;
    return match[3] === undefined || Number(match[3]) <= 65535;
}

/**
 * Reads the server's canonical setting defensively. The server already refuses
 * invalid values; this only keeps a damaged response from showing a broken banner.
 *
 * @param {unknown} raw - The cookie_consent object from the server
 * @returns {{enabled: boolean, privacyNoticeUrl: string, texts: Record<string, string>}}
 */
export function normalizeCookieConsentSiteSettings(raw) {
    if (!raw || typeof raw !== "object" || raw.enabled !== true) return DISABLED;
    if (!isSafeCookieNoticeHref(raw.privacy_notice_url)) return DISABLED;
    const texts = {};
    if (raw.texts && typeof raw.texts === "object" && !Array.isArray(raw.texts)) {
        for (const [language, text] of Object.entries(raw.texts)) {
            if (typeof text === "string" && text.trim() !== "") texts[language.toLowerCase()] = text;
        }
    }
    return Object.freeze({ enabled: true, privacyNoticeUrl: raw.privacy_notice_url, texts: Object.freeze(texts) });
}

/** Stores a new setting from the server and tells listeners. */
export function setCookieConsentSiteSettings(raw) {
    current = normalizeCookieConsentSiteSettings(raw);
    for (const listener of [...listeners]) {
        try {
            listener(current);
        } catch (error) {
            console.error("[cookie consent] settings listener failed", error);
        }
    }
    return current;
}

/**
 * Reads the sign-in page's copy of the setting from its meta element. The page
 * has no auth bootstrap, so the server writes the same canonical object there.
 *
 * @returns {unknown} The parsed object, or null when the page carries none
 */
export function readCookieConsentSettingsMeta(doc = document) {
    const content = doc.querySelector('meta[name="filterest-cookie-consent"]')?.getAttribute("content");
    if (!content) return null;
    try {
        return JSON.parse(content);
    } catch {
        return null;
    }
}

/** The setting currently in force. */
export function getCookieConsentSiteSettings() {
    return current;
}

/**
 * Picks the site's own banner text for the language, if the site wrote one:
 * the exact tag first ("en-gb"), then its base language ("en").
 *
 * @param {{texts: Record<string, string>}} settings
 * @param {string} language
 * @returns {string} The site's text, or an empty string for the translated default
 */
export function siteCookieBannerText(settings, language) {
    const tag = String(language || "").trim().toLowerCase();
    if (!tag) return "";
    return settings.texts[tag] || settings.texts[tag.split("-")[0]] || "";
}

/**
 * Calls the listener whenever the server sends a new setting.
 * @returns {() => void} Unsubscribe
 */
export function onCookieConsentSiteSettingsChange(listener) {
    listeners.add(listener);
    return () => listeners.delete(listener);
}

/** Test helper: back to the default, with no listeners. */
export function resetCookieConsentSiteSettingsForTests() {
    current = DISABLED;
    listeners.clear();
}
