// error_monitor_handler_helpers.js
// Pure helpers for failed-request notices and the global fetch monitor.
// Bridges the monitor, the API pipeline that owns its requests' notices, and
// the translation handler that serves the notices' language keys.
// Exists so the notices stay translatable, free of technical detail and
// testable without the browser's global fetch. Zero DOM access.

/**
 * Bootstrap copy for the failed-request notices (request_failure_notice.js).
 * The installation's runtime translations (system_lang_keys) are
 * authoritative; the translation handler serves this copy only while a site
 * lacks the key. Migrations
 * 20260922000001_seed_failure_notice_and_dataset_form_language_keys.sql and
 * 20260922000004_seed_pending_interface_language_keys.sql seed the same
 * wording, and Python tests keep the two in step.
 * The policy-wait refusal follows migration 20261009000081, including each
 * canonical Chinese locale and the legacy Cantonese copy.
 */
export const FAILURE_NOTICE_TRANSLATION_FALLBACKS = Object.freeze({
    // WO35; migration 20261015000007 seeds the same copy in both stores.
    client_error_notice: {
        fi: "Sovelluksessa tapahtui virhe. Kokeile ladata sivu uudelleen.",
        en: "The application ran into an error. Try reloading the page.",
        ch: "应用程序出现错误。请尝试重新加载页面。",
        yue: "應用程式出咗錯。請試下重新載入頁面。",
    },
    maintenance_read_only_notice: {
        fi: "Sivusto on lukutilassa. Yritä uudelleen päivityksen jälkeen.",
        en: "The site is read-only. Please try again after the update.",
        ch: "网站暂时为只读模式。请在更新完成后重试。",
        yue: "網站暫時只供瀏覽。請喺更新完成之後再試。",
        "zh-cn": "网站暂时为只读模式。请在更新完成后重试。",
        "zh-tw": "網站暫時為唯讀模式。請在更新完成後再試。",
        "zh-hk": "網站暫時只供瀏覽。請喺更新完成之後再試。",
    },
    server_error_notice: {
        fi: "Palvelussa tapahtui virhe. Yritä hetken kuluttua uudelleen.",
        en: "The service ran into an error. Please try again in a moment.",
        ch: "服务出现错误。请稍后再试。",
        yue: "服務出咗錯。請稍後再試。",
    },
    network_error_notice: {
        fi: "Palveluun ei saatu yhteyttä. Tarkista verkkoyhteys ja yritä uudelleen.",
        en: "The service could not be reached. Check your connection and try again.",
        ch: "无法连接到服务。请检查网络连接后重试。",
        yue: "連唔到服務。請檢查網絡連線再試。",
    },
    request_failed_notice: {
        fi: "Pyyntöä ei voitu suorittaa.",
        en: "The request could not be completed.",
        ch: "无法完成请求。",
        yue: "完成唔到呢個請求。",
    },
    rate_limit_notice: {
        fi: "Pyyntöjä tuli liian monta. Odota hetki ja yritä uudelleen.",
        en: "Too many requests. Wait a moment and try again.",
        ch: "请求过多。请稍等片刻后重试。",
        yue: "請求太多。請等一陣再試。",
    },
    service_unavailable_notice: {
        fi: "Palvelu on hetkellisesti huoltotilassa. Yritä pian uudelleen.",
        en: "The service is temporarily under maintenance. Please retry shortly.",
        ch: "服务正在临时维护。请稍后重试。",
        yue: "服務暫時維護緊。請稍後再試。",
    },
    error_runtime_grant_policy_busy: {
        fi: "Toista oikeusmuutosta tallennetaan vielä. Yritä hetken kuluttua uudelleen.",
        en: "Another permission change is still being saved. Try again in a moment.",
        ch: "另一个权限更改仍在保存中。请稍后再试。",
        yue: "另一項權限更改仲儲存緊。請稍後再試。",
        "zh-cn": "另一个权限更改仍在保存中。请稍后再试。",
        "zh-tw": "另一項權限變更仍在儲存中。請稍後再試。",
        "zh-hk": "另一項權限更改仍在儲存中。請稍後再試。",
    },
});

// A registered symbol, so a module evaluated twice (tests, hot reload) still
// recognises the mark. fetch() reads only the members it knows, so the mark
// never reaches the network.
const CALLER_OWNS_FAILURE_NOTICE = Symbol.for("filterest.fetch.callerOwnsFailureNotice");

/**
 * Marks fetch options whose caller shows its own notice when the request
 * fails, so the global monitor does not show a second one. The API pipeline
 * marks every request it sends, because it owns their notices. The mark is not
 * enumerable: the options still compare, spread and serialise as before.
 *
 * @param {object} fetchOptions - The options object later passed to fetch()
 * @returns {object} The same options object
 */
export function markCallerOwnsFailureNotice(fetchOptions) {
    if (fetchOptions && typeof fetchOptions === "object") {
        Object.defineProperty(fetchOptions, CALLER_OWNS_FAILURE_NOTICE, {
            value: true,
            configurable: true,
        });
    }
    return fetchOptions;
}

/**
 * Tells whether the caller of one fetch shows its own failure notice.
 *
 * @param {unknown} fetchOptions - The options given to fetch()
 * @returns {boolean}
 */
export function callerOwnsFailureNotice(fetchOptions) {
    return Boolean(fetchOptions && fetchOptions[CALLER_OWNS_FAILURE_NOTICE] === true);
}

/**
 * Shortens a long URL for display by keeping the start and end,
 * replacing the middle with "...".
 *
 * @param {string} url - URL to shorten
 * @param {number} [maxLength=80] - Maximum character length before truncation
 * @returns {string} Shortened URL, or original if already within maxLength
 */
export function shortenUrl(url, maxLength = 80) {
    if (!url || url.length <= maxLength) return url;
    const half = Math.floor((maxLength - 3) / 2);
    return url.slice(0, half) + "..." + url.slice(url.length - half);
}

/**
 * Detects browser/network abort-style fetch errors that are expected during
 * page unloads or explicitly expendable background maintenance requests.
 *
 * @param {unknown} error
 * @returns {boolean}
 */
export function isAbortLikeNetworkError(error) {
    if (String(error?.name || '') === 'AbortError') {
        return true;
    }
    const message = String(error?.message || error || '');
    if (!message) {
        return false;
    }
    return /AbortError|NS_BINDING_ABORTED|NetworkError when attempting to fetch resource|Failed to fetch|Load failed|signal is aborted without reason/i.test(message);
}
