// G28_rss_feed.spec.ts
// Proves the RSS feed against the running application: a readable document whose links open and that pages lead to.
// Connects /rss.xml and /rss-all.xml (router/public_feed.go) with Home's head and the plain article pages' feed links.
// Uses only what a signed-out visitor may read; skips where the site has no feed.
import { test, expect, type Page } from '@playwright/test';

test.use({ storageState: { cookies: [], origins: [] } });

type FeedItem = { title: string; link: string; guid: string; date: number };

async function readFeed(page: Page, address: string): Promise<{ language: string; self: string; items: FeedItem[] }> {
    const response = await page.request.get(address);
    expect(response.status(), address).toBe(200);
    expect(response.headers()['content-type']).toBe('application/rss+xml; charset=utf-8');
    return page.evaluate(source => {
        const feed = new DOMParser().parseFromString(source, 'application/xml');
        if (feed.querySelector('parsererror')) throw new Error('the feed is not readable XML');
        const text = (parent: ParentNode, name: string) => parent.querySelector(name)?.textContent ?? '';
        return {
            language: text(feed, 'channel > language'),
            self: feed.getElementsByTagName('atom:link')[0]?.getAttribute('href') ?? '',
            items: [...feed.querySelectorAll('item')].map(item => ({
                title: text(item, 'title'), link: text(item, 'link'), guid: text(item, 'guid'), date: Date.parse(text(item, 'pubDate')),
            })),
        };
    }, await response.text());
}

// robots.txt names the sitemap exactly where search engines are let in, and the feed must exist there.
async function feedIsExpected(page: Page): Promise<boolean> {
    return (await (await page.request.get('/robots.txt')).text()).includes('\nSitemap: ');
}

// Whether a menu dataset has a row the feed must be able to list: titled in the
// feed's language and dated, read from the application's own data request. The
// information pages (system_about) never join the site's feed (K73).
async function hasDatedArticle(page: Page, language: string): Promise<boolean> {
    await page.goto('/');
    return page.evaluate(async wanted => {
        const { datasets } = await (await fetch('/api/datasets')).json() as { datasets: Array<{ dataset_name: string;
            is_top_level_in_current_project?: boolean; can_read_rows?: boolean }> };
        let translations: Record<string, string> | undefined;
        for (const dataset of datasets.filter(candidate => candidate.is_top_level_in_current_project && candidate.can_read_rows
            && candidate.dataset_name !== 'system_about')) {
            const query = new URLSearchParams({ dataset: dataset.dataset_name, row_count: '0', view_key: 'article_view', sort_column: '__newest', sort_order: 'DESC', lang: wanted });
            const answer = await fetch(`/api/get-results?${query}`);
            if (!answer.ok) continue;
            const { columns, data, types } = await answer.json() as { columns: string[]; data: Array<Record<string, unknown>>;
                types: Record<string, { data_type?: string; card_element?: string; show_value_on_card?: boolean }> };
            const created = ['created', 'created_at'].find(column => types[column]?.data_type === 'timestamp with time zone');
            const headers = columns.flatMap(column => {
                const meta = types[column];
                if (!meta || meta.show_value_on_card === false) return [];
                const roles = (meta.card_element ?? '').split(',').map(role => role.split('+').map(part => part.trim()));
                if (!roles.some(([base]) => base === 'header')) return [];
                return [{ column, keyHeader: roles.some(([, modifier]) => modifier === 'lang-key' || modifier === 'lang_key') }];
            });
            if (!created || !headers.length) continue;
            if (headers.some(header => header.keyHeader) && !translations) {
                const response = await fetch('/api/translations?' + new URLSearchParams({ lang: wanted }));
                if (!response.ok) throw new Error('Cannot check guest title translations: ' + response.status);
                const payload = await response.json();
                translations = typeof payload.translations === 'object' && payload.translations !== null
                    ? payload.translations : payload;
            }
            const hasWords = (value: unknown): value is string => typeof value === 'string' && value.trim() !== '';
            const hasTitle = (row: Record<string, unknown>): boolean => {
                for (const { column, keyHeader } of headers) {
                    const value = row[column];
                    let title: unknown = value;
                    try { title = typeof value === 'string' ? JSON.parse(value) : value; } catch { /* A plain title. */ }
                    if (title && typeof title === 'object' && !Array.isArray(title)) {
                        const localized = title as Record<string, unknown>;
                        if (!keyHeader && Object.values(localized).some(hasWords)) return hasWords(localized[wanted]);
                        title = localized[wanted];
                    } else if (Array.isArray(title)) {
                        continue;
                    } else {
                        title = value;
                    }
                    if (!hasWords(title)) continue;
                    if (!keyHeader || hasWords(translations?.[title.trim()])) return true;
                }
                return false;
            };
            if (data.some(row => row[created] && Date.parse(String(row[created])) < Date.now() - 60000 && hasTitle(row))) return true;
        }
        return false;
    }, language);
}

