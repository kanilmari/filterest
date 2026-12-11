// T25_every_page_article_buttons.spec.ts
// Proves the every-page article placement on a dataset page while Home is turned off.
// Connects a disposable dataset row, a versioned administrator save, the dataset top bar and the side menu.
// Restores the Home switches and article list through the shared Home snapshot before deleting the owned dataset.
import { expect, test, type APIRequestContext, type BrowserContext, type Locator, type Page } from '@playwright/test';
import { waitForVisiblePageReady } from '../../../server_tools/lib/browser_view_readiness.mjs';
import { getActiveDatasetContainer } from '../helpers/active-dataset';
import { login, loadUserCredentials } from '../helpers/auth';
import { waitForAppReady } from '../helpers/navigation';
import { ensureNavbarVisible } from '../helpers/navbar';
import { buildTempDatasetName, createTempDataset, fetchCsrfTokenForRequest } from '../helpers/temp-dataset';
import { loadDatasetCardVisibility, saveCardVisibilityWithFreshRevisions } from '../helpers/appearance-revisions';
import { runHomeTimeoutBackstop, snapshotHomeSettings, type HomeArticleSettings } from '../helpers/home-settings';
import { testDatasetTeardown } from '../helpers/test-dataset-teardown';

test.describe.configure({ mode: 'default' });
const teardown = testDatasetTeardown(test);
const SETTINGS_URL = '/api/admin/front-page/article-buttons';
const LABEL = 'Contact';
const WIDE_DESKTOP = 1800;
const NARROW_DESKTOP = 760;
const TAB_WIDTHS = [NARROW_DESKTOP, 1280] as const;
const MENU_LINK = '#navbarSiteArticles a';

async function readJSON<T>(request: APIRequestContext, url: string): Promise<T> {
  const response = await request.get(url);
  expect(response.ok(), await response.text()).toBe(true);
  return response.json() as Promise<T>;
}
async function openDataset(page: Page, name: string) {
  await page.goto(`/${name}`, { waitUntil: 'domcontentloaded' });
  await waitForAppReady(page);
  return getActiveDatasetContainer(page, name);
}

function articlePill(dataset: Locator) {
  return dataset.locator('.dataset-shared-topbar .site-article-buttons a.front-page-article-button');
}

// Dataset tabs keep priority: the buttons take only the room the tabs leave.
async function datasetAtWidth(page: Page, name: string, width: number) {
  await page.setViewportSize({ width, height: 900 });
  const dataset = await openDataset(page, name);
  const tabs = dataset.locator('.dataset-shared-topbar .hero-dataset-tabs__button');
  await expect(tabs.first()).toBeVisible();
  await waitForVisiblePageReady(page);
  return { dataset, visibleTabs: tabs.filter({ visible: true }) };
}

async function openArticleMenu(page: Page, rowPath: string) {
  await ensureNavbarVisible(page);
  const link = page.locator(MENU_LINK);
  await expect(link).toBeInViewport();
  await expect(link).toHaveAccessibleName(LABEL);
  await expect(link).toHaveAttribute('href', rowPath);
  return link;
}

