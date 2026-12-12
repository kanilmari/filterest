// G16_topbar_end_order.spec.ts
// Proves original Home hosts, final panel order, row geometry and real label fitting.
// Measures the installed stylesheet with ordinary and long Home labels.
// GET-only policy fixtures and owned temporary datasets leave no saved settings.
import { expect, test, type Locator, type Page } from '@playwright/test';
import { login, loadCredentials } from '../helpers/auth';
import { installHomePolicy } from '../helpers/home-policy-fixture';
import { buildTempDatasetName, createTempDataset, cleanupDatasetViaRequest, openTempDataset } from '../helpers/temp-dataset';
import { closeActiveFilterbarIfOpen } from '../helpers/filterbar';

async function settleFit(page: Page) {
  await page.evaluate(async () => {
    await document.fonts.ready;
    window.dispatchEvent(new Event('resize'));
    for (let frame = 0; frame < 3; frame++) await new Promise<void>(resolve => requestAnimationFrame(() => resolve()));
  });
}

async function geometry(parts: Locator) {
  return parts.evaluate(element => {
    const home = element.querySelector('.top-nav-home-button')!;
    const row = element.querySelector('.filterbar-inline-hero__top-row')!;
    const label = home.querySelector('.navbar-front-page-label')!;
    const size = (node: Element) => {
      const rect = node.getBoundingClientRect();
      return { width: rect.width, height: rect.height };
    };
    return { rowHeight: size(row).height, home: size(home),
      datasetHeights: [...row.querySelectorAll('.hero-dataset-tabs__button[data-dataset]')].map(button => size(button).height),
      compact: home.classList.contains('top-nav-home-button--compact'),
      labelVisible: getComputedStyle(label).display !== 'none' && label.getBoundingClientRect().width > 0 };
  });
}

async function expectHomeGeometry(parts: Locator, { inDatasetRow, labelVisible }: { inDatasetRow: boolean; labelVisible: boolean }) {
  await settleFit(parts.page());
  const actual = await geometry(parts);
  expect(actual.home.height).toBe(44);
  expect(actual.labelVisible).toBe(labelVisible);
  if (!labelVisible) expect(actual.home.width).toBe(44);
  if (inDatasetRow) {
    expect(actual.compact).toBe(!labelVisible);
    expect(actual.rowHeight).toBe(44);
    expect(actual.datasetHeights[0]).toBe(44);
    expect(actual.datasetHeights.filter(height => height > 0).every(height => height === 44)).toBe(true);
  }
  return actual;
}

async function expectEndPair(parts: Locator, width: number, compact = width <= 700) {
  const surface = parts.locator('.dataset-shared-topbar');
  const home = surface.locator('.top-nav-home-button:visible');
  const panel = surface.locator('.filterbar-fixed-toggle:visible');
  const searchToggle = surface.getByTestId('mobile-search-toggle');
  await expect(panel).toHaveCount(1);
  expect(await panel.evaluate(element => element === element.parentElement!.lastElementChild)).toBe(true);
  const p = (await panel.boundingBox())!;
  const rightEdges = await surface.locator('button:visible, a:visible').evaluateAll(elements =>
    elements.map(element => element.getBoundingClientRect().right));
  expect(Math.max(...rightEdges)).toBeLessThanOrEqual(p.x + p.width + 1);
  expect(p.x + p.width).toBeLessThanOrEqual(parts.page().viewportSize()!.width);
  // K529: phones have no top-bar Home; their search toggle leads straight to the panel.
  if (width <= 700) {
    await expect(parts.locator('.top-nav-home-button')).toHaveCount(0);
    await searchToggle.focus(); await searchToggle.press('Tab');
    await expect(panel).toBeFocused();
    return;
  }
  await expect(home).toHaveCount(1);
  const homeHost = compact ? 'dataset-shared-topbar__slot--end' : 'hero-dataset-tabs';
  await expect.poll(() => home.evaluate((element, host) => element.parentElement!.classList.contains(host), homeHost)).toBe(true);
  expect(await home.evaluate(element => Boolean(element.compareDocumentPosition(
    element.closest('.tab_parts_container')!.querySelector('.filterbar-fixed-toggle')!) & Node.DOCUMENT_POSITION_FOLLOWING))).toBe(true);
  const h = (await home.boundingBox())!;
  expect(h.x + h.width).toBeLessThanOrEqual(p.x);
  if (compact) {
    await home.focus(); await home.press('Tab');
    // A long dataset name turns the search into a button, which stays between Home and the panel.
    if (await searchToggle.isVisible()) {
      await expect(searchToggle).toBeFocused();
      await parts.page().keyboard.press('Tab');
    }
    await expect(panel).toBeFocused();
  } else {
    // Home retains its original first position and never overlaps the fitted tabs.
    expect(await home.evaluate(element => element === element.parentElement!.firstElementChild)).toBe(true);
    for (const tab of await surface.locator('.hero-dataset-tabs > .hero-dataset-tabs__button[data-dataset]:visible').all()) {
      const t = (await tab.boundingBox())!;
      expect(h.x + h.width).toBeLessThanOrEqual(t.x);
      expect(t.x + t.width).toBeLessThanOrEqual(p.x);
    }
  }
}

