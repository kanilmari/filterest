/**
 * T6_update_oids.spec.ts
 *
 * Verifies that the admin bootstrap still triggers the update OIDs request.
 */

import { test, expect } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { waitForAppReady } from '../helpers/navigation';

test.describe('T6 — Update OIDs', () => {
  test.use({ storageState: { cookies: [], origins: [] } });
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test('update OIDs request runs during admin app bootstrap', async ({ page }) => {
    // A previous bootstrap in the shared login state can suppress the refresh for ten minutes.
    const [response] = await Promise.all([
      page.waitForResponse((response) => {
        const url = new URL(response.url());
        return url.pathname === '/api/update-oids' && response.request().method() === 'POST';
      }, { timeout: 15000 }),
      login(page, credentials),
    ]);
    await waitForAppReady(page);
    expect(new URL(response.url()).searchParams.get('only_if_changed')).toBe('true');
    expect(response.status()).toBe(200);
    expect(response.ok()).toBe(true);
  });
});
