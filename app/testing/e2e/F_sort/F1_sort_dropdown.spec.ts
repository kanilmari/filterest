// F1_sort_dropdown.spec.ts
// Verifies rendered sort order and the scoped, persistent sorting defaults.
// Connects native dropdown interactions with listing and settings API evidence.
// Keeps timestamp fixtures within the platform-managed create contract.
import { test } from '../helpers/owned-listing-fixture';
import { dropdownCases, prepareDropdownPage } from '../helpers/dropdown-appearance';
import { expect, type Page } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { navigateToDataset, waitForDataLoaded } from '../helpers/navigation';
import { switchToView } from '../helpers/view-switch';
import {
  buildTempDatasetName,
  createTempDataset,
  dropTempDataset,
  openTempDataset,
} from '../helpers/temp-dataset';

type SelectionFrame = {
  shown: boolean;
  opacity: number;
  selected?: string;
  checked: (string | undefined)[];
  chosen?: string;
};

type SelectionRecording = {
  frames: SelectionFrame[];
  hiddenAt?: number;
  changes: number;
  secondPress: boolean;
  blurred: boolean;
  replaced: boolean;
};

// Follow the original portal even if a refresh replaces the entire filter bar.
async function recordSelection(page: Page, suffix: string, reduced: boolean, double = false) {
  const menu = page.locator('[data-testid="sort-dropdown-list"]:visible').first();
  const label = menu.getByTestId(`sort-dropdown-option-${suffix}`).locator('.vdw-option-label');
  await label.scrollIntoViewIfNeeded();
  const box = (await label.boundingBox())!;
  const recording = await menu.evaluateHandle(list => {
    const visible = (el: Element) => el.isConnected && el.getClientRects().length > 0
      && getComputedStyle(el).visibility !== 'hidden';
    let changes = 0, secondPress = false, blurred = false, replaced = false;
    const onSort = () => { changes++; };
    const onPress = (event: MouseEvent) => {
      if (event.detail === 2 && event.target === list && list.classList.contains('vdw-dropdown-list--closing')) {
        secondPress = true;
      }
    };
    const onBlur = (event: FocusEvent) => {
      if (event.target instanceof Element && event.target.matches('.vdw-dropdown-input')) blurred = true;
    };
    const result = new Promise<SelectionRecording>(resolve => {
      list.addEventListener('click', () => {
        const start = performance.now();
        const sample = () => ({
          shown: visible(list), opacity: Number(getComputedStyle(list).opacity),
          selected: list.querySelector<HTMLElement>('.vdw-selected')?.dataset.testid,
          checked: [...list.querySelectorAll('.vdw-option-check')].filter(el => el.textContent === '✓')
            .map(el => el.parentElement?.dataset.testid),
          chosen: list.querySelector<HTMLElement>('.vdw-option--chosen')?.dataset.testid,
        });
        const frames: SelectionFrame[] = [];
        let hiddenAt: number | undefined;
        function inspect() {
          if (!visible(list)) hiddenAt ??= performance.now() - start;
          if ([...document.querySelectorAll('[data-testid="sort-dropdown-list"]')]
            .some(el => el !== list && visible(el))) replaced = true;
        }
        const observer = new MutationObserver(records => {
          // A synchronous remove/reinsert can be invisible by the next frame.
          if (records.some(record => [...record.removedNodes].some(node => node.contains(list)))) {
            hiddenAt ??= performance.now() - start;
          }
          inspect();
        });
        observer.observe(document.body, { childList: true, subtree: true, attributes: true, attributeFilter: ['class', 'style'] });
        window.addEventListener('dataset-sort-sync-changed', onSort);
        document.addEventListener('mousedown', onPress, true);
        document.addEventListener('blur', onBlur, true);
        function frame() {
          inspect();
          frames.push(sample());
          if (performance.now() - start < 410) {
            requestAnimationFrame(frame);
            return;
          }
          observer.disconnect();
          window.removeEventListener('dataset-sort-sync-changed', onSort);
          document.removeEventListener('mousedown', onPress, true);
          document.removeEventListener('blur', onBlur, true);
          resolve({ frames, hiddenAt, changes, secondPress, blurred, replaced });
        }
        requestAnimationFrame(frame);
      }, { capture: true, once: true });
    });
    return { result };
  });
  const x = box.x + box.width / 2, y = box.y + box.height / 2;
  if (double) await page.mouse.dblclick(x, y);
  else await page.mouse.click(x, y);
  const proof = await recording.evaluate(handle => handle.result);
  await recording.dispose();
  expect(proof.replaced).toBe(false);
  expect(proof.changes).toBe(1);
  if (double) {
    expect(proof.secondPress).toBe(true);
    expect(proof.blurred).toBe(false);
  }
  if (reduced) {
    expect(proof.frames.every(frame => !frame.shown)).toBe(true);
    return;
  }
  expect(proof.hiddenAt).toBeGreaterThanOrEqual(100);
  expect(proof.hiddenAt).toBeLessThanOrEqual(400);
  const first = proof.frames[0];
  expect(first.shown).toBe(true);
  expect(first.opacity).toBeGreaterThanOrEqual(0.9);
  const expected = 'sort-dropdown-option-' + (suffix === 'empty' ? 'newest-desc' : suffix);
  for (const frame of proof.frames.filter(frame => frame.shown)) {
    expect(frame.selected).toBe(expected);
    expect(frame.checked).toEqual([expected]);
    expect(frame.chosen).toBe('sort-dropdown-option-' + suffix);
  }
  expect(proof.frames.some(frame => frame.shown && frame.opacity > 0.05 && frame.opacity < 0.95)).toBe(true);
  expect(proof.frames.at(-1)?.shown).toBe(false);
}

