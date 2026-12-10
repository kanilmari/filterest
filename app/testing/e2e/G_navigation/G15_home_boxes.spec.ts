// G15_home_boxes.spec.ts
// Proves Home's stacked compact boxes through response-only fixtures.
// Reuses the real Home policy helper, shared thumbnails and native application CSS.
// Keeps owner settings, datasets and language keys untouched in every viewport/theme.
import { PUBLIC_SERVICE_CATALOG, PUBLIC_DOCUMENTATION } from '../helpers/public-bootstrap-fixture';
import { expect, test, type Page } from '@playwright/test';
import { installHomePolicy, openHomeProbeDataset } from '../helpers/home-policy-fixture';
import { datasetAppearanceDefaultsForPlace } from '../../../frontend/shared/dataset_appearance/validator.js';
import presentationDefinition from '../../../frontend/shared/front_page_presentation/definition.json';

// Keep response rewrites through every assertion, then silence callbacks still in flight at teardown.
test.afterEach(async ({ page, context }) => {
  await page.unrouteAll({ behavior: 'ignoreErrors' });
  await context.unrouteAll({ behavior: 'ignoreErrors' });
});

// Without a written gap the 23px default applies above the original 0.6rem floor, which stops at 30px;
// the slider's minimum writes 0.6rem itself, and a saved pixel setting is inherited by both Home surfaces.
test('Home rows are 23px apart by default, at least 0.6rem up to 30px, and follow a written gap', async ({ page }) => {
  const group = '<section class="supplemental-dataset-group"><ul><li>First</li><li>Second</li></ul></section>';
  await page.setContent(`<style>html { font-size: 60px }</style>
    <main class="front-page-blocks">${group}</main><aside class="front-page-search-sheet__slot">${group}</aside>`);
  await page.addStyleTag({ path: 'frontend/core_components/filterbar/text_search/supplemental_dataset_results.css' });
  await page.addStyleTag({ path: 'frontend/core_components/front_page/front_page.css' });
  const gaps = () => page.locator('.supplemental-dataset-group').evaluateAll(groups => groups.map(element => {
    const [first, second] = element.querySelectorAll('li');
    return second.getBoundingClientRect().top - first.getBoundingClientRect().bottom;
  }));
  expect(await gaps()).toEqual([30, 30]);
  await page.locator('body').evaluate(body => body.style.setProperty('--home-box-row-gap', '0.6rem'));
  expect(await gaps()).toEqual([36, 36]);
  await page.locator('body').evaluate(body => body.style.setProperty('--home-box-row-gap', '30px'));
  expect(await gaps()).toEqual([30, 30]);
  await page.evaluate(() => {
    document.documentElement.style.fontSize = '16px';
    document.body.style.removeProperty('--home-box-row-gap');
  });
  expect(await gaps()).toEqual([23, 23]);
});

// The article rail is hidden at 390px and compact at 1920px (cards_reading_pane_and_small_cards.css).
// Close restores the same full-size card_content at both widths, synchronously
// before popstate restores Home. Compare only that shared summary, without DOM/CSS changes.
function sampleSummary(card: Element, onClose: boolean) {
  const ready = onClose ? new Promise<void>(resolve => {
    const closed = (event: Event) => {
      const { tableName, isOpen } = (event as CustomEvent).detail;
      if (isOpen !== false || tableName !== card.getAttribute('data-dataset-name')) return;
      document.removeEventListener('row-article-toggle', closed);
      resolve();
    };
    document.addEventListener('row-article-toggle', closed);
  }) : Promise.resolve();
  return { geometry: ready.then(() => {
    const grid = card.querySelector('.card_details_kv');
    const field = grid?.firstElementChild;
    const description = card.querySelector('.card_description_container');
    if (!card.isConnected || !grid || !field || !description) throw new Error('Missing mounted card summary');
    const icon = field.querySelector('.card_detail_tile_icon');
    return {
      row: card.getAttribute('data-id'), modern: card.classList.contains('card--modern'),
      columns: getComputedStyle(grid).gridTemplateColumns.split(' ').length,
      cardBorder: parseFloat(getComputedStyle(card).borderTopWidth),
      gridBorder: parseFloat(getComputedStyle(grid).borderTopWidth), fieldDisplay: getComputedStyle(field).display,
      visible: field.getBoundingClientRect().height > 0,
      iconWidth: icon ? parseFloat(getComputedStyle(icon).width) : 0,
      glyph: getComputedStyle(description, '::before').content,
    };
  }) };
}

// The open article itself uses row_article_content and big_card_details_container,
// not list-card markup (row_article_content_builder.js). Sample it before
// the Close handler removes it; its dimensions are not comparable to result cards.
function sampleArticleAtClose(button: Element) {
  const article = button.closest('article.active_row_article');
  const content = article?.querySelector('.row_article_content');
  const heading = content?.querySelector('h1');
  const details = content?.querySelector('.big_card_details_container');
  if (!article || !content || !heading || !details) throw new Error('Missing open article content');
  const measure = () => ({
    tag: article.tagName, heading: heading.textContent?.trim(),
    width: content.getBoundingClientRect().width, height: content.getBoundingClientRect().height,
    detailsWidth: details.getBoundingClientRect().width, detailsHeight: details.getBoundingClientRect().height,
    fields: details.childElementCount,
  });
  return { geometry: new Promise<ReturnType<typeof measure>>(resolve => {
    button.addEventListener('click', () => resolve(measure()), { once: true, capture: true });
  }) };
}

