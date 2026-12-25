// card_visibility_view.test.js
// Verifies the card visibility admin view uses manifest-backed candidate wrappers for load and save.
// Bridges tree selection, visibility-matrix editing, and toast feedback under test control.
// Exists to keep the second stable-candidate migration wired to explicit wrappers instead of endpoint_router.
// @vitest-environment jsdom

import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';
import { DEFAULT_DATASET_APPEARANCE } from '../../shared/dataset_appearance/validator.js';

const mountedForms = [];
const tableOptions = [];
const fetchCardVisibilityMock = vi.fn();
const saveCardVisibilityMock = vi.fn();
const showSuccessToastMock = vi.fn();
const showConfirmModalMock = vi.fn();
const getTranslationForKeyMock = vi.fn();
const getLanguageWithBrowserFallbackMock = vi.fn();
const renderTreeMock = vi.fn();
const extractFirstSelectedTableNameMock = vi.fn();

function buildColumn(overrides = {}) {
    return {
        column_uid: 9,
        column_name: 'title',
        card_element: 'details',
        card_detail_label_mode: 'label',
        card_detail_icon_svg: '',
        card_detail_icon_key: '',
        card_detail_capitalization: true,
        show_key_on_card: true,
        show_key_on_card_override: true,
        show_value_on_card: true,
        hide_everywhere: false,
        client_delivery_mode: 'include',
        client_delivery_mode_locked: false,
        hide_on_small_card: false,
        hide_false_null_on_sml_crd: false,
        hide_false_null_on_big_crd: false,
        hide_on_bg_crd_if_not_own: false,
        hide_in_filter_panel: false,
        ...overrides,
    };
}

async function flushAsyncWork() {
    await Promise.resolve();
    await Promise.resolve();
}

async function loadModule() {
    vi.resetModules();
    vi.doMock('../../reusable_components/vanilla_checkbox_table/vanilla_checkbox_table.js', async importOriginal => {
        const original = await importOriginal();
        return { ...original, createVanillaCheckboxTable: options => {
            tableOptions.push(options);
            return original.createVanillaCheckboxTable(options);
        } };
    });
    vi.doMock('../endpoints/stable_endpoint_router.js', () => ({
        fetchCardVisibility: fetchCardVisibilityMock,
        saveCardVisibility: saveCardVisibilityMock,
    }));
    vi.doMock('../../reusable_components/notifications/toast_notification_printer.js', () => ({
        showSuccessToast: showSuccessToastMock,
    }));
    vi.doMock('../../reusable_components/modal/confirm_modal_builder.js', () => ({
        showConfirmModal: showConfirmModalMock,
    }));
    vi.doMock('../lang/translation_handler.js', () => ({
        getTranslationForKey: getTranslationForKeyMock,
    }));
    vi.doMock('../state_stores/lang_preference_reader.js', () => ({
        getLanguageWithBrowserFallback: getLanguageWithBrowserFallbackMock,
    }));
    vi.doMock('../../reusable_components/vanilla_tree/vanilla_tree_builder.js', () => ({
        render_tree: renderTreeMock,
    }));
    vi.doMock('./tree_selection_helpers.js', () => ({
        extractFirstSelectedTableName: extractFirstSelectedTableNameMock,
    }));
    const module = await import('./card_visibility_view.js');
    return {
        async generate_card_visibility_form(container, options) {
            mountedForms.push(container);
            return module.generate_card_visibility_form(container, options);
        },
    };
}

