// G26_frosted_bars.spec.ts
// Proves the frosted-bars experiment (WL182): an administrator's per-browser switch turns the menu,
// the dataset top bar and the filter panel into translucent blurred panes that let the background
// picture through, keeps their text readable, and restores today's look exactly when switched off.
// Home's top strip and its picture beneath the docked menu are proven in G28.
// Uses the GET-only media fixture (no settings are saved) and the default signed-in storageState.
import { test, expect, type Locator, type Page } from '@playwright/test';
import { installMediaTabFixture, openMediaTabView, PLAIN_DATASET, MEDIA_DATASET, type MediaTabPolicy } from '../helpers/media-tab-fixture';
import { ensureNavbarVisible } from '../helpers/navbar';
import { openBigCard } from '../helpers/view-switch';

const KEY = 'filterest_experimental_bar_surface_v1';
const BACKDROP = '.body_content[data-bar-backdrop]';
const PANES = ['#navbar', '#navbar > .top-button-bar', '.content_div:not(.hidden) .dataset-shared-topbar'];

/** Computed paint values of the bar panes and of every element inside the menu. */
async function barPaint(page: Page) {
  return page.evaluate((panes) => {
    const out: Record<string, string[]> = {};
    for (const selector of panes) {
      const element = document.querySelector(selector);
      if (!element) continue;
      const style = getComputedStyle(element);
      out[selector] = [style.backgroundColor, style.backgroundImage, style.backdropFilter];
    }
    document.querySelectorAll('#navbar *').forEach((element, index) => {
      const style = getComputedStyle(element);
      out[`#navbar *:${index}`] = [style.backgroundColor, style.backdropFilter, (element as SVGElement).getAttribute?.('fill') || ''];
    });
    return out;
  }, PANES);
}

const alphaOf = (colour: string) => {
  const match = colour.match(/\/\s*([\d.]+)\)$|rgba\([^)]*,\s*([\d.]+)\)$/);
  return match ? Number(match[1] ?? match[2]) : 1;
};

async function setSurface(page: Page, choice: 'frosted' | 'solid') {
  await page.evaluate(([key, value]) => {
    localStorage.setItem(key, value);
    if (value === 'frosted') document.documentElement.setAttribute('data-bar-surface', 'frosted');
    else document.documentElement.removeAttribute('data-bar-surface');
  }, [KEY, choice]);
  // Some menu backgrounds fade between values; compare only after every transition has ended.
  await page.evaluate(async () => {
    await new Promise(requestAnimationFrame);
    await Promise.all(document.getAnimations().map(animation => animation.finished.catch(() => {})));
  });
}

/**
 * Composed-pixel contrast of each visible menu label: the label's own colour against the most common
 * colour of the screenshot pixels around it, so whatever shows through the glass counts.
 */
async function menuLabelContrast(page: Page) {
  const labels = await page.locator('#navbar :is(.tab_button_text, .navbar-front-page-label, .animated-disclosure-title):visible').all();
  const ratios: { label: string; ratio: number }[] = [];
  for (const label of labels.slice(0, 8)) {
    const box = await label.boundingBox();
    if (!box || box.width < 8) continue;
    const shot = await page.screenshot({ clip: { x: box.x, y: Math.max(0, box.y - 4), width: box.width, height: box.height + 8 } });
    ratios.push(await label.evaluate(async (element, base64) => {
      // A Blob decode needs no image URL, so the page's image policy does not block it.
      const bytes = Uint8Array.from(atob(base64), character => character.charCodeAt(0));
      const image = await createImageBitmap(new Blob([bytes], { type: 'image/png' }));
      const canvas = document.createElement('canvas'); canvas.width = image.width; canvas.height = image.height;
      const brush = canvas.getContext('2d', { willReadFrequently: true })!; brush.drawImage(image, 0, 0);
      const data = brush.getImageData(0, 0, canvas.width, canvas.height).data;
      const counts = new Map<string, number>();
      for (let i = 0; i < data.length; i += 4) {
        const key = `${data[i] >> 3},${data[i + 1] >> 3},${data[i + 2] >> 3}`;
        counts.set(key, (counts.get(key) || 0) + 1);
      }
      const [r, g, b] = [...counts.entries()].sort((a, b) => b[1] - a[1])[0][0].split(',').map(v => Number(v) * 8 + 4);
      brush.clearRect(0, 0, 1, 1); brush.fillStyle = getComputedStyle(element).color; brush.fillRect(0, 0, 1, 1);
      const text = [...brush.getImageData(0, 0, 1, 1).data];
      const luminance = (rgb: number[]) => rgb.slice(0, 3).map(channel => {
        const value = channel / 255;
        return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
      }).reduce((sum, value, index) => sum + value * [0.2126, 0.7152, 0.0722][index], 0);
      const a = luminance(text), c = luminance([r, g, b]);
      return { label: (element.textContent || '').trim().slice(0, 24), ratio: (Math.max(a, c) + 0.05) / (Math.min(a, c) + 0.05) };
    }, shot.toString('base64')));
  }
  return ratios;
}

