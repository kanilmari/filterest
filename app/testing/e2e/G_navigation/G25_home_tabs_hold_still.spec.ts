// G25_home_tabs_hold_still.spec.ts
// Proves Home's top-row dataset buttons never jump sideways for a frame while the side menu opens or closes, and that
// the content area keeps its right edge in every frame while the window crosses the menu's 1850px breakpoint.
// With less motion requested, the content moves beside the docked menu in the same frame as the menu, without sliding.
// Connects the menu slot Home shows in one frame (front_page_top_row_builder.js) with the centring offset that
// navigation_fit_controller.js must refit before the browser paints, at the narrowest, a drawer and a docked width,
// and the shell's narrow-band width in styles/mobile_friendliness.css with the docked one in styles/base.css.
// Exists because the buttons flicked about 27px and back on every menu toggle while dataset pages did not (owner, 21.11.2026),
// and because crossing the breakpoint with the menu open made every view's right edge jump 300px and slide back (29.11.2026).
// The reduced-motion case exists because the menu already jumped into place while the content still slid for 0.7s (K32, 7.12.2026).
import { expect, test, type Page } from '@playwright/test';
import { installHomePolicy } from '../helpers/home-policy-fixture';
import { LAYOUT_BREAKPOINTS } from '../../../frontend/ui_config.js';
import { translationDictionary } from '../helpers/translation-dictionary';

// Response-only fixtures: four short destinations like the owner's site, in the owner's dark theme.
const datasets = ['app_e2e_still_info', 'app_e2e_still_offers', 'app_e2e_still_blogs', 'app_e2e_still_about'];
const labels = ['Matkainfo', 'Matkatarjoukset', 'Blogit', 'Tietoa meistä'];
// Narrowest desktop, the menu as a drawer over Home, and the menu docked beside Home.
const widths = [LAYOUT_BREAKPOINTS.tablet + 1, 1440, LAYOUT_BREAKPOINTS.navbarCollapsed + 70];
// A frame counts as a jump when its buttons sit this far from both the frame before and the frame after.
const JUMP_PX = 2;

// A frame without a visible destination has no group centre.
type Sample = { fromCentre: number | null };

async function openHome(page: Page, width: number, { topBarHome = true, menuOpen = false } = {}) {
  const policy = await installHomePolicy(page.context(), 'dark', { site_name: 'Fintravel', show_blocks: false });
  policy.topBarHome = topBarHome;
  await page.route(url => url.pathname === '/api/datasets', async route => {
    expect(route.request().method()).toBe('GET');
    const response = await route.fetch(); expect(response.ok()).toBe(true);
    await route.fulfill({ response, json: { ...await response.json(),
      tab_order: datasets.map((dataset_name, sort_order) => ({ dataset_name, sort_order })),
      datasets: datasets.map((dataset_name, index) => ({ dataset_name, table_uid: 900673 + index,
        names: [dataset_name], preferred_name: dataset_name, is_top_level_in_current_project: true,
        can_read_rows: true, icon_key: 'table' })),
    } });
  });
  await page.route(url => url.pathname === '/api/translations', async route => {
    expect(route.request().method()).toBe('GET');
    const response = await route.fetch(); expect(response.ok()).toBe(true);
    const data = await response.json();
    Object.assign(translationDictionary(data), Object.fromEntries(datasets.map((name, index) => [name, labels[index]])));
    await route.fulfill({ response, json: data });
  });
  // Registered last: nothing this test does may write to the target.
  await page.route('**/*', async route => {
    if (route.request().method() === 'GET') return route.fallback();
    await route.abort('blockedbyclient');
  });
  await page.routeWebSocket('**/*', () => {});
  await page.setViewportSize({ width, height: 900 });
  await page.addInitScript(menuOpen => {
    localStorage.setItem('theme', 'dark'); localStorage.setItem('chosen_language', 'fi');
    // The menu starts where each width puts it by default: docked open on wide screens, closed below.
    localStorage.removeItem('navVisibleWide'); localStorage.removeItem('navVisibleNarrow');
    // Or it stays open on both sides of the breakpoint, as when someone opened it in each.
    if (menuOpen) { localStorage.setItem('navVisibleWide', 'true'); localStorage.setItem('navVisibleNarrow', 'true'); }
    // A refit that starts observing an element inside its own resize callback reports a loop error.
    const errors: string[] = [];
    Object.assign(window, { __resizeLoopErrors: errors });
    window.addEventListener('error', event => {
      if (String(event.message).includes('ResizeObserver')) errors.push(String(event.message));
    });
  }, menuOpen);
  await page.goto('/', { waitUntil: 'domcontentloaded' });
  await expect(page.locator('#front_page_container')).toHaveAttribute('aria-busy', 'false');
  const buttons = page.locator('.front-page > .front-page-top-row .hero-dataset-tabs__button');
  await expect(buttons).toHaveCount(4);
  await expect(buttons.first()).toBeVisible();
  // Let the menu's entrance and font loading settle before recording.
  await expect.poll(() => buttons.first().evaluate(async node => {
    const before = node.getBoundingClientRect().left;
    await new Promise(resolve => setTimeout(resolve, 300));
    return Math.abs(node.getBoundingClientRect().left - before);
  })).toBeLessThan(0.5);
}

