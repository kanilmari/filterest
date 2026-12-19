// C36_card_reading_hyphenation.spec.ts
// Proves that result cards and product cards hyphenate each text in its own stored language.
// Connects an owned temporary dataset, real card layouts and the site's per-language policy.
// Covers FI/EN, opposite OS themes, desktop/phone, and cleans up even on failure.
import { expect, test, type Locator, type Page } from '@playwright/test';
import { login, loadCredentials } from '../helpers/auth';
import { buildTempDatasetName, createTempDataset, cleanupDatasetViaRequest, openTempDataset } from '../helpers/temp-dataset';
import { postJsonWithCsrf } from '../helpers/image-first-article';
import { loadDatasetCardVisibility, saveCardVisibilityWithFreshRevisions } from '../helpers/appearance-revisions';
import { closeActiveFilterbarIfOpen } from '../helpers/filterbar';

type Language = 'fi' | 'en';
const languages: Language[] = ['fi', 'en'];
const words = { fi: 'tietojenkäsittelyjärjestelmä', en: 'internationalization' };
// Far longer than the twelve lines a card can show, in one single paragraph.
const longText = (language: Language) => Array.from({ length: 200 }, () => words[language]).join(' ');
const DESCRIPTION_LIMIT = 1200;
const roles: Record<string, string> = { title: 'header', content: 'description', description: 'description2',
  destination: 'details1', summary: 'details2', notes: 'details3' };
const layouts = [
  { style: 'modern', details: 'conditional_multiline', value: '.card_detail_tile_value', label: '.card_detail_tile_label' },
  { style: 'standard', details: 'conditional_multiline', value: '.kv-value', label: '.card_detail_row_label_text' },
  { style: 'standard', details: 'single_line', value: '.card_detail_row_value', label: '.card_detail_row_label_text' },
] as const;

/** The shown words, their optional breaks, and whether copying them keeps the authored text. */
async function readText(value: Locator) {
  return value.evaluate(element => {
    let read = 0, breaks = 0, last = 0;
    const walker = document.createTreeWalker(element, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) {
      const node = walker.currentNode;
      if (node.nodeType === Node.TEXT_NODE) read += (node as Text).data.length;
      else if ((node as Element).matches('.reading-hyphen')) { breaks += 1; last = read; }
    }
    const selection = getSelection()!;
    selection.selectAllChildren(element);
    const copied = selection.toString();
    selection.removeAllRanges();
    // The card's own Show more link follows the description inside the same element.
    const words = element.cloneNode(true) as Element;
    words.querySelectorAll('.show_more_link').forEach(link => link.remove());
    return { text: words.textContent!.trim(), breaks, last, copied,
      runs: [...element.querySelectorAll('[data-hyphenated-run]')].map(run => (run as HTMLElement).dataset.hyphenatedRun),
      fits: element.scrollWidth <= element.clientWidth + 1 };
  });
}

/** Optional breaks take no room: every hyphenated text is as wide as the same text without them. */
async function expectUnchangedWidths(scope: Locator) {
  const widths = await scope.evaluate(root => {
    const width = (element: Element) => {
      const range = document.createRange();
      range.selectNodeContents(element);
      return range.getBoundingClientRect().width;
    };
    return [...root.querySelectorAll('.reading-hyphenate, [data-reading-language]')]
      .filter(element => element.querySelector('.reading-hyphen') && element.textContent!.length < 60)
      .map(element => {
        const [marked, plain] = [element.cloneNode(true), element.cloneNode(true)] as HTMLElement[];
        plain.querySelectorAll('[data-hyphenated-run]').forEach(run => run.replaceWith(run.textContent!));
        const measure = (copy: HTMLElement) => {
          copy.style.cssText += ';white-space: nowrap !important; position: absolute !important; max-width: none !important';
          element.after(copy);
          try { return width(copy); } finally { copy.remove(); }
        };
        return { text: element.textContent, marked: measure(marked), plain: measure(plain) };
      });
  });
  expect(widths.length).toBeGreaterThan(0);
  for (const { text, marked, plain } of widths) expect(Math.abs(marked - plain), `${text}`).toBeLessThan(0.6);
}

