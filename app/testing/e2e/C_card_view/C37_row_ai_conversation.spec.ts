// K124: a row chat opens explicitly and cannot post after its row is deleted.
// The provider is never called: this spec only asks with a token for a row that no longer exists.
import { expect, test } from '@playwright/test';
import { openArticleDisclosure } from '../helpers/article-disclosures';
import { login, loadCredentials } from '../helpers/auth';
import { buildTempDatasetName, createTempDataset, dropTempDataset, fetchCsrfTokenForRequest,
  openTempDatasetRowArticle } from '../helpers/temp-dataset';

const route = '/api/app/ai-chat/row-conversation';
const tab = 'button[data-tab-key="__row_ai_chat"]';
const panel = 'div[data-tab-key="__row_ai_chat"]';

test('a deleted row refuses its open AI conversation while a sibling remains available', async ({ page }) => {
  const dataset = buildTempDatasetName('e2e_row_ai_chat');
  await login(page, loadCredentials());
  await createTempDataset(page, { datasetName: dataset, columns: { id: 'SERIAL', title: 'TEXT' },
    seedRows: [{ title: 'Row to remove' }, { title: 'Row to keep' }] });
  try {
    await openTempDatasetRowArticle(page, dataset, 1);
    const section = await openArticleDisclosure(page, 'related_rows');
    const opened = page.waitForResponse(response => response.url().endsWith(route)
        && response.request().postDataJSON().action === 'open');
    await section.locator(tab).click();
    const response = await opened;
    expect(response.ok(), await response.text()).toBe(true);
    const { row_token, revision } = await response.json();
    const owner = response.request().postDataJSON().owner_id;
    expect(row_token).toMatch(/^[a-f0-9-]{36}$/);
    await expect(section.locator(panel).locator('textarea')).toBeEnabled();

    const csrf = await fetchCsrfTokenForRequest(page.request);
    const headers = { 'X-CSRF-Token': csrf };
    // These are normal, authenticated application actions on a test-owned dataset.
    const deleted = await page.request.post('/api/delete-rows?dataset=' + encodeURIComponent(dataset),
      { headers, data: { ids: [1] } });
    expect(deleted.ok(), await deleted.text()).toBe(true);
    const stale = await page.request.post(route, { headers, data: {
      action: 'ask', dataset, row_id: '1', owner_id: owner, row_token, revision, question: 'Do not send',
    } });
    expect(stale.status()).toBe(404);

    const sibling = await page.request.post(route, { headers, data: {
      action: 'open', dataset, row_id: '2', owner_id: owner,
    } });
    expect(sibling.ok(), await sibling.text()).toBe(true);
    const other = await sibling.json();
    expect(other.row_token).not.toBe(row_token);
    expect(other.messages).toEqual([]);
  } finally {
    await dropTempDataset(page, dataset);
  }
});
