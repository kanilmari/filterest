// owned-listing-fixture.ts
// Gives sorting and scrolling proofs enough real API-created rows on a fresh public install.
// Uses the normal artifact registry and exact numeric-identity cleanup through a fresh transport.
// Leaves public examples, shared settings, timestamp ownership and stock teardown intact.
import { test as base } from '@playwright/test';
import { login, loadCredentials } from './auth';
import { buildTempDatasetName, createTempDataset, openTempDataset } from './temp-dataset';
import { freshAdminRequest, removeOwnedDataset } from './test-dataset-teardown';

export const test = base.extend<{ ownedListingDataset: string; ownedListingRowCount: number }>({
  ownedListingRowCount: [80, { option: true }],
  ownedListingDataset: [async ({ page, playwright, ownedListingRowCount }, use, info) => {
    const name = buildTempDatasetName('e2e_owned_listing');
    if (!Number.isSafeInteger(ownedListingRowCount) || ownedListingRowCount < 2) {
      throw new Error('Owned listing proofs require at least two rows.');
    }
    await login(page, loadCredentials());
    try {
      await createTempDataset(page, {
        datasetName: name,
        columns: { id: 'SERIAL', title: 'TEXT', description: 'TEXT', created: 'TIMESTAMPTZ' },
        // created/updated belong to the platform; do not write those row fields.
        seedRows: Array.from({ length: ownedListingRowCount }, (_, index) => ({
          title: `Listing row ${String(index + 1).padStart(3, '0')}`,
          description: 'Owned scrolling and sorting example. '.repeat(12),
        })),
      });
      // Publish the API-created dataset through normal navigation before the
      // test starts proving same-page scrolling, sorting or mounted-node state.
      await openTempDataset(page, name, 'table');
      await use(name);
    } finally {
      // Independent from a timed-out/closed page. The shared helper accepts only
      // this run's confirmed numeric dataset identity, including partial setup.
      const request = await freshAdminRequest(playwright, info);
      try { await removeOwnedDataset(request, { name }); }
      finally { await request.dispose(); }
    }
  }, { timeout: 120_000 }],
});
