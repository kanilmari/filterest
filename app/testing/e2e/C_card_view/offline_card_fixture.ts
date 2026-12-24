// Render production card builders and styles entirely from this checkout.
// Playwright intercepts every request so these tests need no server or account.
import type { Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';
import * as path from 'node:path';

const appRoot = path.resolve(__dirname, '../../..');
const origin = 'https://card-preview.invalid';
export const cardRoot = '/frontend/core_components/table_views/card_view/';
// Stub only neighbours unrelated to description rendering; all preview code,
// sanitization, language resolution and styles come from this checkout.
const stubs: Record<string, string> = {
  '/frontend/core_components/endpoints/endpoint_router.js': 'export function endpoint_router() { throw Error("Unexpected API call"); }',
  [cardRoot + 'card_avatar_builder.js']: 'export function createImageElement() {} export function create_seeded_avatar() {} export function updateCardImageFrame() {}',
  [cardRoot + 'row_article_opener.js']: 'export function openRowArticleView() {}',
  '/frontend/icons/icon_loader.js': 'export function setElementSvgContent() {}',
  '/frontend/core_components/route_permission_checker.js': 'export function hasRoutePermission() { return true; }',
};

export async function openOfflineFixture(page: Page, theme: string) {
  await page.route('**/*', async route => {
    const url = new URL(route.request().url());
    if (url.origin !== origin) throw Error(`Unexpected request: ${url.origin}`);
    if (url.pathname === '/') return route.fulfill({ contentType: 'text/html', body: `<!doctype html>
      <link rel="stylesheet" href="/frontend/styles/variables.css">
      <!-- Match imports.css: base.css resets paragraph margins before card styles.
           Browser default margins otherwise push short text outside a one-line clamp. -->
      <link rel="stylesheet" href="/frontend/styles/base.css">
      <link rel="stylesheet" href="${cardRoot}cards_container_and_modern_card.css">
      <link rel="stylesheet" href="${cardRoot}cards.css">
      <link rel="stylesheet" href="${cardRoot}cards_detail_rows_and_status_badges.css">
      <link rel="stylesheet" href="${cardRoot}cards_reading_pane_and_small_cards.css">
      <link rel="stylesheet" href="${cardRoot}card_description_lines.css">
      <link rel="stylesheet" href="/frontend/reusable_components/key_value_container/kv_container.css">
      <link rel="stylesheet" href="${cardRoot}card_field_label_placement.css">
      <style>body { margin: 24px; background: var(--bg_color); color: var(--text_color); font: 16px sans-serif; }
      #fixture { width: 440px; max-width: 90vw; } .card { animation: none !important; transition: none !important; }</style>
      <body class="${theme}-mode"><main id="fixture"></main></body>` });
    if (url.pathname === '/symbol-assets/table.svg') {
      return route.fulfill({ contentType: 'image/svg+xml', body: await readFile(path.join(appRoot, 'frontend/icons/symbols/table.svg')) });
    }
    if (stubs[url.pathname]) return route.fulfill({ contentType: 'text/javascript', body: stubs[url.pathname] });
    if (url.pathname === '/frontend/ui_config.js') {
      // Use the real settings, with the separate “show more” control disabled.
      const source = await readFile(path.join(appRoot, 'frontend/ui_config.js'), 'utf8');
      return route.fulfill({ contentType: 'text/javascript',
        body: source.replace(/^(export const show_more_button_on_cards = )true;/m, '$1false;') });
    }
    const file = path.resolve(appRoot, '.' + url.pathname);
    if (!file.startsWith(appRoot + path.sep)) throw Error('Fixture path escaped app');
    // JSON modules (`import … with { type: 'json' }`, e.g. contract_reader.js) need the JSON MIME type, as the server sends.
    const contentType = file.endsWith('.css') ? 'text/css' : file.endsWith('.json') ? 'application/json' : 'text/javascript';
    await route.fulfill({ contentType, body: await readFile(file) });
  });
  await page.goto(origin);
}
