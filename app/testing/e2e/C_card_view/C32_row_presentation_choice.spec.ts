import { openArticleDisclosure } from '../helpers/article-disclosures';
// C32_row_presentation_choice.spec.ts
// Proves the view picker's Article split button: Article, image-first (IFAV) and Page-sized image-first.
// Connects a disposable dataset, the real first listed row, history, themes and a touch phone context.
// Removes its dataset after each case and previews themes only inside the test page.
import { test as base, expect, type Locator, type Page, type TestInfo } from '@playwright/test';
import { login, loadCredentials, loadUserCredentials } from '../helpers/auth';
import { buildTempDatasetName, createTempDataset, cleanupDatasetViaRequest, openTempDatasetRowArticle } from '../helpers/temp-dataset';
import { closeArticleToCardView, configureArticleFieldRoles, postJsonWithCsrf } from '../helpers/image-first-article';
import { getActiveDatasetContainer } from '../helpers/active-dataset';
import { closeActiveFilterbarIfOpen, revealActiveFilterbarSection, waitForActiveFilterbarLayout } from '../helpers/filterbar';
import { listRegisteredTestArtifacts } from '../helpers/test-artifact-run-registry';
import { ROW_OPENING_PATH, saveSiteSortDefault, setRowOpeningOverride } from '../helpers/row-opening-override';
import { solidPng } from '../helpers/solid-png';

type Fixture = { dataset: string; listURL: string };
const FIRST = 'Row presentation first';
const SECOND = 'Row presentation second';
const IFAV = '[data-testid="image-first-view"]';
const PAGE = '.image_first_page_view';
// IFAV closes from the dialog's corner close; Page from its own top bar, which replaces it (owner K65, 4.12.2026).
const CLOSE = '.image_first_view_modal :is([data-testid="modal-close-button"], [data-testid="row-article-page-topbar-close"]):visible';
const MENU = '[data-testid="row-presentation-menu"]';
const option = (viewKey: string) => `[data-testid="row-presentation-menu-option-${viewKey}"]`;

const test = base.extend<{ fixture: Fixture }>({
  fixture: async ({ page }, use, info) => {
    // Limit fixture creation to the intended viewport(s) for each proof.
    const projects = /^R[679] /.test(info.title) ? ['desktop-card', 'mobile-card']
      : info.title.startsWith('R2 ') ? ['mobile-card'] : ['desktop-card'];
    test.skip(!projects.includes(info.project.name), 'Only the requested projects create fixtures');
    await login(page, loadCredentials());
    const dataset = buildTempDatasetName('e2e_row_presentation');
    await createTempDataset(page, { datasetName: dataset, grantUsersRead: true,
      columns: { id: 'SERIAL', title: 'TEXT', description: 'TEXT', e2e_detail_note: 'TEXT' },
      seedRows: [{ title: FIRST, description: 'Has a photo', e2e_detail_note: 'First details' },
        { title: SECOND, description: 'Text only', e2e_detail_note: 'Second details' }] });
    try {
      await configureArticleFieldRoles(page, dataset, 'e2e_detail_note');
      // Isolate these examples from the installation's administrator-selected default.
      await setRowOpeningOverride(page, dataset, 'article_view');
      const enabled = await postJsonWithCsrf(page, '/api/asset-linking/images/enable', { parent_table: dataset, max_file_size_mb: 10 });
      expect(enabled.status, enabled.body).toBe(201);
      await openTempDatasetRowArticle(page, dataset, 1);
      await openArticleDisclosure(page, 'images');
      await page.locator('.big_card_image_gallery input[type="file"]').first()
        .setInputFiles({ name: 'row-presentation.png', mimeType: 'image/png', buffer: solidPng(480, 320) });
      await expect(page.locator('[data-testid^="big-card-image-thumb-"]').first()).toBeVisible();
      expect(await page.evaluate(() => JSON.parse(sessionStorage.getItem('user_permissions') || '[]')),
        'The administrator must hold the global Page right, as in production').toContain('/ui/view/image_first_page_view');
      const articleURL = new URL(page.url());
      const path = articleURL.origin + articleURL.pathname.replace(/\/1(?:-[^/]*)?\/?$/, '');
      await closeClassicArticle(page, info.project.name === 'mobile-card');
      // An explicit order makes "the first listed row" deterministic.
      await use({ dataset, listURL: `${path}?view=card&sort_column=id&sort_order=asc` });
    } finally {
      await cleanupDatasetViaRequest(page.request, dataset);
      const child = dataset + '_assets';
      if (listRegisteredTestArtifacts().some(item => item.kind === 'dataset' && item.name === child && item.status === 'confirmed')) {
        await cleanupDatasetViaRequest(page.request, child);
      }
    }
  },
});
test.describe.configure({ timeout: 180_000 });

