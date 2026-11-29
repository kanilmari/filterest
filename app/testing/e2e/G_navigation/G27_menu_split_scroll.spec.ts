// G27_menu_split_scroll.spec.ts
// Proves the menu's controls row and its lower region share the viewport height (owner 26.11.2026): the
// sections scroll in their own region below the row, never beneath it, at phone, overlay and docked widths,
// in the light and the dark theme. Also holds Home's desktop top row at the menu row's height with a
// top-row article pill, the 1 px case. Home policy and content are response-only fixtures; nothing is saved.
import { expect, test, type Page, type TestInfo } from '@playwright/test';
import { installHomePolicy } from '../helpers/home-policy-fixture';
import { ensureNavbarVisible } from '../helpers/navbar';

const ARTICLE_PILL = {
  article_buttons_placement: 'top_row',
  article_buttons: [{ label: 'Yhteystiedot', href: '/contact/1?view=article_view' }],
};
// The shell's own best-effort background POSTs on every page load; blocked, but not attempts by this test.
const SHELL_BACKGROUND_POSTS = new Set(['/api/check-fingerprint', '/api/update-oids', '/api/generateTranslations', '/api/log-client-error']);
type Theme = 'light' | 'dark' | 'system';

async function openHome(page: Page, theme: Theme, siteName: string) {
  const writes: string[] = [];
  const context = page.context();
  // The fixture's account theme also takes 'system', which follows the emulated OS scheme.
  await installHomePolicy(context, theme as 'light' | 'dark', { site_name: siteName, ...ARTICLE_PILL });
  // Registered after the Home fixtures so a settings save reaches this recorder; reads fall back to them.
  await context.route('**/api/**', async route => {
    const request = route.request(), path = new URL(request.url()).pathname;
    if (['GET', 'HEAD', 'OPTIONS'].includes(request.method())
      || (request.method() === 'POST' && ['/api/check-table-rights', '/api/check-table-rights-multi'].includes(path))) {
      await route.fallback(); return;
    }
    if (request.method() === 'POST' && SHELL_BACKGROUND_POSTS.has(path)) { await route.abort('blockedbyclient'); return; }
    writes.push(`${request.method()} ${path}`);
    await route.abort('blockedbyclient');
  });
  // "system" follows the operating system, so emulate the dark one to tell it apart from the light default.
  await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : theme === 'dark' ? 'light' : 'dark' });
  await page.addInitScript(theme => {
    localStorage.setItem('theme', theme); localStorage.setItem('chosen_language', 'fi');
    localStorage.setItem('navVisibleWide', 'false'); localStorage.setItem('navVisibleNarrow', 'false');
  }, theme);
  await page.goto('/front_page', { waitUntil: 'domcontentloaded' });
  await page.waitForFunction(() => (window as Window & {
    __filterestShellBoot?: { status: () => { ready: boolean } };
  }).__filterestShellBoot?.status().ready === true);
  await expect(page.locator('body')).toHaveClass(new RegExp(`\\b${theme === 'light' ? 'light' : 'dark'}-mode\\b`));
  return writes;
}

/** Reads the menu's two parts; every length is rounded to whole pixels. */
async function menuParts(page: Page) {
  return page.evaluate(() => {
    const navbar = document.getElementById('navbar')!;
    const row = navbar.querySelector<HTMLElement>(':scope > .top-button-bar')!;
    const scroller = navbar.querySelector<HTMLElement>(':scope > #navbarScroll')!;
    const box = (element: Element) => {
      const rect = element.getBoundingClientRect();
      return { top: Math.round(rect.top), bottom: Math.round(rect.bottom), left: Math.round(rect.left), right: Math.round(rect.right), height: Math.round(rect.height) };
    };
    const firstSection = scroller.firstElementChild as HTMLElement | null;
    return {
      children: [...navbar.children].map(element => element.id || element.className),
      sections: [...scroller.children].map(element => element.id || element.className.split(' ')[0]),
      navbar: box(navbar), row: box(row), scroller: box(scroller),
      tabs: box(scroller.querySelector('.navbar-tab-region')!),
      navbarOverflow: getComputedStyle(navbar).overflowY, navbarScrollTop: navbar.scrollTop,
      navbarScrollable: navbar.scrollHeight > navbar.clientHeight,
      rowPosition: getComputedStyle(row).position,
      scrollerOverflow: getComputedStyle(scroller).overflowY, scrollerDirection: getComputedStyle(scroller).direction,
      sectionDirection: firstSection ? getComputedStyle(firstSection).direction : 'ltr',
      scrollTop: scroller.scrollTop, maxScrollTop: scroller.scrollHeight - scroller.clientHeight,
    };
  });
}