/** Exactly the text of a known and enabled language has breaks, and only in that language. */
async function expectText(value: Locator, text: string, language: Language | '', policy: Record<Language, boolean>) {
  const hyphenated = language !== '' && policy[language];
  await expect(value).toContainText(text.slice(0, 20), { ignoreCase: true });
  if (hyphenated) await expect(value.locator('.reading-hyphen').first()).toBeAttached();
  else await expect(value.locator('.reading-hyphen')).toHaveCount(0);
  const read = await readText(value);
  expect(read.text.toLowerCase()).toBe(text);
  expect(read.copied).not.toContain('­');
  expect(read.copied.toLowerCase()).toContain(text.split(' ')[0]);
  expect(new Set(read.runs)).toEqual(new Set(hyphenated ? [language] : []));
  expect(read.fits, 'the text stays inside its own box').toBe(true);
  return read;
}

async function expectCard(card: Locator, language: Language, layout: typeof layouts[number], policy: Record<Language, boolean>) {
  const body = card.locator('.description_value[data-column="content"]');
  await expect(body).toHaveAttribute('data-reading-language', language);
  const description = await expectText(body, longText(language), language, policy);
  expect(description.last).toBeLessThan(DESCRIPTION_LIMIT);
  if (policy[language]) expect(description.last).toBeGreaterThan(DESCRIPTION_LIMIT - 2 * words[language].length);
  // A one-language column: its rich paragraph must not take the page language's patterns.
  await expectText(card.locator('.description_value[data-column="description"]'), words.fi, '', policy);
  const values = card.locator(`.card_details_kv ${layout.value}`);
  await expect(values).toHaveCount(3);
  const value = (owner: string, text: string) => card.locator(
    `.card_details_kv ${layout.value}[data-reading-language="${owner}"]`).filter({ hasText: new RegExp(`^${text}$`, 'i') });
  await expectText(value(language, words[language]).first(), words[language], language, policy);
  // Only English is stored, so a Finnish page shows the English text with English rules.
  await expectText(value('en', words.en).last(), words.en, 'en', policy);
  await expectText(value('', words.fi), words.fi, '', policy);
  await expect(card.locator(`.card_details_kv ${layout.label}.reading-hyphenate`)).toHaveCount(3);
  await expect(card.locator('.header_value .reading-hyphen')).toHaveCount(0);
  if (policy[language]) {
    await expect(card.locator(`.card_details_kv ${layout.label} .reading-hyphen`).first()).toBeAttached();
    await expectUnchangedWidths(card);
  }
}

async function openCards(page: Page, dataset: string, language: Language, theme: string) {
  await page.evaluate(value => localStorage.setItem('chosen_language', value), language);
  await openTempDataset(page, dataset, 'card');
  await closeActiveFilterbarIfOpen(page);
  await expect(page.locator('html')).toHaveAttribute('lang', language);
  await expect(page.locator('body')).toHaveClass(new RegExp(`(^| )${theme}-mode( |$)`));
  const card = page.locator(`#${dataset}_card_view_container [data-testid="card-item"]`).first();
  await expect(card).toBeVisible();
  return card;
}

