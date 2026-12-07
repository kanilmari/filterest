// Provides value builders, localized errors, and navigation guards for the login workflow.
// Bridges pre-auth form state, redirect inputs, and browser location metadata.
// Keeps authentication decisions and pre-auth copy independently testable.
// Exists so login routing and safety rules have one deterministic source.
import { getInterfaceCopyLanguage } from '../state_stores/interface_copy_language.js';

// Japanese copy for the login errors below, whose other copy is Finnish for every
// language. Only a Japanese reader gets it; nothing else changes (#185).
const JAPANESE_LOGIN_ERRORS = Object.freeze({
    wrong_credentials: 'ユーザー名またはパスワードが正しくありません。',
    wrong_otp: '確認コードが正しくありません。',
    csrf_token_invalid: 'CSRFトークンが無効です。ページを再読み込みしてください。',
    no_pending_otp: '保留中の確認はありません。もう一度ログインしてください。',
    no_pending_password_reset: '保留中のパスワード再設定はありません。最初からやり直してください。',
    too_many_otp_requests: 'コードのリクエストが多すぎます。しばらくお待ちください。',
    email_not_found: 'メールアドレスが見つかりません。管理者にお問い合わせください。',
    identifier_required: 'ユーザー名またはメールアドレスを入力してください。',
    new_password_required: '新しいパスワードを入力してください。',
    login_failed: 'ログインでエラーが発生しました。',
});

/**
 * Translate backend login errors, with FI/EN fallback copy for admission-policy failures.
 * These pre-auth failures must remain readable when policy/database lookup is unavailable.
 *
 * @param {string} code - error code from the API (e.g. 'wrong_credentials')
 * @param {string} languageCode - current stored/browser language by default
 * @returns {string} translated message, or the code itself if unknown
 */
export function translateError(code, languageCode = getInterfaceCopyLanguage()) {
    // Accept an optional transport/error prefix for these exact codes only.
    // Existing error messages below keep their established copy and fallback behavior.
    const policyCode = String(code ?? '').match(/(?:^|:\s*)(login_not_allowed|authentication_policy_unavailable|fingerprint_required|legacy_form_login_disabled)\s*$/)?.[1];
    const policyMessages = {
        login_not_allowed: {
            fi: 'Tällä tilillä ei voi kirjautua tähän palveluun.',
            en: 'This account is not allowed to sign in to this service.',
            ja: 'このアカウントではこのサービスにログインできません。',
        },
        authentication_policy_unavailable: {
            fi: 'Kirjautuminen ei ole juuri nyt käytettävissä. Yritä hetken kuluttua uudelleen.',
            en: 'Sign-in is temporarily unavailable. Please try again shortly.',
            ja: 'ログインは一時的に利用できません。しばらくしてからもう一度お試しください。',
        },
        // The browser identity check is now required in every environment,
        // so these two refusals are reachable wherever the product runs.
        fingerprint_required: {
            fi: 'Kirjautuminen vaatii selaimen tunnistetiedon. Salli JavaScript ja avaa palvelu suojatulla https-yhteydellä.',
            en: 'Signing in requires the browser identity check. Allow JavaScript and open the service over a secure https connection.',
            'zh-cn': '登录需要浏览器标识校验。请允许 JavaScript 并通过安全的 https 连接打开本服务。',
            yue: '登入需要瀏覽器識別檢查。請允許 JavaScript，並用安全嘅 https 連線開呢個服務。',
            ja: 'ログインにはブラウザーの識別確認が必要です。JavaScriptを許可し、安全なhttps接続でサービスを開いてください。',
        },
        legacy_form_login_disabled: {
            fi: 'Vanha lomakekirjautuminen ei ole enää käytössä. Lataa sivu uudelleen ja kirjaudu kirjautumislomakkeella.',
            en: 'The old form sign-in is no longer available. Reload the page and sign in with the login form.',
            'zh-cn': '旧版表单登录已停用。请重新加载页面，并使用登录表单登录。',
            yue: '舊版表單登入已經停用。請重新載入頁面，用登入表單登入。',
            ja: '旧フォームによるログインは利用できなくなりました。ページを再読み込みし、ログインフォームからログインしてください。',
        },
    };
    if (policyCode) {
        return pickPreAuthMessage(policyMessages[policyCode], languageCode);
    }

    const map = {
        'wrong_credentials': 'Väärä käyttäjätunnus tai salasana.',
        'wrong_otp': 'Virheellinen vahvistuskoodi.',
        'csrf_token_invalid': 'Virheellinen CSRF-token. Lataa sivu uudelleen.',
        'no_pending_otp': 'Ei odottavaa vahvistusta. Kirjaudu uudelleen.',
        'no_pending_password_reset': 'Ei odottavaa salasanan palautusta. Aloita alusta.',
        'too_many_otp_requests': 'Liian monta koodipyyntöä. Odota hetki.',
        'email_not_found': 'Sähköpostiosoitetta ei löydy. Ota yhteyttä ylläpitoon.',
        'identifier_required': 'Syötä käyttäjätunnus tai sähköposti.',
        'new_password_required': 'Syötä uusi salasana.',
    };
    const readerLanguage = String(languageCode || '').trim().toLowerCase().replace('_', '-').split('-')[0];
    if (readerLanguage === 'ja') {
        return JAPANESE_LOGIN_ERRORS[code] || map[code] || code || JAPANESE_LOGIN_ERRORS.login_failed;
    }
    return map[code] || code || 'Virhe kirjautumisessa.';
}