/** Names every scrolling-region element hit anywhere across the controls row; clipping leaves none. */
async function sectionsBeneathRow(page: Page) {
  return page.evaluate(() => {
    const navbar = document.getElementById('navbar')!;
    const row = navbar.querySelector(':scope > .top-button-bar')!.getBoundingClientRect();
    const scroller = navbar.querySelector(':scope > #navbarScroll')!;
    const found = new Set<string>();
    for (const y of [row.top + 2, row.top + row.height / 2, row.bottom - 1]) {
      for (let x = row.left + 4; x < row.right - 2; x += 24) {
        for (const element of document.elementsFromPoint(x, y)) {
          if (scroller.contains(element) && element !== scroller) found.add(element.id || element.className || element.tagName);
        }
      }
    }
    return [...found];
  });
}

async function setScrollTop(page: Page, value: number) {
  await page.locator('#navbarScroll').evaluate((element, value) => { element.scrollTop = value; }, value);
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
}

/** Makes the region longer than the window on any installation: a page-local list of plain
 *  buttons at the region's end, only when the installed menu is short. Nothing is saved. */
async function ensureLongMenu(page: Page) {
  await page.locator('#navbarScroll').evaluate(region => {
    if (region.scrollHeight - region.clientHeight >= 200) return;
    const list = document.createElement('div');
    list.dataset.g27Fixture = 'true';
    for (let index = 0; index < 12; index++) {
      const button = document.createElement('button');
      button.type = 'button';
      button.textContent = `G27 ${index + 1}`;
      button.style.cssText = 'display: block; width: 100%; min-height: 56px;';
      list.append(button);
    }
    region.append(list);
  });
}

async function shoot(page: Page, info: TestInfo, name: string) {
  await page.screenshot({ path: info.outputPath(`${name}.png`), animations: 'disabled' });
}

