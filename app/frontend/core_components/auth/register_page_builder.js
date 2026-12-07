// register_page_builder.js
// Builds registration factor-field behavior and standalone-page translation.
// Bridges server-rendered factor choices with direct and SPA-mounted registration forms.
// Exists so every registration entry path applies the same explicit sign-in verification rules.

import { mountPinSetup } from "./second_step_view.js";
import { translatePage } from "../lang/translation_handler.js";
import { getPreferredAvailableLanguage } from "../state_stores/lang_preference_reader.js";
import { getUiLanguageOptions, loadPublicUiLanguageCatalog } from "../lang/ui_language_catalog.js";

// The languages registration has always been translated into. A language the site
// publishes in its selector, for example Japanese, is added once the catalogue loads.
const REGISTRATION_LANGUAGES = Object.freeze(["en", "fi", "ch", "yue"]);

async function readRegistrationLanguages() {
    await loadPublicUiLanguageCatalog();
    const published = getUiLanguageOptions("auth").map((language) => language.value);
    return [...REGISTRATION_LANGUAGES, ...published.filter((code) => !REGISTRATION_LANGUAGES.includes(code))];
}

if (document.documentElement.dataset.shellBootProbe === '--filterest-auth-css-applied') {
    window.__filterestShellBoot?.evaluated();
}

const initializedRegistrationForms = new WeakSet();

function updateRegistrationVerificationFields(form) {
    const selectedMethod = form.querySelector('input[name="verification_method"]:checked')?.value || "";
    form.querySelectorAll("[data-register-verification-fields]").forEach((container) => {
        const active = container.dataset.registerVerificationFields === selectedMethod;
        container.hidden = !active;
        container.toggleAttribute("inert", !active);
        container.querySelectorAll("input, button").forEach((input) => {
            if (input instanceof HTMLInputElement) input.required = active;
            input.disabled = !active;
        });
    });
}

// initializeRegistrationVerificationFields makes factor inputs follow the explicit radio selection.
// It bridges one server-rendered registration form with its browser-side required/disabled state.
// It is idempotent so standalone and SPA mounting paths can safely call the same initializer.
export function initializeRegistrationVerificationFields(root = document) {
    const form = root instanceof HTMLFormElement && root.matches('[data-testid="register-form"]')
        ? root
        : root.querySelector?.('[data-testid="register-form"]');
    if (!(form instanceof HTMLFormElement)) return null;

    if (!initializedRegistrationForms.has(form)) {
        form.querySelectorAll('[data-pin-setup]').forEach(fields => mountPinSetup(fields));
        form.querySelectorAll('input[name="verification_method"]').forEach((radio) => {
            radio.addEventListener("change", () => updateRegistrationVerificationFields(form));
        });
        initializedRegistrationForms.add(form);
    }
    updateRegistrationVerificationFields(form);
    return form;
}

const standaloneForm = initializeRegistrationVerificationFields(document);
if (standaloneForm) {
    void readRegistrationLanguages()
        .then((languages) => translatePage(getPreferredAvailableLanguage(languages)))
        .then(() => {
            if (document.documentElement.dataset.shellBootProbe === "--filterest-auth-css-applied") {
                window.__filterestShellBoot?.ready();
            }
        });
}


// Standalone auth recovery uses the same dev-only transport as main.js.
if (document.documentElement.dataset.shellBootProbe === '--filterest-auth-css-applied'
    && document.querySelector('meta[name="app-env"]')?.content === 'dev') {
    import("../error_and_status_handling/dev_error_forwarder_to_backend.js");
}