/** Toggles the menu with its visible control and records where the buttons were painted in every changed frame. */
async function toggleAndRecord(page: Page): Promise<{ direction: string; samples: Sample[] }> {
  await page.evaluate(() => {
    const row = document.querySelector('.front-page > .front-page-top-row')!;
    const nav = row.querySelector('.hero-dataset-tabs')!;
    const samples: Sample[] = [];
    // The visible group's centre relative to the row's centre; the row itself slides with the menu.
    const sample = () => {
      const box = row.getBoundingClientRect();
      const visible = [...nav.querySelectorAll<HTMLElement>(':scope > :is(a, button):not([hidden])')];
      if (!visible.length) { samples.push({ fromCentre: null }); return; }
      const first = visible[0].getBoundingClientRect();
      const last = visible[visible.length - 1].getBoundingClientRect();
      samples.push({ fromCentre: (first.left + last.right) / 2 - (box.left + box.width / 2) });
    };
    // Created after the application's own observer, so this callback runs after its refit and
    // before the browser paints: each sample is what the person saw in that frame.
    const observer = new ResizeObserver(sample);
    for (const target of [row, nav, ...row.children]) observer.observe(target);
    Object.assign(window, { __stillSamples: samples, __stillSample: sample, __stillObserver: observer });
  });
  const navbar = page.locator('#navbar');
  const opening = await navbar.evaluate(element => element.classList.contains('collapsed'));
  await (opening ? page.locator('.front-page-top-row #showMenuButton') : page.locator('#hideMenuButton')).click();
  await expect.poll(() => navbar.evaluate(element => element.classList.contains('collapsed'))).toBe(!opening);
  // The menu slides for 0.7s; wait until the row has kept its width for a while.
  await expect.poll(() => page.evaluate(async () => {
    const row = document.querySelector('.front-page > .front-page-top-row')!;
    const before = row.getBoundingClientRect().width;
    await new Promise(resolve => setTimeout(resolve, 250));
    return Math.abs(row.getBoundingClientRect().width - before);
  })).toBeLessThan(0.5);
  const samples = await page.evaluate(() => {
    const state = window as unknown as { __stillSamples: Sample[]; __stillSample: () => void; __stillObserver: ResizeObserver };
    state.__stillObserver.disconnect();
    state.__stillSample(); // The settled position closes the sequence.
    return state.__stillSamples;
  });
  return { direction: opening ? 'opening' : 'closing', samples };
}

/** Frames whose buttons stood apart from both neighbouring frames in the same direction: a jump and a return. */
function jumps(samples: Sample[]) {
  const found: string[] = [];
  for (let index = 1; index < samples.length - 1; index++) {
    const [previous, current, next] = [samples[index - 1], samples[index], samples[index + 1]].map(sample => sample.fromCentre);
    if (previous === null || current === null || next === null) continue;
    const before = current - previous;
    const after = current - next;
    if (Math.sign(before) === Math.sign(after) && Math.min(Math.abs(before), Math.abs(after)) > JUMP_PX) {
      found.push(`frame ${index}: ${current.toFixed(1)}px from the row centre between `
        + `${previous.toFixed(1)} and ${next.toFixed(1)}`);
    }
  }
  return found;
}

test.use({ serviceWorkers: 'block' });
for (const width of widths) {
  test(`G25 ${width}px: Home's dataset buttons hold still while the menu opens and closes`, async ({ page }) => {
    await openHome(page, width);
    const first = await toggleAndRecord(page);
    const second = await toggleAndRecord(page);
    for (const { direction, samples } of [first, second]) {
      expect(samples.length, `${direction} the menu changed at least one frame`).toBeGreaterThan(2);
      expect(jumps(samples), `${direction} the menu at ${width}px`).toEqual([]);
    }
    // The steady layout is unchanged: closing and reopening returns the buttons to where they began.
    expect(Math.abs(second.samples.at(-1)!.fromCentre! - first.samples[0].fromCentre!)).toBeLessThan(1);
    expect(await page.evaluate(() => (window as unknown as { __resizeLoopErrors: string[] }).__resizeLoopErrors)).toEqual([]);
  });
}

