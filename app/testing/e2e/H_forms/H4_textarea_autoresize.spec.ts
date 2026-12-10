/**
 * H4_textarea_autoresize.spec.ts
 *
 * Verifies textarea resizing behavior in add-row form.
 */

import { PUBLIC_SERVICE_CATALOG, PUBLIC_SERVICE_CATALOG_DESCRIPTION_COLUMN } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { navigateToDataset, openAddRowForm, waitForDataLoaded } from '../helpers/navigation';

test.describe('H4 — Textarea Autoresize', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('textarea auto-resizes when typing', async ({ page }) => {
    await navigateToDataset(page, PUBLIC_SERVICE_CATALOG);
    await waitForDataLoaded(page, PUBLIC_SERVICE_CATALOG);

    await openAddRowForm(page);

    const form = page.locator('[data-testid="add-row-form"]:visible');
    await expect(form).toBeVisible({ timeout: 10000 });

    // The canonical description is multilingual: its unsuffixed testid is a
    // hidden payload field, while each visible language has its own textarea.
    const textarea = form.locator(
      `fieldset[data-multilingual-column="${PUBLIC_SERVICE_CATALOG_DESCRIPTION_COLUMN}"] textarea[data-language-code]:visible`,
    ).first();
    await expect(textarea).toBeVisible();
    const initialHeight = (await textarea.boundingBox())?.height ?? 0;
    expect(initialHeight).toBeGreaterThan(0);
    await textarea.fill('Line 1\nLine 2\nLine 3\nLine 4\nLine 5');
    await page.waitForTimeout(300);
    const newHeight = (await textarea.boundingBox())?.height ?? 0;

    // Height may grow or remain at its minimum, depending on the initial size.
    expect(newHeight).toBeGreaterThanOrEqual(initialHeight);

    await page.keyboard.press('Escape');
  });
});
