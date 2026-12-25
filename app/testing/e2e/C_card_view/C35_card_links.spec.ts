// C35_card_links.spec.ts
// Proves a signed-out visitor's card list links each row's article with a real link: the title and the footer's
// "show more" name the article's readable address, so search engines follow them and a person can open one in a new
// tab, while an ordinary click still opens the article in place without loading a new page (WL175).
// Connects a disposable visitor-readable dataset, the card list, the server's article address check and new tabs.
// Reads the site's browsing policy without changing it, and removes its dataset whether the case passes or fails.
import { test, expect, type APIRequestContext } from '@playwright/test';
import { postJsonWithCsrf } from '../helpers/image-first-article';
import { openArticleDisclosure } from '../helpers/article-disclosures';
import { solidPng } from '../helpers/solid-png';
import { login, loadCredentials } from '../helpers/auth';
import { saveCardVisibilityWithFreshRevisions } from '../helpers/appearance-revisions';
import { closeActiveFilterbarIfOpen } from '../helpers/filterbar';
import { buildTempDatasetName, createTempDataset, cleanupDatasetViaRequest, openTempDataset, openTempDatasetRowArticle } from '../helpers/temp-dataset';

test.use({ storageState: { cookies: [], origins: [] } });

const ROWS = [
  { title: 'Aurora cabin', words: 'aurora-cabin' },
  { title: 'Birch sauna', words: 'birch-sauna' },
];
const ARTICLE_VIEW_RIGHT = '/ui/view/article_view';

