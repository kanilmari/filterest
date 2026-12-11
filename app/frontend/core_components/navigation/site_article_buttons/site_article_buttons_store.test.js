// site_article_buttons_store.test.js
// Pins when the every-page article buttons are read, kept, cleared and dropped.
// Covers the language key, forced reads, late answers, refusals and session changes.
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

const state = vi.hoisted(() => ({
    language: 'fi', calls: [], answers: [], validationRequired: false, revalidations: 0, sessionSubscriber: null,
    viewer: 5, generation: 1, validationError: null,
}));
vi.mock('../../endpoints/endpoint_router.js', () => ({
    endpoint_router: vi.fn((route, options) => {
        state.calls.push({ route, options });
        const next = state.answers.shift();
        return next instanceof Error ? Promise.reject(next) : Promise.resolve(next);
    }),
}));
vi.mock('../../state_stores/lang_preference_reader.js', () => ({
    getLanguageWithBrowserFallback: () => state.language,
}));
vi.mock('../../auth/session_generation_store.js', () => ({
    getSessionGeneration: () => state.generation,
    getVerifiedSessionIdentity: () => state.viewer,
    isSessionValidationRequired: () => state.validationRequired,
    revalidateSessionIdentity: () => {
        state.revalidations += 1;
        if (state.validationError) return Promise.reject(state.validationError);
        state.validationRequired = false;
        return Promise.resolve(state.generation);
    },
    subscribeToSessionGeneration: subscriber => { state.sessionSubscriber = subscriber; return () => {}; },
}));

const flush = () => new Promise(resolve => setTimeout(resolve, 0));
const contact = { href: '/system_about/2', label: 'Yhteystiedot' };
const privacy = { href: '/system_about/4', label: 'Tietosuojaseloste' };
let store;
let unsubscribes = [];
const subscribe = subscriber => { unsubscribes.push(store.subscribeSiteArticleButtons(subscriber)); };

beforeEach(async () => {
    vi.resetModules();
    Object.assign(state, { language: 'fi', calls: [], answers: [], validationRequired: false, revalidations: 0,
        sessionSubscriber: null, viewer: 5, generation: 1, validationError: null });
    store = await import('./site_article_buttons_store.js');
});
// Earlier module instances keep their language observer; without subscribers it reads nothing.
afterEach(() => { unsubscribes.forEach(stop => stop()); unsubscribes = []; });