/**
 * Pick pre-authentication fallback copy for the viewer's language.
 * Matches the exact language tag first, then its base language, then English.
 * Entries that only carry fi/en keep their previous behaviour: any language
 * other than Finnish falls back to English.
 *
 * @param {Record<string, string>} messages - copy keyed by lowercase language tag
 * @param {string} languageCode - current stored/browser language
 * @returns {string}
 */
export function pickPreAuthMessage(messages, languageCode) {
    const normalized = String(languageCode || '').trim().toLowerCase().replace('_', '-');
    if (messages[normalized]) return messages[normalized];
    const base = normalized.split('-')[0];
    if (messages[base]) return messages[base];
    if (base === 'zh' && messages['zh-cn']) return messages['zh-cn'];
    return messages.en;
}

/**
 * Parse a multilingual JSON string and return the value for the requested language.
 * Falls back to English, then the first available value.
 * If the input is not valid JSON, returns it as a plain string.
 *
 * @param {string} jsonStr - JSON string like '{"fi":"Hei","en":"Hello"}'
 * @param {string} lang - language code, e.g. 'fi'
 * @returns {string}
 */
export function pickLang(jsonStr, lang) {
    if (!jsonStr) return "";
    try {
        const obj = JSON.parse(jsonStr);
        return obj[lang] || obj["en"] || Object.values(obj)[0] || "";
    } catch {
        return jsonStr;
    }
}

/**
 * Sanitize an OTP code by stripping all whitespace.
 *
 * @param {string} raw - raw OTP input value
 * @returns {string} cleaned OTP code
 */
export function sanitizeOtpCode(raw) {
    return (raw || '').replace(/\s/g, '');
}

/**
 * Build the request body for the credentials login phase.
 *
 * @param {string} username
 * @param {string} password
 * @param {string} fingerprint
 * @param {string} csrfToken
 * @returns {object}
 */
export function buildCredentialsBody(username, password, fingerprint, csrfToken) {
    return {
        username,
        password,
        fingerprint,
        csrf_token: csrfToken,
    };
}

/**
 * Build the request body for the OTP verification phase.
 *
 * @param {string} otpCode - sanitized OTP code
 * @param {string} csrfToken
 * @returns {object}
 */
export function buildOtpBody(otpCode, csrfToken) {
    return {
        otp_code: otpCode,
        csrf_token: csrfToken,
    };
}

/**
 * Build the request body for the password-reset OTP request phase.
 *
 * @param {string} identifier
 * @param {string} csrfToken
 * @returns {object}
 */
export function buildPasswordResetRequestBody(identifier, csrfToken) {
    return {
        identifier,
        csrf_token: csrfToken,
    };
}