// Codex review 21.11.2026: without the top-row Home link, a menu toggle can hide the only visible
// destination inside the resize callback. The row's own height then changes in the same frame,
// which the browser reports as a resize-loop error unless the row is observed afresh.
test('G25 1440px without the top-row Home link: the only destination comes and goes without a resize-loop error', async ({ page }) => {
  await openHome(page, 1440, { topBarHome: false });
  const nav = page.locator('.front-page > .front-page-top-row > .hero-dataset-tabs');
  await expect(nav.locator('.top-nav-home-button')).toHaveCount(0);
  const widthOf = () => nav.evaluate(element => element.clientWidth);
  const closedWidth = await widthOf();
  await toggleAndRecord(page);
  const openWidth = await widthOf();
  await toggleAndRecord(page);
  // The open menu's closer leaves Home's 44px menu slot and its 8px gap out of the row.
  expect(openWidth - closedWidth).toBeGreaterThan(40);
  // Lengthen the first destination's label until it fits beside the open menu only.
  await nav.evaluate((element, target) => {
    const button = element.querySelector<HTMLElement>('.hero-dataset-tabs__button')!;
    const label = button.querySelector('.hero-dataset-tabs__label')!;
    const measure = () => {
      const hidden = button.hidden;
      const previous = button.style.cssText;
      button.style.cssText += ';position:absolute;visibility:hidden;display:inline-flex;width:max-content;max-width:none;';
      button.hidden = false;
      const width = button.getBoundingClientRect().width;
      button.hidden = hidden;
      button.style.cssText = previous;
      return width;
    };
    while (measure() < target) label.textContent += 'a';
  }, (closedWidth + openWidth) / 2);
  const first = nav.locator('.hero-dataset-tabs__button').first();
  await expect(first).toBeHidden();
  const opened = await toggleAndRecord(page);
  await expect(first).toBeVisible();
  const closed = await toggleAndRecord(page);
  await expect(first).toBeHidden();
  for (const { direction, samples } of [opened, closed]) {
    expect(jumps(samples), `${direction} the menu`).toEqual([]);
  }
  expect(await page.evaluate(() => (window as unknown as { __resizeLoopErrors: string[] }).__resizeLoopErrors)).toEqual([]);
});

// The menu breakpoint (owner, 29.11.2026): above 1850px the open menu docks and the content area moves beside it.
// Its offset always slid with the menu, but below the breakpoint its width was `auto`, which cannot slide, so
// crossing with the menu open snapped the width: the content's right edge started 300px short of the window (or
// 300px past it) and slid back over 0.7s, in every view. The width now slides with the offset.
type Edges = { left: number; right: number; shellLeft: number; shellRight: number; menuRight: number; menuOpen: boolean };

/** Resizes across the menu breakpoint and records the content area's edges in every frame until they settle. */
async function crossAndRecord(page: Page, width: number): Promise<Edges[]> {
  await page.evaluate(() => {
    const samples: Edges[] = [];
    let recording = true;
    const sample = () => {
      const content = document.getElementById('tabs_container')!.getBoundingClientRect();
      const shell = document.querySelector('.body_content')!.getBoundingClientRect();
      const menu = document.getElementById('navbar')!;
      samples.push({ left: content.left, right: content.right, shellLeft: shell.left, shellRight: shell.right,
        menuRight: menu.getBoundingClientRect().right, menuOpen: !menu.classList.contains('collapsed') });
      if (recording) requestAnimationFrame(sample);
    };
    requestAnimationFrame(sample);
    Object.assign(window, { __edgeSamples: samples, __stopEdges: () => { recording = false; } });
  });
  await page.setViewportSize({ width, height: 900 });
  // The width check runs 150ms after the resize and the slide lasts 0.7s; wait until the edges have rested a while.
  await page.waitForTimeout(900);
  await expect.poll(() => page.evaluate(async () => {
    const before = document.getElementById('tabs_container')!.getBoundingClientRect().left;
    await new Promise(resolve => setTimeout(resolve, 250));
    return Math.abs(document.getElementById('tabs_container')!.getBoundingClientRect().left - before);
  })).toBeLessThan(0.5);
  return page.evaluate(() => {
    const state = window as unknown as { __edgeSamples: Edges[]; __stopEdges: () => void };
    state.__stopEdges();
    return state.__edgeSamples;
  });
}

