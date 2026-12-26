/**
 * E8_filterbar_nav_layering.spec.ts
 *
 * Verifies narrow filterbar opening does not get trapped under the navbar
 * overlay. Checks hit testing, Escape focus and the navbar slide-out transition.
 */

import { PUBLIC_SERVICE_CATALOG } from '../helpers/public-bootstrap-fixture';
import { test, expect, type Locator, type Page } from '@playwright/test';
import { login, loadCredentials, type TestCredentials } from '../helpers/auth';
import { closeActiveFilterbarIfOpen, waitForActiveFilterbarLayout } from '../helpers/filterbar';

const DATASET = process.env.FILTEREST_E2E_TOPBAR_DATASET || PUBLIC_SERVICE_CATALOG;
// Exercise the real dataset address; a private installation's alias is not a public fixture.
const DATASET_ADDRESS = '/' + encodeURIComponent(DATASET);
const datasetHost = (page: Page) => page.locator(`[id="${DATASET}_container"]:not(.hidden)`);
const menuButton = (page: Page) => datasetHost(page).getByTestId('shared-topbar-menu-button');
const NARROW_WIDTHS = [320, 375, 480, 768, 1024, 1099];

type LayerState = {
  navbarCollapsed: boolean;
  panelVisible: boolean;
  overlayVisible: boolean;
  panelAboveOverlay: boolean;
  navbarCloserTopmost: boolean;
  filterbarTopmostAtPanelEdge: boolean;
};

async function prepareHiddenNarrowDrawers(page: Page, width: number): Promise<void> {
  await page.setViewportSize({ width, height: 900 });
  // A fresh page shows the view its address names and forgets a view seeded
  // before the load (owner decision K139), so the table view comes from the address.
  await page.goto(`${DATASET_ADDRESS}?view=table`, { waitUntil: 'domcontentloaded' });
  const host = datasetHost(page);
  await waitForActiveFilterbarLayout(page, host);
  await closeActiveFilterbarIfOpen(page, host);
  await expect(host.locator('.filterbar-panel')).toHaveClass(/filterbar-panel--hidden/);
  await expect(page.locator('#navbar')).toHaveClass(/collapsed/);
}

async function openNavbarThenFilterbar(page: Page): Promise<void> {
  await menuButton(page).click();
  await expect(page.locator('#navbar:not(.collapsed)')).toBeVisible({ timeout: 5000 });
  await datasetHost(page).getByTestId('filterbar-toggle').click();
}

async function readLayerState(page: Page): Promise<LayerState> {
  return datasetHost(page).evaluate(host => {
    const navbar = document.getElementById('navbar');
    const panel = host.querySelector('.filterbar-panel');
    const overlay = document.getElementById('mobileFilterOverlay');
    const menuClose = navbar?.querySelector('#hideMenuButton');

    if (!(navbar instanceof HTMLElement) || !(panel instanceof HTMLElement) || !(overlay instanceof HTMLElement) || !(menuClose instanceof HTMLElement)) {
      throw new Error('Missing navbar, filterbar panel, or mobile overlay.');
    }

    const menuRect = menuClose.getBoundingClientRect();
    const panelRect = panel.getBoundingClientRect();
    const panelStyle = getComputedStyle(panel);
    const overlayStyle = getComputedStyle(overlay);
    // Both drawers may overlap on a phone. Check the filter panel's exposed right edge.
    const hitX = Math.min(panelRect.right, window.innerWidth) - 24;
    const hitY = Math.min(Math.max(panelRect.top + 80, 1), window.innerHeight - 2);
    const hit = document.elementFromPoint(hitX, hitY);

    return {
      navbarCollapsed: navbar.classList.contains('collapsed'),
      panelVisible: !panel.classList.contains('filterbar-panel--hidden'),
      overlayVisible: overlay.classList.contains('mfo-overlay--visible'),
      panelAboveOverlay: Number(panelStyle.zIndex) > Number(overlayStyle.zIndex),
      navbarCloserTopmost: menuRect.width > 0 && menuRect.height > 0 && menuClose.contains(
        document.elementFromPoint(menuRect.left + menuRect.width / 2, menuRect.top + menuRect.height / 2)),
      filterbarTopmostAtPanelEdge: panel.contains(hit),
    };
  });
}

