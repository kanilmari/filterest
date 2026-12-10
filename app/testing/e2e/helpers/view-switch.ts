/**
 * view-switch.ts — View switching helpers for E2E tests.
 *
 * Handles switching between card view, big card view, table view, etc.
 * Used by the Playwright matrix to set up the correct view before each test.
 *
 * Direct view buttons expose stable `view-btn-*` data-testid anchors.
 * Dropdown views (tree/ticket/settings) live inside the `view-dropdown-more`
 * VanillaDropdown wrapper.
 *
 * See source: frontend/reusable_components/filterbar/admin_buttons/create_admin_buttons.js
 */

import { expect, type Locator, type Page } from '@playwright/test';
import {
  closeActiveFilterbarIfOpen,
  isVisibleWithin,
  openActiveFilterbarIfCollapsed,
  revealActiveFilterbarSection,
  waitForActiveFilterbarLayout,
} from './filterbar';
import { getActiveDatasetContainer } from './active-dataset';

export type CardView = 'normal' | 'big';
export type ViewMode = 'table' | 'card' | 'article_view' | 'normal' | 'tree' | 'transposed' | 'ticket' | 'settings';
export type SwitchToViewOptions = {
  allowMissing?: boolean;
};

/** Maps viewKey → stable data-testid for direct view buttons */
const DIRECT_VIEW_TEST_IDS: Partial<Record<ViewMode, string>> = {
  table: 'view-btn-table',
  card: 'view-btn-card',
  article_view: 'view-btn-article_view',
  normal: 'view-btn-normal',
  transposed: 'view-btn-transposed',
};

/** Maps viewKey → stable data-testid for dropdown-only views */
const DROPDOWN_VIEW_TEST_IDS: Partial<Record<ViewMode, string>> = {
  tree: 'view-dropdown-more-option-tree',
  ticket: 'view-dropdown-more-option-ticket',
  settings: 'view-dropdown-more-option-settings',
};

/** Maps a requested view to the render container suffix that proves it is already active. */
const VIEW_SURFACE_SUFFIXES: Record<ViewMode, string> = {
  table: 'table_view_container',
  card: 'card_view_container',
  article_view: 'article_view_container',
  normal: 'normal_view_container',
  tree: 'tree_view_container',
  transposed: 'transposed_view_container',
  ticket: 'ticket_view_container',
  settings: 'settings_view_container',
};

/**
 * Detects whether the requested view's rendered container is already visible.
 * Bridges permission-limited selector controls and the actual active dataset surface.
 * Exists so tests can accept an already-correct view without requiring a redundant button.
 */
async function isRequestedViewSurfaceActive(container: Locator, viewMode: ViewMode): Promise<boolean> {
  return container.evaluate((activeTableParts, surfaceSuffix) => {
    const containerStyle = getComputedStyle(activeTableParts);
    if (containerStyle.display === 'none' || containerStyle.visibility === 'hidden'
      || activeTableParts.getClientRects().length === 0) return false;
    const tablePartsSuffix = '_tab_parts_container';
    if (!activeTableParts.id.endsWith(tablePartsSuffix)) {
      return false;
    }

    const datasetName = activeTableParts.id.slice(0, -tablePartsSuffix.length);
    const requestedSurface = document.getElementById(`${datasetName}_${surfaceSuffix}`);
    if (!(requestedSurface instanceof HTMLElement) || !activeTableParts.contains(requestedSurface)) {
      return false;
    }

    const style = getComputedStyle(requestedSurface);
    return style.display !== 'none'
      && style.visibility !== 'hidden'
      && requestedSurface.getClientRects().length > 0;
  }, VIEW_SURFACE_SUFFIXES[viewMode]);
}

/** Opens the shared view-selector disclosure when the current UI keeps tool groups collapsed. */
async function openViewSelectorSectionIfCollapsed(page: Page, container: Locator): Promise<void> {
  const section = container.locator('.dataset-filter-views-section:visible').first();
  if (!await isVisibleWithin(section, 2000)) {
    return;
  }
  if (!await section.evaluate((element) => element.classList.contains('is-collapsed'))) {
    return;
  }

  await revealActiveFilterbarSection(page, 'views', container);
  await expect(section).not.toHaveClass(/\bis-collapsed\b/, { timeout: 5000 });
}

/**
 * Switches to the specified view mode using the view selector buttons.
 *
 * For direct views (table/card/normal/transposed): clicks the matching
 * `view-btn-*` button.
 *
 * For dropdown views (tree/ticket/settings): opens the custom view dropdown
 * trigger and selects the matching option.
 *
 * By default, missing view controls are treated as failures so tests do not
 * silently pass while exercising the wrong view. Callers can opt back into the
 * legacy silent behavior with `{ allowMissing: true }`.
 */