for (const width of [390, 1920]) for (const variant of ['standard', 'modern'] as const) {
  test(`Home article closes to Home and shares ${variant} list-card geometry at ${width}px`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: width === 390 ? 844 : 1080 });
    await page.emulateMedia({ reducedMotion: 'reduce' });
    const inventory = await page.request.get('/api/datasets');
    expect(inventory.ok()).toBe(true);
    const { datasets: readable } = await inventory.json();
    const dataset = [PUBLIC_DOCUMENTATION, PUBLIC_SERVICE_CATALOG].find(name =>
      readable.some((item: { dataset_name: string; can_read_rows?: boolean }) =>
        item.dataset_name === name && item.can_read_rows !== false));
    if (!dataset) throw new Error('The seed must contain a readable example dataset');
    const blocks: Record<string, unknown>[] = [];
    await installHomePolicy(page.context(), 'dark', { show_blocks: true, blocks });
    // Select the test's dataset style on read; never update any shared setting.
    await page.route(url => url.pathname === '/api/get-results' && url.searchParams.get('dataset') === dataset, async route => {
      expect(route.request().method()).toBe('GET');
      const response = await route.fetch();
      expect(response.ok()).toBe(true);
      const result = await response.json();
      await route.fulfill({ response, json: { ...result, dataset_appearance: { ...result.dataset_appearance, overrides: {
        ...result.dataset_appearance.overrides, 'shared.card_style_variant': variant,
      } } } });
    });
    // Let the UI choose its real sort/page, then use a rendered card's exact row
    // from that response for Home. No independent API ordering is assumed.
    const [read] = await Promise.all([
      page.waitForResponse(response => {
        const url = new URL(response.url());
        return url.pathname === '/api/get-results' && url.searchParams.get('dataset') === dataset
          && url.searchParams.get('view_key') === 'card' && url.searchParams.get('offset') === '0';
      }),
      page.goto(`/${dataset}?view=card`),
    ]);
    expect(read.ok()).toBe(true);
    const result = await read.json();
    const regular = page.locator(`.card[data-dataset-name="${dataset}"][data-card-presentation-view="card"]:visible`).first();
    await expect(regular.locator('.card_details_kv')).toBeVisible();
    const rowId = await regular.getAttribute('data-id');
    const row = result.data.find((item: { id: number | string }) => String(item.id) === rowId);
    expect(Number(row?.id)).toBeGreaterThan(0);
    const regularHandle = await regular.evaluateHandle(sampleSummary, false);
    const expected = await regularHandle.evaluate(value => value.geometry);
    await regularHandle.dispose();
    blocks.push({ dataset, data: [row], columns: result.columns, types: result.types,
      dataset_appearance: result.dataset_appearance, result_limit: 1 });
    await page.goto('/');
    const home = page.locator('.front-page-blocks .supplemental-dataset-group li a[href]').first();
    await expect(home).toBeVisible();
    await home.click();
    const close = page.getByTestId('row-article-record-bar-close');
    await expect(close).toBeVisible();
    await expect.poll(() => new URL(page.url()).searchParams.get('view')).toBe('article_view');
    const articleUrl = new URL(page.url());
    expect(articleUrl.pathname.split('/').pop()).toMatch(new RegExp(`^${row.id}(?:-|$)`));
    const article = page.locator(`.article_view_wrapper .card[data-id="${row.id}"]`);
    await expect(article).toHaveCount(1);
    const capturedArticle = await close.evaluateHandle(sampleArticleAtClose);
    const captured = await article.evaluateHandle(sampleSummary, true);
    await close.click();
    const openArticle = await capturedArticle.evaluate(value => value.geometry);
    await capturedArticle.dispose();
    const actual = await captured.evaluate(value => value.geometry);
    await captured.dispose();
    await expect(page).toHaveURL(url => url.pathname === '/' && !url.searchParams.has('view'));
    await expect.soft(home, 'Home must be rendered at the root address').toBeVisible({ timeout: 3000 });
    await expect.soft(page.locator('.card[data-card-presentation-view]:visible')).toHaveCount(0, { timeout: 1000 });

    await info.attach('summary-geometry', { body: JSON.stringify({ openArticle, actual, expected }), contentType: 'application/json' });
    expect(openArticle.tag).toBe('ARTICLE');
    expect(openArticle.heading).toBeTruthy();
    expect(openArticle.width).toBeGreaterThan(0);
    expect(openArticle.height).toBeGreaterThan(0);
    expect(openArticle.fields).toBeGreaterThan(0);
    expect(expected.visible).toBe(true);
    expect(expected.modern).toBe(variant === 'modern');
    expect(Math.max(expected.cardBorder, expected.gridBorder)).toBeGreaterThan(0);
    if (variant === 'modern') {
      expect(expected.iconWidth).toBeGreaterThan(0);
      expect(expected.fieldDisplay).toBe('grid');
      expect(expected.glyph).not.toBe('none');
    }
    expect(actual).toEqual(expected);
  });
}

const datasets = ['app_e2e_home_info', 'app_e2e_home_deals', 'app_e2e_home_blogs'];
const labels = ['Matkailutietoa', 'Matkatarjoukset', 'Matkakertomukset'];
const presentations = ['contain', 'cover', 'contain_blur'] as const;
const imagePath = '/storage/app_e2e_home_boxes/300/landscape.png';
// An in-memory PNG response: no uploaded or persistent test media.
const image = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAKAAAABQCAIAAAARP+ljAAAA7ElEQVR4nO3RMRHCAAAEsCphRgQL1lDHXBE46F4Z/8/lLg5y/N7PBo/Pd911vgod8VrBgjfELwULFixYsGDBRQQLFixYsGDBgsfFLwULFixYsGDBRQQLFixYsGDBgsfFLwULFixYsGDBRQQLFixYsGDBgsfFLwULFixYsGDBRQQLFixYsGDBgsfFLwULFixYsGDBRQQLFixYsGDBgsfFLwULFixYsGDBRQQLFixYsGDBgsfFLwULFixYsGDBRQQLFixYsGDBgsfFLwULFixYsGDBRQQLFixYsGDBgsfFLwULFixYsGDBRQT/efANTQNq43U598UAAAAASUVORK5CYII=', 'base64');
const title = 'Suomalaisen matkailijan pitkä otsikko pohjoisen maisemista ja rauhallisista retkikohteista kaikkina vuodenaikoina';
const description = 'Koe pohjoisen maisemat ja kiireettömät retkipolut. Löydä matkavinkit, majoitus ja paikalliset elämykset seuraavaa lomaa varten. '.repeat(3);