test('a visitor\'s card titles and show-more links are real links to the article, opened in place on a click', async ({ page, browser, playwright }, info) => {
  test.setTimeout(180_000);
  const modes = await (await page.request.get('/api/auth-modes')).json();
  test.skip(Boolean(modes.login_required_for_browse), 'Visitors cannot browse this installation; this proof never changes that.');
  test.skip(!(modes.guest_ui_endpoints || []).includes(ARTICLE_VIEW_RIGHT), 'Visitors may not open articles on this installation.');
  const fresh = { baseURL: info.project.use.baseURL, ignoreHTTPSErrors: true, extraHTTPHeaders: info.project.use.extraHTTPHeaders,
    viewport: info.project.use.viewport, storageState: { cookies: [], origins: [] } };
  const owner = await browser.newContext(fresh);
  const dataset = buildTempDatasetName('e2e_card_links');
  let cleanupRequest: APIRequestContext | undefined;
  let created = false;
  try {
    const ownerPage = await owner.newPage();
    await login(ownerPage, loadCredentials());
    cleanupRequest = await playwright.request.newContext({ ...fresh, storageState: await owner.storageState() });
    await createTempDataset(ownerPage, {
      datasetName: dataset, grantGuestsRead: true, grantUsersRead: false,
      columns: { id: 'SERIAL', title: 'TEXT', description: 'TEXT' },
      seedRows: ROWS.map(row => ({ title: row.title, description: `About ${row.title}` })),
    });
    created = true;

    await page.goto(`/${dataset}?view=card`);
    const titles = page.locator(`#${dataset}_card_view_container .card [data-testid="card-item-header"]`);
    await expect(titles).toHaveCount(ROWS.length, { timeout: 30_000 });

    // Each title and footer link names the article's readable address: the dataset, the row and the title's words,
    // without the list's view, filters or a pinned presentation (the plain address opens the default one).
    const addresses = new Map<string, string>();
    for (const [index, row] of ROWS.entries()) {
      const card = page.locator(`#${dataset}_card_view_container .card[data-id="${index + 1}"]`);
      const title = card.locator('[data-testid="card-item-header"]');
      await expect(title).toHaveText(row.title);
      expect(await title.evaluate(element => element.tagName)).toBe('A');
      const href = await title.getAttribute('href');
      expect(href).toBe(`/${dataset}/${index + 1}-${row.words}`);
      await expect(card.locator('.card_footer > a.card_footer_show_more')).toHaveAttribute('href', href!);
      addresses.set(row.title, href!);
    }

    // The server takes each link address as the article's own: no redirect to another address.
    for (const href of addresses.values()) {
      const answer = await page.request.get(href, { maxRedirects: 0 });
      expect(answer.status(), href).toBe(200);
    }

    // The dataset tabs above the list, where this installation shows them, are links to the datasets too.
    for (const tab of await page.locator('.hero-dataset-tabs__button[data-dataset]').all()) {
      expect(await tab.evaluate(element => element.tagName)).toBe('A');
      await expect(tab).toHaveAttribute('href', /^\/[^/?#]+$/);
    }

    // Ctrl+click leaves the link to the browser: the article opens in a new tab and this page stays on the list.
    const listAddress = page.url();
    const [newTab] = await Promise.all([
      page.context().waitForEvent('page'),
      titles.filter({ hasText: ROWS[1].title }).click({ modifiers: ['Control'] }),
    ]);
    // A new tab starts blank and then loads the link's address.
    await newTab.waitForURL(url => url.pathname === addresses.get(ROWS[1].title), { timeout: 30_000 });
    await newTab.close();
    expect(page.url()).toBe(listAddress);
    await expect(page.locator('[data-testid="big-card-container"]:visible')).toHaveCount(0);

    // An ordinary click opens the article in the same document: nothing reloads.
    await page.evaluate(() => { (window as unknown as { __c35SameDocument: boolean }).__c35SameDocument = true; });
    await titles.filter({ hasText: ROWS[0].title }).click();
    await expect(page.locator('[data-testid="big-card-container"]:visible').first()).toBeVisible({ timeout: 30_000 });
    await expect(page).toHaveURL(new RegExp(`/${dataset}/1(?:[-?#]|$)`));
    expect(await page.evaluate(() => (window as unknown as { __c35SameDocument?: boolean }).__c35SameDocument)).toBe(true);

    // A page opened in an explicit language keeps it in the links it writes, when the site offers that language.
    await page.goto(`/${dataset}?view=card&lang=en`);
    await expect(titles).toHaveCount(ROWS.length, { timeout: 30_000 });
    if ((await page.evaluate(() => document.documentElement.lang)).startsWith('en')) {
      await expect(page.locator(`#${dataset}_card_view_container .card[data-id="1"] [data-testid="card-item-header"]`))
        .toHaveAttribute('href', `/${dataset}/1-${ROWS[0].words}?lang=en`);
    } else {
      info.annotations.push({ type: 'skip-part', description: 'English is not an enabled language here.' });
    }
  } finally {
    try {
      if (created && cleanupRequest) await cleanupDatasetViaRequest(cleanupRequest, dataset);
    } finally {
      await cleanupRequest?.dispose();
      await owner.close();
    }
  }
});

for (const theme of ['light', 'dark'] as const) {
  test('Finnish source lists in cards and article details, ' + theme, async ({ page, context }, info) => {
    test.setTimeout(150_000);
    await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light', reducedMotion: 'reduce' });
    await context.route(url => url.pathname === '/api/user-visual-preference', route =>
      route.fulfill({ json: { configured: true, revision: 1, theme_mode: theme } }));
    await context.addInitScript(value => {
      localStorage.setItem('theme', value);
      localStorage.setItem('chosen_language', 'fi');
    }, theme);
    await login(page, loadCredentials());
    const dataset = buildTempDatasetName('e2e_card_sources');
    const raw = 'Saariston linnusto · https://www.example.org/linnut?vuosi=2026\n'
      + '[Havaintopaikat](https://kartta.example.com/rannikko)\nVesinäytteet — https://example.net/vesi';
    await createTempDataset(page, { datasetName: dataset, columns: { id: 'SERIAL', e2e_title: 'TEXT', e2e_sources: 'TEXT' },
      seedRows: [{ e2e_title: 'Kevät saaristossa', e2e_sources: raw }] });
    try {
      const enabled = await postJsonWithCsrf(page, '/api/asset-linking/images/enable', {
        parent_table: dataset, max_file_size_mb: 10,
      });
      expect(enabled.status, enabled.body).toBe(201);
      await saveCardVisibilityWithFreshRevisions(page.request, dataset, current => ({
        columns: current.columns.map(column => {
          if (column.column_name === 'e2e_title') return { ...column, card_element: 'header', show_value_on_card: true };
          if (column.column_name === 'e2e_sources') return { ...column, card_element: 'details', show_value_on_card: true };
          return column;
        }),
      }));
      for (const width of [1440, 390]) {
        await page.setViewportSize({ width, height: 980 });
        await openTempDataset(page, dataset, 'card');
        await closeActiveFilterbarIfOpen(page);
        const menu = page.locator('[data-navbar-menu-button="true"][aria-expanded="true"]:visible').first();
        if (width === 390 && await menu.isVisible()) await menu.click();
        await expect(page.locator('html')).toHaveAttribute('lang', 'fi');
        await expect(page.locator('body')).toHaveClass(new RegExp(theme + '-mode'));
        const compact = page.locator('#' + dataset + '_card_view_container .http-link-list--compact').first();
        await expect(compact.locator('a')).toHaveCount(0);
        await expect(compact.locator('li > span')).toHaveText(['Saariston linnusto', 'Havaintopaikat', 'Vesinäytteet']);
        await expect(compact.locator('.http-link-list__host')).toHaveCount(0);
        await compact.scrollIntoViewIfNeeded();
        await page.evaluate(() => document.fonts.ready.then(() => undefined));
        const lines = await compact.evaluate(el => {
          const field = el.parentElement!;
          return field.clientHeight / parseFloat(getComputedStyle(field).lineHeight);
        });
        expect(lines).toBeGreaterThan(0);
        console.log('Compact preview', theme, width, lines);
        await expect(compact.locator('li + li').first()).toHaveCSS('display', 'inline');
        expect(lines).toBeLessThanOrEqual(2.05);
        await page.screenshot({ animations: 'disabled', path: info.outputPath('card-' + width + '-' + theme + '.png') });
        await openTempDatasetRowArticle(page, dataset, 1);
        await closeActiveFilterbarIfOpen(page);
        const section = page.getByTestId('big-card-container').locator('.row_article_details_section:visible');
        const toggle = section.locator('.row_article_disclosure_header');
        if (await toggle.getAttribute('aria-expanded') === 'false') await toggle.click();
        const field = section.locator('.big_card_detail_value[data-column="e2e_sources"]');
        await expect(field).toHaveAttribute('data-raw-value', raw);
        await expect(field.getByRole('listitem')).toHaveCount(3);
        await expect(field.locator('.http-link-list__host')).toHaveText(['example.org', 'kartta.example.com', 'example.net']);
        const links = field.getByRole('link');
        await links.first().focus();
        await page.keyboard.press('Tab');
        await expect(links.nth(1)).toBeFocused();
        await expect(links.nth(1)).toHaveCSS('outline-style', 'solid');
        await page.screenshot({ animations: 'disabled', path: info.outputPath('article-' + width + '-' + theme + '.png') });
      }
      await openArticleDisclosure(page, 'images');
      await page.locator('.big_card_image_gallery input[type="file"]').first().setInputFiles({
        name: 'island.png', mimeType: 'image/png', buffer: solidPng(320, 180),
      });
      await expect(page.locator('[data-testid^="big-card-image-thumb-"]').first()).toBeVisible({ timeout: 15_000 });
      await page.goto('/' + dataset + '/1?view=image_first_view&lang=fi');
      const imageDetails = page.getByTestId('image-first-view').locator('.row_article_details_section');
      await expect(imageDetails).toBeAttached({ timeout: 15_000 });
      const header = imageDetails.locator('.row_article_disclosure_header');
      if (await header.getAttribute('aria-expanded') === 'false') await header.click();
      await expect(imageDetails.locator('.http-link-list__host')).toHaveText(['example.org', 'kartta.example.com', 'example.net']);
      await imageDetails.locator('.http-link-list').scrollIntoViewIfNeeded();
      await page.screenshot({ animations: 'disabled', path: info.outputPath('image-first-390-' + theme + '.png') });
    } finally { await cleanupDatasetViaRequest(page.request, dataset); }
  });
}

test('Tab skips clipped sources in a two-line card preview', async ({ page }) => {
  test.setTimeout(120_000);
  await login(page, loadCredentials());
  const dataset = buildTempDatasetName('e2e_card_tab');
  const raw = Array.from({ length: 18 }, (_, i) =>
    'Saariston havaintoasema ' + (i + 1) + ' · https://example.org/' + i).join('\n');
  await createTempDataset(page, { datasetName: dataset, columns: { id: 'SERIAL', e2e_sources: 'TEXT' },
    seedRows: [{ e2e_sources: raw }] });
  try {
    await saveCardVisibilityWithFreshRevisions(page.request, dataset, current => ({
      columns: current.columns.map(column => column.column_name === 'e2e_sources'
        ? { ...column, card_element: 'details', show_value_on_card: true, card_links_clickable: true } : column),
    }));
    const failures: string[] = [];
    for (const width of [390, 1440]) {
      await page.setViewportSize({ width, height: 980 });
      await openTempDataset(page, dataset, 'card');
      await closeActiveFilterbarIfOpen(page);
      const menu = page.locator('[data-navbar-menu-button="true"][aria-expanded="true"]:visible').first();
      if (width === 390 && await menu.isVisible()) await menu.click();
      const list = page.locator('#' + dataset + '_card_view_container .http-link-list--compact').first();
      await expect(list.locator('a')).toHaveCount(18);
      await list.scrollIntoViewIfNeeded();
      await page.evaluate(() => document.fonts.ready.then(() => undefined));
      const height = await list.evaluate(el => {
        const field = el.parentElement!;
        return field.clientHeight / parseFloat(getComputedStyle(field).lineHeight);
      });
      expect(height).toBeCloseTo(2, 1);
      const links = list.locator('a');
      await links.first().focus();
      let visited = 0;
      for (; visited <= 18; visited++) {
        const result = await list.evaluate(el => {
          const active = document.activeElement;
          if (!active || !el.contains(active)) return 'outside';
          const box = el.parentElement!.getBoundingClientRect();
          return Array.from(active.getClientRects()).every(rect =>
            rect.top >= box.top - 1 && rect.bottom <= box.bottom + 1
            && rect.left >= box.left - 1 && rect.right <= box.right + 1)
            && el.parentElement!.scrollTop === 0 ? 'visible' : 'clipped';
        });
        if (result === 'outside') break;
        if (result === 'clipped') failures.push(width + 'px link ' + (visited + 1));
        await page.keyboard.press('Tab');
      }
      console.log('Card Tab', width, { height, visited, failures });
      expect(visited).toBeGreaterThan(0);
      expect(visited).toBeLessThanOrEqual(18);
    }
    expect(failures).toEqual([]);
  } finally { await cleanupDatasetViaRequest(page.request, dataset); }
});
