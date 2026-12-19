/**
 * C9_big_card_image_metadata_editor.spec.ts
 *
 * Verifies the shared-image metadata editor in big-card mode:
 * upload one image, edit title + description, and keep the saved values visible after refresh.
 */

import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import {
  buildTempDatasetName,
  createTempDataset,
  dropTempDataset,
  openTempDataset,
  openTempDatasetRowArticle,
} from '../helpers/temp-dataset';
import { switchToView } from '../helpers/view-switch';
import { loadDatasetCardVisibility } from '../helpers/appearance-revisions';
import { openArticleDisclosure } from '../helpers/article-disclosures';

type E2EPage = import('@playwright/test').Page;

type JsonResponse = {
  status: number;
  ok: boolean;
  body: string;
};

async function fetchCsrfToken(page: E2EPage): Promise<string> {
  const csrfResponse = await page.evaluate(async () => {
    const response = await fetch('/api/csrf-token', {
      credentials: 'include',
    });
    return {
      status: response.status,
      ok: response.ok,
      body: await response.text(),
    };
  });

  expect(csrfResponse.ok, `Failed to fetch CSRF token for image metadata editor test: ${csrfResponse.body}`).toBe(true);

  const csrfData = JSON.parse(csrfResponse.body);
  const csrfToken = csrfData?.csrf_token;
  if (typeof csrfToken !== 'string' || csrfToken.trim() === '') {
    throw new Error('Missing csrf_token in /api/csrf-token response for image metadata editor test.');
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
      const response = await fetch(url, {
        method: 'POST',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          'X-CSRF-Token': csrfToken,
        },
        body: JSON.stringify(payload),
      });
      return {
        status: response.status,
        ok: response.ok,
        body: await response.text(),
      };
    },
    { csrfToken, payload, url },
  );
}

