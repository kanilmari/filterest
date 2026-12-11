// site_article_buttons_top_row.test.js
// Pins the dataset top bar's slot for the every-page article buttons.
// Covers hidden-without-links, store updates, the fitting target and teardown.
import { beforeEach, describe, expect, test, vi } from 'vitest';

const store = vi.hoisted(() => ({ buttons: [], subscriber: null, loads: 0, unsubscribed: 0 }));
const fits = vi.hoisted(() => []);
vi.mock('./site_article_buttons_store.js', () => ({
    getSiteArticleButtons: () => store.buttons,
    loadSiteArticleButtons: () => { store.loads += 1; return Promise.resolve(store.buttons); },
    subscribeSiteArticleButtons: subscriber => {
        store.subscriber = subscriber;
        return () => { store.unsubscribed += 1; store.subscriber = null; };
    },
}));
vi.mock('../main_tabs/navigation_fit_controller.js', () => ({
    createNavigationFitController: element => {
        const fit = { element, destroyed: false, destroy() { this.destroyed = true; } };
        fits.push(fit);
        return fit;
    },
}));

const { createSiteArticleButtonsSlot } = await import('./site_article_buttons_top_row.js');
const flush = () => new Promise(resolve => setTimeout(resolve, 0));
const privacy = { href: '/system_about/4?view=article_view', label: 'Tietosuojaseloste' };
const contact = { href: '/system_about/2?view=article_view', label: 'Yhteystiedot' };

beforeEach(() => {
    Object.assign(store, { buttons: [], subscriber: null, loads: 0, unsubscribed: 0 });
    fits.length = 0;
});

describe('createSiteArticleButtonsSlot', () => {
    test('stays hidden without buttons and asks the store for them', () => {
        const slot = createSiteArticleButtonsSlot();
        expect(slot.element.className).toBe('site-article-buttons');
        expect(slot.element.hidden).toBe(true);
        expect(slot.element.children).toHaveLength(0);
        expect(store.loads).toBe(1);
        expect(fits).toHaveLength(0);
    });

    test('renders the store links with Home\'s builder and fits the link list itself', async () => {
        store.buttons = [contact];
        const slot = createSiteArticleButtonsSlot();
        const links = [...slot.element.querySelectorAll('.front-page-article-buttons > a.front-page-article-button')];
        expect(links.map(link => [link.textContent, link.getAttribute('href')]))
            .toEqual([['Yhteystiedot', '/system_about/2?view=article_view']]);
        expect(slot.element.hidden).toBe(false);
        expect(fits).toHaveLength(1);
        expect(fits[0].element).toBe(slot.element.querySelector('.front-page-article-buttons'));

        store.subscriber([contact, privacy]);
        expect([...slot.element.querySelectorAll('a')].map(link => link.textContent)).toEqual(['Yhteystiedot', 'Tietosuojaseloste']);
        expect(fits[0].destroyed).toBe(true);
        expect(fits).toHaveLength(2);

        store.subscriber([]);
        await flush();
        expect(slot.element.hidden).toBe(true);
        expect(slot.element.querySelector('a')).toBeNull();
        expect(fits[1].destroyed).toBe(true);
    });

    test('drops unusable addresses like Home does', () => {
        store.buttons = [{ href: '//evil.example/x', label: 'Away' }, { href: '/a b', label: 'Space' }];
        const slot = createSiteArticleButtonsSlot();
        expect(slot.element.hidden).toBe(true);
        expect(slot.element.querySelector('a')).toBeNull();
    });

    test('destroy unsubscribes and ignores later lists', () => {
        store.buttons = [contact];
        const slot = createSiteArticleButtonsSlot();
        const subscriber = store.subscriber;
        slot.destroy();
        slot.destroy();
        expect(store.unsubscribed).toBe(1);
        expect(fits[0].destroyed).toBe(true);
        subscriber([privacy]);
        expect([...slot.element.querySelectorAll('a')].map(link => link.textContent)).toEqual(['Yhteystiedot']);
    });
    // Codex delta r2: the slot keeps 8px of leading space, so the list's own zero width hides the links.
    test('hides every link while the list has no width left, so none stays focusable unseen', () => {
        const observers = [];
        window.ResizeObserver = class { constructor(callback) { this.callback = callback; observers.push(this); } observe() {} disconnect() {} };
        try {
            store.buttons = [contact, privacy];
            const slot = createSiteArticleButtonsSlot();
            const list = slot.element.querySelector('.front-page-article-buttons');
            let width = 120;
            Object.defineProperty(list, 'clientWidth', { configurable: true, get: () => width });
            observers.forEach(observer => observer.callback());
            expect([...list.querySelectorAll('a')].map(link => link.hidden)).toEqual([false, false]);
            width = 0;
            observers.forEach(observer => observer.callback());
            expect([...list.querySelectorAll('a')].map(link => link.hidden)).toEqual([true, true]);
            slot.destroy();
        } finally { delete window.ResizeObserver; }
    });
});
