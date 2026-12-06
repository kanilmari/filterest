// G29_home_under_menu.spec.ts
// Proves batch B of the top bars (#189): Home's desktop row and the menu's controls row are one top strip, and
// beside the docked frosted menu Home's own picture or video reaches beneath it (Option 2, owner P1 28.11.2026).
// The picture holds still while the menu slides (or, with less motion requested, while Home jumps beside it: K32),
// reaches nowhere else, and gives way to opaque bars for people who ask for less transparency, more contrast or
// forced colours. Response-only fixtures; nothing is saved.
import { test, expect, type Page } from '@playwright/test';
import { installMediaTabFixture, openMediaTabView, type MediaTabPolicy } from '../helpers/media-tab-fixture';
import { ensureNavbarVisible } from '../helpers/navbar';

const KEY = 'filterest_experimental_bar_surface_v1';
// A 16x9 PNG in one colour, #2f6fd0.
const UNIFORM_PNG = 'iVBORw0KGgoAAAANSUhEUgAAABAAAAAJCAIAAAC0SDtlAAAAFElEQVR4nGPQz79AEmIY1TAoNAAABPjN4XZJ/v8AAAAASUVORK5CYII=';
type Box = { left: number; right: number; top: number; bottom: number };

async function setSurface(page: Page, choice: 'frosted' | 'solid') {
  await page.evaluate(([key, value]) => {
    localStorage.setItem(key, value);
    if (value === 'frosted') document.documentElement.setAttribute('data-bar-surface', 'frosted');
    else document.documentElement.removeAttribute('data-bar-surface');
  }, [KEY, choice]);
  await settle(page);
}

async function settle(page: Page) {
  await page.evaluate(async () => {
    await new Promise(requestAnimationFrame);
    await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {})));
  });
}

/** The shell, Home and the visible part of Home's background (its box less the clipped blur overscan). */
async function geometry(page: Page) {
  return page.evaluate(() => {
    const box = (element: Element) => {
      const rect = element.getBoundingClientRect();
      return { left: Math.round(rect.left), right: Math.round(rect.right), top: Math.round(rect.top), bottom: Math.round(rect.bottom) };
    };
    const layer = document.querySelector('.front-page-background')!;
    const blur = Number.parseFloat(getComputedStyle(layer).getPropertyValue('--dataset-background-image-blur')) || 0;
    const outer = box(layer);
    return {
      shell: box(document.querySelector('.body_content')!), home: box(document.querySelector('.front-page')!),
      picture: { left: outer.left + blur, right: outer.right - blur, top: outer.top + blur, bottom: outer.bottom - blur },
      video: document.querySelector('.front-page-background video') ? box(document.querySelector('.front-page-background video')!) : null,
      layer: outer,
    };
  });
}

/** Every Home element outside the decorative layer and outside the scroller's own clip, beyond Home's box. */
async function escapingHome(page: Page) {
  return page.evaluate(() => {
    const home = document.querySelector('.front-page')!;
    const bounds = home.getBoundingClientRect();
    const scroller = home.querySelector('.front-page-scroller');
    return [...home.querySelectorAll('*')].filter(element => !element.closest('.front-page-background')
      && !(scroller && scroller !== element && scroller.contains(element)) && element.getClientRects().length > 0)
      .filter(element => {
        const rect = element.getBoundingClientRect();
        return rect.width > 0 && (rect.left < bounds.left - 1 || rect.right > bounds.right + 1 || rect.top < bounds.top - 1 || rect.bottom > bounds.bottom + 1);
      }).map(element => element.id || element.className || element.tagName);
  });
}

const expectSpan = (picture: Box, span: Box, label: string) => {
  expect(Math.abs(picture.left - span.left), `${label}: left`).toBeLessThanOrEqual(1);
  expect(Math.abs(picture.right - span.right), `${label}: right`).toBeLessThanOrEqual(1);
};

async function openHome(page: Page, context: Parameters<typeof installMediaTabFixture>[1], width: number, theme: 'light' | 'dark',
  view: 'home' | 'home_video', surface: 'frosted' | 'solid') {
  await page.goto('/', { waitUntil: 'domcontentloaded' });
  const policy: MediaTabPolicy = await installMediaTabFixture(page, context, width, theme);
  policy.home = view === 'home_video' ? 'video' : 'image';
  await page.addInitScript(([key, value]) => localStorage.setItem(key, value), [KEY, surface]);
  await openMediaTabView(page, view);
  await settle(page);
  return policy;
}