describe('site article buttons store', () => {
    test('reads once per language through the dedicated route with the language in the query', async () => {
        state.answers.push({ article_buttons: [contact] });
        const received = [];
        subscribe(buttons => received.push(buttons));
        await store.loadSiteArticleButtons();
        await store.loadSiteArticleButtons();
        expect(state.calls).toHaveLength(1);
        expect(state.calls[0].route).toBe('siteArticleButtons');
        expect(state.calls[0].options).toMatchObject({ suppressErrorToast: true, suppressAuthRedirect: true, url_params: 'lang=fi' });
        expect(store.getSiteArticleButtons()).toEqual([contact]);
        expect(received).toEqual([[contact]]);
        state.answers.push({ article_buttons: [{ href: '/system_about/2', label: 'Contact' }] });
        await store.loadSiteArticleButtons({ language: 'en' });
        expect(state.calls[1].options.url_params).toBe('lang=en');
        expect(store.getSiteArticleButtons()[0].label).toBe('Contact');
    });

    test('force reads again and malformed or refused answers show no buttons', async () => {
        state.answers.push({ article_buttons: [contact] }, { article_buttons: [{ href: 7 }, null] });
        await store.loadSiteArticleButtons();
        await store.loadSiteArticleButtons({ force: true });
        expect(store.getSiteArticleButtons()).toEqual([]);
        state.answers.push({ article_buttons: [contact] });
        await store.loadSiteArticleButtons({ force: true });
        expect(store.getSiteArticleButtons()).toEqual([contact]);
        state.answers.push(new Error('403'));
        await store.loadSiteArticleButtons({ force: true });
        expect(store.getSiteArticleButtons()).toEqual([]);
        expect(state.calls).toHaveLength(4);
    });

    test('a later read wins over an earlier one that answers last', async () => {
        let releaseFirst;
        const { endpoint_router } = await import('../../endpoints/endpoint_router.js');
        endpoint_router.mockImplementationOnce(() => new Promise(resolve => { releaseFirst = resolve; }));
        const first = store.loadSiteArticleButtons();
        state.answers.push({ article_buttons: [contact] });
        await store.loadSiteArticleButtons({ force: true });
        releaseFirst({ article_buttons: [{ href: '/old/1', label: 'Old viewer' }] });
        await first;
        expect(store.getSiteArticleButtons()).toEqual([contact]);
    });

    test('a session change clears the buttons and drops an answer for the previous viewer', async () => {
        state.answers.push({ article_buttons: [contact] });
        subscribe(() => {});
        await store.loadSiteArticleButtons();
        let release;
        const { endpoint_router } = await import('../../endpoints/endpoint_router.js');
        endpoint_router.mockImplementationOnce(() => new Promise(resolve => { release = resolve; }));
        const stale = store.loadSiteArticleButtons({ force: true });
        state.sessionSubscriber('logout');
        expect(store.getSiteArticleButtons()).toEqual([]);
        release({ article_buttons: [contact] });
        await stale;
        expect(store.getSiteArticleButtons()).toEqual([]);
    });

    test('a focus change keeps the buttons; a resumed page verifies the viewer and reads again', async () => {
        state.answers.push({ article_buttons: [contact] });
        subscribe(() => {});
        await store.loadSiteArticleButtons();
        state.sessionSubscriber('blur');
        state.sessionSubscriber('focus');
        expect(store.getSiteArticleButtons()).toEqual([contact]);
        state.answers.push({ article_buttons: [contact] });
        await flush();
        await flush();
        expect(state.revalidations).toBe(1);
        state.sessionSubscriber('suspend');
        expect(store.getSiteArticleButtons()).toEqual([]);
        state.validationRequired = true;
        state.answers.push({ article_buttons: [contact] });
        state.sessionSubscriber('resume');
        await flush();
        await flush();
        expect(state.revalidations).toBe(2);
        expect(state.calls).toHaveLength(3);
        expect(store.getSiteArticleButtons()).toEqual([contact]);
    });

    test('a different or unverifiable viewer on focus loses the old buttons', async () => {
        const reads = [];
        subscribe(buttons => reads.push(buttons));
        state.answers.push({ article_buttons: [contact] }, { article_buttons: [privacy] });
        await store.loadSiteArticleButtons();
        state.viewer = 6;
        state.generation += 1;
        state.sessionSubscriber('focus');
        await flush();
        expect(reads).toEqual([[contact], [], [privacy]]);
        state.validationError = new Error('not verified');
        state.generation += 1;
        state.sessionSubscriber('focus');
        await flush();
        expect(store.getSiteArticleButtons()).toEqual([]);
    });

    test('a page language change reads the buttons again while they are shown', async () => {
        state.answers.push({ article_buttons: [contact] });
        subscribe(() => {});
        await store.loadSiteArticleButtons();
        state.language = 'en';
        state.answers.push({ article_buttons: [{ href: '/system_about/2', label: 'Contact' }] });
        document.documentElement.lang = document.documentElement.lang === 'en' ? 'en-GB' : 'en';
        await flush();
        await flush();
        expect(state.calls.at(-1).options.url_params).toBe('lang=en');
        expect(store.getSiteArticleButtons()[0].label).toBe('Contact');
    });
    // Codex review r1: fi → en → fi must not end on the English answer that arrives last.
    test('returning to the shown language drops a read still pending for another language', async () => {
        state.answers.push({ article_buttons: [contact] });
        subscribe(() => {});
        await store.loadSiteArticleButtons({ language: 'fi' });
        let releaseEnglish;
        const { endpoint_router } = await import('../../endpoints/endpoint_router.js');
        endpoint_router.mockImplementationOnce(() => new Promise(resolve => { releaseEnglish = resolve; }));
        const english = store.loadSiteArticleButtons({ language: 'en' });
        await store.loadSiteArticleButtons({ language: 'fi' });
        releaseEnglish({ article_buttons: [{ href: '/system_about/2', label: 'Contact' }] });
        await english;
        expect(store.getSiteArticleButtons()).toEqual([contact]);
    });

    // Codex review r1: a focus change aborts the viewer check; that is retried, not stored as empty.
    test('an interrupted viewer check reads again once instead of remembering no buttons', async () => {
        subscribe(() => {});
        state.validationRequired = true;
        const { endpoint_router } = await import('../../endpoints/endpoint_router.js');
        endpoint_router.mockImplementationOnce(() => Promise.reject(new DOMException('Session changed', 'AbortError')));
        state.answers.push({ article_buttons: [contact] });
        await store.loadSiteArticleButtons();
        // The aborted first read bypasses the recorder; the retry is the one recorded read.
        expect(state.calls).toHaveLength(1);
        expect(store.getSiteArticleButtons()).toEqual([contact]);
        endpoint_router.mockImplementationOnce(() => Promise.reject(new DOMException('Session changed', 'AbortError')));
        endpoint_router.mockImplementationOnce(() => Promise.reject(new DOMException('Session changed', 'AbortError')));
        await store.loadSiteArticleButtons({ force: true });
        // Two cancellations are still no answer: the shown list stays and nothing is remembered.
        expect(store.getSiteArticleButtons()).toEqual([contact]);
        state.answers.push({ article_buttons: [privacy] });
        state.sessionSubscriber('focus');
        await flush(); await flush();
        expect(store.getSiteArticleButtons()).toEqual([privacy]);
    });
});
