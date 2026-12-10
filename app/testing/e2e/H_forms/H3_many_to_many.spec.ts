/**
 * H3_many_to_many.spec.ts
 *
 * Verifies existing-row many-to-many linking in the shared add-row step.
 */

import { PUBLIC_SERVICE_CATALOG, PUBLIC_SERVICE_CATALOG_TITLE_COLUMN } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import {
  goToAddRowSectionContaining,
  navigateToDataset,
  openAddRowForm,
  waitForDataLoaded,
} from '../helpers/navigation';

test.describe('H3 — Existing relation links', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('many-to-many links select existing rows and never open a nested create form', async ({ page }) => {
    const relationSelector = 'fieldset[data-relation-kind="many_to_many"]';
    // This public example has registered M:M links; a missing picker is a
    // fixture/product failure, never a reason to silently omit the proof.
    await navigateToDataset(page, PUBLIC_SERVICE_CATALOG);
    await waitForDataLoaded(page, PUBLIC_SERVICE_CATALOG);
    const formOpenStartedAt = Date.now();
    await openAddRowForm(page);
    const form = page.locator('[data-testid="add-row-form"]:visible');
    await expect(form).toBeVisible({ timeout: 10000 });
    expect(Date.now() - formOpenStartedAt).toBeLessThan(3000);
    const relationPages = form.locator(relationSelector);
    await expect(relationPages).not.toHaveCount(0);

    // Forward navigation validates Details. Populate the actual required
    // language textareas through normal input events before taking that step.
    const details = form.locator('section[data-section-key="details"]');
    await expect(details.locator(
      `fieldset[data-multilingual-column="${PUBLIC_SERVICE_CATALOG_TITLE_COLUMN}"] textarea[required]:visible`,
    ).first()).toBeVisible();
    const requiredTextareas = details.locator('textarea[required]:visible');
    for (const textarea of await requiredTextareas.all()) {
      await textarea.fill('Browser M:M proof');
    }

    await goToAddRowSectionContaining(page, relationSelector);
    const relationPage = relationPages.first();
    await expect(relationPage).toBeVisible();

    await expect(relationPage.locator('input[type="radio"][value="new"]')).toHaveCount(0);
    await expect(relationPage.locator('.msd-dropdown-input')).toBeVisible();
    await expect(
      form.locator('button[data-form-section-target="link-existing-data"]'),
    ).toHaveAttribute('aria-current', 'step');

    await relationPage.locator('.msd-dropdown-input').click();
    const openList = page.locator('.msd-dropdown-list:visible').last();
    const search = openList.locator('.msd-dropdown-search-input');
    await expect(search).toHaveAttribute('placeholder', /name|ID|nimell/i);

    const firstOption = openList.locator('.msd-option').first();
    if (await firstOption.count() > 0) {
      const label = await firstOption.locator('.msd-option-label').innerText();
      const id = label.match(/#([^\s]+)$/)?.[1];
      if (id) {
        await search.fill(id);
        await expect(openList.locator('.msd-option')).toHaveCount(1);
      }
    }

    await page.keyboard.press('Escape');
  });
});
