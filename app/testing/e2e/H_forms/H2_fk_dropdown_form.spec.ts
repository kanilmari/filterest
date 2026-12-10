/**
 * H2_fk_dropdown_form.spec.ts
 *
 * Verifies foreign key dropdown availability in an owned add-row form.
 * The public examples deliberately prefer M:M over their nullable legacy FKs;
 * this API-created child gives the direct-FK picker its own applicable proof.
 */

import { PUBLIC_SERVICE_CATALOG } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { goToAddRowSectionContaining, openAddRowForm } from '../helpers/navigation';
import { buildTempDatasetName, createTempDataset, openTempDataset } from '../helpers/temp-dataset';
import { freshAdminRequest, removeOwnedDataset } from '../helpers/test-dataset-teardown';

test.describe('H2 — FK Dropdown Form', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('FK dropdown loads options in form', async ({ page, playwright }, info) => {
    const dataset = buildTempDatasetName('e2e_fk_picker');
    let created = false;
    try {
      await createTempDataset(page, {
        datasetName: dataset,
        columns: { id: 'SERIAL', title: 'TEXT', service_ref: 'INTEGER' },
        foreignKeys: [{ referencing_column: 'service_ref', referenced_dataset: PUBLIC_SERVICE_CATALOG,
          referenced_column: 'id' }],
        seedRows: [{ title: 'Direct FK picker proof' }],
      });
      created = true;
      await openTempDataset(page, dataset, 'table');
      await openAddRowForm(page);
      const form = page.locator('[data-testid="add-row-form"]:visible');
      await expect(form).toBeVisible({ timeout: 10000 });
      const relationSelector = 'fieldset[data-relation-kind="foreign-key"][data-testid="foreign-key-service_ref"]';
      const fkRelation = form.locator(relationSelector);
      await expect(fkRelation).toHaveCount(1);

      // Enter actual Details before taking the ordinary validated forward step.
      await form.getByTestId('form-input-title').fill('Browser FK proof');
      await goToAddRowSectionContaining(page, relationSelector);
      await expect(fkRelation.locator('.msd-dropdown-input')).toBeVisible();
      await expect(fkRelation.locator('input[type="radio"][value="new"]')).toHaveCount(0);
      await fkRelation.locator('.msd-dropdown-input').click();

      const openList = page.locator('.msd-dropdown-list:visible').last();
      const search = openList.locator('.msd-dropdown-search-input');
      await expect(search).toHaveAttribute('placeholder', /name|ID|nimell/i);
      // The unchanged readable public service seed supplies a real option.
      const firstOption = openList.locator('.msd-option').first();
      await expect(firstOption).toBeVisible();
      await firstOption.locator('.msd-option-checkbox').click();
      await expect(fkRelation.locator('.msd-dropdown-input')).toHaveValue(/#|·/);
      await page.keyboard.press('Escape');
    } finally {
      if (created) {
        const request = await freshAdminRequest(playwright, info);
        try { await removeOwnedDataset(request, { name: dataset }); }
        finally { await request.dispose(); }
      }
    }
  });
});
