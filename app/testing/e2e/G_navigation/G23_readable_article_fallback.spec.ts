// G23_readable_article_fallback.spec.ts
// Proves an article can be read without the application: with JavaScript off, when the application cannot start,
// and through the article index the menu links to, in the reader's own language (WL175, owner decisions D1, D4, K44 and K66).
// Connects index.html's server fallback, shell_boot_recovery.css/js, router/public_articles_page.go and the menu link.
// Uses only what a signed-out visitor may read; skips on an installation that requires signing in.
import { test, expect, type Browser, type Page } from '@playwright/test';
import { waitForAppReady } from '../helpers/navigation';

test.use({ storageState: { cookies: [], origins: [] } });

type Catalogue = { datasets: Array<{ dataset_name: string; preferred_name: string;
    is_top_level_in_current_project?: boolean; can_read_rows?: boolean }> };

// A visitor-readable article address in a menu dataset, as the plain index lists it.
async function firstPublishedArticle(page: Page): Promise<{ list: string; article: string } | null> {
    const index = await page.request.get('/articles');
    if (index.status() === 404) return null;
    expect(index.ok(), await index.text()).toBe(true);
    await page.goto('/articles');
    const listLink = page.locator('main h2 a').first();
    const articleLink = page.locator('main li a').first();
    if (await articleLink.count() === 0) return null;
    return { list: (await listLink.getAttribute('href'))!, article: (await articleLink.getAttribute('href'))! };
}

// The languages whose pages have an address of their own: the published ones, when there are at least two.
async function addressLanguages(page: Page): Promise<string[]> {
    const response = await page.request.get('/api/ui-languages');
    expect(response.ok(), await response.text()).toBe(true);
    const { languages } = await response.json() as { languages: Array<{ language_code: string; is_enabled: boolean; public_selector_ready: boolean }> };
    const published = languages.filter(language => language.is_enabled && language.public_selector_ready).map(language => language.language_code);
    return published.length > 1 ? published : [];
}

const languageOf = (address: string) => new URL(address, 'https://site.invalid').searchParams.get('lang');

async function fallbackState(page: Page) {
    return page.evaluate(() => {
        const fallback = document.querySelector('[data-server-article]') as HTMLElement | null;
        const notice = document.getElementById('shell-boot-notice');
        return {
            shown: !!fallback && getComputedStyle(fallback).display !== 'none' && fallback.getBoundingClientRect().height > 0,
            heading: fallback?.querySelector('h1')?.textContent?.trim() || '',
            noticeCovers: !!notice && !notice.hidden && getComputedStyle(notice).position === 'fixed',
            scrolls: getComputedStyle(document.body).overflowY !== 'hidden',
        };
    });
}

async function withoutJavaScript(browser: Browser, address: string, run: (page: Page) => Promise<void>) {
    const context = await browser.newContext({ javaScriptEnabled: false, ignoreHTTPSErrors: true, storageState: { cookies: [], origins: [] } });
    try {
        const page = await context.newPage();
        // A new context does not take the project's size; this proof belongs to the phone.
        await page.setViewportSize(test.info().project.use.viewport!);
        await page.goto(address);
        await run(page);
    } finally {
        await context.close();
    }
}