export async function switchToView(
  page: Page,
  viewMode: ViewMode,
  options: SwitchToViewOptions = {},
): Promise<void> {
  const { allowMissing = false } = options;
  const container = await getActiveDatasetContainer(page);
  await container.evaluate((parts) => {
    const candidates = Array.from(parts.querySelectorAll('.scrollable_content')) as HTMLElement[];
    const activeContainer = candidates.find((element) => {
      const style = window.getComputedStyle(element);
      return style.display !== 'none' && style.visibility !== 'hidden' && element.getClientRects().length > 0;
    });

    if (activeContainer) {
      activeContainer.scrollTop = 0;
    }
    window.scrollTo(0, 0);
  });

  if (await isRequestedViewSurfaceActive(container, viewMode)) {
    return;
  }

  await waitForActiveFilterbarLayout(page, container, { allowMissingPanel: true });
  const openedFilterbarForSwitch = await openActiveFilterbarIfCollapsed(page, container);

  try {
    await openViewSelectorSectionIfCollapsed(page, container);
    const directTestId = DIRECT_VIEW_TEST_IDS[viewMode];
    if (directTestId) {
      const btnByTestId = container.locator(`[data-testid="${directTestId}"]:visible`).first();
      if (await isVisibleWithin(btnByTestId, 3000)) {
        await btnByTestId.scrollIntoViewIfNeeded();
        await btnByTestId.click({ timeout: 5000 });
        await expect.poll(
          () => isRequestedViewSurfaceActive(container, viewMode),
          { timeout: 5000 },
        ).toBe(true);
        return;
      }
      if (!allowMissing) {
        throw new Error(`Required direct view control "${viewMode}" was not visible.`);
      }
      return;
    }

    const dropdownOptionTestId = DROPDOWN_VIEW_TEST_IDS[viewMode];
    if (dropdownOptionTestId) {
      const dropdownContainer = container.locator('[data-testid="view-dropdown-more"]:visible').first();
      if (await isVisibleWithin(dropdownContainer, 3000)) {
        // VanillaDropdown portals its menu to body and closes it on a document click outside it, but its trigger
        // stops propagation, so a menu another dataset left open would stay open. Close every open menu first, so
        // the scoped trigger opens the only visible one.
        const menuSelector = '[data-testid="view-dropdown-more-list"]:visible';
        if (await page.locator(menuSelector).count() > 0) {
          await page.evaluate(() => document.body.dispatchEvent(new MouseEvent('click', { bubbles: true })));
        }
        const trigger = dropdownContainer.locator('[data-testid="view-dropdown-more-trigger"]:visible').first();
        if (await isVisibleWithin(trigger, 2000)) {
          await trigger.scrollIntoViewIfNeeded();
          await trigger.click({ timeout: 5000 });
        }
        // Exactly one visible menu now: the one the requested dataset's trigger opened.
        const openMenus = page.locator(menuSelector);
        const option = openMenus.getByTestId(dropdownOptionTestId);
        if (await openMenus.count() === 1 && await isVisibleWithin(option, 3000)) {
          await option.scrollIntoViewIfNeeded();
          await option.click({ timeout: 5000 });
          await expect.poll(
            () => isRequestedViewSurfaceActive(container, viewMode),
            { timeout: 5000 },
          ).toBe(true);
          return;
        }
      }
      if (!allowMissing) {
        throw new Error(`Required dropdown view control "${viewMode}" was not visible.`);
      }
      return;
    }

    if (!allowMissing) {
      throw new Error(`Unsupported or unavailable view mode "${viewMode}".`);
    }
  } finally {
    if (openedFilterbarForSwitch) {
      await closeActiveFilterbarIfOpen(page, container);
    }
  }
}

/**
 * Opens an article with a normal pointer click on the active card view's first header.
 * Returns true if the big card was opened, false if no cards are available.
 *
 * expectedDataset lets a caller require an exact active dataset; without it,
 * the shared active-dataset resolver uses the current selection. Retained
 * inactive tabs never supply a header. C2/C3 require the known public seed to
 * open; no-card false is still available to callers with optional data.
 * With no explicit target, an already-visible article still returns true; an
 * explicit target is validated first. Article controls may be portalled, so
 * visibility is checked separately from the active list container.
 * Specs that own a known row can use openTempDatasetRowArticle instead, including
 * its Show more fallback for cards without a header field.
 */
export async function openBigCard(page: Page, expectedDataset?: string): Promise<boolean> {
  // An explicit target must be validated even when some article is already open.
  const requestedContainer = expectedDataset
    ? await getActiveDatasetContainer(page, expectedDataset) : undefined;
  const visibleArticle = () => page.locator('[data-testid="big-card-container"]:visible');
  if (await isVisibleWithin(visibleArticle(), 1000)) {
    await page.waitForTimeout(750);
    return true;
  }

  const container = requestedContainer ?? await getActiveDatasetContainer(page);
  const partsId = await container.getAttribute('id');
  if (!partsId?.endsWith('_tab_parts_container')) {
    throw new Error('Active dataset has no card-view identity.');
  }
  const cardViewId = partsId.slice(0, -'_tab_parts_container'.length) + '_card_view_container';
  const cardHeader = container
    .locator(`[id=${JSON.stringify(cardViewId)}]:visible [data-testid="card-item-header"]`).first();
  if (await isVisibleWithin(cardHeader, 5000)) {
    await cardHeader.scrollIntoViewIfNeeded();
    await cardHeader.click({ timeout: 5000 });
    await expect(visibleArticle()).toBeVisible({ timeout: 5000 });
    await page.waitForTimeout(750);
    return true;
  }
  return false;
}

/**
 * Closes the open article through its visible chrome and verifies dismissal.
 * Uses the record bar for ordinary articles and the available close action in other layouts.
 */
export async function closeBigCard(page: Page): Promise<void> {
  const closeButton = page.locator(
    '[data-testid="row-article-record-bar-close"]:visible, [data-testid="shared-topbar-article-close"]:visible, [data-testid="big-card-close"]:visible',
  ).first();
  await expect(closeButton).toBeVisible({ timeout: 5000 });
  await closeButton.click();
  await expect(page.locator('[data-testid="big-card-container"]:visible'))
    .toHaveCount(0, { timeout: 5000 });
}

/**
 * Explicitly selects a card presentation when a caller requests it.
 * Currently unused; project metadata alone does not call this helper.
 */
export async function setupCardView(page: Page, cardView: CardView): Promise<void> {
  if (cardView === 'big') {
    await switchToView(page, 'card');
    await openBigCard(page);
  } else {
    await switchToView(page, 'card');
  }
}