const labels = [
  { name: 'translated', value: '', fits: true }, { name: 'site name', value: 'Fintravel', fits: true },
  { name: 'long site name', value: 'Fintravel kansainvälinen matkailu ja paikalliset kulttuurielämykset '.repeat(8), fits: false },
];
// K529: a phone's bar has no Home, so a site's label can't change it; one label per phone case.
for (const width of [1440, 1000, 700, 390]) for (const theme of ['light', 'dark'] as const) for (const label of width <= 700 ? labels.slice(0, 1) : labels) {
  test(`WO96 original hosts/order/geometry/fitter: ${label.name} at ${width}px/${theme}`, async ({ page, context }, info) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light' });
    const policy = await installHomePolicy(context, theme); policy.label = label.value;
    await context.addInitScript(theme => {
      localStorage.setItem('theme', theme); localStorage.setItem('chosen_language', 'fi');
      localStorage.setItem('navVisibleNarrow', 'false'); localStorage.setItem('navVisibleWide', 'false');
    }, theme);
    await login(page, loadCredentials());
    const dataset = buildTempDatasetName('e2e_wo96_order');
    let created = false;
    try {
      await createTempDataset(page, { datasetName: dataset, columns: { id: 'SERIAL', name: 'TEXT' },
        seedRows: [{ name: 'Matkat / Travel' }] });
      created = true;
      await openTempDataset(page, dataset, 'card');
      const parts = page.locator(`#${dataset}_tab_parts_container`);
      await closeActiveFilterbarIfOpen(page, parts);
      await expect(page.locator('body')).toHaveClass(new RegExp(`(^| )${theme}-mode( |$)`));
      await expect(page.locator('html')).toHaveAttribute('lang', 'fi');
      const phone = width <= 700;
      if (phone) { // Main hides the hero row on phones.
        expect(await parts.locator('.filterbar-inline-hero__top-row').evaluate(row => row.getBoundingClientRect().height)).toBe(0);
      } else {
        const home = parts.locator('.top-nav-home-button');
        await expect(home).toHaveAccessibleName(label.value || /\S/);
        await expect(home.locator('.navbar-front-page-label')).toHaveText(label.value || /\S/);
        await info.attach('hero-geometry', {
          body: JSON.stringify(await expectHomeGeometry(parts, { inDatasetRow: true, labelVisible: label.fits })),
          contentType: 'application/json',
        });
      }
      const hero = parts.locator('.filterbar-inline-hero');
      const compact = parts.locator('.dataset-shared-topbar');
      await expectEndPair(parts, width);
      await page.screenshot({ path: info.outputPath('dataset-top.png') });
      await hero.evaluate(element => {
        const scroller = element.closest('.scrollable_content')!;
        const spacer = document.createElement('div'); spacer.dataset.wo96Spacer = 'true'; spacer.style.height = '2200px';
        scroller.append(spacer); scroller.scrollTop = scroller.scrollHeight; scroller.dispatchEvent(new Event('scroll'));
      });
      await expect(parts).toHaveAttribute('data-shared-topbar-visible', 'true');
      await expect.poll(() => compact.evaluate(element => element.getAnimations().length)).toBe(0);
      await expectEndPair(parts, width, true);
      if (!phone) {
        await expect(compact.locator('.top-nav-home-button')).toHaveAccessibleName(label.value || /\S/);
        await info.attach('end-slot-geometry', {
          body: JSON.stringify(await expectHomeGeometry(parts, { inDatasetRow: false, labelVisible: false })),
          contentType: 'application/json',
        });
      }
      await page.screenshot({ path: info.outputPath('dataset-compact.png') });
      for (const resized of [width === 390 ? 1440 : 390, width]) {
        await page.setViewportSize({ width: resized, height: 900 });
        await settleFit(page); await expectEndPair(parts, resized, true);
      }
      if (phone) return; // No top-bar Home to follow forward and back.
      await compact.locator('.top-nav-home-button').click();
      await expect(page.locator('#front_page_container')).toHaveAttribute('aria-busy', 'false');
      await expect(page.locator('#front_page_container .top-nav-home-button')).toHaveAttribute('aria-current', 'page');
      await expect(page.locator('#front_page_container .filterbar-fixed-toggle')).toHaveCount(0);
      await page.screenshot({ path: info.outputPath('home.png') });
      for (const direction of ['back', 'forward', 'back'] as const) {
        if (direction === 'back') await page.goBack(); else await page.goForward();
        if (direction === 'back') {
          await expect(parts).toBeVisible(); await closeActiveFilterbarIfOpen(page, parts); await settleFit(page);
          await expectEndPair(parts, width, width <= 700 || (await compact.getAttribute('data-topbar-mode')) !== 'hero');
        } else await expect(page.locator('#front_page_container')).toBeVisible();
      }
    } finally {
      await page.locator('[data-wo96-spacer]').evaluateAll(elements => elements.forEach(element => element.remove()));
      if (created) await cleanupDatasetViaRequest(page.request, dataset);
    }
  });
}