// Each theme runs one policy: the default, where only Finnish is on, and both languages on.
for (const [theme, policy] of [['light', { fi: true, en: false }], ['dark', { fi: true, en: true }]] as const) {
  test(`#1036 cards hyphenate text in its own language, ${theme}`, async ({ page, context }, info) => {
    test.skip(!['desktop-card', 'mobile-card'].includes(info.project.name), '#1036 desktop and phone matrix');
    test.setTimeout(240_000);
    await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light', reducedMotion: 'reduce' });
    // Response-only choices: no account or site setting is written.
    await context.route(url => url.pathname === '/api/user-visual-preference', route =>
      route.fulfill({ json: { configured: true, revision: 1, theme_mode: theme } }));
    await context.route(url => url.pathname === '/api/ui-languages', async route => {
      const response = await route.fetch();
      await route.fulfill({ response, json: { ...await response.json(), reading_hyphenation: policy } });
    });
    await context.addInitScript(value => localStorage.setItem('theme', value), theme);
    await login(page, loadCredentials());
    const originalLanguage = await page.evaluate(() => localStorage.getItem('chosen_language'));
    const dataset = buildTempDatasetName('e2e_card_hyphens');
    let created = false;
    try {
      const both = JSON.stringify(words);
      await createTempDataset(page, { datasetName: dataset,
        columns: { id: 'SERIAL', title: 'TEXT', content: 'TEXT', description: 'TEXT', destination: 'TEXT', summary: 'TEXT', notes: 'TEXT' },
        // Enough equal rows that the last ones start far below the screen; every assertion reads one card.
        seedRows: Array.from({ length: 12 }, () => ({ title: both, content: JSON.stringify({ fi: `<p>${longText('fi')}</p>`, en: `<p>${longText('en')}</p>` }),
          description: `<p>${words.fi}</p>`, destination: both, summary: JSON.stringify({ en: words.en }), notes: words.fi })) });
      created = true;
      const visibility = await loadDatasetCardVisibility(page.request, dataset);
      for (const name of ['title', 'content', 'destination', 'summary']) {
        const column = visibility.columns.find(column => column.column_name === name);
        expect(column).toBeTruthy();
        const configured = await postJsonWithCsrf(page, '/api/admin/column-multilingual', {
          dataset, column_uid: column!.column_uid, is_multilingual: true,
        });
        expect(configured.ok, configured.body).toBe(true);
      }
      for (const layout of layouts) {
        await saveCardVisibilityWithFreshRevisions(page.request, dataset, current => ({
          card_style_variant: layout.style, card_details_layout: layout.details,
          columns: current.columns.map(column => roles[column.column_name] ? { ...column, card_element: roles[column.column_name],
            show_value_on_card: true, show_key_on_card: true, show_key_on_card_override: true }
            : { ...column, show_value_on_card: false }) }));
        for (const language of languages) await test.step(`${layout.style} ${layout.details} ${language}`, async () => {
          const card = await openCards(page, dataset, language, theme);
          await expectCard(card, language, layout, policy);
          await card.scrollIntoViewIfNeeded();
          await page.screenshot({ path: info.outputPath(`${layout.style}-${layout.details}-${theme}-${language}.png`) });
        });
      }
      await test.step('a live language switch rebuilds the same breaks once', async () => {
        const card = await openCards(page, dataset, 'fi', theme);
        for (const next of ['en', 'fi'] as const) {
          await page.getByTestId(`language-menu-option-${next}`).first().dispatchEvent('change');
          await expect(page.locator('html')).toHaveAttribute('lang', next);
          await expectCard(card, next, layouts[2], policy);
        }
      });
      await test.step('a card far below waits, and is hyphenated before it is seen', async () => {
        await openCards(page, dataset, 'fi', theme);
        const far = page.locator(`#${dataset}_card_view_container [data-testid="card-item"]`).nth(10);
        await expect(far.locator('.description_value[data-column="content"]')).toHaveAttribute('data-reading-language', 'fi');
        await expect(far.locator('.reading-hyphen')).toHaveCount(0);
        const seen = await far.evaluate(async card => {
          const scroller = card.closest('.scrollable_content')!;
          const below = () => card.getBoundingClientRect().top - scroller.getBoundingClientRect().bottom;
          while (below() > 400) {
            scroller.scrollTop += 40;
            await new Promise(resolve => requestAnimationFrame(resolve));
          }
          for (let frame = 0; frame < 120 && !card.querySelector('.reading-hyphen'); frame += 1) {
            await new Promise(resolve => requestAnimationFrame(resolve));
          }
          return { below: below(), breaks: card.querySelectorAll('.reading-hyphen').length };
        });
        expect(seen.below).toBeGreaterThan(0);
        expect(seen.breaks).toBeGreaterThan(0);
      });
      for (const language of languages) await test.step(`product card ${language}`, async () => {
        await page.evaluate(value => localStorage.setItem('chosen_language', value), language);
        await page.goto(`/${dataset}?view=product_card`, { waitUntil: 'domcontentloaded' });
        await expect(page.locator('html')).toHaveAttribute('lang', language, { timeout: 15_000 });
        const card = page.locator(`#${dataset}_product_card_view_container [data-testid="product-card"]`).first();
        await expect(card).toBeVisible({ timeout: 15_000 });
        const title = card.getByTestId('product-card-title').first();
        await expect(title).toHaveAttribute('data-reading-language', language);
        await expectText(title, words[language], language, policy);
        // Details are one line with an ellipsis, so there is nothing to break.
        await expect(card.locator('.product-card-view-details .reading-hyphen')).toHaveCount(0);
        if (policy[language]) await expectUnchangedWidths(card);
        await page.screenshot({ path: info.outputPath(`product-${theme}-${language}.png`) });
      });
    } finally {
      try { if (created) await cleanupDatasetViaRequest(page.request, dataset); }
      finally {
        await page.evaluate(value => {
          if (value === null) localStorage.removeItem('chosen_language');
          else localStorage.setItem('chosen_language', value);
        }, originalLanguage);
      }
    }
  });
}

