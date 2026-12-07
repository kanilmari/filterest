// cookie_consent_banner.js
// Shows the cookie banner and its per-category choices, and opens them again from "Cookie settings".
// Connects the site's banner setting and the visitor's stored choice with the page.
// Keeps the page usable underneath: no overlay, no scroll lock, and the content stays in the document.

import { cookieConsentFallbackCopy } from "./cookie_consent_copy.js";
import {
    acceptAllCookies,
    acceptEssentialCookiesOnly,
    onCookieConsentChange,
    OPTIONAL_COOKIE_CATEGORIES,
    readCookieConsent,
    saveCookieConsent,
} from "./cookie_consent_store.js";
import {
    getCookieConsentSiteSettings,
    onCookieConsentSiteSettingsChange,
    setCookieConsentSiteSettings,
    siteCookieBannerText,
} from "./cookie_consent_site_settings.js";
import { currentChosenLang, getTranslationForKey } from "../lang/translation_handler.js";
import { getLanguageWithBrowserFallback } from "../state_stores/lang_preference_reader.js";

const BANNER_ID = "cookie-consent-banner";
const STATUS_ID = "cookie-consent-status";
const SETTINGS_SLOT_SELECTOR = "[data-cookie-settings-slot]";
const SETTINGS_OPEN_SELECTOR = "[data-cookie-settings-open]";

// Owner decision EV7 (3 December 2026): essential cookies and one optional category.
const CATEGORY_COPY = Object.freeze({
    external_content: {
        name: "cookie_consent_category_external",
        description: "cookie_consent_category_external_description",
    },
});

/** @type {null | {root: HTMLElement, manual: boolean, opener: Element|null, previousFocus: Element|null, languageObserver: MutationObserver|null}} */
let banner = null;
let started = false;

function pageLanguage() {
    return currentChosenLang || getLanguageWithBrowserFallback();
}

// The site's reviewed copy wins; the bundled copy is complete, so a key the site
// lacks is not reported as missing and starts no translation request.
function copyFor(langKey) {
    return getTranslationForKey(langKey, { countUsage: false, fallback: cookieConsentFallbackCopy(langKey, pageLanguage()) });
}

function translatable(tagName, langKey, attributes = {}) {
    const element = document.createElement(tagName);
    element.dataset.langKey = langKey;
    element.textContent = copyFor(langKey);
    for (const [name, value] of Object.entries(attributes)) element.setAttribute(name, value);
    return element;
}

// The choices view repeats some controls; its copies get their own test ids.
function button(langKey, action, className, view = "notice") {
    const element = translatable("button", langKey, { type: "button", class: className });
    element.dataset.cookieConsentAction = action;
    element.dataset.testid = `cookie-consent-${view === "choices" ? "choices-" : ""}${action.replaceAll("_", "-")}`;
    return element;
}

function privacyLink(settings, view = "notice") {
    // Settings opened on a site whose banner is off may have no notice address.
    if (!settings.privacyNoticeUrl) return null;
    const link = translatable("a", "cookie_consent_privacy_link", { class: "cookie-consent__privacy-link" });
    link.href = settings.privacyNoticeUrl;
    link.dataset.testid = view === "choices" ? "cookie-consent-choices-privacy-link" : "cookie-consent-privacy-link";
    return link;
}

/**
 * Writes the banner text: the site's own text for the page language when it has
 * one, otherwise the translated default, which the page translator keeps current.
 */
function renderBodyText(body) {
    const siteText = siteCookieBannerText(getCookieConsentSiteSettings(), pageLanguage());
    if (siteText) {
        delete body.dataset.langKey;
        body.textContent = siteText;
        return;
    }
    if (body.dataset.langKey !== "cookie_consent_body") body.dataset.langKey = "cookie_consent_body";
    body.textContent = copyFor("cookie_consent_body");
}

function categoryRow(id, nameKey, descriptionKey, { checked, locked }) {
    const row = document.createElement("li");
    row.className = "cookie-consent__category";
    const text = document.createElement("div");
    text.className = "cookie-consent__category-text";
    const label = translatable("label", nameKey, { for: id, class: "cookie-consent__category-name" });
    const description = translatable("p", descriptionKey, { id: `${id}-description`, class: "cookie-consent__category-description" });
    text.append(label, description);

    const control = document.createElement("div");
    control.className = "cookie-consent__switch";
    // The real checkbox lies invisibly over the drawn track, so clicks, keys and
    // screen readers reach a native control while the track shows its state.
    const holder = document.createElement("span");
    holder.className = "cookie-consent__switch-control";
    const input = document.createElement("input");
    input.type = "checkbox";
    input.id = id;
    input.setAttribute("role", "switch");
    input.checked = checked;
    input.className = "cookie-consent__switch-input";
    const track = document.createElement("span");
    track.className = "cookie-consent__switch-track";
    track.setAttribute("aria-hidden", "true");
    holder.append(input, track);
    const describedBy = [`${id}-description`];
    if (locked) {
        input.disabled = true;
        const alwaysOn = translatable("span", "cookie_consent_always_on", { id: `${id}-always-on`, class: "cookie-consent__always-on" });
        describedBy.push(alwaysOn.id);
        control.append(holder, alwaysOn);
    } else {
        control.append(holder);
    }
    input.setAttribute("aria-describedby", describedBy.join(" "));
    row.append(text, control);
    return row;
}

