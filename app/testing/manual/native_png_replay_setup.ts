// native_png_replay_setup.ts
// Provisions one synthetic warm table through the released application's normal API/UI.
// Captures old-source language-key effects before the unchanged stock E2E baseline.
// The native fixture owns the whole fresh database and removes it on completion.
import { chromium, expect, type FullConfig } from '@playwright/test';
import * as fs from 'node:fs';
import * as path from 'node:path';
import * as os from 'node:os';
import globalSetup from '../e2e/global-setup';
import { loadCredentials, openLoginEntry, submitCredentialsAndWaitForOtp,
  waitForAuthenticatedApp, loadOtpCode } from '../e2e/helpers/auth';
import { openTempDataset } from '../e2e/helpers/temp-dataset';
import { openAddRowForm, goToAddRowSection } from '../e2e/helpers/navigation';
import { fetchCsrfTokenForRequest } from '../e2e/helpers/test-artifact-csrf-reader';
import { readLangKeyInventory } from '../e2e/helpers/test-artifact-cleanup';
import { readLangKeySources } from '../e2e/helpers/lang-key-source-inventory';

export default async function setup(config: FullConfig) {
  // Direct use of this config must obey the same real network boundary.
  const host = JSON.parse(fs.readFileSync('/run/filterest-native-host-network.json', 'utf8'));
  expect(process.getuid!()).not.toBe(0);
  expect(Object.keys(os.networkInterfaces())).toEqual(['lo']);
  expect(fs.statSync('/proc/self/ns/net').ino).not.toBe(host.namespace_inode);
  const control = process.env.FILTEREST_E2E_NATIVE_REHEARSAL_DIRECTORY || '';
  if (!path.isAbsolute(control)) throw new Error('Owned native fixture directory required.');
  const manifest = JSON.parse(fs.readFileSync(path.join(control, 'fixture.json'), 'utf8'));
  const origin = new URL(manifest.origin);
  expect(origin.protocol).toBe('https:');
  expect(origin.hostname).toBe('127.0.0.1');
  expect(manifest.nonce).toMatch(/^[a-f0-9]{32}$/);
  const browser = await chromium.launch();
  try {
    const context = await browser.newContext({ baseURL: origin.origin, ignoreHTTPSErrors: true,
      extraHTTPHeaders: { 'X-Bypass-Ratelimit': 'test-mode' } });
    const page = await context.newPage();
    await openLoginEntry(page, '', origin.origin);
    const credentials = loadCredentials();
    await page.getByTestId('login-username').fill(credentials.username);
    await page.getByTestId('login-password').fill(credentials.password);
    if (await submitCredentialsAndWaitForOtp(page)) {
      await page.getByTestId('login-otp').fill(loadOtpCode());
      await submitCredentialsAndWaitForOtp(page);
    }
    await waitForAuthenticatedApp(page);
    const versionResponse = await context.request.get('/api/admin/version-info');
    expect(versionResponse.status()).toBe(200);
    const version = await versionResponse.json();
    expect(version.app_version).toBe('9.6.27');
    expect(version.git_commit_sha).toBe(manifest.baseline_git_commit);
    expect(version.source_dirty).toBe(false); // Warmup must happen on the released source.
    const before = await readLangKeyInventory(context.request);
    const datasetName = `e2e_native_baseline_${manifest.nonce.slice(0, 12)}`;
    const datasetResponse = await context.request.get('/api/datasets');
    expect(datasetResponse.status()).toBe(200);
    const datasets = (await datasetResponse.json()).datasets as Array<Record<string, unknown>>;
    const folder = datasets.find((item) => item.is_top_level_in_current_project === true && Number(item.folder_id) > 0)
      || datasets.find((item) => item.is_in_current_project === true && Number(item.folder_id) > 0);
    expect(folder).toBeTruthy();
    const post = async (url: string, data: Record<string, unknown>) => context.request.post(url, {
      headers: { 'X-CSRF-Token': await fetchCsrfTokenForRequest(context.request) }, data,
    });
    const createdResponse = await post('/api/create_dataset', { dataset_name: datasetName,
      column_list: [{ name: 'id', data_type: 'SERIAL' }, { name: 'title', data_type: 'TEXT' }],
      folder_id: folder!.folder_id, grant_users_read: false, grant_guests_read: false });
    expect(createdResponse.status()).toBe(201);
    const created = await createdResponse.json();
    expect(created.dataset_name).toBe(datasetName);
    expect(Number.isSafeInteger(created.table_uid) && created.table_uid > 0).toBe(true);
    expect((await post('/api/asset-linking/images/enable', { parent_table: datasetName,
      max_file_size_mb: 10 })).status()).toBe(201);
    await openTempDataset(page, datasetName, 'table');
    await openAddRowForm(page);
    await goToAddRowSection(page, 'row_article_section_images');
    await expect(page.getByTestId('child-file-upload-image').first()).toBeVisible();
    const after = await readLangKeyInventory(context.request);
    const existing = new Set(before.allLangKeys);
    const added = after.allLangKeys.filter((key) => !existing.has(key));
    const generic = added.filter((key) => !key.includes(datasetName));
    const sources = await readLangKeySources(context.request, generic);
    fs.writeFileSync(path.join(control, 'warmup-evidence.json'), JSON.stringify({
      format: 'filterest-released-native-ui-warmup-v1', nonce: manifest.nonce,
      git_commit_sha: version.git_commit_sha, source_dirty: version.source_dirty,
      app_version: version.app_version, dataset: datasetName, table_uid: created.table_uid,
      before_count: before.totalLangKeyCount, after_count: after.totalLangKeyCount,
      added, generic_added: generic, generic_sources: Object.fromEntries(sources),
    }), { flag: 'wx', mode: 0o600 });
    await context.close();
  } finally { await browser.close(); }
  // No baseline rewrite or cleanup exemption: run the existing suite setup only
  // after ordinary fixture provisioning has completed on the released binary.
  await globalSetup(config);
}