for (const [width, theme, view] of [[2000, 'light', 'home'], [2000, 'dark', 'home_video'], [2800, 'light', 'home_video']] as const) {
  test(`G29 beside the docked frosted menu Home's ${view === 'home' ? 'picture' : 'video'} reaches beneath it at ${width}px/${theme}`, async ({ page, context }) => {
    test.setTimeout(120_000);
    await openHome(page, context, width, theme, view, 'frosted');
    await ensureNavbarVisible(page);
    await settle(page);
    let shape = await geometry(page);
    // The docked menu moves Home right; the picture still spans the whole shell, also past 2560px where the shell stops.
    expect(shape.home.left).toBeGreaterThan(shape.shell.left);
    expectSpan(shape.picture, shape.shell, 'menu open');
    if (shape.video) expect(shape.video).toEqual(shape.layer);
    expect(await escapingHome(page)).toEqual([]);
    expect(await page.locator('.body_content[data-bar-backdrop]').count(), 'Home paints its picture once').toBe(0);
    // The glass shows it: without the reach the menu's pixels change.
    const menu = (await page.locator('#navbarScroll').boundingBox())!;
    const clip = { x: menu.x + 8, y: menu.y + menu.height - 160, width: menu.width - 20, height: 150 };
    const withPicture = await page.screenshot({ clip, animations: 'disabled' });
    await page.locator('.front-page').evaluate(element => element.style.setProperty('--bar-home-background-reach', '0px'));
    await settle(page);
    expect(withPicture.equals(await page.screenshot({ clip, animations: 'disabled' })), 'the picture shows beneath the menu').toBe(false);
    await page.locator('.front-page').evaluate(element => element.style.removeProperty('--bar-home-background-reach'));
    // Removing the probe moves the reach back on the shell's transition; let it finish before the menu slides.
    await settle(page);

    // While the menu slides closed and open, the picture holds still and keeps spanning the shell. With less motion
    // requested, Home jumps beside the menu at once instead (K32, theme_transition.css) and the picture still holds.
    for (const motion of ['no-preference', 'reduce'] as const) {
      await page.emulateMedia({ reducedMotion: motion });
      for (const button of ['#hideMenuButton', '#showMenuButton']) {
        const samples = await page.evaluate(async (selector) => {
          const layer = document.querySelector('.front-page-background')!;
          const blur = Number.parseFloat(getComputedStyle(layer).getPropertyValue('--dataset-background-image-blur')) || 0;
          const found: number[][] = [];
          (document.querySelector(selector) as HTMLElement).click();
          const start = performance.now();
          while (performance.now() - start < 900) {
            await new Promise(requestAnimationFrame);
            const rect = layer.getBoundingClientRect();
            found.push([Math.round(rect.left + blur), Math.round(rect.right - blur), Math.round(document.querySelector('.front-page')!.getBoundingClientRect().left)]);
          }
          return found;
        }, button);
        const homePositions = new Set(samples.map(sample => sample[2])).size;
        if (motion === 'reduce') expect(homePositions, `${button}, less motion: Home jumps beside the menu`).toBeLessThanOrEqual(2);
        else expect(homePositions, `${button}: Home itself slides`).toBeGreaterThan(3);
        for (const [left, right] of samples) {
          expect(Math.abs(left - shape.shell.left), `${button}, ${motion}: picture left`).toBeLessThanOrEqual(2);
          expect(Math.abs(right - shape.shell.right), `${button}, ${motion}: picture right`).toBeLessThanOrEqual(2);
        }
        await settle(page);
        shape = await geometry(page);
        expectSpan(shape.picture, shape.shell, `after ${button}, ${motion}`);
        expect(await escapingHome(page)).toEqual([]);
      }
    }

    // An open article keeps the menu solid; the reach stays, so closing it sweeps nothing in beneath the glass.
    await page.evaluate(() => document.body.append(Object.assign(document.createElement('div'), { className: 'image_first_view_overlay' })));
    await expect.poll(() => page.locator('#navbar').evaluate(element => getComputedStyle(element).backdropFilter)).toBe('none');
    expectSpan((await geometry(page)).picture, shape.shell, 'article open');
    await page.evaluate(() => document.querySelector('body > .image_first_view_overlay')!.remove());

    // The solid look keeps the picture inside Home's own box.
    await setSurface(page, 'solid');
    shape = await geometry(page);
    expectSpan(shape.picture, shape.home, 'solid');
    expect(shape.home.left).toBeGreaterThan(shape.shell.left);
  });
}

for (const width of [1850, 1100]) {
  test(`G29 beside the overlay menu at ${width}px Home's picture stays in Home's box`, async ({ page, context }) => {
    await openHome(page, context, width, 'light', 'home', 'frosted');
    await ensureNavbarVisible(page);
    await settle(page);
    const shape = await geometry(page);
    expectSpan(shape.picture, shape.home, 'overlay menu');
    expect(shape.home.left).toBe(shape.shell.left);
    expect(await page.locator('.front-page').evaluate(element => getComputedStyle(element).overflowX)).toBe('hidden');
    expect(await escapingHome(page)).toEqual([]);
  });
}