test('every-page article buttons: dataset top bar, side menu and ungranted reader without Home', async ({ page, browser }, testInfo) => {
  // Capture 5 s + reader sign-in 10 + dataset 15 + saves 5 + desktop 10 + phone 10 + reader 10 = 65 s; generous margin.
  test.setTimeout(150_000);
  const cleanupSteps: Array<{ name: string; run: (request: APIRequestContext) => Promise<unknown> }> = [];
  let readerContext: BrowserContext | undefined;
  await page.goto('/system_config', { waitUntil: 'domcontentloaded' }); await waitForAppReady(page);
  const homeSnapshot = await snapshotHomeSettings(page.request, testInfo.title);
  teardown.plan(testInfo.testId, cleanupSteps, [() => readerContext?.close(), homeSnapshot.releaseWriter]);
  // Exact restoration of the Home switches, hero, presentation and article list, with readback.
  cleanupSteps.push({ name: 'restore Home settings and article list', run: request => homeSnapshot.restore(request) });
  cleanupSteps.push({ name: 'Home timeout backstop', run: request => runHomeTimeoutBackstop(request, homeSnapshot) });
  expect(homeSnapshot.articles.configuration_error).toBe('');
  expect(homeSnapshot.articles.unavailable_items).toEqual([]);

  const name = buildTempDatasetName('e2e_every_page_article');
  const rowPath = `/${name}/1`;
  readerContext = await browser.newContext({ ignoreHTTPSErrors: true, storageState: { cookies: [], origins: [] } });
  const reader = await readerContext.newPage();
  await reader.setViewportSize({ width: 1280, height: 900 });
  await login(reader, loadUserCredentials());
  expect(await reader.evaluate(() => JSON.parse(sessionStorage.getItem('user_permissions') || '[]')),
    'the reserved reader holds /ui/view/article_view; the omission cannot be proven').not.toContain('/ui/view/article_view');

  teardown.datasets.reserve(testInfo.testId, name);
  await createTempDataset(page, { datasetName: name, grantUsersRead: true,
    columns: { id: 'SERIAL', title: 'TEXT' }, seedRows: [{ title: LABEL }] });
  teardown.recordCreated(testInfo.testId, name);
  await saveCardVisibilityWithFreshRevisions(page.request, name, current => ({
    card_details_layout: current.card_details_layout, card_style_variant: current.card_style_variant,
    columns: current.columns.map(column => ({ ...column, card_element: column.column_name === 'title' ? 'header' : column.card_element,
      show_value_on_card: true, hide_on_big_card: false })),
  }));
  const uid = (await loadDatasetCardVisibility(page.request, name)).dataset_appearance.dataset_uid;

  const tabsWithoutButtons = await test.step('turn Home off and count the dataset tabs without buttons', async () => {
    const headers = { 'X-CSRF-Token': await fetchCsrfTokenForRequest(page.request) };
    const off = await page.request.post('/api/admin/front-page', { headers,
      data: { settings: { ...homeSnapshot.home.settings, separate_front_page: false, display_index_html_at_startup: false } } });
    expect(off.ok(), await off.text()).toBe(true);
    const counts: number[] = [];
    for (const width of TAB_WIDTHS) {
      const { visibleTabs } = await datasetAtWidth(page, name, width);
      counts.push(await visibleTabs.count());
    }
    return counts;
  });

  await test.step('save the every-page placement with the current revision', async () => {
    const headers = { 'X-CSRF-Token': await fetchCsrfTokenForRequest(page.request) };
    const current = await readJSON<HomeArticleSettings>(page.request, SETTINGS_URL);
    const saved = await page.request.post(SETTINGS_URL, { headers, data: { version: current.version, article_buttons: {
      schema_version: 1, placement: 'top_row_all_pages', items: [{ table_uid: uid, row_id: '1', enabled: true }] } } });
    expect(saved.ok(), await saved.text()).toBe(true);
    expect((await page.request.get('/api/front-page')).status()).toBe(404);
    expect((await readJSON<{ article_buttons: unknown[] }>(page.request, '/api/site-article-buttons?lang=en')).article_buttons)
      .toEqual([{ href: rowPath, label: LABEL }]);
  });

  await test.step('wide desktop: the pill follows the dataset tabs in the top bar', async () => {
    const { dataset, visibleTabs } = await datasetAtWidth(page, name, WIDE_DESKTOP);
    const link = articlePill(dataset);
    await expect(link).toHaveCount(1); await expect(link).toBeVisible();
    await expect(link).toHaveAccessibleName(LABEL); await expect(link).toHaveAttribute('href', rowPath);
    const bounds = (await link.boundingBox())!;
    expect(bounds.height).toBeGreaterThanOrEqual(44);
    const lastTab = visibleTabs.last();
    await expect(lastTab).toBeVisible();
    const tab = (await lastTab.boundingBox())!;
    expect(bounds.x).toBeGreaterThanOrEqual(tab.x + tab.width);
    expect(bounds.y + bounds.height / 2).toBeCloseTo(tab.y + tab.height / 2, 0);
    expect(await link.evaluate(el => parseFloat(getComputedStyle(el).borderTopWidth))).toBe(2);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth)).toBe(true);
  });

  await test.step('narrow desktop: the article link does not displace any dataset tabs', async () => {
    for (const [index, width] of TAB_WIDTHS.entries()) {
      const { dataset, visibleTabs } = await datasetAtWidth(page, name, width);
      const link = articlePill(dataset);
      await expect(link).toBeAttached();
      await expect(visibleTabs, `visible dataset tabs at ${width}px`).toHaveCount(tabsWithoutButtons[index]);
    }
  });

  await test.step('phone: no top-bar pill, the side menu lists the link and opens the article', async () => {
    await page.setViewportSize({ width: 375, height: 800 });
    const dataset = await openDataset(page, name);
    await expect(articlePill(dataset)).toBeHidden();
    const menuLink = await openArticleMenu(page, rowPath);
    await expect(page.locator('#navmenu .navtablinks').filter({ visible: true }).first()).toBeVisible();
    await menuLink.click({ timeout: 5000 });
    const heading = page.locator('.active_row_article .big_card_header');
    await expect(heading).toBeVisible(); await expect(heading).toContainText(LABEL);
  });

  await test.step('ungranted reader: no pill, no menu link, no title', async () => {
    expect((await readJSON<{ article_buttons: unknown[] }>(reader.request, '/api/site-article-buttons?lang=en')).article_buttons).toEqual([]);
    const dataset = await openDataset(reader, name);
    await expect(articlePill(dataset)).toHaveCount(0);
    await expect(reader.locator('#navbarSiteArticles')).toBeHidden();
    await expect(reader.locator('#navbarSiteArticles')).not.toContainText(LABEL);
  });
});