for (const width of [390, 1280, 2000]) for (const theme of ['light', 'dark'] as const) {
  test(`G27 menu row and scrolling region share the height at ${width}px/${theme}`, async ({ page }, info) => {
    test.setTimeout(120_000);
    // A short window makes the signed-in menu longer than its region at every width.
    await page.setViewportSize({ width, height: 480 });
    const writes = await openHome(page, theme, 'Fintravel');
    await ensureNavbarVisible(page);
    await ensureLongMenu(page);

    let parts = await menuParts(page);
    expect(parts.children).toEqual(['top-button-bar', 'navbarScroll']);
    for (const section of ['navbarAuthActions', 'navtabs_relative']) expect(parts.sections).toContain(section);
    // The outer menu no longer scrolls; the row is an ordinary first track, the region the second.
    expect(parts.navbarOverflow).toBe('hidden');
    expect(parts.navbarScrollable).toBe(false);
    expect(parts.rowPosition).toBe('static');
    expect(parts.scrollerOverflow).toBe('auto');
    // The scrollbar stays on the menu's left side; the contents keep left-to-right text.
    expect(parts.scrollerDirection).toBe('rtl');
    expect(parts.sectionDirection).toBe('ltr');
    expect(parts.row).toMatchObject({ top: 0, height: 70 });
    expect(parts.scroller.top).toBe(parts.row.bottom);
    expect(parts.scroller.bottom).toBe(480);
    expect(parts.navbar).toMatchObject({ top: 0, bottom: 480 });
    // Tabs keep the full menu width, so rounded and rectangular tab shapes meet the same right edge.
    expect(parts.tabs.left).toBe(parts.navbar.left);
    expect(parts.tabs.right).toBe(parts.navbar.right);
    expect(parts.maxScrollTop, 'the menu must be longer than its region').toBeGreaterThanOrEqual(200);

    // Clipped at the row's bottom edge at every scroll position: nothing of the region lies beneath the row.
    for (const position of [0, Math.round(parts.maxScrollTop / 2), parts.maxScrollTop]) {
      await setScrollTop(page, position);
      expect(await sectionsBeneathRow(page), `scrolled to ${position}`).toEqual([]);
      parts = await menuParts(page);
      expect(parts.row).toMatchObject({ top: 0, height: 70 });
      expect(parts.navbarScrollTop).toBe(0);
    }
    await shoot(page, info, `menu-${width}-${theme}-scrolled-to-end`);

    // The wheel over the controls row scrolls the region, as it did when the whole menu scrolled.
    await setScrollTop(page, 0);
    const row = page.locator('#navbar > .top-button-bar');
    const rowBox = (await row.boundingBox())!;
    await page.mouse.move(rowBox.x + rowBox.width / 2, rowBox.y + rowBox.height / 2);
    await page.mouse.wheel(0, 120);
    await expect.poll(() => page.locator('#navbarScroll').evaluate(element => element.scrollTop)).toBeGreaterThan(0);
    // The wheel over the region scrolls it natively.
    await setScrollTop(page, 0);
    const scrollerBox = (await page.locator('#navbarScroll').boundingBox())!;
    await page.mouse.move(scrollerBox.x + scrollerBox.width / 2, scrollerBox.y + 40);
    await page.mouse.wheel(0, 120);
    await expect.poll(() => page.locator('#navbarScroll').evaluate(element => element.scrollTop)).toBeGreaterThan(0);
    expect(await page.locator('#navbar').evaluate(element => element.scrollTop)).toBe(0);

    // Keyboard: every focused menu control is fully visible below the row; focus scrolls the region.
    await setScrollTop(page, 0);
    await page.locator('#hideMenuButton').focus();
    let scrolledByFocus = false;
    for (let step = 0; step < 60; step++) {
      await page.keyboard.press('Tab');
      const state = await page.evaluate(() => {
        const active = document.activeElement as HTMLElement | null;
        const navbar = document.getElementById('navbar')!;
        const scroller = document.getElementById('navbarScroll')!;
        const row = navbar.querySelector(':scope > .top-button-bar')!.getBoundingClientRect();
        if (!active || !navbar.contains(active)) return { inside: false };
        const box = active.getBoundingClientRect();
        return { inside: true, inRegion: scroller.contains(active), top: box.top, bottom: box.bottom, height: box.height,
          rowBottom: row.bottom, scrollTop: scroller.scrollTop, name: active.dataset.testid || active.id || active.textContent?.trim().slice(0, 30) };
      });
      if (!state.inside) break;
      if (!state.inRegion || !state.height) continue;
      if (state.scrollTop! > 0) scrolledByFocus = true;
      expect(state.top, `${state.name} starts below the row`).toBeGreaterThanOrEqual(state.rowBottom! - 1);
      expect(state.bottom, `${state.name} ends inside the window`).toBeLessThanOrEqual(480 + 1);
    }
    expect(scrolledByFocus, 'keyboard focus reached controls below the first screenful').toBe(true);

    // Closing and reopening keeps the region's scroll position and the split.
    const kept = Math.round(parts.maxScrollTop / 2);
    await setScrollTop(page, kept);
    await page.locator('#hideMenuButton').press('Enter');
    await expect(page.locator('#navbar')).toHaveClass(/\bcollapsed\b/);
    await ensureNavbarVisible(page);
    parts = await menuParts(page);
    expect(Math.abs(parts.scrollTop - kept)).toBeLessThanOrEqual(1);
    expect(parts.scroller.top).toBe(parts.row.bottom);
    await shoot(page, info, `menu-${width}-${theme}-reopened`);
    expect(writes, 'No server mutations were attempted').toEqual([]);
  });
}

// The 1 px case: a top-row article pill used to make Home's row 71px against the menu row's 70px.
for (const width of [1400, 2000]) for (const theme of ['light', 'dark', 'system'] as const) for (const siteName of ['Fintravel', 'Filterest']) {
  test(`G27 Home top row equals the menu row with an article pill at ${width}px/${theme}/${siteName}`, async ({ page }, info) => {
    test.setTimeout(90_000);
    await page.setViewportSize({ width, height: 900 });
    const writes = await openHome(page, theme, siteName);
    const homeRow = page.locator('.front-page > .front-page-top-row');
    const pill = homeRow.locator('.front-page-article-button');
    await expect(pill).toBeVisible();
    await expect.poll(async () => Math.round((await pill.boundingBox())!.height)).toBe(44);
    await expect.poll(async () => Math.round((await homeRow.boundingBox())!.height)).toBe(70);
    await ensureNavbarVisible(page);
    const controls = (await page.locator('#navbar > .top-button-bar').boundingBox())!;
    const home = (await homeRow.boundingBox())!;
    expect(Math.round(home.height)).toBe(Math.round(controls.height));
    expect(Math.round(home.y + home.height)).toBe(Math.round(controls.y + controls.height));
    await page.screenshot({ path: info.outputPath(`home-row-${width}-${theme}-${siteName}.png`),
      clip: { x: 0, y: 0, width, height: 160 }, animations: 'disabled' });
    expect(writes, 'No server mutations were attempted').toEqual([]);
  });
}