test('G25 crossing the menu breakpoint with the menu open: the content keeps its right edge in every frame', async ({ page }) => {
  const narrow = LAYOUT_BREAKPOINTS.navbarCollapsed - 50;
  const wide = LAYOUT_BREAKPOINTS.navbarCollapsed + 50;
  await openHome(page, narrow, { menuOpen: true });
  for (const width of [wide, narrow]) {
    const samples = await crossAndRecord(page, width);
    const docked = width > LAYOUT_BREAKPOINTS.navbarCollapsed;
    // Settled frames alone would hide a jump: the slide itself must be among the recorded frames.
    const sliding = samples.filter(({ left, shellLeft, menuRight }) => left > shellLeft + 5 && left < menuRight - 5);
    expect(sliding.length, `crossing to ${width}px, frames recorded during the slide`).toBeGreaterThan(2);
    expect(samples.every(sample => sample.menuOpen), `the menu stays open while crossing to ${width}px`).toBe(true);
    const off = samples.filter(sample => Math.abs(sample.right - sample.shellRight) > 2)
      .map(sample => `${(sample.right - sample.shellRight).toFixed(1)}px`);
    expect(off, `crossing to ${width}px, frames whose right edge left the window's`).toEqual([]);
    const last = samples.at(-1)!;
    // Docked, the content starts at the menu's edge; as an overlay, the menu covers it from the window's edge.
    expect(Math.abs(last.left - (docked ? last.menuRight : last.shellLeft)), `left edge at ${width}px`).toBeLessThan(1);
  }
});

// Owner decision K32 (7.12.2026): when the person's system asks for less motion, the content moves beside the menu at
// once. The menu already jumped into place through theme_transition.css's reduced-motion rule, but the content area
// (and Home's background layer that follows it) still slid for 0.7s. The same rule now stops both.
type Frame = { left: number; right: number; shellRight: number; menuRight: number };

/** Toggles the menu and records the content area's edges, the shell's right edge and the menu's right edge in every
 * frame for a second. */
async function toggleAndTrace(page: Page): Promise<{ direction: string; frames: Frame[] }> {
  const navbar = page.locator('#navbar');
  const opening = await navbar.evaluate(element => element.classList.contains('collapsed'));
  await page.evaluate(() => {
    const frames: Frame[] = [];
    let recording = true;
    const sample = () => {
      const content = document.getElementById('tabs_container')!.getBoundingClientRect();
      frames.push({ left: content.left, right: content.right,
        shellRight: document.querySelector('.body_content')!.getBoundingClientRect().right,
        menuRight: document.getElementById('navbar')!.getBoundingClientRect().right });
      if (recording) requestAnimationFrame(sample);
    };
    sample();
    Object.assign(window, { __traceFrames: frames, __stopTrace: () => { recording = false; } });
  });
  await (opening ? page.locator('.front-page-top-row #showMenuButton') : page.locator('#hideMenuButton')).click();
  await expect.poll(() => navbar.evaluate(element => element.classList.contains('collapsed'))).toBe(!opening);
  // Longer than the 0.7s slide this test rules out, so a slide would be among the recorded frames.
  await page.waitForTimeout(1000);
  const frames = await page.evaluate(() => {
    const state = window as unknown as { __traceFrames: Frame[]; __stopTrace: () => void };
    state.__stopTrace();
    return state.__traceFrames;
  });
  return { direction: opening ? 'opening' : 'closing', frames };
}

test.describe('with less motion requested', () => {
  test('G25 docked menu with reduced motion: the content moves beside the menu in the same frame, without sliding', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await openHome(page, LAYOUT_BREAKPOINTS.navbarCollapsed + 70);
    expect(await page.evaluate(() => matchMedia('(prefers-reduced-motion: reduce)').matches),
      'the browser uses reduced motion before frames are measured').toBe(true);
    // The shared rule applies once the first themed paint has landed (theme.js).
    await expect(page.locator('body')).toHaveClass(/(?:^|\s)theme-transitions-ready(?:\s|$)/);
    for (const round of [1, 2]) {
      const { direction, frames } = await toggleAndTrace(page);
      const label = `${direction} the menu (round ${round})`;
      const start = frames[0].left;
      const end = frames.at(-1)!.left;
      expect(frames.length, `${label}: frames recorded`).toBeGreaterThan(10);
      expect(Math.abs(end - start), `${label}: the content moved by the menu's width`).toBeGreaterThan(100);
      const partWay = frames.filter(({ left }) => Math.abs(left - start) > 1 && Math.abs(left - end) > 1)
        .map(({ left }) => left.toFixed(1));
      expect(partWay, `${label}: frames with the content part-way`).toEqual([]);
      const apart = frames.filter(({ left, menuRight }) => Math.abs(left - menuRight) > 1)
        .map(({ left, menuRight }) => `content ${left.toFixed(1)} / menu ${menuRight.toFixed(1)}`);
      expect(apart, `${label}: frames where the content does not start at the menu's edge`).toEqual([]);
      // The width moves with the offset: a width still sliding behind a snapped offset would pull the right edge in.
      const short = frames.filter(({ right, shellRight }) => Math.abs(right - shellRight) > 1)
        .map(({ right, shellRight }) => `${(right - shellRight).toFixed(1)}px`);
      expect(short, `${label}: frames whose right edge left the shell's`).toEqual([]);
    }
  });
});
