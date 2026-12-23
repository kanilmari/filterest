// C38_card_heading_icon.spec.ts
// Exercise both result card symbols with real Chromium layout.
// Check the space used by each heading across resizes without remounting.
// Verify that layout changes preserve the independent symbol preference.
import { test, expect, type Locator } from '@playwright/test';
import { cardRoot, openOfflineFixture } from './offline_card_fixture';
import { login, loadCredentials } from '../helpers/auth';
import { buildTempDatasetName, createTempDataset, cleanupDatasetViaRequest } from '../helpers/temp-dataset';
import { loadDatasetCardVisibility, saveCardVisibilityWithFreshRevisions } from '../helpers/appearance-revisions';
import { postJsonWithCsrf } from '../helpers/image-first-article';
import { closeActiveFilterbarIfOpen } from '../helpers/filterbar';

async function measure(header: Locator) {
  return header.evaluate(el => {
    const field = el.querySelector('.header_value')!;
    const icon = el.querySelector('.card_header_dataset_icon');
    const style = getComputedStyle(el);
    const before = getComputedStyle(el, '::before');
    const after = getComputedStyle(el, '::after');
    return {
      state: el.getAttribute('data-heading-icon'),
      dataset: Boolean(icon?.getClientRects().length),
      bars: after.content !== 'none' && after.display !== 'none',
      tile: before.content !== 'none' && before.display !== 'none',
      gap: Math.round(field.getBoundingClientRect().left - el.getBoundingClientRect().left - parseFloat(style.paddingLeft)),
      lines: Math.round(field.clientHeight / parseFloat(getComputedStyle(field).lineHeight)),
    };
  });
}

for (const theme of ['light', 'dark']) for (const language of ['fi', 'en']) {
  test(`C38 heading symbols in ${theme} / ${language}`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light' });
    await openOfflineFixture(page, theme);
    await page.addStyleTag({ url: '/frontend/styles/mobile_friendliness.css' });
    await page.addStyleTag({ url: cardRoot + 'card_heading_fit.css' });
    await page.addStyleTag({ content: '#fixture { width: min(950px, 85vw); } #fixture .card { width: 100%; max-width: none; }' });
    await page.evaluate(async ({ cardRoot, language }) => {
      document.documentElement.lang = language;
      const { addHeaderElement } = await import(cardRoot + 'card_element_builder.js');
      const { bindCardHeading } = await import(cardRoot + 'card_heading_fitter.js');
      const word = language === 'fi' ? 'Satama' : 'Harbour';
      for (const variant of ['bars', 'dataset', 'standard']) {
        if (variant === 'bars') localStorage.removeItem('fixture_tableMeta');
        else localStorage.setItem('fixture_tableMeta', '{"icon_key":"table"}');
        for (const count of [1, 5, 40]) {
          const card = document.createElement('div');
          card.className = variant === 'standard' ? 'card' : 'card card--modern';
          card.id = variant + count;
          document.querySelector('#fixture')!.append(card);
          const block = card.appendChild(document.createElement('div'));
          block.className = 'card_heading_block';
          addHeaderElement(Array(count).fill(word).join(' '), '', 'title', false, { id: count }, 'fixture', block);
          bindCardHeading(card, block);
          card.dispatchEvent(new Event('easelect:card-mounted'));
        }
      }
    }, { cardRoot, language });
    const headers = page.locator('.card_header');
    await expect(headers).toHaveCount(9);
    for (const header of await headers.all()) {
      expect(await measure(header)).toMatchObject({ state: 'off', bars: false, tile: false, dataset: false, gap: 0 });
    }
    const configure = (layout: string, enabled: boolean) => page.locator('.card').evaluateAll((cards, { layout, enabled }) => cards.forEach(card => {
      card.setAttribute('data-card-heading-layout', layout);
      (card as HTMLElement & { _refreshHeading(layout: string, enabled: boolean): void })._refreshHeading(layout, enabled);
    }), { layout, enabled });
    await page.setViewportSize({ width: 390, height: 900 });
    await configure('full_width_single_line', true);
    for (const variant of ['bars', 'dataset', 'standard']) {
      const result = await measure(page.locator(`#${variant}1 .card_header`));
      expect(result).toMatchObject({ state: 'shown', bars: variant === 'bars', tile: variant === 'bars', dataset: variant !== 'bars' });
      expect(result.gap).toBeGreaterThan(15);
    }
    await configure('full_width_single_line', false);
    for (const header of await headers.all()) {
      expect(await measure(header)).toMatchObject({ state: 'off', bars: false, tile: false, dataset: false, gap: 0 });
    }
    await configure('beside_image_multi_line', true);
    for (const width of [1920, 1550, 390, 1920]) {
      await page.setViewportSize({ width, height: 900 });
      for (const variant of ['bars', 'dataset', 'standard']) {
        for (const count of [1, 5, 40]) {
          const header = page.locator(`#${variant}${count} .card_header`);
          const result = await measure(header);
          expect(result).toMatchObject({ state: 'off', bars: false, tile: false, dataset: false });
          expect(Math.abs(result.gap)).toBeLessThanOrEqual(1);
          if (count === 1) expect(result.lines).toBe(1);
          if (count === 40) expect(result.lines).toBeGreaterThan(1);
        }
      }
    }
  });

  test('C38 locked symbol control in ' + theme + ' / ' + language, async ({ page }) => {
    await page.emulateMedia({ colorScheme: theme === 'light' ? 'dark' : 'light' });
    await openOfflineFixture(page, theme);
    const admin = '/frontend/core_components/admin_tools/';
    await page.addStyleTag({ url: admin + 'presentation_palette.css' });
    const normalColor = await page.evaluate(async ({ admin, language }) => {
      const { buildCardHeadingIconControl } = await import(admin + 'card_heading_icon_palette_control.js');
      const { DATASET_COVER_PALETTE_COPY } = await import(admin + 'dataset_cover_palette_copy.js');
      document.documentElement.lang = language;
      const panel = document.querySelector('#fixture')!;
      panel.className = 'dataset-cover-test-palette';
      const control = buildCardHeadingIconControl('preview', () => {});
      control.setCopy(DATASET_COVER_PALETTE_COPY[language]);
      control.setValue(true);
      panel.append(control.element);
      control.setState({ layout: 'full_width_single_line', editable: true });
      const normalColor = getComputedStyle(panel.querySelector('label')!).color;
      control.setState({ layout: 'beside_image_multi_line', editable: true });
      return normalColor;
    }, { admin, language });
    const checkbox = page.getByRole('checkbox');
    await expect(checkbox).toBeDisabled();
    await expect(checkbox).toBeChecked();
    await expect(checkbox).toHaveCSS('cursor', 'not-allowed');
    await expect(page.locator('#fixture small').last()).toBeVisible();
    await expect(page.locator('#fixture label')).not.toHaveCSS('color', normalColor);
  });
}

