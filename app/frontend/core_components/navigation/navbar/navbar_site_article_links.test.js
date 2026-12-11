// navbar_site_article_links.test.js
// Pins the side menu's list of the site's every-page article buttons.
// The menu is their route on phones and wherever the top bar shows no tabs.
import { describe, expect, test, vi } from 'vitest';

const store = vi.hoisted(() => ({ buttons: [], subscribers: [] }));
vi.mock('../site_article_buttons/site_article_buttons_store.js', () => ({
    getSiteArticleButtons: () => store.buttons,
    subscribeSiteArticleButtons: subscriber => { store.subscribers.push(subscriber); return () => {}; },
}));

const { mountNavbarSiteArticleLinks } = await import('./navbar_site_article_links.js');
const flush = () => new Promise(resolve => setTimeout(resolve, 0));

describe('mountNavbarSiteArticleLinks', () => {
    test('lists usable links under the datasets, hides itself when there are none, and mounts once', async () => {
        document.body.innerHTML = '<div id="navbarSiteArticles" hidden></div>';
        store.buttons = [{ href: '/system_about/2?view=article_view', label: 'Yhteystiedot' }];
        mountNavbarSiteArticleLinks();
        mountNavbarSiteArticleLinks();
        expect(store.subscribers).toHaveLength(1);
        const container = document.getElementById('navbarSiteArticles');
        expect(container.hidden).toBe(false);
        expect([...container.querySelectorAll('a.front-page-article-button')].map(link => [link.textContent, link.getAttribute('href')]))
            .toEqual([['Yhteystiedot', '/system_about/2?view=article_view']]);

        store.subscribers[0]([{ href: '//elsewhere.example/', label: 'Away' }]);
        await flush();
        expect(container.hidden).toBe(true);
        expect(container.querySelector('a')).toBeNull();

        store.subscribers[0]([{ href: '/system_about/4?view=article_view', label: 'Privacy notice' }]);
        expect(container.hidden).toBe(false);
        expect(container.textContent).toBe('Privacy notice');
    });
});