test('the RSS feed lists dated articles newest first and pages lead to it', async ({ page, browser }) => {
    test.skip(!await feedIsExpected(page), 'this installation keeps search engines out, so it has no feed');
    const answer = await page.request.get('/rss.xml');
    await page.goto('/articles');
    const feed = await readFeed(page, '/rss.xml');
    expect(feed.items.length).toBeLessThanOrEqual(40);
    expect(new Set(feed.items.map(item => item.guid)).size).toBe(feed.items.length);
    const dates = feed.items.map(item => item.date);
    expect(dates.every(Number.isFinite)).toBe(true);
    expect(dates).toEqual([...dates].sort((first, second) => second - first));
    expect(feed.items.every(item => item.title.trim() !== '')).toBe(true);
    expect(new URL(feed.self).pathname).toBe('/rss.xml');

    // An unchanged feed is answered without its body.
    const repeated = await page.request.get('/rss.xml', { headers: { 'If-None-Match': answer.headers()['etag'] } });
    expect([200, 304]).toContain(repeated.status());
    if (repeated.status() === 304) expect((await repeated.body()).length).toBe(0);
    expect((await page.request.get('/rss.xml?dataset=no_such_dataset')).status()).toBe(404);

    // Home's head and the plain article page name the feed, also without JavaScript.
    const context = await browser.newContext({ javaScriptEnabled: false, ignoreHTTPSErrors: true, storageState: { cookies: [], origins: [] } });
    try {
        const plain = await context.newPage();
        await plain.setViewportSize(test.info().project.use.viewport!);
        for (const address of ['/', '/articles']) {
            await plain.goto(address);
            const named = plain.locator('link[rel="alternate"][type="application/rss+xml"]');
            await expect(named).toHaveCount(1);
            await readFeed(page, (await named.getAttribute('href'))!);
        }
        const link = plain.locator('main nav a[href^="/rss.xml"]');
        await expect(link).toBeVisible();
        await expect(link).toContainText('RSS');
    } finally {
        await context.close();
    }

    const dated = await hasDatedArticle(page, feed.language);
    test.skip(!dated && feed.items.length === 0, 'no dated article is readable to signed-out visitors here');
    expect(feed.items.length).toBeGreaterThan(0);
    const article = new URL(feed.items[0].link);
    expect((await page.request.get(article.pathname + article.search, { maxRedirects: 0 })).status()).toBe(200);
});