/**
 * Composed-pixel contrast of one element over whatever shows through the glass. 'text': its text colour, composed
 * with the colour's alpha and every ancestor's opacity, against the most common colour in and around its box.
 * 'edge': the colour actually painted on its outermost pixels (its border, else its fill; corners skipped) against
 * the most common colour in a 4px ring just outside it, so faded or translucent edges count as painted.
 */
async function composedContrast(page: Page, target: Locator, mode: 'text' | 'edge') {
  const box = await target.boundingBox();
  if (!box || box.width < 12 || box.height < 12) return null;
  const pad = 4;
  const clip = { x: Math.round(box.x) - pad, y: Math.round(box.y) - pad, width: Math.round(box.width) + 2 * pad, height: Math.round(box.height) + 2 * pad };
  if (clip.x < 0 || clip.y < 0) return null;
  const shot = await page.screenshot({ clip });
  return target.evaluate(async (element, [base64, mode, pad]) => {
    const bytes = Uint8Array.from(atob(base64 as string), character => character.charCodeAt(0));
    const image = await createImageBitmap(new Blob([bytes], { type: 'image/png' }));
    const canvas = document.createElement('canvas'); canvas.width = image.width; canvas.height = image.height;
    const brush = canvas.getContext('2d', { willReadFrequently: true })!; brush.drawImage(image, 0, 0);
    const data = brush.getImageData(0, 0, image.width, image.height).data;
    const [width, height, p] = [image.width, image.height, pad as number];
    const style = getComputedStyle(element);
    // Rounded corners are skipped; a round control keeps the middle of each side, where its curve is outermost.
    const corner = Math.min(Math.ceil(Number.parseFloat(style.borderTopLeftRadius) || 0) + 2,
      Math.floor(Math.min(width, height) / 2) - p - 1);
    const commonest = (keep: (x: number, y: number) => boolean) => {
      const counts = new Map<string, number>();
      for (let y = 0; y < height; y++) for (let x = 0; x < width; x++) {
        if (!keep(x, y)) continue;
        const i = (y * width + x) * 4;
        const key = `${data[i] >> 3},${data[i + 1] >> 3},${data[i + 2] >> 3}`;
        counts.set(key, (counts.get(key) || 0) + 1);
      }
      const top = [...counts.entries()].sort((a, b) => b[1] - a[1])[0];
      return top ? top[0].split(',').map(value => Number(value) * 8 + 4) : null;
    };
    const inside = (x: number, y: number) => x >= p && x < width - p && y >= p && y < height - p;
    let around: number[], own: number[];
    if (mode === 'edge') {
      around = commonest((x, y) => !inside(x, y))!;
      // The element's outermost pixel row and column, without the rounded corners.
      const painted = commonest((x, y) => inside(x, y) && (x === p || x === width - p - 1 || y === p || y === height - p - 1)
        && !((x < p + corner || x >= width - p - corner) && (y < p + corner || y >= height - p - corner)));
      if (!painted) return null;
      own = painted;
    } else {
      around = commonest(() => true)!;
      brush.clearRect(0, 0, 1, 1); brush.fillStyle = style.color; brush.fillRect(0, 0, 1, 1);
      const [r, g, b, a] = brush.getImageData(0, 0, 1, 1).data;
      let alpha = a / 255;
      for (let node: Element | null = element; node && node !== document.body; node = node.parentElement) alpha *= Number(getComputedStyle(node).opacity);
      own = [r, g, b].map((channel, index) => channel * alpha + around[index] * (1 - alpha));
    }
    const luminance = (rgb: number[]) => rgb.slice(0, 3).map(channel => {
      const value = channel / 255;
      return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
    }).reduce((sum, value, index) => sum + value * [0.2126, 0.7152, 0.0722][index], 0);
    const a = luminance(own), b = luminance(around);
    return { name: (element.textContent || element.getAttribute('aria-label') || '').trim().slice(0, 24), ratio: (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05) };
  }, [shot.toString('base64'), mode, pad] as const);
}

