/**
 * G7_dataset_scroll_retention.spec.ts
 *
 * Verifies that switching between already-mounted dataset tabs preserves both
 * the infinite-scroll result set and the user's logical viewport anchor.
 */

import { test } from '../helpers/owned-listing-fixture';
import { expect, type Page } from '@playwright/test';
import { login } from '../helpers/auth';
import { navigateToDataset, waitForDataLoaded } from '../helpers/navigation';
import { switchToView } from '../helpers/view-switch';

type DatasetViewportSnapshot = {
  cardCount: number;
  scrollTop: number;
  anchorId: string;
  anchorOffset: number;
};

async function readDatasetViewport(page: Page, datasetName: string): Promise<DatasetViewportSnapshot> {
  return page.evaluate((fixtureDataset) => {
    const container = document.getElementById((fixtureDataset + "_card_view_container"));
    if (!(container instanceof HTMLElement)) {
      throw new Error('Owned listing card scroll container is missing.');
    }

    const containerTop = container.getBoundingClientRect().top;
    const cards = Array.from(container.querySelectorAll('.card[data-id]'))
      .filter((candidate): candidate is HTMLElement => candidate instanceof HTMLElement);
    const anchor = cards.find((card) => card.getBoundingClientRect().bottom > containerTop + 1);
    if (!anchor?.dataset.id) {
      throw new Error('Could not resolve the top visible owned listing card.');
    }

    return {
      cardCount: cards.length,
      scrollTop: container.scrollTop,
      anchorId: anchor.dataset.id,
      anchorOffset: anchor.getBoundingClientRect().top - containerTop,
    };
  }, datasetName);
}

test.describe('G7 — Dataset tab scroll retention', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('keeps loaded cards and the logical viewport anchor across dataset tabs', async ({ page, ownedListingDataset }, testInfo) => {
    test.skip(!['desktop-card', 'firefox'].includes(testInfo.project.name));
    await page.setViewportSize({ width: 2200, height: 1200 });

    await navigateToDataset(page, ownedListingDataset);
    await waitForDataLoaded(page, ownedListingDataset);
    await switchToView(page, 'card');

    const listingContainer = page.locator(("#" + ownedListingDataset + "_card_view_container"));
    await expect(listingContainer).toBeVisible({ timeout: 10_000 });

    const initialCardCount = await listingContainer.locator('.card[data-id]').count();
    for (let attempt = 0; attempt < 4; attempt += 1) {
      if (await listingContainer.locator('.card[data-id]').count() > initialCardCount) break;
      await listingContainer.hover();
      const { top, max } = await listingContainer.evaluate(el => ({
        top: el.scrollTop, max: el.scrollHeight - el.clientHeight,
      }));
      if (top + 1 >= max) break;
      // wheel() returns before Chromium applies the delta. Finish that motion
      // before sampling the anchor or sending a second wheel event.
      await page.mouse.wheel(0, 4_000);
      await expect.poll(() => listingContainer.evaluate(el => el.scrollTop))
        .toBeGreaterThanOrEqual(Math.min(top + 4_000, max) - 1);
    }
    await expect.poll(
      () => listingContainer.locator('.card[data-id]').count(),
      { timeout: 10_000 },
    ).toBeGreaterThanOrEqual(initialCardCount);
    await expect.poll(
      () => listingContainer.evaluate((element) => element.scrollTop),
      { timeout: 5_000 },
    ).toBeGreaterThan(0);

    const beforeSwitch = await readDatasetViewport(page, ownedListingDataset);
    const retainedNodeCount = await listingContainer.locator('.card[data-id]').evaluateAll((cards) => {
      cards.forEach((card, index) => {
        Object.defineProperty(card, '__datasetScrollRetentionProof', {
          configurable: true,
          value: `retained-${index}`,
        });
      });
      return cards.length;
    });

    await page.locator('[data-testid="tab-system_users"]:visible').first().click();
    await waitForDataLoaded(page, 'system_users');
    await expect(page.locator('#system_users_container')).toBeVisible({ timeout: 10_000 });
    await page.locator(("[data-testid=\"tab-" + ownedListingDataset + "\"]:visible")).first().click();
    await expect(listingContainer).toBeVisible({ timeout: 10_000 });

    const afterSwitch = await readDatasetViewport(page, ownedListingDataset);
    const retainedNodesAfterSwitch = await listingContainer.locator('.card[data-id]').evaluateAll((cards) => (
      cards.filter((card, index) => (
        (card as HTMLElement & { __datasetScrollRetentionProof?: string })
          .__datasetScrollRetentionProof === `retained-${index}`
      )).length
    ));
    expect(afterSwitch.cardCount).toBe(beforeSwitch.cardCount);
    expect(retainedNodesAfterSwitch).toBe(retainedNodeCount);
    expect(afterSwitch.anchorId).toBe(beforeSwitch.anchorId);
    expect(afterSwitch.anchorOffset).toBeCloseTo(beforeSwitch.anchorOffset, 0);
    expect(afterSwitch.scrollTop).toBeCloseTo(beforeSwitch.scrollTop, 0);
  });
});