test('multi-line headings keep their link across resizing and fit five lines', async ({ page, context }, info) => {
  test.setTimeout(150_000);
  await context.route(url => url.pathname === '/api/ui-languages', async route => {
    const response = await route.fetch();
    await route.fulfill({ response, json: { ...await response.json(), reading_hyphenation: { fi: true } } });
  });
  await login(page, loadCredentials());
  const dataset = buildTempDatasetName('e2e_heading_layout');
  const title = 'Miten tietojenkäsittelyjärjestelmä tukee saariston muuttuvan luonnon seurantaa eri vuodenaikoina?';
  await createTempDataset(page, { datasetName: dataset, columns: { id: 'SERIAL', title: 'TEXT', content: 'TEXT' },
    seedRows: [title, Array(12).fill(title).join(' ')].map(fi => ({ title: JSON.stringify({ fi }), content: 'Havaintoja saaristosta' })) });
  try {
    const original = await loadDatasetCardVisibility(page.request, dataset);
    const column = original.columns.find(item => item.column_name === 'title')!;
    const configured = await postJsonWithCsrf(page, '/api/admin/column-multilingual', {
      dataset, column_uid: column.column_uid, is_multilingual: true,
    });
    expect(configured.ok, configured.body).toBe(true);
    await saveCardVisibilityWithFreshRevisions(page.request, dataset, current => ({
      columns: current.columns.map(item => ({ ...item, card_element: roles[item.column_name] || '',
        show_value_on_card: !!roles[item.column_name], show_key_on_card: false, show_key_on_card_override: true })) }));
    const current = (await loadDatasetCardVisibility(page.request, dataset)).dataset_appearance;
    const saved = await postJsonWithCsrf(page, '/api/admin/dataset-appearance', {
      schema_version: 2, dataset_uid: current.dataset_uid, version: current.version, shared_version: current.shared_version,
      set: { 'shared.card_heading_layout': 'beside_image_multi_line' }, unset: [], tab_set: {},
    });
    expect(saved.ok, saved.body).toBe(true);
    await page.goto('/' + dataset + '?view=card&lang=fi');
    await closeActiveFilterbarIfOpen(page);
    const cards = page.locator('#' + dataset + '_card_view_container [data-testid="card-item"]');
    const card = cards.locator('.card_heading_block').filter({ hasText: title }).first();
    await expect(card).toBeVisible();
    const link = await card.locator('.card_header').elementHandle();
    for (const width of [1920, 390, 1550, 1920]) {
      await page.setViewportSize({ width, height: 980 });
      const close = page.locator('[data-navbar-menu-button="true"][aria-hidden="false"][aria-expanded="true"]:visible, #hideMenuButton[aria-hidden="false"][aria-expanded="true"]:visible').first();
      if (width === 390 && await close.isVisible()) await close.click();
      await expect(card.locator('.reading-hyphen').first()).toBeAttached();
      await expect.poll(() => card.evaluate(block => {
        const image = block.parentElement!.querySelector('.card_image_content')!.getBoundingClientRect();
        return block.getBoundingClientRect().left >= image.right - 1;
      })).toBe(width > 1550);
      expect(await link!.evaluate(element => element.isConnected)).toBe(true);
      const long = cards.locator('.card_header').filter({ hasText: title + ' ' + title }).first();
      await expect.poll(() => long.evaluate(el => (el as HTMLElement).style.getPropertyValue('--card-heading-font-size'))).toBe('1.1rem');
      expect(await long.locator('.header_value').evaluate(el =>
        el.clientHeight / parseFloat(getComputedStyle(el).lineHeight))).toBeLessThanOrEqual(5.05);
      await expect(long.locator('.header_value')).toHaveCSS('-webkit-line-clamp', '5');
      await expect.poll(() => long.locator('.header_value').evaluate(el =>
        el.clientHeight / parseFloat(getComputedStyle(el).lineHeight))).toBeGreaterThan(4.9);
      await closeActiveFilterbarIfOpen(page);
      await card.scrollIntoViewIfNeeded();
      await page.evaluate(() => Promise.all(document.getAnimations().filter(a => a instanceof CSSTransition).map(a => a.finished.catch(() => {}))));
      if (width === 390) {
        await page.evaluate(() => document.fonts.ready.then(() => undefined));
        await expect(close).toBeHidden();
        await expect(page.locator('#navbar')).not.toBeInViewport();
        for (const [kind, originalText] of [['ordinary', title], ['extreme', Array(12).fill(title).join(' ')]] as const) {
          const candidates = cards.locator('.header_value').filter({ hasText: originalText });
          const field = (kind === 'ordinary' ? candidates.filter({ hasNotText: title + ' ' + title }) : candidates).first();
          await field.scrollIntoViewIfNeeded();
          await field.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve(true)))));
          const measured = await field.evaluate((el, original) => {
            const css = getComputedStyle(el);
            return { sameText: el.textContent === original, lines: Math.round(el.clientHeight / parseFloat(css.lineHeight)),
              rem: parseFloat(css.fontSize) / parseFloat(getComputedStyle(document.documentElement).fontSize),
              height: el.clientHeight, scrollHeight: el.scrollHeight,
              overflow: el.scrollHeight > el.clientHeight + 1, horizontal: el.scrollWidth > el.clientWidth + 1 };
          }, originalText);
          console.log('Heading 390', kind, JSON.stringify(measured));
          expect(measured.sameText).toBe(true);
          expect(measured.lines).toBeLessThanOrEqual(5);
          expect(measured.horizontal).toBe(false);
          expect(measured.overflow).toBe(kind === 'extreme');
          if (kind === 'extreme') expect(measured.rem).toBeCloseTo(1.1);
          await page.screenshot({ animations: 'disabled', path: info.outputPath('heading-390-' + kind + '.png') });
        }
      }
      await page.screenshot({ animations: 'disabled', path: info.outputPath('heading-' + width + '.png') });
    }
  } finally { await cleanupDatasetViaRequest(page.request, dataset); }
});