/** A 1600x900 PNG drawn in the page: a bright or a dark gradient, or hard black, white and colour checks. */
async function drawnPicture(page: Page, kind: 'bright' | 'dark' | 'pattern') {
  return page.evaluate(kind => {
    const canvas = document.createElement('canvas'); canvas.width = 1600; canvas.height = 900;
    const brush = canvas.getContext('2d')!;
    if (kind === 'pattern') {
      for (let y = 0; y < 900; y += 30) for (let x = 0; x < 1600; x += 30) {
        brush.fillStyle = ['#000000', '#ffffff', '#e0102a', '#ffffff', '#1040ff', '#000000'][((x + y) / 30) % 6];
        brush.fillRect(x, y, 30, 30);
      }
    } else {
      const gradient = brush.createLinearGradient(0, 0, 1600, 900);
      gradient.addColorStop(0, kind === 'bright' ? '#ffffff' : '#000000'); gradient.addColorStop(1, kind === 'bright' ? '#ffe98a' : '#0b1d4a');
      brush.fillStyle = gradient; brush.fillRect(0, 0, 1600, 900);
    }
    return canvas.toDataURL('image/png').split(',')[1];
  }, kind);
}

const STRIP_TEXT = '#navbar :is(.tab_button_text, .navbar-front-page-label, .animated-disclosure-title):visible, '
  + '.front-page > .front-page-top-row :is(.front-page-site-name, .hero-dataset-tabs__label, .front-page-article-button__label):visible';
const STRIP_CONTROLS = '#navbar > .top-button-bar :is(button, .language-button):visible, .front-page > .front-page-top-row :is(button, a):visible';

