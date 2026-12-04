// article_presentation_contract.test.js
// Holds active browser constants and reserved vocabulary to the shared contract.
// Connects registry, K379 access guard and legacy disclosure settings.
// Prevents a future route split from silently changing today's compatibility gate.
import { describe, expect, test } from 'vitest';
import { ARTICLE_PRESENTATION_CONTRACT as contract, ARTICLE_PRESENTATIONS, articlePresentation } from '../../shared/article_presentations/contract_reader.js';
import { ARTICLE_VIEW_KEY, IMAGE_FIRST_VIEW_KEY, DATASET_VIEW_DEFINITIONS,
    getDatasetViewDefinition, normalizeDatasetViewKey } from './dataset_view_registry.js';
import { ARTICLE_VIEW_ROUTE } from './card_view/article_view_access.js';
import { ROW_ARTICLE_VIEW_KEY } from './card_view/row_article_data_fetcher.js';
import { ROW_PRESENTATIONS } from './row_presentation/row_presentation_choice.js';
import { ARTICLE_BUTTON_VIEWS } from '../admin_tools/front_page_article_row_picker.js';

import orderExamples from '../../../testing/shared_contracts/legacy_ifav_order_examples.json' with { type: 'json' };
import { sortColumnsByRole } from './card_view/row_article_opener_helpers.js';

describe('article presentation contract drift', () => {
    test('allows all three row presentations and keeps Page out of the dataset renderer registry', () => {
        expect([ARTICLE_VIEW_KEY, IMAGE_FIRST_VIEW_KEY, 'image_first_page_view']).toEqual(
            Object.keys(contract.presentations).filter(key => !contract.presentations[key].reserved));
        expect(ROW_ARTICLE_VIEW_KEY).toBe(ARTICLE_VIEW_KEY);
        expect(ARTICLE_VIEW_ROUTE).toBe(contract.presentations.article_view.current_permission_route);
        for (const [alias, key] of Object.entries(contract.aliases)) {
            expect(normalizeDatasetViewKey(alias)).toBe(key);
        }
        for (const [key, value] of Object.entries(contract.presentations)) {
            expect(value.permission_route).toBe(`/ui/view/${key}`);
            if (key === 'image_first_page_view') {
                expect(getDatasetViewDefinition(key)).toBeNull();
                expect(value.current_permission_route).toBe(value.permission_route);
            }
            else expect(getDatasetViewDefinition(key).permissionRoute).toBe(value.current_permission_route);
        }
        expect(DATASET_VIEW_DEFINITIONS.find(value => value.viewKey === IMAGE_FIRST_VIEW_KEY).rendererKey).toBeUndefined();
        expect(normalizeDatasetViewKey('toString')).toBe('toString');
        const nonStringKey = { toString: () => 'article' };
        expect(normalizeDatasetViewKey(nonStringKey)).toBe(nonStringKey);
    });
    test('owns supported blocks and every approved opener default as immutable data', () => {
        expect(ARTICLE_PRESENTATIONS.map(({ section_key, blocks }) => [section_key, blocks])).toEqual([
            ['classic', contract.blocks], ['image_first', ['details']], ['image_first_page_view', ['details']]]);
        expect(contract.absent_block_initial_open).toBe(false);
        expect(Object.keys(contract.opener_defaults).sort()).toEqual([
            'article-image', 'calendar-event', 'card-body', 'card-image', 'card-summary', 'card-title',
            'field-link', 'free-layout-body', 'free-layout-image', 'gallery-thumbnail', 'home-button',
            'product-body', 'product-image', 'search-result', 'show-more',
        ]);
        for (const [role, key] of Object.entries(contract.opener_defaults)) {
            expect(key).toBe(['card-image', 'article-image', 'gallery-thumbnail'].includes(role)
                ? 'image_first_view' : 'article_view');
        }
        expect(Object.isFrozen(contract.presentations.article_view.blocks)).toBe(true);
    });
});

describe('one descriptor per presentation', () => {
    const policy = (host, projection_view_key, media_kind, flags) => ({ host, projection_view_key, media_kind,
        ...Object.fromEntries(['record_navigation', 'editable', 'language_redraw', 'photo_required', 'instant_open',
            'background_media_hold', 'home_button_view'].map(name => [name, flags.includes(name)])) });
    test.each([
        ['article_view', ['article', 'big_card', 'row_article'], policy('dataset_article', 'article_view', 'inline_carousel',
            ['record_navigation', 'editable', 'language_redraw', 'home_button_view'])],
        ['image_first_view', [], policy('image_modal', 'article_view', 'viewport_stage',
            ['record_navigation', 'photo_required', 'instant_open'])],
        ['image_first_page_view', [], policy('image_modal', 'image_first_page_view', 'contained_figure',
            ['language_redraw', 'background_media_hold', 'home_button_view'])],
    ])('%s', (key, aliases, expected) => {
        const descriptor = articlePresentation(key);
        expect(descriptor).toMatchObject({ ...contract.presentations[key], ...expected, key, aliases });
        expect(Object.isFrozen(descriptor) && Object.isFrozen(descriptor.aliases)).toBe(true);
        for (const alias of aliases) expect(articlePresentation(alias)).toBe(descriptor);
    });
    test('lists every presentation in menu order and recognizes nothing else', () => {
        expect(ARTICLE_PRESENTATIONS.map(({ key }) => key)).toEqual(Object.keys(contract.presentations));
        expect(ROW_PRESENTATIONS).toEqual([
            { viewKey: 'article_view', langKey: 'view_article' },
            { viewKey: 'image_first_view', langKey: 'view_image_first' },
            { viewKey: 'image_first_page_view', langKey: 'article_presentations_page' },
        ]);
        expect(ARTICLE_BUTTON_VIEWS).toEqual(['article_view', 'image_first_page_view']);
        for (const other of ['card', 'classic', 'image_first', 'page', 'toString', '__proto__', '', null, undefined, 3, ['article_view']]) {
            expect(articlePresentation(other)).toBeNull();
        }
    });
});

test('baseline IFAV examples match the current browser role sorter on server JSON keys', () => {
    for (const example of orderExamples) {
        const names = example.fields.map(field => field.column).sort();
        const types = Object.fromEntries(example.fields.map(field => [field.column, field]));
        expect(sortColumnsByRole(names, types)).toEqual(example.ordered);
    }
});
