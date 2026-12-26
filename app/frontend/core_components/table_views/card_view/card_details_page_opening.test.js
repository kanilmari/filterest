// @vitest-environment jsdom
// card_details_page_opening.test.js
// Exercise real description and source nodes with both row openers available.
import { beforeEach, expect, test, vi } from 'vitest';

const { openImageFirstView } = vi.hoisted(() => ({ openImageFirstView: vi.fn() }));

vi.mock('../../endpoints/endpoint_router.js', () => ({ endpoint_router: vi.fn() }));
vi.mock('./card_avatar_builder.js', () => ({
    createImageElement: vi.fn(() => document.createElement('img')),
    create_seeded_avatar: vi.fn(async () => document.createElement('span')),
}));
vi.mock('./row_article_opener.js', () => ({ openRowArticleView: vi.fn() }));
vi.mock('./image_first_view_opener.js', () => ({ openImageFirstView }));
vi.mock('./image_first_view_activation.js', () => ({
    bindImageFirstViewActivation: vi.fn(), refreshCardListImageAffordance: vi.fn(),
}));
vi.mock('./card_keyword_builder.js', () => ({ addKeywordsSection: vi.fn() }));
vi.mock('../table_view/row_selection_handler.js', () => ({ update_card_selection: vi.fn() }));
vi.mock('./card_selection_action_bar.js', () => ({
    resolveCardRenderContext: vi.fn(), updateMassDeleteBar: vi.fn(),
}));
vi.mock('../../filterbar/filter_list/column_visibility_handler.js', () => ({
    makeColumnClass: vi.fn((table, column) => `${table}_${column}`),
}));
vi.mock('../../../icons/icon_loader.js', () => ({ setElementSvgContent: vi.fn() }));
vi.mock('./dataset_icon_builder.js', () => ({ createDatasetIconElement: vi.fn() }));
vi.mock('../../route_permission_checker.js', () => ({
    hasRoutePermission: vi.fn(() => true), hasDatasetPermission: vi.fn(() => false),
}));
vi.mock('../../../ui_config.js', () => ({
    always_show_empty_fields_on_cards: false, show_more_button_on_cards: false,
    predictCardImageCssWidth: vi.fn(() => 300),
    resolveCardMediaFolderForImageWidth: vi.fn(() => '1000'),
}));

import { createSingleCard } from './card_row_builder.js';
import { setRowPresentationChoice } from '../row_presentation/row_presentation_choice.js';
import { datasetAppearanceState } from '../dataset_appearance_state.js';
import { DEFAULT_DATASET_APPEARANCE } from '../../../shared/dataset_appearance/validator.js';
import { disposeCardResources } from './card_resource_lifecycle.js';

beforeEach(() => {
    document.querySelectorAll('.card').forEach(disposeCardResources);
    document.body.replaceChildren();
    localStorage.clear();
    sessionStorage.clear();
    datasetAppearanceState.clear();
    openImageFirstView.mockReset().mockResolvedValue({});
});

test.each(['standard', 'modern'])("clicking non-clickable Sources on a %s card opens the same article as clicking its description", async style => {
    const config = structuredClone(DEFAULT_DATASET_APPEARANCE);
    config.shared.card_style_variant = style;
    await datasetAppearanceState.updateSite(config);
    setRowPresentationChoice('news', 'article_view');
    const row = { id: 4, title: 'Helus Pharma', body: 'Results https://example.test/body', sources: '[Sources](https://example.test/report)' };
    const card = await createSingleCard(row, ['title', 'body', 'sources'], 'news', {
        title: { card_element: 'header', show_value_on_card: true },
        body: { card_element: 'description', show_value_on_card: true },
        sources: { card_element: 'details', show_value_on_card: true },
    }, { hasDeleteRight: false, canManageRowAccess: false, canManageRowGroups: false,
        tableHasImageRole: false, timestampDisplayOptions: {} }, 0, 'en', 'card');
    document.body.append(card);

    const source = card.querySelector('.card_details_kv .http-link-list li > span');
    expect(source.textContent).toBe('Sources');
    expect(card.querySelector('.card_details_kv a')).toBeNull();
    const { openRowArticleView } = await import('./row_article_opener.js');
    vi.mocked(openRowArticleView).mockClear();
    card.querySelector('.description_value').click();
    await vi.waitFor(() => expect(openRowArticleView).toHaveBeenCalledTimes(1));
    source.click();
    await vi.waitFor(() => expect(openRowArticleView).toHaveBeenCalledTimes(2));
    // Dispatch creates a fresh cancellation callback for each opening.
    const targets = openRowArticleView.mock.calls.map(([item, dataset, selected, options]) =>
        [item.id, dataset, selected, options?.openBlocks]);
    expect(targets[0]).toEqual([row.id, 'news', card, undefined]);
    expect(targets[1]).toEqual(targets[0]);
    expect(openImageFirstView).not.toHaveBeenCalled();

    for (const enabled of [true, false]) {
        config.shared.card_links_clickable = enabled;
        await datasetAppearanceState.updateSite(structuredClone(config));
        expect(card.querySelectorAll('.description_value a')).toHaveLength(enabled ? 1 : 0);
        expect(card.querySelectorAll('.card_details_kv li > a')).toHaveLength(enabled ? 1 : 0);
    }
});

test.each([
    ['modern', 'conditional_multiline'], ['standard', 'single_line'],
    ['standard', 'conditional_multiline'], ['standard', 'stacked'],
])('%s / %s uses column, dataset and product defaults for direct links only', async (style, layout) => {
    const { renderCardDetailsSection } = await import('./card_row_presentation.js');
    const { createKeyValueElement } = await import('./card_field_formatter.js');
    const url = 'https://example.test/report';
    for (const [datasetValue, override, enabled, viewKey] of [
        [undefined, undefined, false], [true, null, true], [false, true, true], [true, false, false], [false, false, true, 'article_view'],
    ]) {
        const linkPolicy = { viewKey, datasetValue };
        const meta = { card_links_clickable: override };
        const description = createKeyValueElement('', `Read <a href="${url}"><em>here</em></a> or ${url}`,
            'body', false, 'description_value', undefined, meta, linkPolicy);
        expect(description.querySelectorAll('a')).toHaveLength(enabled ? 2 : 0);
        expect(description.querySelector(enabled ? 'a > em' : 'span > em').textContent).toBe('here');
        const host = document.createElement('div');
        document.body.append(host);
        const cleanup = renderCardDetailsSection(host, [
            { column: 'url', rawValue: url, isLink: true },
            { column: 'sources', rawValue: `[Sources](${url})` },
            { column: 'note', rawValue: 'See ' + url },
            { column: 'html', rawValue: `<a href="${url}"><strong>Report</strong></a>` },
            { column: 'related', rawValue: 'Related', isLink: true, href: '/news/5',
                rowDestination: { tableName: 'news', path: '/news/5' } },
        ], { url: meta, sources: meta, note: meta, html: meta }, layout, style, { linkPolicy });
        expect(host.querySelectorAll('a[href^="https:"]')).toHaveLength(enabled ? 4 : 0);
        expect(host.querySelector(enabled ? 'a > strong' : 'span > strong').textContent).toBe('Report');
        expect(host.querySelector('a[href^="/news/5"]')).toBeTruthy();
        expect(host.querySelector('a a')).toBeNull();
        expect(host.querySelector(enabled ? 'li > a' : 'li > span').textContent).toBe('Sources');
        cleanup?.();
        host.remove();
    }
});