async function openHomeBoxes(page: Page, theme: 'light' | 'dark', width: number, anchor = 'center-left',
    titleOnly?: { presentation: typeof presentationDefinition.default; heading: string; accent: string }) {
  const writes: string[] = [];
  await installHomePolicy(page.context(), theme, {
    site_name: 'WO95', show_blocks: true,
    presentation: titleOnly?.presentation ?? { ...presentationDefinition.default, anchor, max_width_px: 750, horizontal_margin_px: 160 },
    hero: titleOnly ? { title: { fi: titleOnly.heading, en: titleOnly.heading },
      slogan: { fi: titleOnly.accent, en: titleOnly.accent }, description: { fi: 'Piilotettava kuvaus', en: 'Hidden text' } }
      : { title: { fi: 'Matkailijan etusivu', en: 'Traveller home' } },
    blocks: datasets.map((dataset, index) => ({ dataset, result_limit: 3,
      // The Home facade forwards the same authorized snapshot as get-results;
      // focal coordinates remain per-image companions, just as on full cards.
      dataset_appearance: { schema_version: 2, dataset_uid: 900304 + index, version: '1', shared_version: 'wo95',
        tab_values: datasetAppearanceDefaultsForPlace('tab_only'), site_values: datasetAppearanceDefaultsForPlace('site_only'),
        defaults: datasetAppearanceDefaultsForPlace('site_default'),
        overrides: { 'shared.card_image_presentation': presentations[index] } },
      columns: ['title', 'description'], types: {
        title: { card_element: 'header', show_value_on_card: true, is_multilingual: true },
        description: { card_element: 'description', show_value_on_card: true, is_multilingual: true },
      }, data: [1, 2, 3].map(id => ({ id,
        title: { fi: `${id === 2 ? 'Kuvaton' : 'Suomen'} ${title}`, en: 'Northern travel story' },
        description: { fi: description, en: 'Travel tips and quiet northern scenery.' },
        ...(id === 1 ? { cached_image: imagePath, cached_image_focal_x: 0.2, cached_image_focal_y: 0.3 } : {}),
      })),
    })),
  });
  // Register last so a write is rejected before installHomePolicy's simulated save handler.
  await page.context().route(/\/api\/(?:admin\/)?front-page(?:[/?]|$)/, async route => {
    if (route.request().method() === 'GET') return route.fallback();
    writes.push(`${route.request().method()} ${new URL(route.request().url()).pathname}`);
    await route.abort();
  });
  await page.route(url => url.pathname === '/api/datasets', async route => {
    expect(route.request().method()).toBe('GET');
    const response = await route.fetch();
    expect(response.ok()).toBe(true);
    const data = await response.json();
    // The saved order's entries are { dataset_name, sort_order } (main_dataset_tabs.js); bare names would be ignored.
    await route.fulfill({ response, json: { ...data,
      tab_order: datasets.map((dataset_name, sort_order) => ({ dataset_name, sort_order })),
      datasets: datasets.map((dataset_name, index) => ({ dataset_name, table_uid: 900304 + index,
        is_top_level_in_current_project: true, can_read_rows: true, icon_key: 'table' })),
    } });
  });
  await page.route(url => url.pathname === '/api/translations', async route => {
    expect(route.request().method()).toBe('GET');
    const response = await route.fetch();
    expect(response.ok()).toBe(true);
    const data = await response.json();
    const translations = data.translations && typeof data.translations === 'object' ? data.translations : data;
    datasets.forEach((dataset, index) => { translations[dataset] = labels[index]; });
    await route.fulfill({ response, json: data });
  });
  await page.route(url => url.pathname === imagePath, route => route.fulfill({ contentType: 'image/png', body: image }));
  await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light', reducedMotion: 'reduce' });
  await page.setViewportSize({ width, height: 900 });
  await page.addInitScript(({ theme }) => {
    localStorage.setItem('theme', theme);
    localStorage.setItem('chosen_language', 'fi');
    localStorage.setItem('navVisibleWide', 'false');
    localStorage.setItem('navVisibleNarrow', 'false');
  }, { theme });
  await page.goto('/front_page', { waitUntil: 'domcontentloaded' });
  await expect(page.locator('#front_page_container')).toHaveAttribute('aria-busy', 'false');
  await expect(page.locator('body')).toHaveClass(new RegExp(`\\b${theme}-mode\\b`));
  return writes;
}