test('an article is readable without JavaScript, after a failed start, and from the plain index', async ({ page, browser }) => {
    const published = await firstPublishedArticle(page);
    test.skip(!published, 'this installation publishes no article to signed-out visitors');
    const { article } = published!;

    // The index is part of the application (K66). Without JavaScript its list is the readable page;
    // with JavaScript the application shows the same list in its own view and keeps the copy out of sight.
    await withoutJavaScript(browser, '/articles', async plain => {
        const state = await fallbackState(plain);
        expect(state.shown).toBe(true);
        expect(state.heading.length).toBeGreaterThan(0);
        await expect(plain.locator('[data-server-article] li a').first()).toBeVisible();
    });
    await waitForAppReady(page);
    const appList = page.locator('#public_articles_container [data-testid="public-articles-list"]');
    await expect(appList.locator('li a').first()).toBeVisible();
    expect(await appList.locator('li a').count()).toBe(await page.locator('[data-server-article] li a').count());
    expect((await fallbackState(page)).shown).toBe(false);

    await withoutJavaScript(browser, article, async plain => {
        const state = await fallbackState(plain);
        expect(state.shown).toBe(true);
        expect(state.heading.length).toBeGreaterThan(0);
        expect(state.noticeCovers).toBe(false);
        expect(state.scrolls).toBe(true);
        await expect(plain.locator('.shell-boot-noscript')).toBeVisible();
        await expect(plain.locator('[data-server-article] a[href^="/articles"]')).toBeVisible();
    });

    // A normal start shows the application and keeps the plain copy out of sight.
    await page.goto(article);
    await waitForAppReady(page);
    await page.waitForLoadState('networkidle');
    expect((await fallbackState(page)).shown).toBe(false);
    const menuLink = page.locator('[data-testid="navbar-all-articles"]');
    // The index lists its articles in the language it is shown in, and the menu leads back to it in the same one.
    const language = languageOf(article);
    expect(language === null).toBe((await addressLanguages(page)).length === 0);
    await expect(menuLink).toHaveAttribute('href', language ? `/articles?lang=${language}` : '/articles');

    // When the application's code cannot load, the same article appears under a slim notice.
    const failing = await browser.newContext({ ignoreHTTPSErrors: true, storageState: { cookies: [], origins: [] } });
    try {
        const broken = await failing.newPage();
        await broken.setViewportSize(test.info().project.use.viewport!);
        await broken.route(/\/frontend\/(main\.js|dist\/main[^/]*\.js)(\?.*)?$/, route => route.abort());
        await broken.route(/^https?:\/\/localhost:5173\//, route => route.abort());
        await broken.goto(article);
        await expect.poll(async () => (await fallbackState(broken)).shown, { timeout: 15000 }).toBe(true);
        const state = await fallbackState(broken);
        expect(state.noticeCovers).toBe(false);
        expect(state.scrolls).toBe(true);
        await expect(broken.locator('#shell-boot-reload')).toBeVisible();
    } finally {
        await failing.close();
    }
});

test('the menu leads to the plain lists in the language the reader has chosen, not the browser\'s', async ({ browser, page }) => {
    const published = await firstPublishedArticle(page);
    const languages = await addressLanguages(page);
    const chosen = languages.includes('en') ? languages.find(code => code !== 'en') : undefined;
    test.skip(!published || !chosen, 'this installation publishes no article, or not English and another language');
    const context = await browser.newContext({ locale: 'en-US', ignoreHTTPSErrors: true, storageState: { cookies: [], origins: [] } });
    try {
        const reader = await context.newPage();
        await reader.setViewportSize(test.info().project.use.viewport!);
        await reader.addInitScript(code => localStorage.setItem('chosen_language', code), chosen!);
        await reader.goto('/');
        await waitForAppReady(reader);
        const menuLink = reader.locator('[data-testid="navbar-all-articles"]');
        await expect(menuLink).toHaveAttribute('href', `/articles?lang=${chosen}`);

        // The address alone decides the list's language: the browser still asks for English.
        await reader.goto((await menuLink.getAttribute('href'))!);
        await expect(reader.locator('html')).toHaveAttribute('lang', chosen!);
        expect(languageOf((await reader.locator('link[rel="canonical"]').getAttribute('href'))!)).toBe(chosen);
        for (const address of await reader.locator('main a').evaluateAll(links => links.map(link => link.getAttribute('href')!))) {
            expect(languageOf(address), address).toBe(chosen);
        }

        // Without a language in its address the same list speaks the browser's, and says so to search engines.
        await reader.goto('/articles');
        const negotiated = await reader.locator('html').getAttribute('lang');
        expect(negotiated).not.toBe(chosen);
        expect(languageOf((await reader.locator('link[rel="canonical"]').getAttribute('href'))!)).toBe(negotiated);
    } finally {
        await context.close();
    }
});