describe('card_visibility_view', () => {
    test.each(['ownership', 'mismatched snapshot'])('a late field-editor %s cannot install another dataset style', async reason => {
        const { generate_card_visibility_form } = await loadModule();
        const { datasetAppearanceState } = await import('../table_views/dataset_appearance_state.js');
        const { setAllSpecs } = await import('../state_stores/table_specs_reader.js');
        setAllSpecs({ orders: { table_uid: 11 } });
        const snapshot = { dataset_uid: 11, schema_version: 1, version: '1', shared_version: 'shared-1',
            overrides: {}, effective: DEFAULT_DATASET_APPEARANCE };
        datasetAppearanceState.accept('orders', snapshot);
        let complete;
        fetchCardVisibilityMock.mockImplementationOnce(() => new Promise(resolve => { complete = resolve; }));
        const container = document.createElement('div');
        const pending = generate_card_visibility_form(container, { initialDatasetName: 'orders' });
        await vi.waitFor(() => expect(complete).toBeTypeOf('function'));
        if (reason === 'ownership') setAllSpecs({ orders: { table_uid: 22 }, renamed: { table_uid: 11 } });
        complete({ columns: [buildColumn()], card_style_variant: 'standard', dataset_appearance:
            { ...snapshot, dataset_uid: reason === 'ownership' ? 11 : 22 } });
        await pending;
        expect(container.querySelector('[data-testid="card-style-variant-select"]')).toBeNull();
    });
    afterEach(() => {
        mountedForms.splice(0).forEach(container => container.__cleanupListeners?.());
    });
    beforeEach(() => {
        tableOptions.length = 0;
        document.body.innerHTML = '';
        localStorage.clear();
        fetchCardVisibilityMock.mockReset();
        saveCardVisibilityMock.mockReset();
        showSuccessToastMock.mockReset();
        showConfirmModalMock.mockReset();
        getTranslationForKeyMock.mockReset();
        getLanguageWithBrowserFallbackMock.mockReset();
        renderTreeMock.mockReset();
        extractFirstSelectedTableNameMock.mockReset();
        showConfirmModalMock.mockResolvedValue(false);
        getTranslationForKeyMock.mockImplementation((key) => key);
        getLanguageWithBrowserFallbackMock.mockReturnValue('en');
        extractFirstSelectedTableNameMock.mockImplementation((selectedCategories) => (
            Array.isArray(selectedCategories) && selectedCategories.length > 0 ? 'orders' : null
        ));
        vi.restoreAllMocks();
    });

    test('renders localized fallback instructions before a dataset is selected', async () => {
        getLanguageWithBrowserFallbackMock.mockReturnValue('fi');
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');

        await generate_card_visibility_form(container);

        expect(container.textContent).toContain('Korttien näkyvyysasetukset');
        expect(container.textContent).toContain('Valitse datasetti');
        expect(container.textContent).toContain('Muuta sarakkeiden näkyvyysasetuksia editorissa.');
    });

    test('palette field editor starts with its dataset and cancels a late initial read on close', async () => {
        let finish;
        fetchCardVisibilityMock.mockImplementation(() => new Promise(resolve => { finish = resolve; }));
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        const loading = generate_card_visibility_form(container, { initialDatasetName: 'orders' });
        await vi.waitFor(() => expect(fetchCardVisibilityMock).toHaveBeenCalledWith('orders'));
        container.__cleanupListeners();
        finish({ columns: [buildColumn()] }); await loading;
        expect(container.querySelector('.vct-row')).toBeNull();
    });

    test('loads one table through the card visibility candidate wrapper', async () => {
        localStorage.setItem('full_tree_data', JSON.stringify({ nodes: [{ id: 'node-1' }] }));
        fetchCardVisibilityMock.mockResolvedValue({
            card_details_layout: 'single_line',
            card_style_variant: 'modern',
            columns: [buildColumn()],
        });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');

        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', {
            detail: { selectedCategories: ['node-1'] },
        }));
        await flushAsyncWork();

        expect(renderTreeMock).toHaveBeenCalled();
        expect(renderTreeMock).toHaveBeenCalledWith(expect.anything(), expect.objectContaining({
            render_mode: 'checkbox',
            selection_mode: 'single',
            checkbox_mode: 'leaf',
        }));
        expect(fetchCardVisibilityMock).toHaveBeenCalledWith('orders');
        expect(container.textContent).toContain('title');
        expect(container.querySelector('[data-testid="card-details-layout-select"]')?.value).toBe('single_line');
        expect(container.querySelector('[data-testid="card-style-variant-select"]')?.value).toBe('modern');
        expect(container.textContent).not.toContain('Saved');
    });

    test('keeps the newest table selection when an older request finishes last', async () => {
        localStorage.setItem('full_tree_data', JSON.stringify({ nodes: [{ id: 'node-1' }] }));
        extractFirstSelectedTableNameMock.mockImplementation((selectedCategories) => (
            Array.isArray(selectedCategories) ? selectedCategories[0] || null : null
        ));

        /** @type {(value: unknown) => void} */
        let resolveOrders;
        /** @type {(value: unknown) => void} */
        let resolveUsers;
        fetchCardVisibilityMock.mockImplementation((tableName) => new Promise((resolve) => {
            if (tableName === 'orders') {
                resolveOrders = resolve;
            } else if (tableName === 'users') {
                resolveUsers = resolve;
            }
        }));

        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        await generate_card_visibility_form(container);

        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', {
            detail: { selectedCategories: ['orders'] },
        }));
        await flushAsyncWork();
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', {
            detail: { selectedCategories: ['users'] },
        }));
        await flushAsyncWork();

        resolveUsers({ columns: [buildColumn({ column_name: 'users_title' })] });
        await flushAsyncWork();
        expect(container.textContent).toContain('users_title');

        resolveOrders({ columns: [buildColumn({ column_name: 'orders_title' })] });
        await flushAsyncWork();
        expect(container.textContent).toContain('users_title');
        expect(container.textContent).not.toContain('orders_title');
    });

    test('saves edits through the card visibility candidate wrapper', async () => {
        fetchCardVisibilityMock.mockResolvedValue({
            card_details_layout: 'conditional_multiline',
            card_style_variant: 'standard',
            columns: [buildColumn({
                card_detail_icon_svg: '<svg viewBox="0 0 16 16"><path d="M1 1h14v14H1z" /></svg>',
            })],
        });
        saveCardVisibilityMock.mockImplementation(async request => {
            fetchCardVisibilityMock.mockResolvedValue({ table_name: 'orders', columns: request.columns });
            return { status: 'ok', message: 'Saved via wrapper' };
        });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        localStorage.setItem('full_tree_data', JSON.stringify({ nodes: [{ id: 'node-1' }] }));
        localStorage.setItem('orders_dataTypes', JSON.stringify({ title: 'text' }));
        localStorage.setItem('orders_tableMeta', JSON.stringify({ card_details_layout: 'single_line' }));

        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', {
            detail: { selectedCategories: ['node-1'] },
        }));
        await flushAsyncWork();

        const editButton = /** @type {HTMLButtonElement | null} */ (
            container.querySelector('[data-testid="card-visibility-edit-button"]')
        );
        const saveButton = /** @type {HTMLButtonElement | null} */ (
            container.querySelector('[data-testid="card-visibility-save-button"]')
        );
        const cancelButton = /** @type {HTMLButtonElement | null} */ (
            container.querySelector('[data-testid="card-visibility-cancel-button"]')
        );
        expect(editButton).not.toBeNull();
        expect(saveButton).not.toBeNull();
        expect(cancelButton).not.toBeNull();

        editButton.click();
        await flushAsyncWork();

        expect(cancelButton.disabled).toBe(false);

        const checkbox = /** @type {HTMLInputElement | null} */ (
            container.querySelector('[data-testid="card-label-visibility-select"]')
        );
        expect(checkbox).not.toBeNull();
        checkbox.value = 'false';
        checkbox.dispatchEvent(new Event('change', { bubbles: true }));
        await flushAsyncWork();

        const links = container.querySelector('[data-testid="card-links-clickable-select"]');
        expect(links.value).toBe('inherit');
        expect([...links.options].map(option => option.value)).toEqual(['inherit', 'true', 'false']);
        links.value = 'false';
        links.dispatchEvent(new Event('change', { bubbles: true }));
        await flushAsyncWork();

        const selectInputs = Array.from(container.querySelectorAll('tbody tr select'));
        const cardElementSelect = /** @type {HTMLSelectElement | undefined} */ (selectInputs[0]);
        expect(cardElementSelect).toBeDefined();
        expect(Array.from(cardElementSelect.options).map((option) => option.value)).toContain('details_link');
        cardElementSelect.value = 'details_link';
        cardElementSelect.dispatchEvent(new Event('change', { bubbles: true }));
        await flushAsyncWork();

        const labelModeSelect = /** @type {HTMLSelectElement | undefined} */ (
            selectInputs.find((select) => Array.from(select.options).some((option) => option.value === 'both'))
        );
        expect(labelModeSelect).toBeDefined();
        labelModeSelect.value = 'both';
        labelModeSelect.dispatchEvent(new Event('change', { bubbles: true }));
        await flushAsyncWork();

        const iconKeySelect = /** @type {HTMLSelectElement | undefined} */ (
            selectInputs.find((select) => Array.from(select.options).some((option) => option.value === 'calendar'))
        );
        expect(iconKeySelect).toBeDefined();
        iconKeySelect.value = 'calendar';
        iconKeySelect.dispatchEvent(new Event('change', { bubbles: true }));
        await flushAsyncWork();

        expect(container.textContent).not.toContain('card_detail_icon_svg');
        expect(container.querySelector('tbody tr input[type="text"]')).toBeNull();

        expect(localStorage.getItem('card_visibility_draft_orders')).toContain('"show_key_on_card_override":false');
        expect(localStorage.getItem('card_visibility_draft_orders')).toContain('"card_element":"details_link"');
        expect(localStorage.getItem('card_visibility_draft_orders')).toContain('"card_detail_capitalization":true');
        expect(localStorage.getItem('card_visibility_draft_orders')).toContain('"card_detail_label_mode":"both"');
        expect(localStorage.getItem('card_visibility_draft_orders')).toContain('"card_detail_icon_key":"calendar"');
        expect(localStorage.getItem('card_visibility_draft_orders')).toContain('"card_detail_icon_svg":"<svg viewBox=\\"0 0 16 16\\"><path d=\\"M1 1h14v14H1z\\" /></svg>"');

        saveButton.click();
        await flushAsyncWork();

        expect(saveCardVisibilityMock).toHaveBeenCalledWith({
            table_name: 'orders',
            card_details_layout: 'conditional_multiline',
            card_style_variant: 'standard',
            columns: [expect.objectContaining({
                column_uid: 9,
                card_element: 'details_link',
                card_links_clickable: false,
                card_detail_label_mode: 'both',
                card_detail_icon_key: 'calendar',
                card_detail_icon_svg: '<svg viewBox="0 0 16 16"><path d="M1 1h14v14H1z" /></svg>',
                show_key_on_card: true,
                show_key_on_card_override: false,
            })],
        });
        expect(localStorage.getItem('orders_dataTypes')).toBe(null);
        expect(localStorage.getItem('orders_tableMeta')).toBe(null);
        await vi.waitFor(() => expect(localStorage.getItem('card_visibility_draft_orders')).toBe(null));
        expect(showSuccessToastMock).toHaveBeenCalledWith('Saved via wrapper');
    });

    test('saves the table-level card detail layout without requiring column edits', async () => {
        fetchCardVisibilityMock.mockResolvedValue({
            card_details_layout: 'conditional_multiline',
            card_style_variant: 'standard',
            columns: [buildColumn()],
        });
        saveCardVisibilityMock.mockResolvedValue({ status: 'ok', message: 'Layout saved' });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        localStorage.setItem('full_tree_data', JSON.stringify({ nodes: [{ id: 'node-1' }] }));

        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', {
            detail: { selectedCategories: ['node-1'] },
        }));
        await flushAsyncWork();

        const layoutSelect = /** @type {HTMLSelectElement | null} */ (
            container.querySelector('[data-testid="card-details-layout-select"]')
        );
        const layoutSaveButton = /** @type {HTMLButtonElement | null} */ (
            container.querySelector('[data-testid="card-details-layout-save-button"]')
        );
        expect(layoutSelect).not.toBeNull();
        expect(layoutSaveButton).not.toBeNull();
        expect(layoutSaveButton.disabled).toBe(true);

        layoutSelect.value = 'stacked';
        layoutSelect.dispatchEvent(new Event('change', { bubbles: true }));
        await flushAsyncWork();

        expect(layoutSaveButton.disabled).toBe(false);
        layoutSaveButton.click();
        await flushAsyncWork();

        expect(saveCardVisibilityMock).toHaveBeenCalledWith({
            table_name: 'orders',
            card_details_layout: 'stacked',
            card_style_variant: 'standard',
            columns: [expect.objectContaining({ column_uid: 9 })],
        });
        expect(showSuccessToastMock).toHaveBeenCalledWith('Layout saved');
        expect(saveCardVisibilityMock.mock.calls[0][0].columns).toEqual([buildColumn()]);
    });

    test('saves the table-level card style variant without requiring column edits', async () => {
        fetchCardVisibilityMock.mockResolvedValue({
            card_details_layout: 'conditional_multiline',
            card_style_variant: 'standard',
            dataset_appearance: { dataset_uid: 11, schema_version: 1, version: '1', shared_version: 'shared-1',
                overrides: {}, effective: DEFAULT_DATASET_APPEARANCE },
            columns: [buildColumn()],
        });
        saveCardVisibilityMock.mockResolvedValue({ status: 'ok', message: 'Style saved' });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        localStorage.setItem('full_tree_data', JSON.stringify({ nodes: [{ id: 'node-1' }] }));

        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', {
            detail: { selectedCategories: ['node-1'] },
        }));
        await flushAsyncWork();

        const styleSelect = /** @type {HTMLSelectElement | null} */ (
            container.querySelector('[data-testid="card-style-variant-select"]')
        );
        const layoutSaveButton = /** @type {HTMLButtonElement | null} */ (
            container.querySelector('[data-testid="card-details-layout-save-button"]')
        );
        expect(styleSelect).not.toBeNull();
        expect(layoutSaveButton).not.toBeNull();

        styleSelect.value = 'modern';
        styleSelect.dispatchEvent(new Event('change', { bubbles: true }));
        await flushAsyncWork();

        expect(layoutSaveButton.disabled).toBe(false);
        layoutSaveButton.click();
        await flushAsyncWork();

        expect(saveCardVisibilityMock).toHaveBeenCalledWith({
            table_name: 'orders',
            card_details_layout: 'conditional_multiline',
            card_style_variant: 'modern', version: '1', shared_version: 'shared-1',
            columns: [expect.objectContaining({ column_uid: 9 })],
        });
        expect(showSuccessToastMock).toHaveBeenCalledWith('Style saved');
        expect(saveCardVisibilityMock.mock.calls[0][0].columns).toEqual([buildColumn()]);
    });
    test.each(['en', 'fi'])('keeps dataset inheritance explicit and saves either override or null in %s', async language => {
        getLanguageWithBrowserFallbackMock.mockReturnValue(language);
        fetchCardVisibilityMock.mockResolvedValue({ card_style_variant: null, columns: [buildColumn()] });
        saveCardVisibilityMock.mockResolvedValue({ status: 'ok' });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', { detail: { selectedCategories: ['orders'] } }));
        await flushAsyncWork();
        const select = container.querySelector('[data-testid="card-style-variant-select"]');
        const save = container.querySelector('[data-testid="card-details-layout-save-button"]');
        expect(select.value).toBe(''); expect(save.disabled).toBe(true);
        expect(select.options[0].textContent).toBe(language === 'fi' ? 'Sivuston oletus' : 'Site default');
        select.value = 'standard'; select.dispatchEvent(new Event('change')); save.click();
        await vi.waitFor(() => expect(save.disabled).toBe(true));
        expect(saveCardVisibilityMock).toHaveBeenLastCalledWith(expect.objectContaining({card_style_variant: 'standard'}));
        select.value = ''; select.dispatchEvent(new Event('change')); save.click();
        await vi.waitFor(() => expect(save.disabled).toBe(true));
        expect(saveCardVisibilityMock).toHaveBeenLastCalledWith(expect.objectContaining({card_style_variant: null}));
        expect(saveCardVisibilityMock).toHaveBeenCalledTimes(2);
    });

    async function openVisibilityEditor(legacyLayout = null) {
        fetchCardVisibilityMock.mockResolvedValue({
            table_name: 'orders', columns: [buildColumn({ label_value_layout: legacyLayout })],
        });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', {
            detail: { selectedCategories: ['orders'] },
        }));
        await flushAsyncWork();
        container.querySelector('[data-testid="card-visibility-edit-button"]').click();
        await flushAsyncWork();
        return container;
    }

    test.each(['en', 'fi'])('omits retired layout from visibility saves in %s even when old responses contain it', async language => {
        getLanguageWithBrowserFallbackMock.mockReturnValue(language);
        const container = await openVisibilityEditor('inline');
        expect(container.querySelector('[data-testid="label-value-layout-select"]')).toBeNull();
        expect(container.querySelector('.cv-layout-help')).toBeNull();
        expect(container.textContent).not.toContain('label_value_layout');
        const select = container.querySelector('[data-testid="card-label-visibility-select"]');
        select.value = 'false'; select.dispatchEvent(new Event('change'));
        saveCardVisibilityMock.mockImplementation(async request => {
            fetchCardVisibilityMock.mockResolvedValue({ table_name: 'orders', columns: request.columns });
            return { status: 'ok' };
        });
        container.querySelector('[data-testid="card-visibility-save-button"]').click();
        await vi.waitFor(() => expect(showSuccessToastMock).toHaveBeenCalled());
        expect(saveCardVisibilityMock).toHaveBeenCalledWith(expect.objectContaining({
            columns: [expect.objectContaining({ show_key_on_card_override: false })],
        }));
        expect(saveCardVisibilityMock.mock.calls[0][0].columns[0]).not.toHaveProperty('label_value_layout');
        expect(fetchCardVisibilityMock).toHaveBeenCalledTimes(2);
        container.__cleanupListeners();
    });

    test('drops retired layout from an old local draft while preserving its visibility edit', async () => {
        localStorage.setItem('card_visibility_draft_orders', JSON.stringify({
            version: 1, editMode: true,
            draftRows: [buildColumn({ label_value_layout: 'stacked', show_key_on_card_override: false })],
        }));
        fetchCardVisibilityMock.mockResolvedValue({ table_name: 'orders', columns: [buildColumn()] });
        saveCardVisibilityMock.mockImplementation(async request => {
            fetchCardVisibilityMock.mockResolvedValue({ table_name: 'orders', columns: request.columns });
            return { status: 'ok' };
        });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', { detail: { selectedCategories: ['orders'] } }));
        await flushAsyncWork();
        expect(container.querySelector('[data-testid="card-label-visibility-select"]').value).toBe('false');
        container.querySelector('[data-testid="card-visibility-save-button"]').click();
        await vi.waitFor(() => expect(showSuccessToastMock).toHaveBeenCalled());
        expect(saveCardVisibilityMock.mock.calls[0][0].columns[0]).not.toHaveProperty('label_value_layout');
        expect(saveCardVisibilityMock.mock.calls[0][0].columns[0].show_key_on_card_override).toBe(false);
        await vi.waitFor(() => expect(localStorage.getItem('card_visibility_draft_orders')).toBeNull());
    });

    test.each([null, true, false])('edits raw label override %s without replacing the effective boolean', async initial => {
        let stored = buildColumn({ show_key_on_card: true, show_key_on_card_override: initial });
        fetchCardVisibilityMock.mockImplementation(async () => ({ table_name: 'orders', columns: [stored] }));
        saveCardVisibilityMock.mockImplementation(async request => {
            stored = { ...request.columns[0] };
            return { status: 'ok' };
        });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', { detail: { selectedCategories: ['orders'] } }));
        await flushAsyncWork();
        container.querySelector('[data-testid="card-visibility-edit-button"]').click();
        let select = container.querySelector('[data-testid="card-label-visibility-select"]');
        expect(select).not.toBeNull();
        expect(select.value).toBe(initial === null ? 'inherit' : String(initial));
        const next = initial === false ? null : false;
        select.value = next === null ? 'inherit' : String(next);
        select.dispatchEvent(new Event('change', { bubbles: true }));
        getLanguageWithBrowserFallbackMock.mockReturnValue('fi');
        document.documentElement.lang = 'fi';
        await new Promise(resolve => setTimeout(resolve, 0));
        select = container.querySelector('[data-testid="card-label-visibility-select"]');
        expect(select.value).toBe(next === null ? 'inherit' : String(next));
        expect(select.options[0].textContent).toBe('Roolin oletus');
        container.querySelector('[data-testid="card-visibility-save-button"]').click();
        await vi.waitFor(() => expect(showSuccessToastMock).toHaveBeenCalled());
        expect(saveCardVisibilityMock).toHaveBeenLastCalledWith(expect.objectContaining({
            columns: [expect.objectContaining({ show_key_on_card: true, show_key_on_card_override: next })],
        }));
    });


    test.each([['en', 'Role default', 'Show', 'Hide'], ['fi', 'Roolin oletus', 'Näytä', 'Piilota'],
        ['ch', '角色默认值', '显示', '隐藏'], ['yue', '角色預設值', '顯示', '隱藏']])(
        'localizes label inheritance in %s and preserves false', async (language, inherit, show, hide) => {
            getLanguageWithBrowserFallbackMock.mockReturnValue(language);
            fetchCardVisibilityMock.mockResolvedValue({ columns: [buildColumn({ show_key_on_card_override: false })] });
            const { generate_card_visibility_form } = await loadModule();
            const container = document.createElement('div');
            await generate_card_visibility_form(container);
            document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', { detail: { selectedCategories: ['orders'] } }));
            await flushAsyncWork();
            container.querySelector('[data-testid="card-visibility-edit-button"]').click();
            const select = container.querySelector('[data-testid="card-label-visibility-select"]');
            expect([...select.options].map(option => option.textContent)).toEqual([inherit, show, hide]);
            expect(select.value).toBe('false');
        });

    test('retains a raw null draft when save readback still reports an explicit boolean', async () => {
        fetchCardVisibilityMock.mockResolvedValue({ table_name: 'orders', columns: [buildColumn()] });
        saveCardVisibilityMock.mockResolvedValue({ status: 'ok' });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        await generate_card_visibility_form(container);
        document.dispatchEvent(new CustomEvent('checkboxSelectionChanged', { detail: { selectedCategories: ['orders'] } }));
        await flushAsyncWork();
        container.querySelector('[data-testid="card-visibility-edit-button"]').click();
        const select = container.querySelector('[data-testid="card-label-visibility-select"]');
        select.value = 'inherit'; select.dispatchEvent(new Event('change'));
        container.querySelector('[data-testid="card-visibility-save-button"]').click();
        await vi.waitFor(() => expect(container.querySelector('[data-testid="card-visibility-save-error"]').hidden).toBe(false));
        expect(showSuccessToastMock).not.toHaveBeenCalled();
        expect(getTranslationForKeyMock).toHaveBeenCalledWith('save_failed', expect.anything());
        expect(container.querySelector('[data-testid="card-visibility-save-error"]').textContent).toBe('Save failed.');
        expect(container.querySelector('[data-testid="card-label-visibility-select"]').value).toBe('inherit');
        expect(localStorage.getItem('card_visibility_draft_orders')).toContain('"show_key_on_card_override":null');
    });

    test('normalizes legacy booleans without guessing missing overrides or replacing explicit null', async () => {
        await loadModule();
        const { prepareCardLabelVisibilityRows } = await import('./card_label_visibility_setting.js');
        expect(prepareCardLabelVisibilityRows([
            { show_key_on_card: false }, { show_key_on_card: true },
            { show_key_on_card: true, show_key_on_card_override: null }, {},
        ])).toEqual([
            { show_key_on_card: false, show_key_on_card_override: false },
            { show_key_on_card: true, show_key_on_card_override: true },
            { show_key_on_card: true, show_key_on_card_override: null }, {},
        ]);
    });

    test('pins recovered Cancel and the label passed by Card', async () => {
        localStorage.setItem('card_visibility_draft_orders', JSON.stringify({ version: 1, editMode: true,
            draftRows: [buildColumn({ show_key_on_card_override: null })] }));
        fetchCardVisibilityMock.mockResolvedValue({ columns: [buildColumn()] });
        const { generate_card_visibility_form } = await loadModule();
        const container = document.createElement('div');
        await generate_card_visibility_form(container, { initialDatasetName: 'orders' });
        const passed = tableOptions.find(options => options.storageKey === 'card_visibility_draft_orders');
        expect(container.querySelector('.vct-btn-cancel').textContent).toBe(passed.cancelLabel);
        expect(container.querySelectorAll('tbody')).toHaveLength(1);
        expect([...container.querySelectorAll('.vct-toolbar button')].map(node => node.tabIndex)).toEqual([0, 0, 0]);
        container.querySelector('[data-testid="card-visibility-cancel-button"]').click();
        await flushAsyncWork();
        expect(localStorage.getItem('card_visibility_draft_orders')).toBeNull();
        expect(saveCardVisibilityMock).not.toHaveBeenCalled();
    });

});