function buildBanner(settings) {
    const root = document.createElement("section");
    root.id = BANNER_ID;
    root.className = "cookie-consent";
    root.setAttribute("aria-labelledby", "cookie-consent-title");
    root.dataset.testid = "cookie-consent-banner";

    // Notice: the first thing a visitor sees.
    const notice = document.createElement("div");
    notice.className = "cookie-consent__notice";
    notice.dataset.cookieConsentView = "notice";
    const title = translatable("h2", "cookie_consent_title", { id: "cookie-consent-title", class: "cookie-consent__title" });
    const text = document.createElement("p");
    text.className = "cookie-consent__text";
    const body = document.createElement("span");
    body.className = "cookie-consent__body";
    body.dataset.testid = "cookie-consent-body";
    renderBodyText(body);
    const noticeLink = privacyLink(settings);
    text.append(body);
    if (noticeLink) text.append(" ", noticeLink);
    const actions = document.createElement("div");
    actions.className = "cookie-consent__actions";
    const choose = button("cookie_consent_choose", "choose", "cookie-consent__choose");
    choose.setAttribute("aria-controls", "cookie-consent-choices");
    choose.setAttribute("aria-expanded", "false");
    // EV2: both decisions look the same, so refusing is as easy as accepting.
    actions.append(
        button("cookie_consent_accept_all", "accept_all", "fw-btn cookie-consent__button cookie-consent__button--primary"),
        button("cookie_consent_essential_only", "essential_only", "fw-btn cookie-consent__button cookie-consent__button--primary"),
        choose,
    );
    notice.append(title, text, actions);

    // Choices: every category, essential ones locked on.
    const choices = document.createElement("div");
    choices.id = "cookie-consent-choices";
    choices.className = "cookie-consent__choices";
    choices.dataset.cookieConsentView = "choices";
    choices.hidden = true;
    const choicesTitle = translatable("h2", "cookie_consent_settings_title", {
        id: "cookie-consent-choices-title",
        class: "cookie-consent__title",
        tabindex: "-1",
    });
    const list = document.createElement("ul");
    list.className = "cookie-consent__categories";
    list.append(categoryRow("cookie-consent-category-essential", "cookie_consent_category_essential",
        "cookie_consent_category_essential_description", { checked: true, locked: true }));
    const consent = readCookieConsent();
    for (const category of OPTIONAL_COOKIE_CATEGORIES) {
        const copy = CATEGORY_COPY[category];
        list.append(categoryRow(`cookie-consent-category-${category}`, copy.name, copy.description,
            { checked: consent.categories[category] === true, locked: false }));
    }
    const choicesLinkElement = privacyLink(settings, "choices");
    const choiceActions = document.createElement("div");
    choiceActions.className = "cookie-consent__actions";
    choiceActions.append(
        button("cookie_consent_save", "save", "fw-btn cookie-consent__button cookie-consent__button--primary", "choices"),
        button("cookie_consent_accept_all", "accept_all", "fw-btn cookie-consent__button", "choices"),
    );
    choices.append(choicesTitle, list);
    if (choicesLinkElement) {
        const choicesLink = document.createElement("p");
        choicesLink.className = "cookie-consent__text";
        choicesLink.append(choicesLinkElement);
        choices.append(choicesLink);
    }
    choices.append(choiceActions);

    root.append(notice, choices);
    root.addEventListener("click", onBannerClick);
    root.addEventListener("keydown", onBannerKeydown);
    return { root, title, body };
}

function ensureStatusRegion() {
    let status = document.getElementById(STATUS_ID);
    if (!status) {
        status = document.createElement("div");
        status.id = STATUS_ID;
        status.className = "cookie-consent__status";
        status.setAttribute("role", "status");
        status.setAttribute("aria-live", "polite");
        document.body.append(status);
    }
    return status;
}

function announceSaved() {
    const status = ensureStatusRegion();
    status.textContent = "";
    // A fresh text node after a tick makes screen readers announce repeated saves too.
    window.setTimeout(() => {
        status.textContent = copyFor("cookie_consent_saved");
    }, 50);
}

function showView(view) {
    if (!banner) return;
    const { root } = banner;
    root.dataset.view = view;
    for (const section of root.querySelectorAll("[data-cookie-consent-view]")) {
        section.hidden = section.dataset.cookieConsentView !== view;
    }
    root.setAttribute("aria-labelledby", view === "choices" ? "cookie-consent-choices-title" : "cookie-consent-title");
    root.querySelector('[data-cookie-consent-action="choose"]')?.setAttribute("aria-expanded", String(view === "choices"));
    if (view === "choices") {
        const consent = readCookieConsent();
        for (const category of OPTIONAL_COOKIE_CATEGORIES) {
            const input = root.querySelector(`#cookie-consent-category-${category}`);
            if (input) input.checked = consent.categories[category] === true;
        }
    }
}

