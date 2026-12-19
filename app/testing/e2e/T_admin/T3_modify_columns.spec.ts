/**
 * T3_modify_columns.spec.ts
 *
 * Verifies column administration and a late-added link field through stable UI anchors.
 * Connects throwaway datasets, revision-aware field roles and the real article editor.
 * Keeps schema and presentation regressions visible without changing shared fixtures.
 */

import { recordTestDatasetColumnsFromRequest } from '../helpers/test-artifact-dataset-column-recorder';
import { openArticleDisclosure } from '../helpers/article-disclosures';
import { PUBLIC_SERVICE_CATALOG } from '../helpers/public-bootstrap-fixture';
import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { navigateToDataset, waitForDataLoaded } from '../helpers/navigation';
import { revealActiveFilterbarSection } from '../helpers/filterbar';
import { saveCardVisibilityWithFreshRevisions } from '../helpers/appearance-revisions';
import {
  buildTempDatasetName,
  createTempDataset,
  dropTempDataset,
  openTempDatasetRowArticle,
} from '../helpers/temp-dataset';

type E2EPage = import('@playwright/test').Page;

type JsonResponse = {
  status: number;
  ok: boolean;
  body: string;
};

async function fetchCsrfToken(page: E2EPage): Promise<string> {
  const response = await page.evaluate(async () => {
    const result = await fetch('/api/csrf-token', { credentials: 'include' });
    return {
      ok: result.ok,
      body: await result.text(),
    };
  });
  expect(response.ok, `Failed to fetch CSRF token for T3: ${response.body}`).toBe(true);

  const csrfToken = JSON.parse(response.body)?.csrf_token;
  if (typeof csrfToken !== 'string' || csrfToken.trim() === '') {
    throw new Error('Missing csrf_token in /api/csrf-token response for T3.');
  }
  return csrfToken;
}

async function postJsonWithCsrf(
  page: E2EPage,
  url: string,
  payload: Record<string, unknown>,
): Promise<JsonResponse> {
  const csrfToken = await fetchCsrfToken(page);
  return page.evaluate(
    async ({ csrfToken, payload, url }) => {
      const result = await fetch(url, {
        method: 'POST',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          'X-CSRF-Token': csrfToken,
        },
        body: JSON.stringify(payload),
      });
      return {
        status: result.status,
        ok: result.ok,
        body: await result.text(),
      };
    },
    { csrfToken, payload, url },
  );
}

async function getJson(page: E2EPage, url: string): Promise<JsonResponse> {
  return page.evaluate(async (targetUrl) => {
    const result = await fetch(targetUrl, { credentials: 'include' });
    return {
      status: result.status,
      ok: result.ok,
      body: await result.text(),
    };
  }, url);
}