for (const theme of ['light', 'dark'] as const) {
  test(`G29 the menu row and Home's row are one top strip at 2000px/${theme}`, async ({ page, context }) => {
    // One uniform picture colour (#2f6fd0), so both strips sample the same thing through the glass.
    await page.route('**/d572.png', route => route.fulfill({ contentType: 'image/png', body: Buffer.from(UNIFORM_PNG, 'base64') }));
    await openHome(page, context, 2000, theme, 'home', 'solid');
    await ensureNavbarVisible(page);
    await settle(page);
    const strips = async () => {
      const menu = (await page.locator('#navbar > .top-button-bar').boundingBox())!;
      const home = (await page.locator('.front-page > .front-page-top-row').boundingBox())!;
      // y = 3 lies in both rows' top padding, above every control.
      const pick = async (x: number, width: number) => {
        const shot = await page.screenshot({ clip: { x, y: 3, width, height: 2 }, animations: 'disabled' });
        return page.evaluate(async (base64) => {
          const bytes = Uint8Array.from(atob(base64), character => character.charCodeAt(0));
          const image = await createImageBitmap(new Blob([bytes], { type: 'image/png' }));
          const canvas = document.createElement('canvas'); canvas.width = image.width; canvas.height = image.height;
          const brush = canvas.getContext('2d', { willReadFrequently: true })!; brush.drawImage(image, 0, 0);
          const data = brush.getImageData(0, 0, image.width, image.height).data;
          const counts = new Map<string, number>();
          for (let i = 0; i < data.length; i += 4) { const key = `${data[i]},${data[i + 1]},${data[i + 2]}`; counts.set(key, (counts.get(key) || 0) + 1); }
          return [...counts.entries()].sort((a, b) => b[1] - a[1])[0][0].split(',').map(Number);
        }, shot.toString('base64'));
      };
      return { menu: await pick(menu.x + 70, 180), home: await pick(home.x + 520, 300) };
    };
    const solid = await strips();
    expect(solid.menu).toEqual(solid.home);
    await setSurface(page, 'frosted');
    const frosted = await strips();
    expect(frosted.menu, 'the glass lets the picture through').not.toEqual(solid.menu);
    for (const channel of [0, 1, 2]) expect(Math.abs(frosted.menu[channel] - frosted.home[channel]), `channel ${channel}`).toBeLessThanOrEqual(2);
    // One material: Home's row blurs once like the menu pane; the menu row adds no blur of its own.
    expect(await page.locator('#navbar > .top-button-bar').evaluate(element => getComputedStyle(element).backdropFilter)).toBe('none');
    expect(await page.locator('.front-page > .front-page-top-row').evaluate(element => getComputedStyle(element).backdropFilter))
      .toBe(await page.locator('#navbar').evaluate(element => getComputedStyle(element).backdropFilter));
  });
}

test('G29 less transparency, more contrast and forced colours: opaque bars and no picture beneath the menu', async ({ page, context }) => {
  const opacityOf = (selector: string) => page.locator(selector).first().evaluate(element => {
    const canvas = document.createElement('canvas').getContext('2d')!;
    canvas.fillStyle = getComputedStyle(element).backgroundColor; canvas.fillRect(0, 0, 1, 1);
    return canvas.getImageData(0, 0, 1, 1).data[3] / 255;
  });
  await openHome(page, context, 2000, 'light', 'home', 'frosted');
  await ensureNavbarVisible(page);
  await settle(page);
  for (const media of [{ contrast: 'more' as const }, { forcedColors: 'active' as const }]) {
    await page.emulateMedia(media);
    await settle(page);
    const shape = await geometry(page);
    expectSpan(shape.picture, shape.home, JSON.stringify(media));
    expect(await page.locator('.front-page').evaluate(element => getComputedStyle(element).overflowX)).toBe('hidden');
    expect(await opacityOf('.front-page > .front-page-top-row'), JSON.stringify(media)).toBe(1);
    expect(await page.locator('#navbar').evaluate(element => getComputedStyle(element).backdropFilter)).toBe('none');
    await page.emulateMedia({ contrast: 'no-preference', forcedColors: 'none' });
  }
  // The dataset top bar and Home's phone bar are translucent even in the solid look; here they become opaque.
  await setSurface(page, 'solid');
  await openMediaTabView(page, 'dataset_media');
  expect(await opacityOf('.content_div:not(.hidden) .dataset-shared-topbar')).toBeLessThan(1);
  await page.emulateMedia({ contrast: 'more' });
  expect(await opacityOf('.content_div:not(.hidden) .dataset-shared-topbar')).toBe(1);
  await page.emulateMedia({ contrast: 'no-preference' });
  await page.setViewportSize({ width: 360, height: 780 });
  await openMediaTabView(page, 'home');
  await expect(page.locator('.front-page-phone-topbar')).toBeVisible();
  expect(await opacityOf('.front-page-phone-topbar')).toBeLessThan(1);
  await page.emulateMedia({ contrast: 'more' });
  expect(await opacityOf('.front-page-phone-topbar')).toBe(1);
});