function mountBanner({ view, manual, opener }) {
    const settings = getCookieConsentSiteSettings();
    if (!banner) {
        const previousFocus = document.activeElement;
        const { root, title, body } = buildBanner(settings);
        // First in the document, so keyboard and screen-reader users reach it first;
        // it is drawn in the corner and leaves the page underneath usable.
        document.body.prepend(root);
        // The translator rewrites the title when the language changes; the site's own
        // text has no language key, so it follows that change from here.
        const languageObserver = new MutationObserver(() => renderBodyText(body));
        languageObserver.observe(title, { childList: true, characterData: true, subtree: true });
        banner = { root, manual: false, opener: null, previousFocus, languageObserver };
    }
    banner.manual = banner.manual || manual;
    if (opener) banner.opener = opener;
    showView(view);
}

function unmountBanner() {
    if (!banner) return;
    const { root, opener, previousFocus, languageObserver } = banner;
    const focusWasInside = root.contains(document.activeElement);
    languageObserver?.disconnect();
    root.remove();
    banner = null;
    if (!focusWasInside) return;
    const target = [opener, previousFocus].find(element =>
        element instanceof HTMLElement && element.isConnected && element !== document.body);
    if (target) target.focus();
    else document.activeElement?.blur?.();
}

function decide(action) {
    if (action === "accept_all") acceptAllCookies();
    else if (action === "essential_only") acceptEssentialCookiesOnly();
    else if (action === "save") {
        const choices = {};
        for (const category of OPTIONAL_COOKIE_CATEGORIES) {
            choices[category] = banner?.root.querySelector(`#cookie-consent-category-${category}`)?.checked === true;
        }
        saveCookieConsent(choices);
    }
    unmountBanner();
    announceSaved();
}

function onBannerClick(event) {
    const target = event.target instanceof Element ? event.target.closest("[data-cookie-consent-action]") : null;
    if (!target) return;
    const action = target.dataset.cookieConsentAction;
    if (action === "choose") {
        showView("choices");
        banner?.root.querySelector("#cookie-consent-choices-title")?.focus();
        return;
    }
    decide(action);
}

function onBannerKeydown(event) {
    if (event.key !== "Escape" || !banner || banner.root.dataset.view !== "choices") return;
    event.preventDefault();
    // Settings opened later close without changes; the first visit returns to the notice,
    // because the banner stays until the visitor has chosen.
    if (banner.manual && readCookieConsent().decided) {
        unmountBanner();
        return;
    }
    showView("notice");
    banner.root.querySelector('[data-cookie-consent-action="choose"]')?.focus();
}

/** Shows the banner when the site has it on and this browser has no current choice. */
export function syncCookieConsentBanner() {
    if (banner?.manual) return;
    const settings = getCookieConsentSiteSettings();
    if (settings.enabled && !readCookieConsent().decided) mountBanner({ view: "notice", manual: false });
    else unmountBanner();
}

/**
 * Opens the per-category choices from a "Cookie settings" link. It works even
 * when the site's banner is off, so a choice made at a map can still be withdrawn.
 *
 * @param {{opener?: Element|null}} options - The link that opened it, for returning focus
 */
export function openCookieConsentSettings({ opener = null } = {}) {
    mountBanner({ view: "choices", manual: true, opener });
    banner?.root.querySelector("#cookie-consent-choices-title")?.focus();
}

/** Shows the "Cookie settings" links where the banner is on or the visitor has chosen something. */
export function syncCookieSettingsLinks() {
    const visible = getCookieConsentSiteSettings().enabled || readCookieConsent().decided;
    for (const slot of document.querySelectorAll(SETTINGS_SLOT_SELECTOR)) slot.hidden = !visible;
}

function onDocumentClick(event) {
    const opener = event.target instanceof Element ? event.target.closest(SETTINGS_OPEN_SELECTOR) : null;
    if (!opener) return;
    event.preventDefault();
    openCookieConsentSettings({ opener });
}

/**
 * Starts the banner once per page. The SPA passes nothing (its auth bootstrap
 * delivers the setting); the sign-in page passes the setting from its meta element.
 *
 * @param {{settings?: unknown}} options
 */
export function startCookieConsent({ settings } = {}) {
    if (settings !== undefined) setCookieConsentSiteSettings(settings);
    if (!started) {
        started = true;
        onCookieConsentSiteSettingsChange(() => {
            syncCookieConsentBanner();
            syncCookieSettingsLinks();
        });
        onCookieConsentChange(() => {
            syncCookieSettingsLinks();
            syncCookieConsentBanner();
        });
        document.addEventListener("click", onDocumentClick);
    }
    syncCookieConsentBanner();
    syncCookieSettingsLinks();
}

/** Test helper: removes the banner and forgets the started state. */
export function resetCookieConsentBannerForTests() {
    banner?.languageObserver?.disconnect();
    banner?.root.remove();
    banner = null;
    started = false;
    document.removeEventListener("click", onDocumentClick);
    document.getElementById(STATUS_ID)?.remove();
}