// Verify persistence independently of the site's chosen default. The offline
// cases above cover the unconfigured state and the full theme/language matrix.
test('C38 saved dataset override reaches mounted cards', async ({ page }) => {
  await login(page, loadCredentials());
  const dataset = buildTempDatasetName('e2e_heading_symbol');
  const short = 'Satama';
  const long = 'Saariston muuttuva luonto eri vuodenaikoina '.repeat(12).trim();
  await createTempDataset(page, { datasetName: dataset, columns: { id: 'SERIAL', title: 'TEXT' },
    seedRows: [short, long].map(title => ({ title })) });
  try {
    await saveCardVisibilityWithFreshRevisions(page.request, dataset, current => ({
      card_style_variant: 'modern',
      columns: current.columns.map(column => ({ ...column, card_element: column.column_name === 'title' ? 'header' : '',
        show_value_on_card: column.column_name === 'title', show_key_on_card: false, show_key_on_card_override: true })),
    }));
    for (const [layout, enabled] of [
      ['beside_image_multi_line', false], ['beside_image_multi_line', true], ['full_width_single_line', true],
    ] as const) {
      const current = (await loadDatasetCardVisibility(page.request, dataset)).dataset_appearance;
      const saved = await postJsonWithCsrf(page, '/api/admin/dataset-appearance', {
        schema_version: 2, dataset_uid: current.dataset_uid, version: current.version, shared_version: current.shared_version,
        set: { 'shared.card_heading_layout': layout, 'shared.card_show_heading_icon': enabled },
        unset: [], tab_set: {},
      });
      expect(saved.ok, saved.body).toBe(true);
      await page.goto('/' + dataset + '?view=card&lang=fi');
      await closeActiveFilterbarIfOpen(page);
      const headings = page.locator('#' + dataset + '_card_view_container .card_heading_block .card_header');
      await expect(headings).toHaveCount(2);
      const brief = headings.filter({ hasText: short });
      const wrapped = headings.filter({ hasText: 'Saariston' });
      const single = layout === 'full_width_single_line';
      await expect(brief).toHaveAttribute('data-heading-icon', single ? 'shown' : 'off');
      await expect(wrapped).toHaveAttribute('data-heading-icon', single ? 'shown' : 'off');
      const result = await measure(brief);
      expect(result.bars || result.dataset).toBe(single);
      if (!single) {
        expect(result).toMatchObject({ lines: 1, gap: 0 });
        const multiline = await measure(wrapped);
        expect(multiline.lines).toBeGreaterThan(1);
        expect(multiline).toMatchObject({ bars: false, tile: false, dataset: false, gap: 0 });
      }
    }
  } finally {
    await cleanupDatasetViaRequest(page.request, dataset);
  }
});
