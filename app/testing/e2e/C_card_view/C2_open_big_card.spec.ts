/**
 * C2_open_big_card.spec.ts
 *
 * Verifies opening the big card modal from card view.
 */

import { PUBLIC_SERVICE_CATALOG } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { navigateToDataset } from '../helpers/navigation';
import { switchToView, openBigCard, closeBigCard } from '../helpers/view-switch';

test.describe('C2 — Open Big Card', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('clicking a card opens big card modal', async ({ page }) => {
    await navigateToDataset(page, PUBLIC_SERVICE_CATALOG);
    await switchToView(page, 'card');
    await page.locator(`#${PUBLIC_SERVICE_CATALOG}_card_view_container:visible`).locator('[data-testid="card-item"]').first().waitFor({ state: 'visible', timeout: 10000 });
    const opened = await openBigCard(page, PUBLIC_SERVICE_CATALOG);
    expect(opened, 'The known public fixture card must open its article').toBe(true);
    await expect(
      page.locator('[data-testid="big-card-container"]'),
    ).toBeVisible({ timeout: 5000 });
  });
});