test.describe('C9 — Big Card Image Metadata Editor', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('a JPEG on an existing draft retains its preview and translated details', async ({ page }) => {
    test.setTimeout(90_000);
    page.setDefaultTimeout(10_000);
    const datasetName = buildTempDatasetName('e2e_draft_media');
    await createTempDataset(page, {
      datasetName, columns: { id: 'SERIAL', title: 'TEXT', publication_state: 'TEXT' },
      seedRows: [{ title: JSON.stringify({ fi: 'Luonnos', en: 'Draft' }), publication_state: 'draft' }],
    });
    try {
      const enabled = await postJsonWithCsrf(page, '/api/asset-linking/images/enable', {
        parent_table: datasetName, max_file_size_mb: 10,
      });
      expect(enabled.status, enabled.body).toBe(201);
      const child: string = JSON.parse(enabled.body).child_table;
      for (const [dataset, names] of [[datasetName, ['title']], [child, ['title', 'description']]] as const) {
        const visibility = await loadDatasetCardVisibility(page.request, dataset);
        for (const name of names) {
          const column = visibility.columns.find(entry => entry.column_name === name);
          expect(column).toBeTruthy();
          const result = await postJsonWithCsrf(page, '/api/admin/column-multilingual', {
            dataset, column_uid: column!.column_uid, is_multilingual: true,
          });
          expect(result.ok, result.body).toBe(true);
        }
      }
      await openTempDatasetRowArticle(page, datasetName, 1);
      await openArticleDisclosure(page, 'images');
      const jpeg = await page.evaluate(() => {
        const canvas = document.createElement('canvas');
        canvas.width = canvas.height = 8;
        return canvas.toDataURL('image/jpeg').split(',')[1];
      });
      const [uploaded] = await Promise.all([
        page.waitForResponse(r => r.url().includes('/api/add-row-multipart') && r.request().method() === 'POST'),
        page.locator('.big_card_image_gallery input[type=file]').setInputFiles({
          name: 'sample.jpg', mimeType: 'image/jpeg', buffer: Buffer.from(jpeg, 'base64'),
        }),
      ]);
      expect(uploaded.ok(), await uploaded.text()).toBe(true);
      const picture = page.getByTestId('big-card-image-thumb-0').locator('img');
      await expect.poll(() => picture.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0);
      await page.getByTestId('big-card-image-editor-toggle').click();
      const values = { 'title-fi': 'Kuva', 'title-en': 'Image', 'description-fi': 'Kuvateksti', 'description-en': 'Caption' };
      for (const [field, value] of Object.entries(values)) {
        const [column, lang] = field.split('-');
        await page.getByTestId(`big-card-image-${column}-input-${lang}`).fill(value);
      }
      const saving = page.waitForResponse(r => r.url().includes('/api/update-row') && r.request().method() === 'POST');
      await page.getByTestId('big-card-image-save').click();
      expect((await saving).ok()).toBe(true);
      const readRows = async (dataset: string) => {
        const result = await page.request.get(`/api/get-results?dataset=${encodeURIComponent(dataset)}&view_key=table`);
        expect(result.ok()).toBe(true);
        return (await result.json()).data;
      };
      const parents = await readRows(datasetName);
      expect(parents).toHaveLength(1);
      expect(parents[0]).toMatchObject({ publication_state: 'draft' });
      const children = await readRows(child);
      expect(children).toHaveLength(1);
      const stored = (value: unknown) => typeof value === 'string' ? JSON.parse(value) : value;
      expect(stored(children[0].title)).toEqual({ fi: 'Kuva', en: 'Image' });
      expect(stored(children[0].description)).toEqual({ fi: 'Kuvateksti', en: 'Caption' });
    } finally {
      await dropTempDataset(page, datasetName);
    }
  });

  test('shared image rows can edit title and description in the big-card editor', async ({ page }) => {
    test.setTimeout(70_000);
    const datasetName = buildTempDatasetName('e2e_card_image_meta');

    await createTempDataset(page, {
      datasetName,
      columns: {
        id: 'SERIAL',
        title: 'TEXT',
      },
      seedRows: [
        {
          title: 'Image metadata row',
        },
      ],
    });

    try {
      const enableImageResponse = await postJsonWithCsrf(page, '/api/asset-linking/images/enable', {
        parent_table: datasetName,
        max_file_size_mb: 10,
      });
      expect(enableImageResponse.status, enableImageResponse.body).toBe(201);

      // The article is a view of its own; switching to it opens the first result's article.
      await openTempDataset(page, datasetName, 'card');
      await switchToView(page, 'article_view');
      await expect(page.locator('[data-testid="big-card-container"]').first()).toBeVisible({ timeout: 10000 });
      await openArticleDisclosure(page, 'images');

      const galleryInput = page.locator('.big_card_image_gallery input[type="file"]').first();
      await galleryInput.setInputFiles({
        name: 'hero.png',
        mimeType: 'image/png',
        buffer: Buffer.from(
          'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
          'base64',
        ),
      });

      await expect(page.locator('[data-testid="big-card-image-thumb-0"]').first()).toBeVisible({ timeout: 15000 });
      await page.locator('[data-testid="big-card-image-editor-toggle"]').first().click();
      await expect(page.locator('[data-testid="big-card-image-editor"]').first()).toBeVisible({ timeout: 5000 });

      await page.locator('[data-testid="big-card-image-title-input"]').first().fill('Marketing hero');
      await page.locator('[data-testid="big-card-image-description-input"]').first().fill('Shared asset image description');
      await page.locator('[data-testid="big-card-image-save"]').first().click();

      await expect(page.locator('[data-testid="big-card-image-title-input"]').first()).toHaveValue('Marketing hero', { timeout: 15000 });
      await expect(page.locator('[data-testid="big-card-image-description-input"]').first()).toHaveValue('Shared asset image description', { timeout: 15000 });
      // The thumbnail is a presentation wrapper; the picture is the image inside it.
      await expect(page.locator('[data-testid="big-card-image-thumb-0"] img').first()).toHaveAttribute('src', /\/storage\//, { timeout: 5000 });
    } finally {
      if (!page.isClosed()) {
        // Shared drop records managed children before the parent API removes them.
        await dropTempDataset(page, datasetName);
      }
    }
  });
});