test.describe('T3 — Modify Columns', () => {
  test.use({ viewport: { width: 1440, height: 900 } });
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('admin can open column management', async ({ page }) => {
    await navigateToDataset(page, PUBLIC_SERVICE_CATALOG);
    await waitForDataLoaded(page, PUBLIC_SERVICE_CATALOG);

    // Column management shares Delete's default-collapsed tools disclosure.
    const toolsSection = await revealActiveFilterbarSection(page, 'tools');
    const adminBtn = toolsSection.getByTestId('btn-edit-table');
    await expect(adminBtn).toBeVisible({ timeout: 5000 });
    await adminBtn.click();

    const adminPanel = page.getByTestId('modal-container');
    await expect(adminPanel).toBeVisible({ timeout: 10000 });
    await adminPanel.getByTestId('modal-close-button').click();
    await expect(adminPanel).toBeHidden({ timeout: 5000 });
  });

  test('a link field added after table creation is editable and clickable in article view', async ({ page }) => {
    test.setTimeout(60_000);
    const datasetName = buildTempDatasetName('e2e_late_link_field');

    await createTempDataset(page, {
      datasetName,
      columns: {
        id: 'SERIAL',
        title: 'TEXT',
      },
      seedRows: [{ title: 'Late link field proof' }],
    });

    try {
      const addColumnResponse = await postJsonWithCsrf(page, '/api/modify-columns', {
        dataset_name: datasetName,
        modified_columns: [],
        added_columns: [{
          original_name: '',
          new_name: 'website',
          data_type: 'TEXT',
          length: null,
        }],
        removed_columns: [],
      });
      expect(
        addColumnResponse.ok,
        `Admin could not add the late link field: ${addColumnResponse.body}`,
      ).toBe(true);

      const saveVisibilityResponse = await saveCardVisibilityWithFreshRevisions(
        page.request, datasetName, visibility => {
          const columns = visibility.columns;
          const websiteColumn = columns.find(column => column.column_name === 'website');
          expect(websiteColumn, 'The late link field must receive system column metadata.').toBeTruthy();
          const websiteColumnUID = websiteColumn?.column_uid;
          expect(
            Number.isInteger(websiteColumnUID) && Number(websiteColumnUID) > 0,
            'The late link field must receive a positive stable column_uid.',
          ).toBe(true);
          return {
            card_details_layout: visibility.card_details_layout,
            card_style_variant: visibility.card_style_variant,
            columns: columns.map(column => (
              column.column_name === 'website'
                ? { ...column, card_element: 'details_link' }
                : column
            )),
          };
        },
      );
      expect(
        saveVisibilityResponse.ok(),
        `Admin could not assign the late link field's presentation role: ${await saveVisibilityResponse.text()}`,
      ).toBe(true);

      // Open the row's article from its card, as a person does.
      await openTempDatasetRowArticle(page, datasetName, 1);
      await expect(page.locator('[data-testid="big-card-container"]').first()).toBeVisible({ timeout: 10000 });

      await page.locator('[data-testid="big-card-edit-button"]').first().click();
      await openArticleDisclosure(page, 'details');
      const websiteField = page.locator('[data-column="website"]').first();
      const websiteInput = websiteField.locator('input, textarea').first();
      await expect(websiteInput).toBeVisible({ timeout: 5000 });
      await websiteInput.fill('https://example.test/late-link');
      await page.locator('[data-testid="big-card-edit-button"]').first().click();

      const websiteLink = websiteField.locator('a[href="https://example.test/late-link"]').first();
      await expect(websiteLink).toBeVisible({ timeout: 15000 });
      await expect(websiteLink).toHaveAttribute('target', '_blank');
      await expect(websiteLink).toHaveAttribute('rel', /noopener/);

      // Capture the server-confirmed late column before the rename replaces its metadata.
      await recordTestDatasetColumnsFromRequest(page.request, datasetName);
      const renameColumnResponse = await postJsonWithCsrf(page, '/api/modify-columns', {
        dataset_name: datasetName,
        modified_columns: [{
          original_name: 'website',
          new_name: 'website_url',
          data_type: 'TEXT',
          length: null,
        }],
        added_columns: [],
        removed_columns: [],
      });
      expect(
        renameColumnResponse.ok,
        `Admin could not rename the late link field: ${renameColumnResponse.body}`,
      ).toBe(true);

      const renamedVisibilityResponse = await getJson(
        page,
        `/api/card-visibility/${encodeURIComponent(datasetName)}`,
      );
      expect(
        renamedVisibilityResponse.ok,
        `Could not load renamed field metadata: ${renamedVisibilityResponse.body}`,
      ).toBe(true);
      const renamedVisibility = JSON.parse(renamedVisibilityResponse.body);
      const renamedColumns = Array.isArray(renamedVisibility?.columns)
        ? renamedVisibility.columns
        : [];
      const renamedWebsiteColumn = renamedColumns.find(
        (column: Record<string, unknown>) => column.column_name === 'website_url',
      );
      expect(renamedWebsiteColumn, 'The renamed field must retain one metadata row.').toBeTruthy();
      expect(
        Number.isInteger(renamedWebsiteColumn?.column_uid)
          && Number(renamedWebsiteColumn?.column_uid) > 0,
        'The renamed field must receive a positive stable column_uid.',
      ).toBe(true);
      expect(
        renamedColumns.filter(
          (column: Record<string, unknown>) => column.column_name === 'website_url',
        ),
      ).toHaveLength(1);
      expect(
        renamedColumns.some(
          (column: Record<string, unknown>) => column.column_name === 'website',
        ),
      ).toBe(false);
    } finally {
      if (!page.isClosed()) {
        await page.keyboard.press('Escape').catch(() => {});
        await dropTempDataset(page, datasetName);
      }
    }
  });
});