test('each language and dataset has a feed of its own', async ({ page }) => {
    test.skip(!await feedIsExpected(page), 'this installation keeps search engines out, so it has no feed');
    const { languages } = await (await page.request.get('/api/ui-languages')).json() as { languages: Array<{ language_code: string; is_enabled: boolean; public_selector_ready: boolean }> };
    const published = languages.filter(language => language.is_enabled && language.public_selector_ready).map(language => language.language_code);
    test.skip(!['fi', 'en'].every(code => published.includes(code)), 'this installation does not publish Finnish and English');
    await page.goto('/articles?lang=fi');
    await expect(page.locator('link[type="application/rss+xml"]')).toHaveAttribute('href', '/rss.xml?lang=fi');
    const finnish = await readFeed(page, '/rss.xml?lang=fi');
    const english = await readFeed(page, '/rss.xml?lang=en');
    expect([finnish.language, english.language]).toEqual(['fi', 'en']);
    const shared = new Set(english.items.map(item => item.guid));
    expect(finnish.items.filter(item => shared.has(item.guid))).toEqual([]);
    const dated = await hasDatedArticle(page, 'fi');
    test.skip(!dated && finnish.items.length === 0, 'no dated Finnish article is readable to signed-out visitors here');
    expect(finnish.items.length).toBeGreaterThan(0);
    const dataset = new URL(finnish.items[0].link).pathname.split('/')[1];
    const own = await readFeed(page, `/rss.xml?dataset=${encodeURIComponent(dataset)}&lang=fi`);
    expect(own.items.map(item => item.guid)).toContain(finnish.items[0].guid);
    expect(own.items.every(item => new URL(item.link).pathname.startsWith(`/${dataset}/`))).toBe(true);
});

// Owner decision K73: the site's feed is its news, so the information pages
// (About: the site, contact, cookies, the privacy notice) stay out of it. They
// keep a feed of their own where their rows are dated.
test('the site feed leaves out the information pages', async ({ page }) => {
    test.skip(!await feedIsExpected(page), 'this installation keeps search engines out, so it has no feed');
    const own = await page.request.get('/rss.xml?dataset=system_about');
    test.skip(own.status() === 404, 'the information pages have no dated feed here');
    const pages = await readFeed(page, '/rss.xml?dataset=system_about');
    const site = await readFeed(page, '/rss.xml');
    // Only a page dated within the site feed's span would have been listed before K73.
    const oldest = site.items.length < 40 ? -Infinity : Math.min(...site.items.map(item => item.date));
    test.skip(!pages.items.some(item => item.date >= oldest), 'no information page is new enough to be in the site feed here');
    const listed = new Set(site.items.map(item => item.guid));
    expect(pages.items.filter(item => listed.has(item.guid)).map(item => item.title)).toEqual([]);
});

// Owner decision K109: /rss-all.xml is the site feed with the information pages,
// built by the same code, so it shares the language, the order and the refusals.
test('the site feed with the information pages has an address of its own', async ({ page }) => {
    test.skip(!await feedIsExpected(page), 'this installation keeps search engines out, so it has no feed');
    const all = await readFeed(page, '/rss-all.xml');
    const site = await readFeed(page, '/rss.xml');
    expect(new URL(all.self).pathname).toBe('/rss-all.xml');
    expect(all.language).toBe(site.language);
    expect(all.items.length).toBeLessThanOrEqual(40);
    const dates = all.items.map(item => item.date);
    expect(dates).toEqual([...dates].sort((first, second) => second - first));
    // Whatever either part lists newer than this feed's oldest item is in this feed too.
    const oldest = all.items.length < 40 ? -Infinity : Math.min(...dates);
    const listed = new Set(all.items.map(item => item.guid));
    const missing = (items: FeedItem[]) => items.filter(item => item.date > oldest && !listed.has(item.guid)).map(item => item.title);
    expect(missing(site.items)).toEqual([]);
    if ((await page.request.get('/rss.xml?dataset=system_about')).status() !== 404) {
        expect(missing((await readFeed(page, '/rss.xml?dataset=system_about')).items)).toEqual([]);
    }
    // One dataset has one feed, under /rss.xml.
    const dataset = await page.request.get('/rss-all.xml?dataset=no_such_dataset', { maxRedirects: 0 });
    expect(dataset.status()).toBe(301);
    expect(dataset.headers()['location']).toBe('/rss.xml?dataset=no_such_dataset');
});
