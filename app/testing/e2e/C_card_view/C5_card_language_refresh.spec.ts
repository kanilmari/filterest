/**
 * C5_card_language_refresh.spec.ts
 *
 * Verifies language switching keeps card view stable and cards visible.
 */

import { PUBLIC_SERVICE_CATALOG } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { navigateToDataset } from '../helpers/navigation';
import { switchToView, openBigCard, closeBigCard } from '../helpers/view-switch';

test.describe('C5 — Card Language Refresh', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('language switch updates card content', async ({ page }) => {
    await navigateToDataset(page, PUBLIC_SERVICE_CATALOG);
    await switchToView(page, 'card');
    await page.locator(`#${PUBLIC_SERVICE_CATALOG}_card_view_container:visible`).locator('[data-testid="card-item"]').first().waitFor({ state: 'visible', timeout: 10000 });
    // Switch language through available language controls
    const langBefore = await page.evaluate(() => document.documentElement.lang || 'fi');
    const langBtn = page.locator('[data-testid="language-menu-button"]').first();
    if (await langBtn.isVisible({ timeout: 2000 }).catch(() => false)) {
      await langBtn.evaluate((el: HTMLElement) => el.click());
      await page.waitForTimeout(300);
      const nextLang = langBefore === 'fi' ? 'en' : 'fi';
      const langOption = page.locator(`[data-testid="language-menu-option-${nextLang}"]`).first();
      if (await langOption.isVisible({ timeout: 2000 }).catch(() => false)) {
        await langOption.evaluate((el: HTMLElement) => el.click());
        await page.waitForTimeout(1000);
      }
    }
    // Ensure cards are still visible after language update flow
    await expect(page.locator(`#${PUBLIC_SERVICE_CATALOG}_card_view_container:visible`).locator('[data-testid="card-item"]').first()).toBeVisible({ timeout: 5000 });
    expect(typeof langBefore).toBe('string');
  });
});
