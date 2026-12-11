// site_article_buttons_store.js
// Holds the viewer's every-page article buttons for the dataset top bar and the side menu.
// Bridges the dedicated read (/api/site-article-buttons), the page language and the session generation.
// One read per language and session epoch; answers from an older language or viewer are dropped.
import { endpoint_router } from '../../endpoints/endpoint_router.js';
import { getLanguageWithBrowserFallback } from '../../state_stores/lang_preference_reader.js';
import {
    getSessionGeneration, getVerifiedSessionIdentity, isSessionValidationRequired,
    revalidateSessionIdentity, subscribeToSessionGeneration,
} from '../../auth/session_generation_store.js';

const EMPTY = Object.freeze([]);
const subscribers = new Set();
// Grows on every session change except a focus change, which keeps the same viewer
// and page in view (as on Home). A grown epoch clears the buttons at once.
let epoch = 0;
let sequence = 0;
let snapshot = { key: '', buttons: EMPTY };
let pending = null;
let languageObserver = null;
// True once something asked for the buttons; only then does a resumed page read again.
let requested = false;
let answeredViewer = null;

function currentLanguage() {
    return getLanguageWithBrowserFallback() || document.documentElement.lang || 'en';
}

function publish(buttons) {
    if (snapshot.buttons === buttons) return;
    snapshot = { ...snapshot, buttons };
    for (const subscriber of subscribers) subscriber(buttons);
}

/** Keep only well-formed items; the renderer applies its own address checks too. */
function acceptedButtons(data) {
    const items = Array.isArray(data?.article_buttons) ? data.article_buttons : [];
    const buttons = items.filter(item => typeof item?.href === 'string' && typeof item?.label === 'string');
    return buttons.length ? Object.freeze(buttons) : EMPTY;
}

/** Latest accepted buttons for the current viewer and language; empty until read. */
export function getSiteArticleButtons() {
    return snapshot.buttons;
}

/** The subscriber receives each new list. Returns its unsubscribe function. */
export function subscribeSiteArticleButtons(subscriber) {
    subscribers.add(subscriber);
    return () => subscribers.delete(subscriber);
}

/**
 * Read the buttons for this language once per session epoch. force reads again,
 * e.g. after a sign-in rebuilt the menu or an administrator saved the list.
 * A failed or refused read shows no buttons; it never keeps another viewer's.
 * The latest request always wins, also when it asks for the list already shown.
 */
export function loadSiteArticleButtons({ language = currentLanguage(), force = false } = {}) {
    return load(language, force, false);
}

function load(language, force, retried) {
    requested = true;
    watchLanguage();
    const key = `${epoch}:${language}`;
    if (!force && pending?.key === key) return pending.promise;
    if (!force && snapshot.key === key) {
        // Switching back to the shown language drops a read still pending for another one.
        if (pending) { sequence += 1; pending = null; }
        return Promise.resolve(snapshot.buttons);
    }
    const readEpoch = epoch;
    const readSequence = ++sequence;
    const request = () => endpoint_router('siteArticleButtons', {
        suppressErrorToast: true, suppressAuthRedirect: true,
        url_params: new URLSearchParams({ lang: language }).toString(),
    });
    const promise = (isSessionValidationRequired() ? revalidateSessionIdentity().then(request) : request())
        .then(data => ({ buttons: acceptedButtons(data) }),
            error => ({ buttons: EMPTY, interrupted: error?.name === 'AbortError' }))
        .then(({ buttons, interrupted }) => {
            if (readSequence !== sequence || readEpoch !== epoch) return snapshot.buttons;
            // A focus change cancels a viewer check in progress; that is no answer.
            // Ask once more; if that is cancelled too, remember nothing and keep the
            // shown list, so the next focus change or other trigger asks again.
            if (interrupted && !retried) return load(language, true, true);
            if (interrupted) return snapshot.buttons;
            answeredViewer = getVerifiedSessionIdentity();
            snapshot = { key, buttons: snapshot.buttons };
            publish(buttons);
            return buttons;
        })
        .finally(() => { if (pending?.promise === promise) pending = null; });
    pending = { key, promise };
    return promise;
}

/** A language change reads the buttons again while anything shows them. */
function watchLanguage() {
    if (languageObserver || typeof MutationObserver !== 'function') return;
    languageObserver = new MutationObserver(() => {
        if (subscribers.size) void loadSiteArticleButtons();
    });
    languageObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] });
}

subscribeToSessionGeneration(reason => {
    if (reason === 'blur') return;
    if (reason === 'focus') {
        // Retain the layout during a short recheck. A changed or unverifiable
        // viewer cannot keep labels from a previous verified account.
        if (!requested || !subscribers.size) return;
        const generation = getSessionGeneration();
        const previousViewer = answeredViewer;
        const isCurrent = () => generation === getSessionGeneration();
        const clear = () => {
            sequence += 1;
            pending = null;
            answeredViewer = null;
            snapshot = { key: '', buttons: snapshot.buttons };
            publish(EMPTY);
        };
        void revalidateSessionIdentity({ requireIdentity: true }).then(() => {
            if (!isCurrent()) return;
            if (previousViewer === null || previousViewer !== getVerifiedSessionIdentity()) clear();
            void loadSiteArticleButtons({ force: true });
        }, () => {
            if (isCurrent()) clear();
        });
        return;
    }
    // A hidden or restored page, a sign-in or a sign-out may now belong to another
    // viewer: clear the buttons until the server answers for the current one.
    epoch += 1;
    sequence += 1;
    pending = null;
    answeredViewer = null;
    snapshot = { key: '', buttons: snapshot.buttons };
    publish(EMPTY);
    if (requested && (reason === 'resume' || reason === 'restore') && subscribers.size) void loadSiteArticleButtons();
});
