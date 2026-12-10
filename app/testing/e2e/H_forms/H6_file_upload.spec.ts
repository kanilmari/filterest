/**
 * H6_file_upload.spec.ts
 *
 * Verifies file input interaction in add-row form and deletion of a parent row
 * that owns shared image and attachment records.
 */

import { test, expect } from '@playwright/test';
import * as fs from 'node:fs';
import * as path from 'node:path';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { goToAddRowSection, goToAddRowSectionContaining, openAddRowForm } from '../helpers/navigation';
import {
  buildTempDatasetName,
  createTempDataset,
  cleanupDatasetViaRequest,
  dropTempDataset,
  openTempDataset,
} from '../helpers/temp-dataset';
import { cleanupDatasetLanguageKeys } from '../helpers/dataset-language-key-cleanup';
import { readLangKeyInventory } from '../helpers/test-artifact-cleanup';
import { getCurrentArtifactRun, listRegisteredTestArtifacts, resolveArtifactRegistryRoot } from '../helpers/test-artifact-run-registry';
import { readCompletedDatasetNames } from '../helpers/test-artifact-dataset-history';
import { readRecordedDatasetColumns } from '../helpers/test-artifact-dataset-columns';

type JsonResponse = {
  status: number;
  ok: boolean;
  body: string;
};

async function fetchCsrfToken(page: import('@playwright/test').Page): Promise<string> {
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

  expect(csrfResponse.ok, `Failed to fetch CSRF token for H6 file-upload test: ${csrfResponse.body}`).toBe(true);

  const csrfData = JSON.parse(csrfResponse.body);
  const csrfToken = csrfData?.csrf_token;
  if (typeof csrfToken !== 'string' || csrfToken.trim() === '') {
    throw new Error('Missing csrf_token in /api/csrf-token response for H6 file-upload test.');
  }

  return csrfToken;
}

async function postJsonWithCsrf(
  page: import('@playwright/test').Page,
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

async function fetchDatasetRows(
  page: import('@playwright/test').Page,
  datasetName: string,
): Promise<Array<Record<string, unknown>>> {
  const response = await page.evaluate(async (targetDataset) => {
    const result = await fetch(`/api/get-results?dataset=${encodeURIComponent(targetDataset)}`, {
      credentials: 'include',
    });
    return {
      status: result.status,
      ok: result.ok,
      body: await result.text(),
    };
  }, datasetName);

  expect(response.ok, `Failed to fetch dataset rows for "${datasetName}": ${response.body}`).toBe(true);
  const parsed = JSON.parse(response.body);
  return Array.isArray(parsed?.data) ? parsed.data : [];
}

async function fetchDynamicChildren(
  page: import('@playwright/test').Page,
  datasetName: string,
  rowId: number | string,
  options: { allowMissingParent?: boolean } = {},
): Promise<Array<Record<string, unknown>>> {
  const csrfToken = await fetchCsrfToken(page);
  const response = await page.evaluate(
    async ({ csrfToken, datasetName, rowId }) => {
      const result = await fetch(`/api/fetch-dynamic-children?dataset=${encodeURIComponent(datasetName)}`, {
        method: 'POST',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          'X-CSRF-Token': csrfToken,
        },
        body: JSON.stringify({
          parent_dataset: datasetName,
          parent_pk_value: String(rowId),
        }),
      });
      return {
        status: result.status,
        ok: result.ok,
        body: await result.text(),
      };
    },
    { csrfToken, datasetName, rowId },
  );

  if (options.allowMissingParent === true && response.status === 404) {
    return [];
  }
  expect(response.ok, `Failed to fetch dynamic children for "${datasetName}" row ${rowId}: ${response.body}`).toBe(true);
  const parsed = JSON.parse(response.body);
  return Array.isArray(parsed?.child_tables) ? parsed.child_tables : [];
}