test.use({ ownedListingRowCount: 8 });

test.describe('FX — Sort Dropdown', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
  });

  for (const appearance of dropdownCases) {
    test(`selection feedback and focus in ${appearance.name}`, async ({ page, ownedListingDataset }) => {
      await prepareDropdownPage(page, appearance);
      await openTempDataset(page, ownedListingDataset, 'table');
      await waitForDataLoaded(page, ownedListingDataset);
      await expect(page.locator('html')).toHaveAttribute('lang', appearance.language);
      await expect(page.locator('body')).toHaveClass(new RegExp(`${appearance.theme}-mode`));
      const trigger = page.locator('[data-testid="sort-dropdown-trigger"]:visible').first();
      const menu = page.locator('[data-testid="sort-dropdown-list"]:visible');
      await trigger.focus();
      await trigger.press('Enter');
      await expect(menu).toBeVisible();
      await trigger.press('Enter');
      await expect(menu).toHaveCount(0);
      await expect(trigger).toHaveCSS('caret-color', 'rgba(0, 0, 0, 0)');
      await expect(trigger).toHaveCSS('outline-style', 'none');
      await expect(trigger).toHaveCSS('box-shadow', 'none');
      await expect(trigger).toHaveCSS('transform', 'none');
      await expect(trigger).toHaveCSS('border-top-width', '0px');
      await expect(trigger.locator('..')).toHaveCSS('border-top-width', '1px');
      await expect(trigger.locator('..')).not.toHaveCSS('box-shadow', 'none');

      await trigger.click();
      await recordSelection(page, 'newest-asc', appearance.reduced, !appearance.reduced);
      await expect(trigger).toHaveAttribute('data-lang-key', 'sort_oldest');
      await expect(trigger).toBeFocused();
      await page.keyboard.press('Tab');
      await expect(trigger).not.toBeFocused();
      await expect(page.locator('body')).not.toBeFocused();

      await trigger.click();
      await recordSelection(page, 'empty', appearance.reduced);
      await expect(trigger).toHaveAttribute('data-lang-key', 'sort_newest');
      await expect(trigger).toBeFocused();
    });
  }

  for (const theme of ['light', 'dark'] as const) {
    test(`Newest and Oldest show their primary headers in ${theme} theme`, async ({ page, context, ownedListingDataset }) => {
      // Opposite OS preference proves the application's explicit theme wins.
      await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light' });
      // The account preference is authoritative after login. Supply its normal
      // GET response without writing shared settings or forcing rendered classes.
      await context.route(url => url.pathname === '/api/user-visual-preference', async route => {
        expect(route.request().method()).toBe('GET');
        await route.fulfill({ json: { configured: true, revision: 1, theme_mode: theme } });
      });
      await context.addInitScript(chosenTheme => {
        localStorage.setItem('theme', chosenTheme);
      }, theme);
      // Establish the requested theme on a normal entry before measurements;
      // the Newest-to-Oldest proof below never reloads to repair its rendering.
      await openTempDataset(page, ownedListingDataset, 'table');
      await waitForDataLoaded(page, ownedListingDataset);
      await switchToView(page, "table");
      await expect(page.locator('body')).toHaveClass(new RegExp(`${theme}-mode`));

      const sortBtn = page.locator('[data-testid="sort-dropdown-trigger"]:visible').first();
      await expect(sortBtn).toBeVisible({ timeout: 5000 });
      await sortBtn.click();

      const sortOption = page
        .locator('[data-testid="sort-dropdown-option-newest-desc"]:visible')
        .first();
      await expect(sortOption).toBeVisible({ timeout: 3000 });
      const sortedResponsePromise = page.waitForResponse((response) => {
        const url = new URL(response.url());
        return url.pathname === '/api/get-results'
          && url.searchParams.get('dataset') === ownedListingDataset
          && url.searchParams.get('sort_column') === '__newest'
          && url.searchParams.get('sort_order') === 'DESC'
          && Number(url.searchParams.get('offset') || 0) === 0;
      }, { timeout: 10000 });
      await sortOption.click();

      await expect(sortBtn).toHaveAttribute('data-lang-key', 'sort_newest', { timeout: 5000 });
      await expect(page).toHaveURL(/sort_column=__newest.*sort_order=DESC|sort_order=DESC.*sort_column=__newest/);
      const sortedResponse = await sortedResponsePromise;
      expect(sortedResponse.ok()).toBe(true);
      const { data, effective_sort: effectiveSort } = await sortedResponse.json() as {
        data: Array<{ id: number; created: string | null }>;
        effective_sort: { column: string; direction: string } | null;
      };
      expect(effectiveSort).toEqual({ column: 'created', direction: 'DESC' });
      const table = page.locator(("#" + ownedListingDataset + "_table"));
      const primaryIndicator = table.getByTestId(`column-sort-${effectiveSort!.column}`);
      const primaryHeader = table.getByTestId(`column-header-${effectiveSort!.column}`);
      await expect(primaryIndicator).toHaveText('▼');
      const newestLabel = await sortBtn.inputValue();
      await expect(primaryIndicator).toHaveAttribute('title', `${newestLabel}: created`);
      await expect(primaryHeader).toHaveAttribute('aria-label', await primaryIndicator.getAttribute('title') || '');
      await expect(primaryIndicator).toHaveAttribute('data-title-lang-key', 'sort_newest');
      await expect(primaryHeader).toHaveAttribute('data-aria-label-lang-key', 'sort_newest');
      await expect(primaryHeader).toHaveAttribute('aria-sort', 'descending');
      await expect(table.locator('thead [aria-sort]')).toHaveCount(1);
      const otherIndicators = table.locator('[data-testid^="column-sort-"]');
      await expect.poll(() => otherIndicators.evaluateAll((elements) =>
        elements.filter(element => element.textContent === '▲' || element.textContent === '▼').length,
      )).toBe(1);
      await expect(table.getByTestId('column-sort-id')).toHaveText('⇵');
      await expect(page.locator('body')).toHaveClass(new RegExp(`${theme}-mode`));
      expect(data.length, 'The sort proof needs multiple service rows').toBeGreaterThan(1);
      for (const row of data) {
        if (row.created != null) expect(Number.isFinite(Date.parse(row.created))).toBe(true);
      }
      // The header describes the primary created order; id only breaks ties.
      // Check actual created DESC NULLS LAST, id DESC order and rendered rows.
      const expectedRows = [...data].sort((left, right) => {
        if (left.created == null && right.created != null) return 1;
        if (right.created == null && left.created != null) return -1;
        const timeDifference = left.created != null && right.created != null
          ? Date.parse(right.created) - Date.parse(left.created) : 0;
        return timeDifference || right.id - left.id;
      });
      expect(data.map((row) => row.id)).toEqual(expectedRows.map((row) => row.id));
      const rows = page.locator(
        ("#" + ownedListingDataset + "_table_view_container [data-testid=\"dataset-view-table\"] tbody tr"),
      );
      await expect(rows.first()).toBeVisible({ timeout: 10000 });
      await expect.poll(
        () => rows.evaluateAll((elements) => elements.map((row) => row.getAttribute('data-row-id'))),
        { timeout: 10000 },
      ).toEqual(expectedRows.map((row) => String(row.id)));
      await test.info().attach(`newest-header-${theme}`, {
        body: await page.screenshot(), contentType: 'image/png',
      });

      // Repaint the same table from Newest to Oldest, including its accessible name.
      await sortBtn.click();
      const oldestResponsePromise = page.waitForResponse((response) => {
        const url = new URL(response.url());
        return url.pathname === '/api/get-results'
          && url.searchParams.get('dataset') === ownedListingDataset
          && url.searchParams.get('sort_column') === '__newest'
          && url.searchParams.get('sort_order') === 'ASC'
          && Number(url.searchParams.get('offset') || 0) === 0;
      }, { timeout: 10000 });
      await page.locator('[data-testid="sort-dropdown-option-newest-asc"]:visible').first().click();
      const oldestResponse = await oldestResponsePromise;
      expect(oldestResponse.ok()).toBe(true);
      const oldestResult = await oldestResponse.json() as {
        effective_sort: { column: string; direction: string } | null;
      };
      expect(oldestResult.effective_sort).toEqual({ column: 'created', direction: 'ASC' });
      const oldestColumn = oldestResult.effective_sort!.column;
      const oldestHeader = table.getByTestId(`column-header-${oldestColumn}`);
      const oldestIndicator = table.getByTestId(`column-sort-${oldestColumn}`);
      await expect(sortBtn).toHaveAttribute('data-lang-key', 'sort_oldest');
      const oldestLabel = await sortBtn.inputValue();
      await expect(oldestIndicator).toHaveText('▲');
      await expect(oldestIndicator).toHaveAttribute('title', `${oldestLabel}: ${oldestColumn}`);
      await expect(oldestHeader).toHaveAccessibleName(`${oldestLabel}: ${oldestColumn}`);
      await expect(oldestIndicator).toHaveAttribute('data-title-lang-key', 'sort_oldest');
      await expect(oldestHeader).toHaveAttribute('data-aria-label-lang-key', 'sort_oldest');
      await expect(oldestHeader).toHaveAttribute('aria-sort', 'ascending');
      await expect(table.locator('thead [aria-sort]')).toHaveCount(1);
      await expect(table.locator('thead [aria-sort="descending"]')).toHaveCount(0);
      await expect(page.locator('body')).toHaveClass(new RegExp(`${theme}-mode`));
      await test.info().attach(`oldest-header-${theme}`, {
        body: await page.screenshot(), contentType: 'image/png',
      });
    });
  }

  test('admin can open the scoped default action without changing the saved default', async ({ page, ownedListingDataset }) => {
    await navigateToDataset(page, ownedListingDataset);
    await waitForDataLoaded(page, ownedListingDataset);
    const defaultUrl = ("/api/dataset-sort-default?dataset=" + ownedListingDataset);
    const beforeResponse = await page.request.get(defaultUrl);
    expect(beforeResponse.ok()).toBe(true);
    const savedDefault = await beforeResponse.json();

    const sortBtn = page.locator('[data-testid="sort-dropdown-trigger"]:visible').first();
    await expect(sortBtn).toBeVisible({ timeout: 5000 });
    await sortBtn.click();

    const newestOption = page
      .locator('[data-testid="sort-dropdown-option-newest-desc"]:visible')
      .first();
    await expect(newestOption).toBeVisible({ timeout: 3000 });
    await newestOption.hover();

    const menu = page.locator('.vdw-dropdown-list:visible').first();
    const menuBox = await menu.boundingBox();
    const viewport = page.viewportSize();
    expect(menuBox).not.toBeNull();
    expect(viewport).not.toBeNull();
    expect(menuBox!.width).toBeLessThanOrEqual(380);
    expect(menuBox!.x).toBeGreaterThanOrEqual(0);
    expect(menuBox!.x + menuBox!.width).toBeLessThanOrEqual(viewport!.width);

    const setDefaultStar = newestOption.locator('.sort-default-star');
    await expect(setDefaultStar).toBeVisible();
    await expect(setDefaultStar).toHaveAttribute('aria-label', /Set default|Aseta oletukseksi/);
    await setDefaultStar.click();

    const modal = page.locator('.modal_overlay:visible').last();
    await expect(modal).toBeVisible();
    await expect(modal.locator('[data-lang-key="sort_default_for_me"]')).toBeVisible();
    await expect(modal.locator('[data-lang-key="sort_default_for_everyone"]')).toBeVisible();

    await page.keyboard.press('Escape');
    await expect(modal).toBeHidden();
    const afterResponse = await page.request.get(defaultUrl);
    expect(afterResponse.ok()).toBe(true);
    await expect(afterResponse.json()).resolves.toEqual(savedDefault);
  });

  test('admin can persist a personal default for a temporary dataset', async ({ page }) => {
    test.skip(test.info().project.name !== 'desktop-card');
    const datasetName = buildTempDatasetName('e2e_sort_default');

    await createTempDataset(page, {
      datasetName,
      columns: {
        id: 'SERIAL',
        title: 'TEXT',
        created: 'TIMESTAMPTZ',
      },
      // The create API refuses created/updated in row payloads (18356d0c).
      seedRows: [{
        title: 'Sorting default proof',
      }],
    });

    try {
      await openTempDataset(page, datasetName, 'card');

      const sortBtn = page.locator('[data-testid="sort-dropdown-trigger"]:visible').first();
      await expect(sortBtn).toBeVisible({ timeout: 5000 });
      await sortBtn.click();

      const newestOption = page
        .locator('[data-testid="sort-dropdown-option-newest-desc"]:visible')
        .first();
      await newestOption.hover();
      const saveResponsePromise = page.waitForResponse((response) => (
        response.url().includes('/api/dataset-sort-default/personal')
          && !response.url().includes('/delete')
          && response.request().method() === 'POST'
      ));
      await newestOption.locator('.sort-default-star').click();
      await expect(sortBtn).not.toBeFocused();
      await expect(newestOption).toBeVisible();
      const saveResponse = await saveResponsePromise;
      expect(saveResponse.ok()).toBe(true);

      await expect(
        page.locator('[data-testid="toast"]:visible').filter({ hasText: /newest|uusimmat/i }),
      ).toBeVisible({ timeout: 5000 });
      await expect(page.locator('.vdw-dropdown-list:visible')).toBeVisible();
      await expect(newestOption.locator('.family-star-icon--selected')).toBeVisible({ timeout: 5000 });

      const readResponse = await page.request.get(
        `/api/dataset-sort-default?dataset=${encodeURIComponent(datasetName)}`,
      );
      expect(readResponse.ok()).toBe(true);
      await expect(readResponse.json()).resolves.toMatchObject({
        dataset: datasetName,
        value: '__newest:DESC',
        scope: 'user',
        configured: true,
      });
    } finally {
      if (!page.isClosed()) {
        await dropTempDataset(page, datasetName);
      }
    }
  });
});
