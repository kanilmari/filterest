/**
 * E5_search_panel.spec.ts
 *
 * Tests search panel accessibility and basic structure.
 * Verifies that a visible search input is available after opening panel.
 */

import { PUBLIC_SERVICE_CATALOG } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { openActiveDatasetSearch } from '../helpers/dataset-search';
import { navigateToDataset } from '../helpers/navigation';

test.describe('E5 — Search Panel', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('search panel contains search input', async ({ page }) => {
    await navigateToDataset(page, PUBLIC_SERVICE_CATALOG);

    const searchInput = await openActiveDatasetSearch(page);
    await expect(searchInput).toBeVisible();
  });
});