// The public API fills rows without their own spacing with the 23px default; the slider's
// minimum is the original 0.6rem (9.6px here); a saved value such as 23.2px stays its own.
for (const width of [1440, 390]) for (const [label, gap, expected] of [
  ['default', presentationDefinition.default.box_row_gap_px, 23], ['original', 9.6, 9.6], ['saved', 23.2, 23.2],
] as const) {
  test(`Home box rows are ${expected}px apart at ${width}px (${label})`, async ({ page }) => {
    const presentation = { ...presentationDefinition.default, box_row_gap_px: gap };
    const writes = await openHomeBoxes(page, 'light', width, 'center-left', { presentation, heading: 'Etusivu', accent: '' });
    const groups = page.locator('.front-page-blocks .supplemental-dataset-group');
    await expect(groups).toHaveCount(datasets.length);
    await expect(groups.first().locator(':scope > ul > li')).toHaveCount(3);
    const measured = await groups.evaluateAll(elements => elements.map(element => {
      const rows = [...element.querySelectorAll(':scope > ul > li')];
      return { heading: getComputedStyle(element.querySelector(':scope > h2')!).marginBlockEnd,
        gaps: rows.slice(1).map((row, index) => row.getBoundingClientRect().top - rows[index].getBoundingClientRect().bottom) };
    }));
    for (const { heading, gaps } of measured) {
      // The heading gap is a separate setting and keeps its 8px default.
      expect(heading).toBe('8px');
      expect(gaps).toHaveLength(2);
      for (const value of gaps) expect(value).toBeCloseTo(expected, 1);
    }
    expect(writes).toEqual([]);
  });
}

// The palette's row slider moves in whole pixels; a saved 23.2px keeps its exact label until the first move.
// Preview only: openHomeBoxes aborts every Home write.
test('the Home palette shows a saved 23.2px row gap and its first move previews a whole pixel', async ({ page }) => {
  const presentation = { ...presentationDefinition.default, box_row_gap_px: 23.2 };
  const writes = await openHomeBoxes(page, 'light', 1440, 'center-left', { presentation, heading: 'Etusivu', accent: '' });
  await page.getByTestId('home-palette-button').click();
  const slider = page.getByTestId('home-palette-box-row-gap');
  const label = page.getByTestId('home-palette-box-row-gap-value');
  await expect(slider).toHaveAttribute('step', '1');
  await expect(slider).toHaveValue('23');
  await expect(label).toHaveText('23.2px');
  await expect(slider).toHaveAttribute('aria-valuetext', '23.2px');
  await slider.focus();
  await page.keyboard.press('ArrowRight');
  await expect(slider).toHaveValue('24');
  await expect(label).toHaveText('24px');
  const gap = () => page.locator('.front-page-blocks .supplemental-dataset-group').first().evaluate(element => {
    const [first, second] = element.querySelectorAll(':scope > ul > li');
    return second.getBoundingClientRect().top - first.getBoundingClientRect().bottom;
  });
  await expect.poll(gap).toBeCloseTo(24, 1);
  await page.keyboard.press('Home');
  await expect(slider).toHaveValue('9');
  await expect(label).toHaveText('9.6px');
  await expect.poll(gap).toBeCloseTo(9.6, 1);
  expect(writes).toEqual([]);
});

// One response fixture per case; moving the saved anchor only changes subsequent GETs.
for (const width of [1440, 768, 390]) for (const [label, heading, accent] of [
  ['short', 'Etusivu', ''], ['saved', 'Matkatiedot ja -edut', 'yhdellä silmäyksellä'],
]) {
  test(`Title-only Home boxes follow the heading at ${width}px (${label})`, async ({ page }, testInfo) => {
    // WO124 model C: keep the stored geometry and copy; only change the text style and anchor.
    const presentation = { ...presentationDefinition.default, light_wash: 73,
      text_style: { ...presentationDefinition.default.text_style, preset: 'none' } };
    const anchors = ['top-left', 'top-center', 'top-right', 'center-right', 'center-center', 'center-left'];
    presentation.anchor = anchors[0];
    const writes = await openHomeBoxes(page, 'light', width, anchors[0], { presentation, heading, accent });
    for (const anchor of anchors) {
      if (presentation.anchor !== anchor) {
        presentation.anchor = anchor;
        await page.reload({ waitUntil: 'domcontentloaded' });
      }
      const stage = page.locator('.front-page-text-stage');
      await expect(stage).toHaveAttribute('data-anchor', anchor);
      await expect(stage.locator('h1')).toHaveText([heading, accent].filter(Boolean).join(' '));
      if (accent) await expect(stage.locator('h1 em')).toHaveText(accent);
      else await expect(stage.locator('h1 em')).toHaveCount(0);
      await expect(stage.locator('h1')).toHaveCSS('font-family', /Georgia/i);
      await expect(stage.locator('.front-page-slogan')).toBeHidden();
      await expect(stage.locator('.front-page-description')).toBeHidden();
      await expect.poll(() => stage.evaluate((element, { anchor, width }) => {
        const first = element.parentElement?.querySelector('.supplemental-dataset-group');
        if (!first) return 999;
        const block = first.getBoundingClientRect();
        const hero = element.querySelector('.front-page-hero')!.getBoundingClientRect();
        const stage = element.getBoundingClientRect();
        const inset = parseFloat(getComputedStyle(element).paddingLeft);
        const offset = (rect: DOMRect, blockInset: number) => anchor.endsWith('center') || width <= 700
          ? (rect.left + rect.right - stage.left - stage.right) / 2
          : anchor.endsWith('left') ? rect.left - stage.left - blockInset : stage.right - rect.right - blockInset;
        const y = anchor.startsWith('top') ? parseFloat(getComputedStyle(element).paddingTop) : (stage.height - hero.height) / 2;
        return Math.max(Math.abs(block.top - hero.bottom - 40), Math.abs(offset(hero, inset)),
          Math.abs(offset(block, inset)), Math.abs(hero.top - stage.top - y));
      }, { anchor, width })).toBeLessThanOrEqual(1);
      const measurements = await stage.evaluate(el => {
        const heading = el.querySelector('h1')!.getBoundingClientRect();
        const firstBox = el.parentElement!.querySelector('.supplemental-dataset-group')!.getBoundingClientRect();
        return { heading: heading.toJSON(), firstBox: firstBox.toJSON(), gap: firstBox.top - heading.bottom };
      });
      await testInfo.attach(`layout-${width}-${label}-${anchor}.json`, {
        body: JSON.stringify(measurements), contentType: 'application/json',
      });
    }
    expect(writes).toEqual([]);
  });
}

