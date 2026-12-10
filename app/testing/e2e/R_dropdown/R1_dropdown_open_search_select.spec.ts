import { PUBLIC_SERVICE_CATALOG } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { navigateToDataset, waitForDataLoaded } from '../helpers/navigation';

test.describe('R1 — Dropdown Open Search Select', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('vanilla dropdown opens, searches, and selects', async ({ page }) => {
    await navigateToDataset(page, PUBLIC_SERVICE_CATALOG);
    await waitForDataLoaded(page, PUBLIC_SERVICE_CATALOG);

    const triggerManagementButton = page.locator('[data-testid="admin-tree-btn-add_notification_trigger"]');
    await expect(triggerManagementButton).toHaveCount(1, { timeout: 5000 });
    await page.evaluate(() => {
      const button = document.querySelector('[data-testid="admin-tree-btn-add_notification_trigger"]');
      if (button instanceof HTMLElement) {
        button.click();
      }
    });

    const dropdownTrigger = page.locator('[data-testid="source_table_dropdown_container-trigger"]');
    const searchInput = page.locator('[data-testid="source_table_dropdown_container-search-input"]');
    const option = page.locator(`[data-testid="source_table_dropdown_container-option-${PUBLIC_SERVICE_CATALOG.replaceAll('_', '-')}"]`);

    await expect(dropdownTrigger).toBeVisible({ timeout: 5000 });
    await dropdownTrigger.click();
    await expect(searchInput).toBeVisible({ timeout: 3000 });
    await expect(option).toBeVisible({ timeout: 3000 });
    const optionLabel = (await option.innerText()).trim();
    expect(optionLabel).not.toBe('');
    // Search the label the dropdown actually presents.
    await searchInput.fill(optionLabel);
    await expect(option).toBeVisible({ timeout: 3000 });
    await option.click();
    await expect(dropdownTrigger).toHaveValue(PUBLIC_SERVICE_CATALOG);
  });
});