/**
 * Build the request body for the password-reset confirmation phase.
 *
 * @param {string} otpCode
 * @param {string} newPassword
 * @param {string} csrfToken
 * @returns {object}
 */
export function buildPasswordResetBody(otpCode, newPassword, csrfToken) {
    return {
        otp_code: otpCode,
        new_password: newPassword,
        csrf_token: csrfToken,
    };
}

/**
 * Resolve the post-login navigation target from the login page context.
 * Prefers the existing ?redirect= query captured by auth redirects, then falls
 * back to the backend-provided redirect if it is same-origin.
 *
 * @param {string} loginSearch - window.location.search from the login page
 * @param {string} apiRedirect - redirect returned by the login API response
 * @param {string} currentOrigin - window.location.origin
 * @returns {string} safe relative target path, defaulting to '/'
 */
export function resolvePostLoginTarget(loginSearch, apiRedirect, currentOrigin) {
    const redirectFromQuery = new URLSearchParams(loginSearch || '').get('redirect');

    return normalizeSameOriginRedirect(redirectFromQuery, currentOrigin)
        || normalizeSameOriginRedirect(apiRedirect, currentOrigin)
        || '/';
}

function normalizeSameOriginRedirect(candidate, currentOrigin) {
    if (!candidate || !currentOrigin) {
        return '';
    }

    try {
        const resolvedUrl = new URL(candidate, currentOrigin);
        if (resolvedUrl.origin !== currentOrigin) {
            return '';
        }

        return `${resolvedUrl.pathname}${resolvedUrl.search}${resolvedUrl.hash}`;
    } catch {
        return '';
    }
}

const NON_PUBLIC_LOGIN_RETURN_PREFIXES = [
    '/admin',
    '/api',
    '/first-run',
    '/login',
    '/register',
    '/system',
];

/**
 * Resolve a safe destination from the optional-browsing standalone login page.
 * Between the login document referrer and public app routes, it permits an exact
 * same-origin return while rejecting auth, admin, API, and recovery-loop paths.
 * Why: a guest should be able to leave login without reopening a protected route.
 *
 * @param {string} referrer - document.referrer
 * @param {string} currentOrigin - window.location.origin
 * @param {string} loginSearch - window.location.search on the login page
 * @returns {string} safe relative destination, defaulting to '/'
 */
export function computeStandaloneLoginBackTarget(referrer, currentOrigin, loginSearch = '') {
    const loginParams = new URLSearchParams(loginSearch || '');
    if (loginParams.has('redirect') || loginParams.has('auth_notice')) {
        return '/';
    }

    try {
        const refUrl = new URL(referrer);
        if (refUrl.origin !== currentOrigin || !isPublicLoginReturnPath(refUrl)) {
            return '/';
        }
        return `${refUrl.pathname}${refUrl.search}${refUrl.hash}`;
    } catch {
        return '/';
    }
}

function isPublicLoginReturnPath(refUrl) {
    const normalizedPath = refUrl.pathname.toLowerCase().replace(/\/+$/, '') || '/';
    if (NON_PUBLIC_LOGIN_RETURN_PREFIXES.some((prefix) => (
        normalizedPath === prefix || normalizedPath.startsWith(`${prefix}/`)
    ))) {
        return false;
    }

    return !refUrl.searchParams.has('login-entry')
        && !refUrl.searchParams.has('register-entry');
}

/**
 * Bind a login/recovery control to a lang key so live language switches retarget it.
 * Submit inputs keep their visible label in `value`; other nodes use textContent.
 * Why: recovery used to overwrite the shared submit value with Finnish and leave
 * `data-lang-key="login"`, so English UI and later language changes never caught up.
 *
 * @param {HTMLElement|null|undefined} element
 * @param {string} langKey
 * @param {string} label - already-resolved translation or fallback
 */
export function applyLoginLangKey(element, langKey, label) {
    if (!element || !langKey) {
        return;
    }

    element.dataset.langKey = langKey;
    if (element.tagName === 'INPUT') {
        element.value = label;
        return;
    }
    element.textContent = label;
}
