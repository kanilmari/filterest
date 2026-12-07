// external_content_gate.js
// Holds back embedded third-party content, such as a Google map, until the visitor allows it.
// Connects embeds with the stored cookie choice; a "Show map" button gives and remembers consent.
// Keeps the provider from receiving the visitor's address or setting cookies before permission.

import { cookieConsentFallbackCopy } from "./cookie_consent_copy.js";
import { hasCookieConsent, onCookieConsentChange, readCookieConsent, saveCookieConsent } from "./cookie_consent_store.js";
import { currentChosenLang, getTranslationForKey } from "../lang/translation_handler.js";
import { getLanguageWithBrowserFallback } from "../state_stores/lang_preference_reader.js";

const GATE_SELECTOR = "[data-consent-gate]";
const MAP_COPY = Object.freeze({
    title: "cookie_consent_map_title",
    body: "cookie_consent_map_body",
    show: "cookie_consent_map_show",
    frameTitle: "cookie_consent_map_frame_title",
});

let listening = false;
let gateCount = 0;
// Every gate, mounted or still being built off screen. Weak references let
// discarded cards go; withdrawal reaches detached gates through this list.
const gates = new Set();

// The site's reviewed copy wins; the bundled copy is complete, so a key the site
// lacks is not reported as missing and starts no translation request.
function copyFor(langKey) {
    const language = currentChosenLang || getLanguageWithBrowserFallback();
    return getTranslationForKey(langKey, { countUsage: false, fallback: cookieConsentFallbackCopy(langKey, language) });
}

function translatable(tagName, langKey, className) {
    const element = document.createElement(tagName);
    element.dataset.langKey = langKey;
    element.textContent = copyFor(langKey);
    if (className) element.className = className;
    return element;
}

function buildFrame(gate) {
    const frame = document.createElement("iframe");
    frame.src = gate.dataset.consentSrc;
    frame.width = "100%";
    frame.height = gate.dataset.consentHeight || "400";
    frame.style.border = "0";
    frame.loading = "lazy";
    frame.referrerPolicy = "no-referrer";
    frame.dataset.titleLangKey = gate.dataset.consentFrameTitle;
    frame.title = copyFor(gate.dataset.consentFrameTitle);
    return frame;
}

function buildPlaceholder(gate) {
    const placeholder = document.createElement("div");
    placeholder.className = "consent-gate__placeholder";
    placeholder.setAttribute("role", "group");
    placeholder.dataset.testid = "consent-gate-placeholder";
    const titleId = `${gate.id}-title`;
    placeholder.setAttribute("aria-labelledby", titleId);
    const title = translatable("p", gate.dataset.consentTitle, "consent-gate__title");
    title.id = titleId;
    const body = translatable("p", gate.dataset.consentBody, "consent-gate__body");
    const actions = document.createElement("div");
    actions.className = "consent-gate__actions";
    const show = translatable("button", gate.dataset.consentShow, "fw-btn cookie-consent__button cookie-consent__button--primary consent-gate__show");
    show.type = "button";
    show.dataset.testid = "consent-gate-show";
    show.addEventListener("click", () => {
        const categories = { ...readCookieConsent().categories, [gate.dataset.consentGate]: true };
        saveCookieConsent(categories);
        // The consent listener has swapped in the embed; keep the visitor's place.
        gate.querySelector("iframe")?.focus();
    });
    const settings = translatable("button", "cookie_consent_settings_title", "consent-gate__settings");
    settings.type = "button";
    settings.dataset.cookieSettingsOpen = "";
    actions.append(show, settings);
    placeholder.append(title, body, actions);
    return placeholder;
}

/**
 * Shows the embed only in a gate that is on the page and allowed; everywhere else
 * the placeholder. A gate built off screen therefore holds no iframe: an iframe
 * starts loading as soon as it enters the page, so the check repeats on mounting.
 */
export function renderConsentGate(gate) {
    const show = gate.isConnected && hasCookieConsent(gate.dataset.consentGate);
    if (show && !gate.querySelector("iframe")) gate.replaceChildren(buildFrame(gate));
    else if (!show && !gate.querySelector(".consent-gate__placeholder")) gate.replaceChildren(buildPlaceholder(gate));
}

function renderEveryGate() {
    for (const reference of gates) {
        const gate = reference.deref();
        if (gate) renderConsentGate(gate);
        else gates.delete(reference);
    }
    // Gates restored from elsewhere (for example a cached page) are found on the page too.
    for (const gate of document.querySelectorAll(GATE_SELECTOR)) renderConsentGate(gate);
}

function listen() {
    if (listening) return;
    listening = true;
    onCookieConsentChange(renderEveryGate);
}

/**
 * Creates a Google map embed that loads only after the visitor allows external content.
 * Call renderConsentGate(gate) once the gate is on the page (result cards do it on
 * their mount event); until then, or without that call, it shows the placeholder.
 *
 * @param {{src: string, height?: string|number}} options - The embed address and its height in pixels
 * @returns {HTMLDivElement} The element to place where the embed belongs
 */
export function createConsentGatedMap({ src, height = 400 }) {
    const gate = document.createElement("div");
    gateCount += 1;
    gate.id = `consent-gate-${gateCount}`;
    gate.className = "consent-gate";
    gate.dataset.consentGate = "external_content";
    gate.dataset.consentSrc = src;
    gate.dataset.consentHeight = String(height);
    gate.dataset.consentTitle = MAP_COPY.title;
    gate.dataset.consentBody = MAP_COPY.body;
    gate.dataset.consentShow = MAP_COPY.show;
    gate.dataset.consentFrameTitle = MAP_COPY.frameTitle;
    gate.dataset.testid = "consent-gate";
    gates.add(new WeakRef(gate));
    listen();
    renderConsentGate(gate);
    return gate;
}

/** Test helper: lets the next gate register its listener again. */
export function resetExternalContentGateForTests() {
    listening = false;
    gateCount = 0;
    gates.clear();
}