/** The phone returns through history; its compact bar has no desktop article close (C29). */
async function closeClassicArticle(page: Page, phone: boolean) {
  if (!phone) return closeArticleToCardView(page);
  await page.goBack();
  await expect(page.locator('[data-testid="big-card-container"]:visible')).toHaveCount(0, { timeout: 10_000 });
}

/** Reveals the Views section (opening the phone panel when needed) and returns the split's halves. */
async function split(page: Page) {
  const parts = await getActiveDatasetContainer(page);
  await revealActiveFilterbarSection(page, 'views', parts);
  const primary = parts.locator('[data-testid="view-btn-article_view"]:visible').first();
  const toggle = parts.locator('[data-testid="row-presentation-toggle"]:visible').first();
  await expect(primary).toBeVisible(); await expect(toggle).toBeVisible();
  return { primary, toggle };
}
async function press(locator: Locator, touch: boolean) {
  if (touch) await locator.tap(); else await locator.click();
}
/** Chooses a presentation and proves the caption, the check mark and their shared label. */
async function choose(page: Page, viewKey: string, touch: boolean, info?: TestInfo, shot = '') {
  const { primary, toggle } = await split(page);
  await press(toggle, touch);
  const menu = page.locator(MENU);
  await expect(menu).toBeVisible();
  await expect(toggle).toHaveAttribute('aria-expanded', 'true');
  const box = await menu.boundingBox(); const viewport = page.viewportSize()!;
  expect(box).not.toBeNull();
  expect(box!.x).toBeGreaterThanOrEqual(0); expect(box!.x + box!.width).toBeLessThanOrEqual(viewport.width + 1);
  expect(box!.y).toBeGreaterThanOrEqual(0); expect(box!.y + box!.height).toBeLessThanOrEqual(viewport.height + 1);
  for (const item of await menu.locator('[role="menuitemradio"]').all()) {
    expect((await item.boundingBox())!.height).toBeGreaterThanOrEqual(43.5);
  }
  if (info && shot) await page.screenshot({ path: info.outputPath(`${shot}-menu.png`) });
  const label = (await page.locator(`${option(viewKey)} .anchored-action-menu__label`).textContent())!.trim();
  await press(page.locator(option(viewKey)), touch);
  await expect(menu).toHaveCount(0);
  await expect(primary).toHaveAttribute('data-presentation', viewKey);
  await expect(primary).toHaveText(label);
  return { primary, label };
}
async function expectChecked(page: Page, viewKey: string, touch: boolean) {
  const { toggle } = await split(page);
  await press(toggle, touch);
  await expect(page.locator(`${MENU} [aria-checked="true"]`)).toHaveCount(1);
  await expect(page.locator(option(viewKey))).toHaveAttribute('aria-checked', 'true');
  await page.keyboard.press('Escape');
  await expect(page.locator(MENU)).toHaveCount(0);
}
async function expectOpen(page: Page, selector: string, title: string, rowId: number, view: string) {
  await expect(page.locator(selector)).toBeVisible();
  await expect(page.locator(`${selector} .image_first_view_article_content`)).toContainText(title);
  await expect(page).toHaveURL(new RegExp(`/${rowId}(?:-[^/?]*)?\\?.*view=${view}`));
}

