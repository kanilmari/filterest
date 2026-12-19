/**
 * E4_filter_bar.spec.ts
 *
 * Tests filter bar toggle and visibility.
 * Confirms filter UI can be opened from dataset view.
 */

import { PUBLIC_SERVICE_CATALOG } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { getActiveDatasetContainer } from '../helpers/active-dataset';
import { closeActiveFilterbarIfOpen, openActiveFilterbarIfCollapsed, waitForActiveFilterbarLayout } from '../helpers/filterbar';
import { navigateToDataset } from '../helpers/navigation';

test.describe('E4 — Filter Bar', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('filter bar opens and shows filter options', async ({ page }) => {
    await navigateToDataset(page, PUBLIC_SERVICE_CATALOG);

    const host = await getActiveDatasetContainer(page);
    await waitForActiveFilterbarLayout(page, host);
    const panel = host.locator('.filterbar-panel');
    // Wide layouts can start open, so first establish the closed state.
    await closeActiveFilterbarIfOpen(page, host);
    await expect(panel).toHaveClass(/filterbar-panel--hidden/);
    expect(await openActiveFilterbarIfCollapsed(page, host)).toBe(true);
    await expect(panel).toBeVisible();
  });
});