test.describe('E8 — Filterbar and Navbar Layering', () => {
  let credentials: TestCredentials;

  test.beforeAll(() => {
    credentials = loadCredentials();
  });

  test.beforeEach(async ({ page }) => {
    await login(page, credentials);
    await page.addInitScript(dataset => {
      localStorage.setItem('navVisibleNarrow', 'false');
      localStorage.setItem(`${dataset}_filterbar_visible`, 'false');
    }, DATASET);
  });

  test('narrow filterbar opens above its backdrop and toggles independently of the navbar across breakpoints', async ({ page }, testInfo) => {
    test.skip(
      testInfo.project.metadata?.screenWidth !== 'desktop',
      'This test drives its own viewport sweep and only needs one project.',
    );
    // Each viewport needs a fresh page load and data wait: the default 30 s ran out under nightly load (20.10.).
    test.setTimeout(90_000);

    for (const width of NARROW_WIDTHS) {
      await prepareHiddenNarrowDrawers(page, width);
      await openNavbarThenFilterbar(page);
      const navbar = page.locator('#navbar');
      const panel = datasetHost(page).locator('.filterbar-panel');
      await expect.poll(() => readLayerState(page), { message: `both drawers and filter hit target at ${width}px` })
        .toEqual({
          navbarCollapsed: false, panelVisible: true, overlayVisible: true, panelAboveOverlay: true,
          filterbarTopmostAtPanelEdge: true, navbarCloserTopmost: true,
        });
      await panel.locator('.hide_filter_bar_button').click();
      await expect(panel).toHaveClass(/filterbar-panel--hidden/);
      await expect(navbar).not.toHaveClass(/collapsed/);
    }
  });

  test.describe('Mouse and touch dismissal', () => {
    test.use({ hasTouch: true });

    test('touch drags open both bars from their corners and close each independently', async ({ page, browserName }, testInfo) => {
      test.skip(browserName !== 'chromium' || testInfo.project.metadata?.screenWidth !== 'desktop',
        'Native touch movement uses Chromium input at a fixed viewport.');
      await prepareHiddenNarrowDrawers(page, 1024);
      const touch = await page.context().newCDPSession(page);
      const host = datasetHost(page);
      const navbar = page.locator('#navbar');
      const panel = host.locator('.filterbar-panel');
      async function swipe(start: Locator, drawer: Locator, dx: number) {
        await start.click({ trial: true });
        const box = (await start.boundingBox())!;
        const x = box.x + box.width / 2;
        const y = box.y + box.height / 2;
        await touch.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x, y }] });
        for (const fraction of [0.3, 0.6, 1]) {
          await touch.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: [{ x: x + dx * fraction, y }] });
        }
        await expect(drawer).toHaveClass(/drawer-swiping/);
        await expect(drawer).toHaveCSS('transition-property', 'none');
        const preview = (await drawer.boundingBox())!;
        expect(preview.x).toBeLessThan(1024);
        expect(preview.x + preview.width).toBeGreaterThan(0);
        await touch.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
        await expect(drawer).not.toHaveClass(/drawer-swiping/);
      }
      try {
        await swipe(menuButton(page), navbar, 100);
        await expect(navbar).not.toHaveClass(/collapsed/);
        await swipe(host.getByTestId('filterbar-toggle'), panel, -100);
        await expect(panel).not.toHaveClass(/filterbar-panel--hidden/);
        await swipe(navbar.locator('.top-button-bar'), navbar, -100);
        await expect(navbar).toHaveClass(/collapsed/);
        await expect(page.locator('#mobileFilterOverlay')).toBeVisible();
        await expect(panel).not.toHaveClass(/filterbar-panel--hidden/);
        await swipe(panel.locator('.filterbar-clock-bar'), panel, 100);
        await expect(panel).toHaveClass(/filterbar-panel--hidden/);
        await expect(page.locator('#mobileFilterOverlay')).toBeHidden();
      } finally {
        await touch.detach();
      }
    });

    test('outside presses close one drawer at a time and the next press reaches the result', async ({ page }, testInfo) => {
      test.skip(testInfo.project.metadata?.screenWidth !== 'desktop', 'This proof sets its own viewport.');
      await prepareHiddenNarrowDrawers(page, 1099);
      const host = datasetHost(page);
      const panel = host.locator('.filterbar-panel');
      const navbar = page.locator('#navbar');
      const backdrop = page.locator('#mobileFilterOverlay');
      // Keep a known, harmless result action in the gap between the drawers,
      // independent of the installation's rows, translations and column widths.
      await host.locator('.tab-content-body').first().evaluate(body => {
        const result = document.createElement('button');
        result.type = 'button';
        result.dataset.testid = 'e8-result-action';
        Object.assign(result.style, {
          position: 'fixed', left: '480px', top: '380px', width: '80px', height: '60px', zIndex: '10',
        });
        result.dataset.events = '';
        for (const type of ['pointerdown', 'mousedown', 'pointerup', 'click']) {
          result.addEventListener(type, () => { result.dataset.events += type + ' '; });
        }
        body.append(result);
      });
      const result = host.getByTestId('e8-result-action');
      await openNavbarThenFilterbar(page);
      await expect(panel).not.toHaveClass(/filterbar-panel--hidden/);
      await expect(backdrop).toHaveCSS('pointer-events', 'auto');
      await page.mouse.click(520, 410);
      await expect(panel).toHaveClass(/filterbar-panel--hidden/);
      await expect(navbar).not.toHaveClass(/collapsed/);
      await expect(result).toHaveAttribute('data-events', '');
      await page.touchscreen.tap(520, 410);
      // Check synchronously so an accidental tap guard cannot expire during polling.
      expect(await page.evaluate(() => document.elementFromPoint(520, 410)?.getAttribute('data-testid')))
        .toBe('e8-result-action');
      expect(await result.getAttribute('data-events')).toBe('');
      await page.touchscreen.tap(520, 410);
      await expect(navbar).toHaveClass(/collapsed/);
      await expect(result).toHaveAttribute('data-events', /pointerdown .*click /);
    });
  });

  test('Escape follows reverse opening order and returns focus to each opener', async ({ page }, testInfo) => {
    test.skip(testInfo.project.metadata?.screenWidth !== 'desktop', 'This proof sets its own viewport.');
    await prepareHiddenNarrowDrawers(page, 1099);
    const host = datasetHost(page);
    const toggle = host.getByTestId('filterbar-toggle');
    const panel = host.locator('.filterbar-panel');
    await toggle.click();
    await menuButton(page).click();
    await expect(page.locator('#navbar')).not.toHaveClass(/collapsed/);
    await expect(panel).not.toHaveClass(/filterbar-panel--hidden/);
    await page.keyboard.press('Escape');
    await expect(page.locator('#navbar')).toHaveClass(/collapsed/);
    await expect(menuButton(page)).toBeFocused();
    await expect(panel).not.toHaveClass(/filterbar-panel--hidden/);
    await page.keyboard.press('Escape');
    await expect(panel).toHaveClass(/filterbar-panel--hidden/);
    await expect(toggle).toBeFocused();
  });

  test('navbar is still sliding during its narrow close transition', async ({ page }, testInfo) => {
    test.skip(
      testInfo.project.metadata?.screenWidth !== 'desktop',
      'This test drives its own viewport and only needs one project.',
    );

    await prepareHiddenNarrowDrawers(page, 375);
    await menuButton(page).click();
    await expect(page.locator('#navbar:not(.collapsed)')).toBeVisible({ timeout: 5000 });
    await page.waitForTimeout(850);

    await page.locator('#navbar #hideMenuButton').click();
    await page.waitForTimeout(100);

    const transitionState = await page.locator('#navbar').evaluate((navbar) => {
      const element = navbar as HTMLElement;
      const rect = element.getBoundingClientRect();
      return {
        opacity: Number(getComputedStyle(element).opacity),
        right: rect.right,
        width: rect.width,
      };
    });
    expect(transitionState.opacity).toBe(1);
    expect(transitionState.right).toBeGreaterThan(0);
    expect(transitionState.right).toBeLessThan(transitionState.width);
  });

  // navbar_layout.css keeps the sliding top row on a neutral cursor while it opens (it moves under a stationary
  // pointer); only the navbar's own menu control stays a pointer. Its Vitest pins the same contract.
  test('keeps the opening top row neutral except for its menu button', async ({ page }, testInfo) => {
    test.skip(
      testInfo.project.metadata?.screenWidth !== 'desktop',
      'This proof drives its own viewport and only needs one project.',
    );

    await prepareHiddenNarrowDrawers(page, 375);
    await menuButton(page).click();

    const navbar = page.locator('#navbar');
    await expect(navbar).toHaveClass(/navbar-opening/);
    const openingCursorState = await navbar.evaluate((element) => {
      const topBar = element.querySelector<HTMLElement>('.top-button-bar');
      const historyGap = element.querySelector<HTMLElement>('.nav-history-buttons');
      const menuButton = element.querySelector<HTMLElement>('#hideMenuButton');
      const disabledHistoryButtons = Array.from(
        element.querySelectorAll<HTMLButtonElement>('.nav-history-btn:disabled'),
      );
      return {
        topBar: topBar ? getComputedStyle(topBar).cursor : '',
        historyGap: historyGap ? getComputedStyle(historyGap).cursor : '',
        menuButton: menuButton ? getComputedStyle(menuButton).cursor : '',
        disabledButtons: disabledHistoryButtons.map((button) => ({
          cursor: getComputedStyle(button).cursor,
          disabled: button.disabled,
        })),
      };
    });

    expect(openingCursorState.topBar).toBe('default');
    expect(openingCursorState.historyGap).toBe('default');
    expect(openingCursorState.menuButton).toBe('pointer');
    expect(openingCursorState.disabledButtons.length).toBeGreaterThan(0);
    expect(openingCursorState.disabledButtons.every(({ cursor }) => cursor === 'default')).toBe(true);
    expect(openingCursorState.disabledButtons.every(({ disabled }) => disabled)).toBe(true);

    await expect(navbar).not.toHaveClass(/navbar-opening/, { timeout: 1000 });
    const settledDisabledCursors = await navbar
      .locator('.nav-history-btn:disabled')
      .evaluateAll((buttons) => buttons.map((button) => getComputedStyle(button).cursor));
    expect(settledDisabledCursors.every((cursor) => cursor === 'default')).toBe(true);
  });
});