/** The three presentations on the first listed row, with Close, Escape, Back, Forward and reload. */
async function provePresentations(page: Page, fixture: Fixture, touch: boolean, info: TestInfo) {
  await page.goto(fixture.listURL, { waitUntil: 'domcontentloaded' });
  const { primary } = await split(page);
  await expect(primary).toHaveAttribute('data-presentation', 'article_view');
  await expectChecked(page, 'inherit', touch);

  await choose(page, 'image_first_view', touch, info, `${info.project.name}-ifav`);
  await expectOpen(page, IFAV, FIRST, 1, 'image_first_view');
  await expect(page.locator(`${IFAV} .row_article_image_first_stage`)).toBeVisible();
  await page.screenshot({ path: info.outputPath(`${info.project.name}-ifav.png`) });
  await press(page.locator(CLOSE), touch);
  await expect(page.locator(IFAV)).toHaveCount(0);
  await expect(page).toHaveURL(/view=card/);
  // The modal returns focus to the split's primary button, which was focused when the choice was made.
  if (!touch) await expect.soft(page.locator('[data-testid="view-btn-article_view"]:visible').first()).toBeFocused();
  await expectChecked(page, 'image_first_view', touch);

  // The primary now opens the chosen presentation; history keeps it.
  await press((await split(page)).primary, touch);
  await expectOpen(page, IFAV, FIRST, 1, 'image_first_view');
  await page.goBack(); await expect(page.locator(IFAV)).toHaveCount(0);
  await page.goForward(); await expectOpen(page, IFAV, FIRST, 1, 'image_first_view');
  await page.reload(); await expectOpen(page, IFAV, FIRST, 1, 'image_first_view');
  await page.keyboard.press('Escape'); await expect(page.locator(IFAV)).toHaveCount(0);

  await choose(page, 'image_first_page_view', touch, info, `${info.project.name}-page`);
  await expectOpen(page, PAGE, FIRST, 1, 'image_first_page_view');
  await page.screenshot({ path: info.outputPath(`${info.project.name}-page.png`) });
  await page.goBack(); await expect(page.locator(PAGE)).toHaveCount(0);

  await choose(page, 'article_view', touch);
  const article = page.locator('[data-testid="big-card-container"]:visible').first();
  await expect(article).toContainText(FIRST);
  await page.screenshot({ path: info.outputPath(`${info.project.name}-article.png`) });
  await closeClassicArticle(page, touch);
  if (touch) await expect(page).toHaveURL(/view=card/);
}

test('R1 desktop: Article, IFAV and Page open the first listed row and return', async ({ page, fixture }, info) => {
  test.skip(info.project.name !== 'desktop-card', 'Desktop proof');
  await provePresentations(page, fixture, false, info);
  // Keyboard: Enter opens the menu, arrows move, Escape returns focus to the chevron.
  const { toggle } = await split(page);
  await toggle.focus(); await page.keyboard.press('ArrowDown');
  await expect(page.locator(option('article_view'))).toBeFocused();
  await page.keyboard.press('ArrowDown'); await expect(page.locator(option('image_first_view'))).toBeFocused();
  await page.keyboard.press('Escape'); await expect(toggle).toBeFocused();
});