// WO107: each case proves one anchor; the full matrix ran once in proof job d330m. Phones ignore the side.
const HOME_BOX_ANCHORS = {
  1440: { light: 'center-left', dark: 'center-right' },
  1000: { light: 'center-right', dark: 'center-center' },
  390: { light: 'center-left', dark: 'center-right' },
} as const;

for (const width of [1440, 1000, 390] as const) {
  for (const theme of ['light', 'dark'] as const) {
    const anchor = HOME_BOX_ANCHORS[width][theme];
    test(`Home boxes: one column, shared media and row links at ${width}px in ${theme}`, async ({ page }, info) => {
      const writes = await openHomeBoxes(page, theme, width, anchor);
      const blocks = page.locator('.front-page-blocks');
      const groups = blocks.locator(':scope > .supplemental-dataset-group');
      await expect(groups).toHaveCount(3);
      expect(await groups.evaluateAll(elements => elements.map(element => (element as HTMLElement).dataset.dataset))).toEqual(datasets);
      expect(await page.locator('.front-page-top-row .hero-dataset-tabs__button').evaluateAll(
        elements => elements.map(element => (element as HTMLElement).dataset.dataset))).toEqual(datasets);
      await expect(groups.locator('h2')).toHaveText(labels);
      const bar = page.locator(width <= 700 ? '.front-page-phone-topbar' : '.front-page > .front-page-top-row');
      const edge = await bar.evaluate(element => {
        const style = getComputedStyle(element);
        const colour = document.createElement('span'); colour.style.color = 'var(--border_color)'; element.append(colour);
        const expectedColour = getComputedStyle(colour).color; colour.remove();
        return { style: style.borderBottomStyle, colour: style.borderBottomColor, width: style.borderBottomWidth, expectedColour };
      });
      await expect(bar).toBeVisible();
      await expect(bar).toHaveCSS('visibility', 'visible');
      await expect(bar).toHaveCSS('opacity', '1');
      expect(edge.style).toBe('solid');
      expect(edge.colour).toBe(edge.expectedColour);
      expect(edge.colour).toMatch(/^rgb\(/); // An opaque theme colour, never a transparent separator.
      expect(edge.width).toBe(width > 700 ? '2px' : '1px');
      if (width > 700) {
        const geometry = await bar.evaluate(element => {
          const targets = [element, document.querySelector('.front-page-hero')!, document.querySelector('.front-page-scroller')!];
          const measure = () => targets.map(node => {
            const { x, y, width, height } = node.getBoundingClientRect(); return { x, y, width, height };
          });
          const before = measure(), row = element as HTMLElement;
          // Hide the actual painted border without changing its reserved 2px or moving the content.
          row.style.setProperty('border-bottom-color', 'transparent', 'important');
          const withoutEdge = measure(), hiddenColour = getComputedStyle(row).borderBottomColor;
          row.style.removeProperty('border-bottom-color');
          return { before, withoutEdge, restored: measure(), hiddenColour, restoredColour: getComputedStyle(row).borderBottomColor };
        });
        expect(geometry.before).toEqual(geometry.withoutEdge); expect(geometry.restored).toEqual(geometry.before);
        expect(geometry.hiddenColour).toBe('rgba(0, 0, 0, 0)');
        expect(geometry.restoredColour).toBe(edge.colour);
      }
      const boxes = await groups.evaluateAll(elements => elements.map(element => {
        const { x, y, width, height } = element.getBoundingClientRect();
        return { x, y, width, height };
      }));
      for (const [index, box] of boxes.entries()) {
        expect(box.x).toBeCloseTo(boxes[0].x, 1);
        expect(box.width).toBeCloseTo(boxes[0].width, 1);
        if (index) expect(Math.abs(box.y - boxes[index - 1].y - boxes[index - 1].height - 40)).toBeLessThanOrEqual(1);
      }
      const layout = await blocks.evaluate(element => {
        const rect = element.getBoundingClientRect();
        const parent = element.parentElement!.getBoundingClientRect();
        return { width: rect.width, centre: rect.x + rect.width / 2, parentCentre: parent.x + parent.width / 2,
          tracks: getComputedStyle(element).gridTemplateColumns.split(' ').length };
      });
      expect(layout.tracks).toBe(1);
      expect(layout.width).toBeLessThanOrEqual(800);
      if (width >= 1000) expect(layout.width).toBe(800);
      if (width <= 700 || anchor.endsWith('-center')) {
        expect(layout.centre).toBeCloseTo(layout.parentCentre, 1);
      } else {
        const text = (await page.locator('.front-page-hero').boundingBox())!;
        for (const box of boxes) {
          const boxEdge = anchor.endsWith('-left') ? box.x : box.x + box.width;
          const textEdge = anchor.endsWith('-left') ? text.x : text.x + text.width;
          expect(Math.abs(boxEdge - textEdge)).toBeLessThanOrEqual(1);
          expect(box.width).toBe(768);
        }
      }

      for (let groupIndex = 0; groupIndex < 3; groupIndex++) {
        const group = groups.nth(groupIndex);
        const heading = group.locator('h2 > a[href]');
        if (groupIndex === 0) {
          // Seed just before the first heading; every checked stop is then reached by forward Tab.
          await heading.focus();
          await page.keyboard.press('Shift+Tab');
          await page.keyboard.press('Tab');
        }
        await expect(heading).toBeVisible();
        await expect(heading).toBeFocused();
        await page.keyboard.press('Tab');
        const radius = await group.evaluate(element => {
          const style = getComputedStyle(element);
          return { actual: style.borderRadius, token: style.getPropertyValue('--fw-radius-lg').trim() };
        });
        if (width <= 700) {
          // WO108/K531: on a phone the box is one layer with square corners.
          expect(radius.actual).toBe('0px');
        } else {
          expect(radius.actual).toBe(radius.token); expect(radius.actual).toBe('10px');
        }
        const rows = group.locator('li');
        for (let rowIndex = 0; rowIndex < 3; rowIndex++) {
          const row = rows.nth(rowIndex);
          // Centre the row: at the screen's edge the phone's sticky Home bar would be the element hit at its points.
          await row.evaluate(element => element.scrollIntoView({ block: 'center' }));
          await expect(row.locator('.card_small_image_inner')).toBeVisible();
          await expect(row.locator('.supplemental-dataset-thumbnail')).toHaveAttribute('aria-hidden', 'true');
          await expect(row.locator('a[href], button, [tabindex]')).toHaveCount(1);
          const geometry = await row.evaluate(element => {
            const text = element.querySelector('.supplemental-dataset-result-text')!;
            const anchor = text.querySelector('a')!;
            const excerpt = text.querySelector('p')!;
            const titleStyle = getComputedStyle(anchor);
            const excerptRect = excerpt.getBoundingClientRect();
            const linkAt = (x: number, y: number) => document.elementFromPoint(x, y)?.closest('a') === anchor;
            const rect = element.getBoundingClientRect();
            return { height: rect.height, titleHeight: anchor.getBoundingClientRect().height, titleScrollHeight: anchor.scrollHeight,
              titleLineHeight: parseFloat(titleStyle.lineHeight), clamp: titleStyle.webkitLineClamp,
              titleDisplay: titleStyle.display, titleOverflow: titleStyle.overflow,
              excerptHeight: excerptRect.height, excerptLineHeight: parseFloat(getComputedStyle(excerpt).lineHeight),
              excerptVisible: excerptRect.bottom <= text.getBoundingClientRect().bottom + 0.5,
              imageClickable: linkAt(rect.x + 38, rect.y + 38),
              excerptClickable: linkAt(excerptRect.x + 10, excerptRect.y + excerptRect.height / 2) };
          });
          expect(geometry.height).toBe(76);
          expect(geometry.clamp).toBe('1');
          // Chromium computes a -webkit-line-clamp box as flow-root; the height checks below prove the clamp itself.
          expect(['-webkit-box', 'flow-root']).toContain(geometry.titleDisplay);
          expect(geometry.titleOverflow).toBe('hidden');
          expect(geometry.titleHeight).toBeCloseTo(geometry.titleLineHeight, 0);
          expect(geometry.titleScrollHeight).toBeGreaterThan(geometry.titleHeight);
          expect(geometry.excerptHeight).toBeCloseTo(2 * geometry.excerptLineHeight, 0);
          expect(geometry.excerptVisible).toBe(true);
          expect(geometry.imageClickable).toBe(true);
          expect(geometry.excerptClickable).toBe(true);
          if (rowIndex === 0) {
            const photo = row.locator('img');
            await expect(photo).toBeVisible();
            await expect.poll(() => photo.evaluate(image => image.complete && image.naturalWidth > 0)).toBe(true);
            const mode = presentations[groupIndex];
            const wrapper = row.locator('.card_photo_presentation');
            await expect(wrapper).toHaveAttribute('data-card-image-presentation', mode);
            await expect(wrapper).toHaveAttribute('data-card-image-source', 'dataset');
            await expect(photo).toHaveCSS('object-fit', mode === 'cover' ? 'cover' : 'contain');
            await expect(photo).toHaveCSS('object-position', mode === 'cover' ? '20% 30%' : '50% 50%');
            expect(await wrapper.evaluate(element => getComputedStyle(element).borderRadius))
              .toBe(await wrapper.evaluate(element => getComputedStyle(element).getPropertyValue('--fw-radius-md').trim()));
            const scrim = await wrapper.evaluate(element => {
              const before = getComputedStyle(element, '::before');
              return { display: before.display, filter: before.filter, inset: before.top,
                source: getComputedStyle(element).getPropertyValue('--card-photo-source').trim() };
            });
            expect(scrim.display).toBe(mode === 'contain_blur' ? 'block' : 'none');
            if (mode === 'contain_blur') {
              expect(scrim.filter).toBe('blur(48px)'); expect(scrim.inset).toBe('-144px');
              expect(scrim.source).toContain(imagePath);
            }
          } else {
            await expect(row.locator('.card_small_image_inner')).toContainText(rowIndex === 1 ? 'K' : 'S');
            await expect(row.locator('img')).toHaveCount(0);
          }
          const link = row.locator('.supplemental-dataset-result-text > a');
          await expect(link).toBeVisible();
          await expect(link).toBeFocused();
          await page.keyboard.press('Tab');
        }
        const showAll = group.locator('.supplemental-dataset-show-all');
        await expect(showAll).toBeVisible();
        await expect(showAll).toHaveText('Näytä kaikki');
        await expect(showAll).toBeFocused();
        await expect(showAll).toHaveCSS('min-height', '44px');
        expect((await showAll.boundingBox())!.height).toBeGreaterThanOrEqual(44);
        // Filter results follows Show all on the same row, with the same touch height.
        await page.keyboard.press('Tab');
        const filterResults = group.locator('.supplemental-dataset-filter-results');
        await expect(filterResults).toBeFocused();
        await expect(filterResults).toHaveText('Suodata tuloksia');
        await expect(filterResults).toHaveCSS('min-height', '44px');
        const [allBox, filterBox] = [(await showAll.boundingBox())!, (await filterResults.boundingBox())!];
        expect(Math.abs(allBox.y - filterBox.y)).toBeLessThanOrEqual(1);
        expect(filterBox.x).toBeGreaterThan(allBox.x + allBox.width);
        await group.screenshot({ path: info.outputPath(`home-box-${groupIndex + 1}-${width}-${theme}.png`), animations: 'disabled' });
        await page.keyboard.press('Tab');
      }
      if (width <= 700) {
        // The same 1px phone edge survives scroll and either drawer state; its
        // measured height (used by G13) must not change when the drawer opens.
        const initial = await bar.boundingBox();
        await page.locator('.front-page-scroller').evaluate(element => { element.scrollTop = element.scrollHeight; });
        for (const open of [true, false]) {
          await page.locator(open ? '#showMenuButton' : '#hideMenuButton').evaluate((element: HTMLElement) => element.click());
          await expect(page.locator('#navbar')).toHaveClass(open ? /^(?!.*\bcollapsed\b)/ : /\bcollapsed\b/);
          await expect(bar).toHaveCSS('border-bottom-width', '1px');
          await expect(bar).toHaveCSS('border-bottom-color', edge.expectedColour);
          expect((await bar.boundingBox())!.height).toBe(initial!.height);
          expect(await page.locator('.front-page-scroller').evaluate(element => parseFloat(getComputedStyle(element)
            .getPropertyValue('--home-phone-bar-size')))).toBe(initial!.height);
        }
      }
      expect(writes).toEqual([]);
    });
  }
}

for (const width of [390, 1440]) for (const theme of ['light', 'dark'] as const) {
  for (const layout of ['classic', 'top-left', 'center-left', 'bottom-right']) {
    test(`Home spacing: ${layout}, 40px gaps and bottom clearance at ${width}px in ${theme}`, async ({ page }, info) => {
      const writes = await openHomeBoxes(page, theme, width, layout === 'classic' ? 'center-left' : layout);
      const content = page.locator('.front-page-content');
      if (layout === 'classic') {
        // The printer always selects positioned mode today. Exercise the retained classic CSS contract in the
        // same response-only page, without changing saved presentation, node order or the phone projection.
        await content.evaluate(element => {
          element.classList.remove('front-page-content--positioned');
          element.parentElement!.classList.remove('front-page-scroller--positioned');
          element.querySelector('.front-page-text-stage')!.classList.remove('front-page-text-stage');
        });
      }
      const groups = content.locator('.front-page-blocks > .supplemental-dataset-group');
      await expect(groups).toHaveCount(3);
      await expect.poll(() => content.evaluate(element => {
        const hero = element.querySelector('.front-page-hero')!.getBoundingClientRect();
        const first = element.querySelector('.supplemental-dataset-group')!.getBoundingClientRect();
        return Math.abs(first.top - hero.bottom - 40);
      })).toBeLessThanOrEqual(1);
      const geometry = await content.evaluate(element => {
        const hero = element.querySelector('.front-page-hero')!;
        const heroRect = hero.getBoundingClientRect();
        const stage = hero.parentElement!, stageRect = stage.getBoundingClientRect();
        const stageStyle = getComputedStyle(stage);
        const scroller = element.parentElement!;
        const boxes = [...element.querySelectorAll('.supplemental-dataset-group')].map(box => box.getBoundingClientRect());
        return { textHeight: heroRect.height, viewportHeight: scroller.clientHeight,
          heroY: heroRect.top - stageRect.top, stageHeight: stageRect.height,
          insetTop: parseFloat(stageStyle.paddingTop), insetBottom: parseFloat(stageStyle.paddingBottom),
          alignment: getComputedStyle(hero).textAlign,
          gaps: boxes.slice(1).map((box, index) => box.top - boxes[index].bottom) };
      });
      expect(geometry.textHeight).toBeLessThan(geometry.viewportHeight);
      geometry.gaps.forEach(gap => expect(Math.abs(gap - 40)).toBeLessThanOrEqual(1));
      if (layout !== 'classic') {
        const expectedY = layout.startsWith('top-') ? geometry.insetTop : layout.startsWith('bottom-')
          ? geometry.stageHeight - geometry.insetBottom - geometry.textHeight
          : (geometry.stageHeight - geometry.textHeight) / 2;
        expect(Math.abs(geometry.heroY - expectedY)).toBeLessThanOrEqual(1);
        expect(geometry.alignment).toBe('start');
      }
      await page.screenshot({ path: info.outputPath(`home-spacing-${layout}-${width}-${theme}.png`), animations: 'disabled' });
      // Measure the real scroll end, rather than treating a padding declaration as proof of clearance.
      const bottomSpace = await page.locator('.front-page-scroller').evaluate(element => {
        element.scrollTop = element.scrollHeight;
        const viewport = element.getBoundingClientRect();
        const last = element.querySelector('.front-page-blocks > :last-child')!.getBoundingClientRect();
        // scrollHeight rounds to whole pixels; retain the fractional content end when it lies beyond that rounding.
        const contentEnd = element.querySelector('.front-page-content')!.getBoundingClientRect().bottom;
        return Math.max(viewport.top + element.clientTop + element.clientHeight, contentEnd) - last.bottom;
      });
      expect(bottomSpace).toBeGreaterThanOrEqual(40);
      await page.screenshot({ path: info.outputPath(`home-bottom-${layout}-${width}-${theme}.png`), animations: 'disabled' });
      expect(writes).toEqual([]);
    });
  }
}

// Filter results: the same listing as Show all, arriving with the filter bar and its filters open.
// A real readable dataset receives the visitor; Home itself stays a response-only fixture.
const FILTER_DATASET = PUBLIC_SERVICE_CATALOG;
const FILTER_PANEL = `#${FILTER_DATASET}_filterBar_panel`;

/** The visitor's saved filter-bar and section choices, which the arrival must leave as they were. */
async function savedFilterChoices(page: Page) {
  return page.evaluate(() => ({
    local: Object.fromEntries(Object.keys(localStorage).filter(key => /filterbar/i.test(key)).sort()
      .map(key => [key, localStorage.getItem(key)])),
    session: Object.fromEntries(Object.keys(sessionStorage).filter(key => /disclosure/i.test(key)).sort()
      .map(key => [key, sessionStorage.getItem(key)])),
  }));
}

async function expectFiltersOpen(page: Page) {
  const panel = page.locator(FILTER_PANEL);
  await expect(panel).toBeVisible();
  await expect(panel).not.toHaveClass(/(?:^|\s)filterbar-panel--hidden(?:\s|$)/);
  const filters = panel.locator('.filterbar-filters-section');
  await expect(filters).toHaveClass(/(?:^|\s)is-expanded(?:\s|$)/);
  await expect(filters).toBeVisible();
  // The address names the listing only; the one-time request is gone from it.
  expect(new URL(page.url()).searchParams.has('open-filters')).toBe(false);
  expect(new URL(page.url()).searchParams.get('sort_column')).toBe('__newest');
}

for (const width of [1440, 390] as const) {
  for (const theme of ['light', 'dark'] as const) {
    test(`Home Filter results opens the dataset with its filters at ${width}px in ${theme}`, async ({ page }, info) => {
      await installHomePolicy(page.context(), theme, {
        site_name: 'WO95', show_blocks: true,
        presentation: { ...presentationDefinition.default, max_width_px: 750 },
        hero: { title: { fi: 'Matkailijan etusivu', en: 'Traveller home' } },
        blocks: [{ dataset: FILTER_DATASET, result_limit: 3, columns: ['title'],
          types: { title: { card_element: 'header', show_value_on_card: true, is_multilingual: true } },
          data: [1, 2].map(id => ({ id, title: { fi: `Palvelu ${id}`, en: `Service ${id}` } })) }],
      });
      const writes: string[] = [];
      await page.context().route(/\/api\/(?:admin\/)?front-page(?:[/?]|$)/, async route => {
        if (route.request().method() === 'GET') return route.fallback();
        writes.push(route.request().url());
        await route.abort();
      });
      const markedRequests: string[] = [];
      page.context().on('request', request => {
        const url = new URL(request.url());
        if (url.pathname.startsWith('/api/') && request.url().includes('open-filters')) markedRequests.push(request.url());
      });
      await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light', reducedMotion: 'reduce' });
      await page.setViewportSize({ width, height: 900 });
      await page.addInitScript(({ theme }) => {
        localStorage.setItem('theme', theme);
        localStorage.setItem('chosen_language', 'fi');
      }, { theme });
      // The visitor last closed this dataset's filter bar; that choice is saved.
      await openHomeProbeDataset(page, false);
      await expect(page.locator(FILTER_PANEL)).toHaveClass(/(?:^|\s)filterbar-panel--hidden(?:\s|$)/);
      const before = await savedFilterChoices(page);

      // The site root opens Home when a separate Home is enabled.
      await page.goto('/', { waitUntil: 'domcontentloaded' });
      await expect(page.locator('#front_page_container')).toHaveAttribute('aria-busy', 'false');
      await expect(page.locator('body')).toHaveClass(new RegExp(`\\b${theme}-mode\\b`));
      const group = page.locator('.front-page-blocks > .supplemental-dataset-group');
      await expect(group).toHaveCount(1);
      const showAll = group.locator('.supplemental-dataset-show-all');
      const filterResults = group.locator('.supplemental-dataset-filter-results');
      await expect(showAll).toHaveText('Näytä kaikki');
      await expect(filterResults).toHaveText('Suodata tuloksia');
      const allHref = (await showAll.getAttribute('href'))!;
      const filterHref = (await filterResults.getAttribute('href'))!;
      const marked = new URL(filterHref, page.url());
      expect(marked.searchParams.get('open-filters')).toBe('1');
      marked.searchParams.delete('open-filters');
      expect(marked.pathname + marked.search).toBe(allHref);
      // The icon is drawn in the link's own colour, so it follows the theme.
      // The icon and label are drawn in the link's own ink, so both follow the theme.
      const ink = await filterResults.evaluate(link => ({ link: getComputedStyle(link).color,
        icon: getComputedStyle(link.querySelector('.supplemental-dataset-filter-results__icon')!).backgroundColor,
        label: getComputedStyle(link.lastElementChild!).color,
        showAll: getComputedStyle(link.parentElement!.querySelector('.supplemental-dataset-show-all')!).color }));
      expect(ink.icon).toBe(ink.link);
      expect(ink.label).toBe(ink.link);
      expect(ink.showAll).toBe(ink.link);
      await group.screenshot({ path: info.outputPath(`home-filter-results-box-${width}-${theme}.png`), animations: 'disabled' });

      // An ordinary click opens the listing in place, with the filters open.
      await filterResults.click();
      await expectFiltersOpen(page);
      expect(await savedFilterChoices(page)).toEqual(before);
      await page.screenshot({ path: info.outputPath(`home-filter-results-arrival-${width}-${theme}.png`), animations: 'disabled' });

      // A new tab or a copied link opens the filters too, from the address alone.
      const copied = await page.context().newPage();
      await copied.setViewportSize({ width, height: 900 });
      await copied.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light', reducedMotion: 'reduce' });
      await copied.goto(new URL(filterHref, page.url()).href, { waitUntil: 'domcontentloaded' });
      await expectFiltersOpen(copied);
      expect((await savedFilterChoices(copied)).local).toEqual(before.local);
      await copied.screenshot({ path: info.outputPath(`home-filter-results-copied-link-${width}-${theme}.png`), animations: 'disabled' });
      await copied.close();

      expect(markedRequests).toEqual([]);
      expect(writes).toEqual([]);
    });
  }
}