for (const theme of ['light', 'dark'] as const) {
  test.describe(`G26 — Frosted bars (${theme})`, () => {
    let policy: MediaTabPolicy;
    test.beforeEach(async ({ page, context }) => {
      await page.goto('/', { waitUntil: 'domcontentloaded' });
      policy = await installMediaTabFixture(page, context, 1600, theme);
      await page.addInitScript(key => { if (localStorage.getItem(key) === null) localStorage.setItem(key, 'solid'); }, KEY);
    });

    test('the switch is in the administration tools, remembers the choice and follows to Home', async ({ page }) => {
      await openMediaTabView(page, 'dataset_media');
      await ensureNavbarVisible(page);
      const heading = page.locator('[data-testid="nav-group-admin-and-development-tools"]');
      await heading.scrollIntoViewIfNeeded();
      if (await heading.getAttribute('aria-expanded') !== 'true') await heading.click();
      const toggle = page.locator('[data-testid="bar-surface-experiment-switch"] input');
      await expect(toggle).toBeVisible();
      // The media fixture reads the interface in Finnish; the label comes from the DB 9.13.9 seed.
      await expect(page.locator('[data-testid="bar-surface-experiment-switch"] [data-lang-key="bar_surface_frosted_experiment"]'))
        .toHaveText('Huurretut palkit (kokeilu)');
      await expect(toggle).not.toBeChecked();
      await expect(page.locator('html')).not.toHaveAttribute('data-bar-surface', 'frosted');
      await toggle.click();
      await expect(page.locator('html')).toHaveAttribute('data-bar-surface', 'frosted');
      await page.reload({ waitUntil: 'domcontentloaded' });
      // The first-paint script marks the root before the application starts.
      await expect(page.locator('html')).toHaveAttribute('data-bar-surface', 'frosted');
      await openMediaTabView(page, 'home');
      await expect(page.locator('html')).toHaveAttribute('data-bar-surface', 'frosted');
      await ensureNavbarVisible(page);
      expect(await page.locator('#navbar').evaluate(element => getComputedStyle(element).backdropFilter)).toContain('blur');
    });

    test('frosted panes let the picture through; switching off restores today\'s look exactly', async ({ page }) => {
      await openMediaTabView(page, 'dataset_media');
      await ensureNavbarVisible(page);
      const solid = await barPaint(page);
      await setSurface(page, 'frosted');
      const frosted = await barPaint(page);
      // The menu pane is translucent and blurred; its plain layers are transparent; the controls row is a denser
      // cap on the pane's one blur, the top strip Home's desktop row also paints (G28).
      expect(alphaOf(frosted['#navbar'][0])).toBeCloseTo(theme === 'light' ? 0.78 : 0.8, 2);
      expect(frosted['#navbar'][2]).toMatch(/blur\(16px\) saturate/);
      expect(alphaOf(frosted['#navbar > .top-button-bar'][0])).toBeCloseTo(0.6, 2);
      expect(frosted['#navbar > .top-button-bar'][2]).toBe('none');
      const topbar = frosted['.content_div:not(.hidden) .dataset-shared-topbar'];
      if (topbar) expect(topbar[2]).toMatch(/blur\(16px\) saturate/);
      const opaqueLayers = await page.evaluate(() => [...document.querySelectorAll(
        '#navbar .navbar-disclosure-section, #navbar .navbar-disclosure-section > .navbar-section-heading',
      )].map(element => getComputedStyle(element).backgroundColor).filter(colour => colour !== 'rgba(0, 0, 0, 0)'));
      expect(opaqueLayers).toEqual([]);
      // Composed-pixel contrast: normal text needs 4.5:1 over whatever shows through.
      const contrast = await menuLabelContrast(page);
      expect(contrast.length, 'menu labels were measured').toBeGreaterThan(2);
      for (const { label, ratio } of contrast) expect(ratio, label).toBeGreaterThanOrEqual(4.5);
      await setSurface(page, 'solid');
      expect(await barPaint(page)).toEqual(solid);
    });

    test('the bars stay solid while an article is open', async ({ page }) => {
      await openMediaTabView(page, 'dataset_media');
      await setSurface(page, 'frosted');
      expect(await page.locator('#navbar').evaluate(element => getComputedStyle(element).backdropFilter)).toContain('blur');
      expect(await openBigCard(page)).toBe(true);
      await expect.poll(() => page.locator('#navbar').evaluate(element => getComputedStyle(element).backdropFilter)).toBe('none');
    });

    test('on a wide screen the docked bars show the view\'s picture, only while frosted and only with a picture', async ({ page }) => {
      await page.setViewportSize({ width: 2200, height: 1000 });
      await openMediaTabView(page, 'dataset_media');
      await expect(page.locator(BACKDROP)).toHaveCount(0);
      expect(await page.locator('.body_content').evaluate(element => getComputedStyle(element, '::before').content)).toBe('none');
      // The application starts the picture layer with the stored choice, as after the switch or a reload.
      await page.evaluate(key => localStorage.setItem(key, 'frosted'), KEY);
      await openMediaTabView(page, 'dataset_media');
      await expect(page.locator(BACKDROP)).toHaveCount(1);
      const layer = await page.locator('.body_content').evaluate(element => {
        const area = document.querySelector('.content_div:not(.hidden) .tab-content-area--has-dataset-background')!;
        return { image: getComputedStyle(element, '::before').backgroundImage, position: getComputedStyle(element, '::before').position,
          opacity: element.style.getPropertyValue('--bar-backdrop-opacity'), viewOpacity: getComputedStyle(area, '::before').opacity };
      });
      expect(layer.image).toContain('d572.png');
      expect(layer.position).toBe('fixed');
      expect(layer.opacity).toBe(layer.viewOpacity);
      // The picture shows through the docked menu: removing only the layer changes the menu's pixels.
      const menu = await page.locator('#navbar').boundingBox();
      const clip = { x: menu!.x + 4, y: menu!.y + 4, width: menu!.width - 12, height: menu!.height - 8 };
      const withPicture = await page.screenshot({ clip });
      await page.locator('.body_content').evaluate(element => element.removeAttribute('data-bar-backdrop'));
      const withoutPicture = await page.screenshot({ clip });
      expect(withPicture.equals(withoutPicture), 'the picture shows beneath the docked menu').toBe(false);
      await page.locator('.body_content').evaluate(element => element.setAttribute('data-bar-backdrop', ''));
      // A view without a picture clears the layer; returning brings it back.
      await page.locator(`#navbar .navtablinks[data-id="${PLAIN_DATASET}"]`).click();
      await expect(page.locator(`#${PLAIN_DATASET}_tab_parts_container`)).toBeVisible();
      await expect(page.locator(BACKDROP)).toHaveCount(0);
      await page.locator(`#navbar .navtablinks[data-id="${MEDIA_DATASET}"]`).click();
      await expect(page.locator(BACKDROP)).toHaveCount(1);
      // Home publishes no copy: its own image or video reaches beneath the docked menu instead (G28).
      policy.home = 'image';
      await openMediaTabView(page, 'home');
      await expect(page.locator(BACKDROP)).toHaveCount(0);
      policy.home = 'video';
      await openMediaTabView(page, 'home_video');
      await expect(page.locator(BACKDROP)).toHaveCount(0);
      await expect(page.locator('.body_content')).not.toHaveAttribute('style', /--bar-backdrop/);
    });

    test('over bright, dark and patterned pictures and a video frame the glass keeps the top strip readable', async ({ page }) => {
      // Owner decision P2 (#189): today's strength stays. Text needs 4.5:1 over whatever shows through. Control
      // edges are below 3:1 already in the solid look (their 1px border colour); the glass may weaken one by at
      // most 15 % of its solid contrast. The lighter variant measured on 29.11.2026 (pane 0.62/0.66, cap 0.45)
      // fell to 75 % and was not adopted.
      test.setTimeout(180_000);
      await page.setViewportSize({ width: 2000, height: 1000 });
      const pictures = { bright: await drawnPicture(page, 'bright'), dark: await drawnPicture(page, 'dark'), pattern: await drawnPicture(page, 'pattern') };
      for (const picture of ['bright', 'dark', 'pattern', 'video'] as const) {
        await page.unroute('**/d572.png');
        if (picture !== 'video') {
          const body = Buffer.from(pictures[picture], 'base64');
          await page.route('**/d572.png', route => route.fulfill({ contentType: 'image/png', body }));
        }
        policy.home = picture === 'video' ? 'video' : 'image';
        policy.articleButtons = true;
        await openMediaTabView(page, picture === 'video' ? 'home_video' : 'home');
        await ensureNavbarVisible(page);
        const measured: Record<string, { text: ({ name: string; ratio: number } | null)[]; edge: ({ name: string; ratio: number } | null)[] }> = {};
        for (const surface of ['solid', 'frosted'] as const) {
          await setSurface(page, surface);
          measured[surface] = { text: [], edge: [] };
          for (const item of (await page.locator(STRIP_TEXT).all()).slice(0, 24)) measured[surface].text.push(await composedContrast(page, item, 'text'));
          for (const item of (await page.locator(STRIP_CONTROLS).all()).slice(0, 24)) measured[surface].edge.push(await composedContrast(page, item, 'edge'));
        }
        const texts = measured.frosted.text.filter(Boolean);
        expect(texts.length, `${picture}: labels were measured in both rows`).toBeGreaterThan(4);
        // Fintravel's top-row article pill is in both lists, so its text and edge are always measured.
        expect(texts.map(result => result!.name), picture).toContain('Yhteystiedot');
        expect(measured.frosted.edge.filter(Boolean).map(result => result!.name), picture).toContain('Yhteystiedot');
        for (const result of texts) expect(result!.ratio, `${picture}: ${result!.name}`).toBeGreaterThanOrEqual(4.5);
        measured.frosted.edge.forEach((result, index) => {
          const solid = measured.solid.edge[index];
          if (result && solid) expect(result.ratio, `${picture}: edge of ${result.name}`).toBeGreaterThanOrEqual(solid.ratio * 0.85);
        });
        await setSurface(page, 'solid');
      }
    });

    test('forced colours and a request for more contrast keep the solid bars', async ({ page }) => {
      await openMediaTabView(page, 'dataset_media');
      const solid = await page.locator('#navbar').evaluate(element => getComputedStyle(element).backgroundColor);
      await setSurface(page, 'frosted');
      for (const media of [{ contrast: 'more' as const }, { forcedColors: 'active' as const }]) {
        await page.emulateMedia(media);
        const style = await page.locator('#navbar').evaluate(element => {
          const computed = getComputedStyle(element); return [computed.backgroundColor, computed.backdropFilter];
        });
        expect(style[1], JSON.stringify(media)).toBe('none');
        if (!('forcedColors' in media)) expect(style[0]).toBe(solid);
        await page.emulateMedia({ contrast: 'no-preference', forcedColors: 'none' });
      }
    });
  });
}