test('R2 phone with touch: the same three presentations by tapping', async ({ browser, page, fixture }, info) => {
  test.skip(info.project.name !== 'mobile-card', 'Phone proof');
  const context = await browser.newContext({ baseURL: fixture.listURL, ignoreHTTPSErrors: true, hasTouch: true, isMobile: true,
    viewport: { width: 375, height: 667 }, storageState: await page.context().storageState() });
  try {
    const phone = await context.newPage();
    await provePresentations(phone, fixture, true, info);
    expect(await phone.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  } finally { await context.close(); }
});

test('R3 the open article row wins; a photo-less row opens text-only IFAV through reload and Forward', async ({ page, fixture }, info) => {
  test.skip(info.project.name !== 'desktop-card', 'Desktop history proof');
  await page.goto(fixture.listURL, { waitUntil: 'domcontentloaded' });
  const cards = page.locator(`#${fixture.dataset}_card_view_container .card:visible`);
  await expect(cards.first()).toContainText(FIRST);
  // A search alone leaves no article open and can still return row 1. Open row 2
  // through its real card header before asking either presentation to keep it.
  await cards.locator('[data-testid="card-item-header"]').filter({ hasText: SECOND }).click();
  const article = page.locator(`#${fixture.dataset}_article_view_container [data-testid="big-card-container"]:visible`);
  await expect(article).toContainText(SECOND);
  await expect(page).toHaveURL(/\/2(?:-[^/?]*)?\?.*view=article_view/);
  await choose(page, 'image_first_view', false);
  await expectOpen(page, IFAV, SECOND, 2, 'image_first_view');
  await expect(page.locator(`${IFAV}.image_first_view--text-only`)).toBeVisible();
  await expect(page.locator(`${IFAV} img, ${IFAV} .row_article_image_first_stage`)).toHaveCount(0);
  await page.reload(); await expect(page.locator(`${IFAV}.image_first_view--text-only`)).toContainText(SECOND);
  await page.goBack(); await expect(page.locator(IFAV)).toHaveCount(0);
  await page.goForward(); await expect(page.locator(`${IFAV}.image_first_view--text-only`)).toContainText(SECOND);
  await page.locator(CLOSE).click(); await expect(page.locator(IFAV)).toHaveCount(0);

  // The IFAV choice is remembered for ordinary card opens. Explicitly choose
  // Article through the menu before proving that Page keeps the open second row.
  await choose(page, 'article_view', false);
  await openTempDatasetRowArticle(page, fixture.dataset, 2);
  await expect(article).toContainText(SECOND);
  await choose(page, 'image_first_page_view', false);
  await expectOpen(page, PAGE, SECOND, 2, 'image_first_page_view');
  await page.locator(CLOSE).click(); await expect(page.locator(PAGE)).toHaveCount(0);
  await expect(page.locator('[data-testid="big-card-container"]:visible').first()).toContainText(SECOND);
});

test('R6 table default, per-tab choice, pinned link and reset all target the right row', async ({ page, fixture }) => {
  const path = ROW_OPENING_PATH;
  const publicSettings = await page.request.get('/api/site-presentation-settings', {
    headers: { 'X-Filterest-Appearance': 'row-presentation' },
  });
  expect(publicSettings.ok()).toBe(true);
  const siteDefault = (await publicSettings.json()).defaults[path];
  expect(['article_view', 'image_first_view', 'image_first_page_view']).toContain(siteDefault);
  // Keep the table override distinct so resetting it proves site-default inheritance.
  const override = siteDefault === 'image_first_page_view' ? 'image_first_view' : 'image_first_page_view';
  const selector = override === 'image_first_page_view' ? PAGE : IFAV;
  await setRowOpeningOverride(page, fixture.dataset, override);
  await page.goto(fixture.listURL);
  const { primary } = await split(page);
  await expect(primary).toHaveAttribute('data-presentation', override);
  const openSecondRow = async () => {
    // split() opens the phone's panel over the cards. Close it with the real
    // control before clicking the title; never force a click through the panel.
    await closeActiveFilterbarIfOpen(page);
    await page.locator(`#${fixture.dataset}_card_view_container [data-testid="card-item-header"]:visible`)
      .filter({ hasText: SECOND }).click();
  };
  await openSecondRow();
  await expectOpen(page, selector, SECOND, 2, override);
  const pinnedPage = page.url();
  await page.locator(CLOSE).click();

  await choose(page, 'article_view', false);
  await page.goto(fixture.listURL);
  await openSecondRow();
  await expect(page.locator('[data-testid="big-card-container"]:visible').first()).toContainText(SECOND);
  await page.goto(pinnedPage);
  await expectOpen(page, selector, SECOND, 2, override);
  await page.goto(fixture.listURL);
  const parts = await split(page);
  await expect(parts.primary).toHaveAttribute('data-presentation', 'article_view');
  await parts.toggle.click();
  await page.locator(option('inherit')).click();
  await expectOpen(page, selector, FIRST, 1, override);
  expect(await page.evaluate(key => sessionStorage.getItem(key), fixture.dataset + '_row_presentation')).toBeNull();

  await setRowOpeningOverride(page, fixture.dataset, null);
  await page.goto(fixture.listURL);
  await expect((await split(page)).primary).toHaveAttribute('data-presentation', siteDefault);
});

/** The card titles in the order the list shows them. */
const listedTitles = (page: Page, dataset: string) => page
  .locator(`#${dataset}_card_view_container [data-testid="card-item-header"]:visible`).allTextContents();

test('R8 a plain row address opens the table default Page cold and keeps its row', async ({ page, fixture }, info) => {
  test.skip(info.project.name !== 'desktop-card', 'Desktop proof');
  // Links from the plain article index, the sitemap and search engines name only
  // the row. The list loading behind the article used to replace that address
  // with the list's own before the image-first article could open (9.6.12).
  await setRowOpeningOverride(page, fixture.dataset, 'image_first_page_view');
  const listPath = new URL(fixture.listURL).pathname;
  await page.goto(`${listPath}/1-row-presentation-first`);
  await expectOpen(page, PAGE, FIRST, 1, 'image_first_page_view');
  // The browser tab, and what a search engine reads after rendering, name the article.
  await expect(page).toHaveTitle(new RegExp(`^${FIRST}`));
  await page.locator(CLOSE).click();
  await expect(page).toHaveURL(new RegExp(`${listPath}\\?(?:.*&)?view=card`));
  await expect(page).not.toHaveTitle(new RegExp(`^${FIRST}`));

  // The sitemap's own form names a language; it opens the same way and keeps it.
  await page.goto(`${listPath}/2-row-presentation-second?lang=en`);
  await expectOpen(page, PAGE, SECOND, 2, 'image_first_page_view');
  await expect(page).toHaveURL(/[?&]lang=en(?:&|$)/);
});

test('R9 a saved default sort neither replaces a plain row address nor is lost when its article closes', async ({ page, fixture }) => {
  // Runs at desktop and phone widths: the list behind the article builds its sort control at both.
  await setRowOpeningOverride(page, fixture.dataset, 'image_first_page_view');
  // Newest first is the list's own order; only the saved default (oldest first) lists the first row first.
  await saveSiteSortDefault(page, fixture.dataset, '__newest:ASC');
  // A first visit: nothing this browser stored says a sort was already chosen.
  await page.evaluate(() => { localStorage.clear(); sessionStorage.clear(); });
  const listPath = new URL(fixture.listURL).pathname;
  await page.goto(`${listPath}/1-row-presentation-first`);
  await expectOpen(page, PAGE, FIRST, 1, 'image_first_page_view');
  await page.locator(CLOSE).click();
  await expect(page.locator(PAGE)).toHaveCount(0);
  // The list has its entry back: the saved default arrives now, in the address and in the rows.
  await expect(page).toHaveURL(new RegExp(`${listPath}\\?(?=.*view=card)(?=.*sort_column=__newest)(?=.*sort_order=ASC)`));
  await expect.poll(() => listedTitles(page, fixture.dataset)).toEqual([FIRST, SECOND]);
});

test('R10 a row address keeps the list view and the search it names behind its article', async ({ page, fixture }, info) => {
  test.skip(info.project.name !== 'desktop-card', 'Desktop proof');
  await setRowOpeningOverride(page, fixture.dataset, 'image_first_page_view');
  const listPath = new URL(fixture.listURL).pathname;
  const parts = page.locator(`#${fixture.dataset}_container .tab_parts_container`);

  await page.goto(`${listPath}/1-row-presentation-first?view=table`);
  await expectOpen(page, PAGE, FIRST, 1, 'image_first_page_view');
  await expect(parts).toHaveAttribute('data-view', 'table');
  await page.locator(CLOSE).click();
  await expect(page).toHaveURL(new RegExp(`${listPath}\\?(?:.*&)?view=table`));
  await expect(parts).toHaveAttribute('data-view', 'table');

  await page.goto(`${listPath}/2-row-presentation-second?search=presentation`);
  await expectOpen(page, PAGE, SECOND, 2, 'image_first_page_view');
  await expect(page).toHaveURL(/[?&]search=presentation(?:&|$)/);
  await page.locator(CLOSE).click();
  await expect(page).toHaveURL(new RegExp(`${listPath}\\?(?=.*search=presentation)(?=.*view=card)`));
});

test('R4 light and dark themes with the opposite system theme', async ({ page, fixture }, info) => {
  let activeTheme: 'light' | 'dark' = 'light';
  await page.route(url => url.pathname === '/api/user-visual-preference', route =>
    route.request().method() === 'GET'
      ? route.fulfill({ json: { configured: true, theme_mode: activeTheme, revision: 1 } })
      : route.continue());
  for (const theme of ['light', 'dark'] as const) {
    activeTheme = theme;
    await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light', reducedMotion: 'reduce' });
    await page.goto(fixture.listURL, { waitUntil: 'domcontentloaded' });
    await expect(page.locator('body')).toHaveClass(new RegExp(`\\b${theme}-mode\\b`));
    const { toggle } = await split(page);
    await toggle.click();
    const colors = await page.locator(MENU).evaluate(node => {
      const style = getComputedStyle(node); return { color: style.color, background: style.backgroundColor };
    });
    expect(colors.color).not.toBe(colors.background);
    await page.screenshot({ path: info.outputPath(`${info.project.name}-${theme}-menu.png`) });
    await page.locator(option('image_first_page_view')).click();
    await expectOpen(page, PAGE, FIRST, 1, 'image_first_page_view');
    await page.screenshot({ path: info.outputPath(`${info.project.name}-${theme}-page.png`) });
    await page.keyboard.press('Escape'); await expect(page.locator(PAGE)).toHaveCount(0);
  }
});

test('R5 a reader without the Page right is never offered Page', async ({ browser, fixture }, info) => {
  test.skip(info.project.name !== 'desktop-card', 'Desktop permission proof');
  const context = await browser.newContext({ baseURL: fixture.listURL, ignoreHTTPSErrors: true, storageState: { cookies: [], origins: [] } });
  try {
    const reader = await context.newPage(); await login(reader, loadUserCredentials());
    const rights: string[] = await reader.evaluate(() => JSON.parse(sessionStorage.getItem('user_permissions') || '[]'));
    test.skip(rights.includes('/ui/view/image_first_page_view'), 'This installation grants readers Page; no denial to prove');
    await reader.goto(fixture.listURL, { waitUntil: 'domcontentloaded' });
    await expect(reader.locator(`[id$="_tab_parts_container"]:visible`).first()).toBeVisible();
    // Readers without the view-style right have no picker at all; with it, the menu omits Page.
    const parts = await getActiveDatasetContainer(reader);
    await waitForActiveFilterbarLayout(reader, parts, { allowMissingPanel: true });
    const toggle = parts.getByTestId('row-presentation-toggle');
    const grant = await reader.request.get('/api/check-table-right', {
      params: { route: '/ui/table-view-style-buttons', dataset: fixture.dataset },
    });
    expect(grant.ok()).toBe(true);
    const mayChoose = (await grant.json()).allowed && rights.includes('/ui/view/article_view');
    if (mayChoose) {
      await revealActiveFilterbarSection(reader, 'views', parts);
      await toggle.first().click();
      await expect(reader.locator(MENU)).toBeVisible();
      await expect(reader.locator(option('image_first_page_view'))).toHaveCount(0);
    } else {
      await expect(toggle).toHaveCount(0);
    }
    await expect(reader.locator(PAGE)).toHaveCount(0);
    await info.attach('R5-reader-picker', { body: (await toggle.count()) ? 'picker shown without Page' : 'no picker', contentType: 'text/plain' });
  } finally { await context.close(); }
});

test('R7 #997 card photo and Page chooser share the application blur from open to close', async ({ browser, page: originalPage, fixture }, info) => {
  const touch = info.project.name === 'mobile-card';
  // This project's default changes the viewport only. Real taps need a touch-enabled context.
  const phone = touch ? await browser.newContext({
    baseURL: fixture.listURL, ignoreHTTPSErrors: true, hasTouch: true, isMobile: true,
    viewport: originalPage.viewportSize()!, storageState: await originalPage.context().storageState(),
  }) : undefined;
  try {
    const page = phone ? await phone.newPage() : originalPage;
    await page.goto(fixture.listURL, { waitUntil: 'domcontentloaded' });
    const overlay = page.locator('#custom_modal_overlay');
    const photo = page.locator(`#${fixture.dataset}_card_view_container .card[data-id="1"] .card_image [data-image-first-src][role="button"]`);

    for (const view of ['image_first_view', 'image_first_page_view'] as const) {
      if (view === 'image_first_view' && !touch) {
        await press(photo, touch);
      } else {
        await choose(page, view, touch);
      }
      await expectOpen(page, view === 'image_first_view' ? `${IFAV}:not(${PAGE})` : PAGE, FIRST, 1, view);
      await expect.poll(() => overlay.evaluate(node => {
        const style = getComputedStyle(node);
        return { radius: style.getPropertyValue('--image-first-application-blur').trim(), filter: style.backdropFilter };
      })).toEqual({ radius: '48px', filter: 'blur(48px)' });

      await press(page.locator(CLOSE), touch);
      await expect(overlay).toBeHidden();
      await expect(overlay).toHaveCSS('backdrop-filter', 'none');
      await expect(page).toHaveURL(url => url.pathname === new URL(fixture.listURL).pathname && url.searchParams.get('view') === 'card');
      await expect(photo).toBeVisible();
    }
  } finally { await phone?.close(); }
});
