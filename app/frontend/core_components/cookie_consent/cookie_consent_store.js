// cookie_consent_store.js
// Remembers the visitor's cookie choices in this browser and tells listeners when they change.
// Connects the banner, the settings links and consent-gated content such as embedded maps.
// Keeps optional content off until the visitor allows it, and asks again after a year or a new category.

// The storage key is a device setting that every sign-out and ended session keeps (K114).
import { COOKIE_CONSENT_STORAGE_KEY } from "../state_stores/browser_data_policy.js";
export { COOKIE_CONSENT_STORAGE_KEY };

// Bump when an optional category is added or its meaning changes; every visitor is asked again.
export const COOKIE_CONSENT_POLICY_VERSION = 1;

// A choice is asked again after a year.
export const COOKIE_CONSENT_MAX_AGE_MS = 365 * 24 * 60 * 60 * 1000;

// Optional categories the product can gate. Essential cookies are always on and are not stored.
export const OPTIONAL_COOKIE_CATEGORIES = Object.freeze(["external_content"]);

const listeners = new Set();
// This page's latest decision. It decides alone once the browser has refused to
// read or write the stored record (private window, blocked or full storage).
let memoryRecord = null;
let storageRefusedWrite = false;
let storageListenerBound = false;

function emptyCategories() {
    return Object.fromEntries(OPTIONAL_COOKIE_CATEGORIES.map(category => [category, false]));
}

// Readable storage is the only source, so a record that another tab changed,
// removed or damaged counts as it now is; it never brings back an earlier grant.
function readStoredRecord() {
    if (storageRefusedWrite) return memoryRecord;
    let raw;
    try {
        if (!window.localStorage) return memoryRecord;
        raw = window.localStorage.getItem(COOKIE_CONSENT_STORAGE_KEY);
    } catch {
        return memoryRecord;
    }
    if (!raw) return null;
    try {
        return JSON.parse(raw);
    } catch {
        return null;
    }
}

/**
 * Turns a stored record into the current choice. Anything unknown, from an older
 * policy, or older than a year counts as "not chosen", so the banner asks again
 * and optional content stays off.
 *
 * @param {unknown} record - Parsed storage value
 * @param {number} now - Current time in milliseconds
 * @returns {{decided: boolean, decidedAt: number|null, categories: Record<string, boolean>}}
 */
export function interpretCookieConsentRecord(record, now = Date.now()) {
    const undecided = { decided: false, decidedAt: null, categories: emptyCategories() };
    if (!record || typeof record !== "object" || Array.isArray(record)) return undecided;
    if (record.policy !== COOKIE_CONSENT_POLICY_VERSION) return undecided;
    const decidedAt = record.decided_at;
    if (!Number.isFinite(decidedAt) || decidedAt > now + 60_000 || now - decidedAt > COOKIE_CONSENT_MAX_AGE_MS) {
        return undecided;
    }
    const stored = record.categories;
    if (!stored || typeof stored !== "object") return undecided;
    const categories = emptyCategories();
    for (const category of OPTIONAL_COOKIE_CATEGORIES) {
        if (typeof stored[category] !== "boolean") return undecided;
        categories[category] = stored[category];
    }
    return { decided: true, decidedAt, categories };
}

/** Returns the visitor's current choice in this browser. */
export function readCookieConsent(now = Date.now()) {
    return interpretCookieConsentRecord(readStoredRecord(), now);
}

/** True only when the visitor has allowed this optional category and the choice is current. */
export function hasCookieConsent(category, now = Date.now()) {
    const consent = readCookieConsent(now);
    return consent.decided && consent.categories[category] === true;
}

function notify() {
    const consent = readCookieConsent();
    for (const listener of [...listeners]) {
        try {
            listener(consent);
        } catch (error) {
            console.error("[cookie consent] listener failed", error);
        }
    }
}

/**
 * Saves the visitor's choice for every optional category; a category left out is off.
 *
 * @param {Record<string, boolean>} choices - Category name to allowed
 * @param {number} now - Decision time in milliseconds
 * @returns {{decided: boolean, decidedAt: number|null, categories: Record<string, boolean>}}
 */
export function saveCookieConsent(choices = {}, now = Date.now()) {
    const categories = emptyCategories();
    for (const category of OPTIONAL_COOKIE_CATEGORIES) {
        categories[category] = choices?.[category] === true;
    }
    const record = { policy: COOKIE_CONSENT_POLICY_VERSION, decided_at: now, categories };
    memoryRecord = record;
    try {
        window.localStorage.setItem(COOKIE_CONSENT_STORAGE_KEY, JSON.stringify(record));
        // Storage works again: it is the shared source once more, so another
        // tab's later withdrawal reaches this page.
        storageRefusedWrite = false;
    } catch {
        // The new decision holds for this page. An older stored grant must not
        // return after a reload, so it is removed where the browser allows it.
        storageRefusedWrite = true;
        try {
            window.localStorage?.removeItem(COOKIE_CONSENT_STORAGE_KEY);
        } catch {
            // Nothing stored can be changed; this page keeps the new decision.
        }
    }
    notify();
    return interpretCookieConsentRecord(record, now);
}

/** Allows every optional category. */
export function acceptAllCookies(now = Date.now()) {
    return saveCookieConsent(Object.fromEntries(OPTIONAL_COOKIE_CATEGORIES.map(category => [category, true])), now);
}

/** Keeps only the essential cookies. */
export function acceptEssentialCookiesOnly(now = Date.now()) {
    return saveCookieConsent({}, now);
}

/**
 * Calls the listener whenever the choice changes in this tab or another tab of the same site.
 *
 * @param {(consent: ReturnType<typeof readCookieConsent>) => void} listener
 * @returns {() => void} Unsubscribe
 */
export function onCookieConsentChange(listener) {
    listeners.add(listener);
    if (!storageListenerBound && typeof window !== "undefined") {
        storageListenerBound = true;
        window.addEventListener("storage", event => {
            if (event.key === COOKIE_CONSENT_STORAGE_KEY || event.key === null) notify();
        });
    }
    return () => listeners.delete(listener);
}

/** Test helper: forgets the in-memory record and every listener. */
export function resetCookieConsentStateForTests() {
    memoryRecord = null;
    storageRefusedWrite = false;
    listeners.clear();
}