test.describe('H6 — File Upload', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  test('add-row form accepts shared image + attachment uploads on the canonical asset path', async ({ page }) => {
    test.setTimeout(90_000);
    const datasetName = buildTempDatasetName('e2e_file_upload');

    await createTempDataset(page, {
      datasetName,
      columns: {
        id: 'SERIAL',
        title: 'TEXT',
        description: 'TEXT',
      },
    });

    try {
      const enableImageResponse = await postJsonWithCsrf(page, '/api/asset-linking/images/enable', {
        parent_table: datasetName,
        max_file_size_mb: 10,
      });
      expect(enableImageResponse.status, `Failed to enable image linking for "${datasetName}": ${enableImageResponse.body}`).toBe(201);

      const enableAttachmentResponse = await postJsonWithCsrf(page, '/api/asset-linking/attachments/enable', {
        parent_table: datasetName,
        max_file_size_mb: 25,
      });
      expect(enableAttachmentResponse.status, `Failed to enable attachment linking for "${datasetName}": ${enableAttachmentResponse.body}`).toBe(201);

      await openTempDataset(page, datasetName, 'table');

      await openAddRowForm(page);

      const form = page.locator('[data-testid="add-row-form"]');
      await expect(form.first()).toBeVisible({ timeout: 10000 });

      await form.locator('[data-testid="form-input-title"]').first().fill('Shared asset upload row');
      await form.locator('[data-testid="form-input-description"]').first().fill('Created through the add-row shared asset test.');

      await goToAddRowSection(page, 'row_article_section_images');
      const imageInput = form.locator('[data-testid="child-file-upload-image"]').first();
      await expect(imageInput).toBeVisible({ timeout: 10000 });

      await imageInput.setInputFiles({
        name: 'cover.png',
        mimeType: 'image/png',
        buffer: Buffer.from(
          'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=',
          'base64',
        ),
      });

      await goToAddRowSection(page, 'row_article_section_attachments');
      const attachmentInput = form.locator('[data-testid="child-file-upload-attachment"]').first();
      await expect(attachmentInput).toBeVisible({ timeout: 10000 });
      await attachmentInput.setInputFiles([
        {
          name: 'test-file.txt',
          mimeType: 'text/plain',
          buffer: Buffer.from('test content'),
        },
        {
          name: 'offer.pdf',
          mimeType: 'application/pdf',
          buffer: Buffer.from('%PDF-1.4\nShared attachment test\n'),
        },
      ]);

      await expect(form.locator('[data-testid="child-file-selected-attachment-0"]')).toContainText('test-file.txt');
      await expect(form.locator('[data-testid="child-file-selected-attachment-1"]')).toContainText('offer.pdf');

      await form.locator('[data-testid="btn-add-row-submit"]').first().click();
      await expect.poll(async () => {
        const rows = await fetchDatasetRows(page, datasetName);
        return rows.some((row) => row.title === 'Shared asset upload row');
      }, { timeout: 30000 }).toBe(true);

      const rows = await fetchDatasetRows(page, datasetName);
      expect(rows.length).toBeGreaterThanOrEqual(1);
      const createdRow = rows.find((row) => row.title === 'Shared asset upload row');
      expect(createdRow).toBeTruthy();

      const childTables = await fetchDynamicChildren(page, datasetName, createdRow?.id as number | string);
      const assetChild = childTables.find((child) => child.relation_kind === 'shared_asset');
      expect(assetChild).toBeTruthy();

      const assetRows = Array.isArray(assetChild?.rows) ? assetChild.rows : [];
      expect(assetRows.some((row) => row.asset_kind === 'image' && typeof row.filename === 'string')).toBe(true);
      expect(assetRows.some((row) => row.asset_kind === 'document' && row.original_name === 'test-file.txt')).toBe(true);
      expect(assetRows.some((row) => row.asset_kind === 'pdf' && row.original_name === 'offer.pdf')).toBe(true);

      const createdRowId = createdRow?.id as number | string;
      const deleteResponse = await postJsonWithCsrf(
        page,
        `/api/delete-rows?dataset=${encodeURIComponent(datasetName)}`,
        { ids: [createdRowId] },
      );
      expect(
        deleteResponse.ok,
        `Failed to delete shared-asset parent row from "${datasetName}": ${deleteResponse.body}`,
      ).toBe(true);

      await expect.poll(async () => {
        const currentRows = await fetchDatasetRows(page, datasetName);
        return currentRows.some((row) => String(row.id) === String(createdRowId));
      }, { timeout: 15000 }).toBe(false);

      const childrenAfterDelete = await fetchDynamicChildren(
        page,
        datasetName,
        createdRowId,
        { allowMissingParent: true },
      );
      expect(
        childrenAfterDelete.every((child) => !Array.isArray(child.rows) || child.rows.length === 0),
        'Deleting a parent row must cascade its managed image and attachment rows.',
      ).toBe(true);
    } finally {
      if (!page.isClosed()) {
        await page.keyboard.press('Escape').catch(() => {});
        // Shared drop records managed children before the parent API removes them.
        await dropTempDataset(page, datasetName);
      }
    }
  });

  test('an open 9.6.27 form replays its committed PNG save after native process replacement', async ({ page, context }) => {
    // The operator owns the disposable native processes and their one shared DB.
    // This spec requests an ordinary stop/start through a private file handshake;
    // it never signals processes or controls a deployment target itself.
    const control = process.env.FILTEREST_E2E_NATIVE_REHEARSAL_DIRECTORY || '';
    test.skip(!control, 'Requires the explicit owned native rehearsal fixture.');
    test.setTimeout(180_000);
    expect(path.isAbsolute(control)).toBe(true);
    const directory = fs.lstatSync(control);
    expect(directory.isDirectory() && !directory.isSymbolicLink()).toBe(true);
    expect(directory.mode & 0o077).toBe(0);
    const manifest = JSON.parse(fs.readFileSync(path.join(control, 'fixture.json'), 'utf8'));
    const origin = new URL(manifest.origin);
    expect(origin.protocol).toBe('https:');
    expect(origin.hostname).toBe('127.0.0.1');
    expect(origin.port).not.toBe('');
    expect(new URL(page.url()).origin).toBe(origin.origin);
    expect(manifest.format).toBe('filterest-owned-native-browser-fixture-v1');
    expect(manifest.app_version).toBe('9.6.27');
    expect(manifest.database_version).toBe('9.13.18');
    expect(manifest.nonce).toMatch(/^[a-f0-9]{32}$/);
    expect(manifest.baseline_binary_sha256).not.toBe(manifest.candidate_binary_sha256);
    expect(manifest.baseline_git_commit).toBe('1af33db37826aafb66b91848dd425e9206e532c5');
    expect(manifest.candidate_git_commit).toMatch(/^[a-f0-9]{40}$/);
    expect(typeof manifest.candidate_source_dirty).toBe('boolean');
    const warmup = JSON.parse(fs.readFileSync(path.join(control, 'warmup-evidence.json'), 'utf8'));
    expect(warmup.nonce).toBe(manifest.nonce);
    expect(warmup.git_commit_sha).toBe(manifest.baseline_git_commit);
    expect(warmup.source_dirty).toBe(false);
    expect(warmup.app_version).toBe('9.6.27');
    const phase = (name: string) => fs.writeFileSync(path.join(control, 'phase.json'),
      JSON.stringify({ nonce: manifest.nonce, phase: name }), { mode: 0o600 });
    phase('authenticated');

    const readBuild = async (commit: string) => {
      const response = await page.request.get('/api/admin/version-info');
      expect(response.status()).toBe(200);
      const info = await response.json();
      expect(info.app_version).toBe('9.6.27');
      expect(info.db_version).toBe('9.13.18');
      expect(info.git_commit_sha).toBe(commit);
      return { app_version: info.app_version, db_version: info.db_version,
        git_commit_sha: info.git_commit_sha, source_dirty: info.source_dirty,
        build_id: info.build_id || '', built_at: info.built_at };
    };
    const baselineBuild = await readBuild(manifest.baseline_git_commit);
    expect(baselineBuild.source_dirty).toBe(false);
    phase('baseline_build_verified');

    const datasetName = buildTempDatasetName('e2e_native_png_retry');
    const languageBaseline = new Set((await readLangKeyInventory(page.request)).allLangKeys);
    const other = await context.newPage();
    await createTempDataset(page, { datasetName, columns: { id: 'SERIAL', title: 'TEXT' } });
    phase('dataset_created');
    let replaced = false;
    try {
      expect((await postJsonWithCsrf(page, '/api/asset-linking/images/enable', {
        parent_table: datasetName, max_file_size_mb: 10,
      })).status).toBe(201);
      for (const [tab, title] of [[page, 'PNG reply lost'], [other, 'Concurrent independent save']] as const) {
        await openTempDataset(tab, datasetName, 'table');
        await openAddRowForm(tab);
        await tab.getByTestId('form-input-title').first().fill(title);
      }
      phase('forms_open');
      const form = page.getByTestId('add-row-form').first();
      await goToAddRowSection(page, 'row_article_section_images');
      await form.getByTestId('child-file-upload-image').first().setInputFiles({
        name: 'replay.png', mimeType: 'image/png',
        buffer: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=', 'base64'),
      });
      phase('png_selected');
      // The public form puts Submit on its final page, even when that page is
      // a managed relation. Follow the normal section navigator on both tabs.
      for (const tab of [page, other]) {
        await goToAddRowSectionContaining(tab, '[data-testid="btn-add-row-submit"]');
      }

      let firstAttempt = '';
      let firstPost = true;
      let committed = false;
      const attempts: string[] = [];
      await page.route('**/api/add-row-multipart?*', async (route) => {
        const request = route.request();
        if (request.method() !== 'POST' || new URL(request.url()).searchParams.get('dataset') !== datasetName) {
          await route.continue();
          return;
        }
        // Inspect only the random attempt field; never store the multipart body.
        const body = request.postDataBuffer()?.toString('latin1') || '';
        const attempt = body.match(/name="submission_attempt_id"\r\n\r\n([a-f0-9-]{36})\r\n/)?.[1] || '';
        expect(attempt).toMatch(/^[a-f0-9-]{36}$/);
        attempts.push(attempt);
        if (firstPost) {
          firstPost = false;
          firstAttempt = attempt;
          const response = await route.fetch({ maxRetries: 0 });
          expect(response.status()).toBe(201);
          // A real successful response exists before only its browser delivery
          // is discarded. This is post-commit response loss, not an aborted save.
          committed = true;
          await route.abort('failed');
        } else {
          expect(attempt).toBe(firstAttempt);
          await route.continue();
        }
      });

      const independent = other.waitForResponse((response) =>
        new URL(response.url()).pathname === '/api/add-row-multipart' && response.request().method() === 'POST');
      await Promise.all([
        form.getByTestId('btn-add-row-submit').first().click(),
        other.getByTestId('btn-add-row-submit').first().click(),
      ]);
      expect((await independent).status()).toBe(201);
      await expect.poll(() => committed).toBe(true);
      await expect(form).toBeVisible();
      const before = await fetchDatasetRows(page, datasetName);
      expect(before).toHaveLength(2);
      const row = before.find((item) => item.title === 'PNG reply lost');
      expect(row).toBeTruthy();
      const children = await fetchDynamicChildren(page, datasetName, row!.id as number);
      const assets = children.find((item) => item.relation_kind === 'shared_asset')?.rows;
      expect(Array.isArray(assets) && assets.length).toBe(1);

      const request = { format: manifest.format, nonce: manifest.nonce, action: 'replace' };
      phase('both_saves_committed');
      fs.writeFileSync(path.join(control, 'replace-request.json'), JSON.stringify(request), { flag: 'wx', mode: 0o600 });
      await expect.poll(() => fs.existsSync(path.join(control, 'replacement-ready.json')), { timeout: 90_000 }).toBe(true);
      const ready = JSON.parse(fs.readFileSync(path.join(control, 'replacement-ready.json'), 'utf8'));
      expect(ready.nonce).toBe(manifest.nonce);
      expect(ready.candidate_binary_sha256).toBe(manifest.candidate_binary_sha256);
      expect(ready.database_version).toBe('9.13.18');
      replaced = true;
      const candidateBuild = await readBuild(manifest.candidate_git_commit);
      expect(candidateBuild.source_dirty).toBe(manifest.candidate_source_dirty);
      phase('candidate_build_verified');

      // No page reload or recreated form: its File and attempt id must survive.
      await expect(form).toBeVisible();
      await expect(form.getByTestId('form-input-title').first()).toHaveValue('PNG reply lost');
      const replay = page.waitForResponse((response) =>
        new URL(response.url()).pathname === '/api/add-row-multipart' && response.request().method() === 'POST');
      await form.getByTestId('btn-add-row-submit').first().click();
      expect((await replay).status()).toBe(201);
      await expect(form).toBeHidden();
      const after = await fetchDatasetRows(page, datasetName);
      expect(after).toEqual(before);
      expect(await fetchDynamicChildren(page, datasetName, row!.id as number)).toEqual(children);
      expect(attempts).toEqual([firstAttempt, firstAttempt]);
      fs.writeFileSync(path.join(control, 'browser-proof.json'), JSON.stringify({
        format: 'filterest-native-browser-replay-proof-v1', nonce: manifest.nonce,
        rows: after.length, png_assets: assets.length, same_attempt: true,
        old_open_form: true, concurrent_independent_save: true, response_lost_after_commit: true,
        baseline_build: baselineBuild, candidate_build: candidateBuild,
      }), { flag: 'wx', mode: 0o600 });
      // The fixture compares the actual media byte inventory before this
      // test's intentional dataset cleanup removes its managed image.
      await expect.poll(() => fs.existsSync(path.join(control, 'media-verified.json')), { timeout: 15_000 }).toBe(true);
      expect(JSON.parse(fs.readFileSync(path.join(control, 'media-verified.json'), 'utf8')).nonce).toBe(manifest.nonce);
    } finally {
      await other.close();
      // If replacement has not completed, the fixture preserves the failure;
      // do not send cleanup to an uncertain or stopped generation.
      if (replaced) {
        await page.keyboard.press('Escape').catch(() => {});
        await dropTempDataset(page, datasetName);
        // Reuse the strict existing fixture cleanup: complete the managed
        // child's absence evidence, then remove only our new proven keys.
        await cleanupDatasetViaRequest(page.request, `${datasetName}_assets`);
        const run = getCurrentArtifactRun();
        if (!run) throw new Error('Native H6 fixture lost its artifact ownership registry.');
        const runDirectory = path.join(resolveArtifactRegistryRoot(), run.runId);
        const completed = readCompletedDatasetNames(runDirectory, run.runId);
        const allNames = [...completed, ...listRegisteredTestArtifacts()
          .filter((entry) => entry.kind === 'dataset').map((entry) => entry.name)];
        const columns = readRecordedDatasetColumns(runDirectory, run.runId, allNames);
        const ownNames = new Set([datasetName, `${datasetName}_assets`]);
        const ownedColumns = new Map([...columns].filter(([name]) => ownNames.has(name) && completed.includes(name)));
        expect(ownedColumns.size).toBe(2);
        await cleanupDatasetLanguageKeys(page.request, languageBaseline, ownedColumns);
      }
    }
  });
});
