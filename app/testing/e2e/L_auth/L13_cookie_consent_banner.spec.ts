// L13_cookie_consent_banner.spec.ts
// Proves the cookie banner's choices, "Cookie settings" links and sign-in page delivery in both themes.
// Uses response-only banner settings (auth bootstrap and sign-in page), never the stored site setting.
// Each test starts with empty browser storage, so no choice outlives its test.
import { test, expect, type BrowserContext, type Page } from '@playwright/test';
import { ensureNavbarVisible } from '../helpers/navbar';
import { waitForAppReady } from '../helpers/navigation';

const SETTING = { enabled: true, privacy_notice_url: '/system_about/4-tietosuojaseloste' };
const RECORD_KEY = 'filterest_cookie_consent_v1';

// The banner setting arrives with the auth bootstrap; only this browser sees it on.
async function bannerOn(context: BrowserContext) {
  await context.route('**/api/auth-modes', async route => {
    const response = await route.fetch();
    await route.fulfill({ response, json: { ...(await response.json()), cookie_consent: SETTING } });
  });
}

async function storedChoice(page: Page) {
  return page.evaluate(key => JSON.parse(localStorage.getItem(key) || 'null'), RECORD_KEY);
}

for (const theme of ['light', 'dark'] as const) {
  test(`cookie banner choices and the menu's Cookie settings (${theme})`, async ({ page, context }) => {
    test.setTimeout(90_000);
    await page.emulateMedia({ colorScheme: theme });
    await page.addInitScript(() => { if (!sessionStorage.getItem('l13')) { localStorage.setItem('chosen_language', 'fi'); sessionStorage.setItem('l13', '1'); } });
    await bannerOn(context);
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));

    await page.goto('/', { waitUntil: 'domcontentloaded' });
    await waitForAppReady(page);
    const banner = page.locator('#cookie-consent-banner');
    await expect(banner).toBeVisible();
    await expect(banner).toHaveCSS('position', 'fixed');
    await expect(banner.locator('#cookie-consent-title')).toHaveText('Evästeet');
    await expect(banner.getByTestId('cookie-consent-privacy-link')).toHaveAttribute('href', SETTING.privacy_notice_url);
    // EV2: refusing looks and works like accepting.
    const accept = banner.getByTestId('cookie-consent-accept-all');
    const essential = banner.getByTestId('cookie-consent-essential-only');
    expect(await accept.evaluate(n => getComputedStyle(n).backgroundColor))
      .toBe(await essential.evaluate(n => getComputedStyle(n).backgroundColor));

    // The banner is first in the document, so the keyboard reaches it first.
    await page.locator('body').focus();
    await page.keyboard.press('Tab');
    await expect(page.locator(':focus')).toHaveAttribute('data-testid', 'cookie-consent-privacy-link');

    await banner.getByTestId('cookie-consent-choose').click();
    await expect(banner).toHaveAttribute('data-view', 'choices');
    await expect(page.locator(':focus')).toHaveId('cookie-consent-choices-title');
    await expect(page.locator('#cookie-consent-category-essential')).toBeChecked();
    await expect(page.locator('#cookie-consent-category-essential')).toBeDisabled();
    await expect(page.locator('#cookie-consent-category-external_content')).not.toBeChecked();
    await page.keyboard.press('Escape');
    await expect(banner).toHaveAttribute('data-view', 'notice');

    await essential.click();
    await expect(banner).toHaveCount(0);
    expect((await storedChoice(page)).categories).toEqual({ external_content: false });
    await expect(page.locator('#cookie-consent-status')).toHaveText('Evästevalinnat tallennettu.');

    await page.reload({ waitUntil: 'domcontentloaded' });
    await waitForAppReady(page);
    await expect(banner).toHaveCount(0);

    await ensureNavbarVisible(page);
    const menuLink = page.getByTestId('navbar-cookie-settings');
    await expect(menuLink).toBeVisible();
    await menuLink.click();
    await expect(banner).toHaveAttribute('data-view', 'choices');
    await page.locator('#cookie-consent-category-external_content').check();
    await banner.getByTestId('cookie-consent-choices-save').click();
    await expect(banner).toHaveCount(0);
    expect((await storedChoice(page)).categories).toEqual({ external_content: true });
    expect(errors).toEqual([]);
  });
}

test.describe('Signed-out visitor', () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  test('the standalone sign-in page carries the banner and its Cookie settings link', async ({ page, context }, info) => {
    test.skip(info.project.name !== 'desktop-card' && info.project.name !== 'mobile-card', 'two widths are enough');
    await page.addInitScript(() => { if (!sessionStorage.getItem('l13')) { localStorage.setItem('chosen_language', 'en'); sessionStorage.setItem('l13', '1'); } });
    // The sign-in page has no auth bootstrap; the server writes the setting into a meta element.
    await context.route(url => url.pathname === '/login', async route => {
      if (route.request().resourceType() !== 'document') return route.continue();
      const response = await route.fetch();
      const body = (await response.text()).replace(
        /<meta name="filterest-cookie-consent" content="[^"]*">/,
        `<meta name="filterest-cookie-consent" content="${JSON.stringify(SETTING).replaceAll('"', '&#34;')}">`);
      await route.fulfill({ response, body });
    });
    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    const banner = page.locator('#cookie-consent-banner');
    await expect(banner).toBeVisible();
    await expect(banner).toHaveCSS('position', 'fixed');
    await expect(banner.getByTestId('cookie-consent-body')).toHaveText(/^We use essential cookies/);
    const link = page.getByTestId('login-cookie-settings');
    await expect(link).toBeVisible();
    await expect(link).toHaveCSS('border-top-width', '0px');
    await banner.getByTestId('cookie-consent-accept-all').click();
    await expect(banner).toHaveCount(0);
    await link.click();
    await expect(banner).toHaveAttribute('data-view', 'choices');
    await expect(page.locator('#cookie-consent-category-external_content')).toBeChecked();
  });
});
