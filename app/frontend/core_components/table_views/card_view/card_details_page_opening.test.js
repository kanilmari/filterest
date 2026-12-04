// @vitest-environment jsdom
// card_details_page_opening.test.js
// Proves that a real card's details area opens the row's Page-sized image-first article.
// Connects createSingleCard's details block with the shared row dispatcher and the Page opener.
// Keeps the description and title on their own opening while only the details ask for Details open.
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
vi.mock('../../../reusable_components/key_value_container/kv_container_printer.js', () => ({
    renderKeyValuePairs: vi.fn(),
}));
vi.mock('./card_detail_single_line_helpers.js', () => ({ renderSingleLineCardDetails: vi.fn() }));
vi.mock('./card_detail_tile_builder.js', () => ({ renderModernCardDetails: vi.fn() }));
vi.mock('../../dev_tools/function_counter.js', () => ({ count_this_function: vi.fn() }));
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

test.each(['standard', 'modern'])("a %s card's details open Page with Details; its description keeps the title's opening", async style => {
    const config = structuredClone(DEFAULT_DATASET_APPEARANCE);
    config.shared.card_style_variant = style;
    await datasetAppearanceState.updateSite(config);
    setRowPresentationChoice('news', 'article_view');
    const row = { id: 4, title: 'Helus Pharma', body: 'Results', sources: 'SEC EDGAR' };
    const card = await createSingleCard(row, ['title', 'body', 'sources'], 'news', {
        title: { card_element: 'header', show_value_on_card: true },
        body: { card_element: 'description', show_value_on_card: true },
        sources: { card_element: 'details', show_value_on_card: true },
    }, { hasDeleteRight: false, canManageRowAccess: false, canManageRowGroups: false,
        tableHasImageRole: false, timestampDisplayOptions: {} }, 0, 'en', 'card');
    document.body.append(card);

    const details = card.querySelectorAll('.card_details_kv');
    expect(details).toHaveLength(1);
    expect(details[0].getAttribute('role')).toBe('link');
    details[0].click();
    await vi.waitFor(() => expect(openImageFirstView).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({
        tableName: 'news', rowItem: { id: 4 }, selectedCard: card,
        viewKey: 'image_first_page_view', openBlocks: ['details'],
    })));

    // The description is the article's text, not its Details: it opens what the title opens.
    const { openRowArticleView } = await import('./row_article_opener.js');
    vi.mocked(openRowArticleView).mockClear();
    card.querySelector('.card_description_container').click();
    await vi.waitFor(() => expect(openRowArticleView).toHaveBeenCalledTimes(1));
    expect(openImageFirstView).toHaveBeenCalledTimes(1);
});
