// card_field_formatter.test.js
// Verifies multilingual card editing keeps one active language and preserves sibling translations.
// Bridges the live card field editor DOM with jsdom-driven language selector interactions.
// Exists to lock ticket #20's stacked-checkbox language-selection behavior to explicit regression tests.
// @vitest-environment jsdom

import { afterAll, beforeAll, beforeEach, describe, expect, test, vi } from 'vitest';
import { DATE_TIME_DISPLAY_SEPARATOR } from '../timestamp_display_formatter.js';

const {
    endpointRouterMock,
    getLanguageWithBrowserFallbackMock,
} = vi.hoisted(() => ({
    endpointRouterMock: vi.fn(),
    getLanguageWithBrowserFallbackMock: vi.fn(),
}));

vi.mock('../../endpoints/endpoint_router.js', () => ({
    endpoint_router: endpointRouterMock,
}));

vi.mock('../../state_stores/lang_preference_reader.js', () => ({
    getLanguageWithBrowserFallback: getLanguageWithBrowserFallbackMock,
}));

import {
    cancelEditing,
    collectCardUpdates,
    createKeyValueElement,
    disableEditing,
    enableEditing,
    sendCardUpdates,
} from './card_field_formatter.js';

function displayDateTime(dateText, timeText) {
    return `${dateText}${DATE_TIME_DISPLAY_SEPARATOR}${timeText}`;
}

let currentDataTypes = {};

function setColumnDetails(columnDetails) {
    currentDataTypes = Object.fromEntries(
        (columnDetails || []).map((column) => [column.column_name, {
            data_type: column.data_type,
            editable_in_ui: column.editable_in_ui,
            is_multilingual: column.is_multilingual,
        }])
    );
}

function createEditableField(columnName, rawValue) {
    const field = document.createElement('div');
    field.setAttribute('data-column', columnName);
    field.setAttribute('data-raw-value', rawValue);
    field.textContent = rawValue;
    return field;
}

function buildMultilangContainer() {
    const container = document.createElement('div');
    const titleValue = JSON.stringify({ fi: 'Hei', en: 'Hello' });
    const summaryValue = JSON.stringify({ fi: 'Kuvaus', sv: 'Beskrivning' });

    container.appendChild(createEditableField('title', titleValue));
    container.appendChild(createEditableField('summary', summaryValue));

    return container;
}

describe('card_field_formatter schema source', () => {
    test('a column known only to the rendered response is editable, whatever a cached catalog says', () => {
        // A column added moments ago is in the dataset's own response before any
        // cached catalog knows about it, so editing must follow the response.
        localStorage.setItem('full_tree_data', JSON.stringify({ column_details: [] }));
        const container = document.createElement('div');
        container.appendChild(createEditableField('re_examine_date', '2026-10-05'));
        document.body.appendChild(container);

        enableEditing(container, 'subscriptions', {
            re_examine_date: { data_type: 'date', editable_in_ui: true, is_multilingual: false },
        });

        const input = container.querySelector('[data-column="re_examine_date"] input');
        expect(input).not.toBeNull();
        expect(input.type).toBe('date');
        container.remove();
    });

    test('a column the response does not describe is left untouched', () => {
        const container = document.createElement('div');
        container.appendChild(createEditableField('unknown_column', 'x'));
        document.body.appendChild(container);

        enableEditing(container, 'subscriptions', {});

        expect(container.querySelector('[data-column="unknown_column"] input')).toBeNull();
        container.remove();
    });

    test('uses the declared scale for a decimal article field', () => {
        const container = document.createElement('div');
        container.appendChild(createEditableField('price', '22.39'));
        document.body.appendChild(container);

        enableEditing(container, 'subscriptions', {
            price: { data_type: 'numeric(18,2)', editable_in_ui: true },
        });

        const input = container.querySelector('[data-column="price"] input');
        expect(input.type).toBe('number');
        expect(input.step).toBe('0.01');
        expect(input.validity.stepMismatch).toBe(false);
        container.remove();
    });
});

describe('card_field_formatter multilingual editing', () => {
    const originalTimezone = process.env.TZ;

    beforeAll(() => {
        process.env.TZ = 'Asia/Hong_Kong';
    });

    afterAll(() => {
        if (originalTimezone === undefined) {
            delete process.env.TZ;
        } else {
            process.env.TZ = originalTimezone;
        }
    });

    beforeEach(() => {
        document.body.innerHTML = '';
        localStorage.clear();
        sessionStorage.clear();
        endpointRouterMock.mockReset();
        getLanguageWithBrowserFallbackMock.mockReset();
        getLanguageWithBrowserFallbackMock.mockReturnValue('fi');

        setColumnDetails([
            {
                table_name: 'demo_dataset',
                column_name: 'title',
                editable_in_ui: true,
                data_type: 'text',
                is_multilingual: true,
            },
            {
                table_name: 'demo_dataset',
                column_name: 'summary',
                editable_in_ui: true,
                data_type: 'text',
                is_multilingual: true,
            },
        ]);
    });

    test('renders a stacked checkbox selector and initializes fields to one active language', () => {
        const container = buildMultilangContainer();

        enableEditing(container, 'demo_dataset', currentDataTypes);

        const selector = container.querySelector('.multilang-selector');
        const selectorHeading = container.querySelector('.multilang-selector__heading');
        const selectorOptions = container.querySelectorAll('.multilang-selector__option');
        const checkboxes = Array.from(selector.querySelectorAll('input[type="checkbox"]'));
        const checkedLanguages = checkboxes.filter((checkbox) => checkbox.checked).map((checkbox) => checkbox.value);
        const titleInput = container.querySelector('[data-column="title"] input');
        const summaryInput = container.querySelector('[data-column="summary"] input');

        expect(selector).not.toBeNull();
        expect(selectorHeading?.textContent).toBe('🌐');
        expect(selectorOptions).toHaveLength(3);
        expect(checkboxes.map((checkbox) => checkbox.value)).toEqual(['en', 'fi', 'sv']);
        expect(checkedLanguages).toEqual(['fi']);
        expect(titleInput?.value).toBe('Hei');
        expect(summaryInput?.value).toBe('Kuvaus');
        expect(container.querySelector('[data-column="title"]')?.getAttribute('data-multilang-edit-lang')).toBe('fi');
        expect(container.querySelector('[data-column="summary"]')?.getAttribute('data-multilang-edit-lang')).toBe('fi');
    });

    test('switches the active language with single-selection checkboxes and preserves other translations on save', () => {
        const container = buildMultilangContainer();

        enableEditing(container, 'demo_dataset', currentDataTypes);

        const titleField = container.querySelector('[data-column="title"]');
        const titleInput = titleField.querySelector('input');
        titleInput.value = 'Terve';

        const englishCheckbox = container.querySelector('.multilang-selector input[value="en"]');
        englishCheckbox.checked = true;
        englishCheckbox.dispatchEvent(new Event('change', { bubbles: true }));

        const checkedValues = Array.from(container.querySelectorAll('.multilang-selector input[type="checkbox"]'))
            .filter((checkbox) => checkbox.checked)
            .map((checkbox) => checkbox.value);
        const updatedJson = JSON.parse(titleField.getAttribute('data-multilang-json'));

        expect(checkedValues).toEqual(['en']);
        expect(updatedJson).toEqual({ fi: 'Terve', en: 'Hello' });
        expect(titleInput.value).toBe('Hello');
        expect(titleField.getAttribute('data-multilang-edit-lang')).toBe('en');

        titleInput.value = 'Hello updated';

        const updatedValues = disableEditing(container);

        expect(JSON.parse(updatedValues.title)).toEqual({ fi: 'Terve', en: 'Hello updated' });
        expect(updatedValues).not.toHaveProperty('summary');
        expect(container.querySelector('.multilang-selector')).toBeNull();
    });

    test('keeps split multilingual keyword tags read-only while other multilingual article fields remain editable', () => {
        setColumnDetails([
            {
                table_name: 'demo_dataset',
                column_name: 'title',
                editable_in_ui: true,
                data_type: 'text',
                is_multilingual: true,
            },
            {
                table_name: 'demo_dataset',
                column_name: 'keywords',
                editable_in_ui: true,
                data_type: 'text',
                is_multilingual: true,
            },
        ]);
        const container = document.createElement('div');
        const titleField = createEditableField(
            'title',
            JSON.stringify({ fi: 'Matkatarjous', en: 'Travel deal' })
        );
        const keywordTag = createEditableField('keywords', 'risteilyt');
        keywordTag.dataset.articleEditReadonly = 'true';
        container.append(titleField, keywordTag);

        enableEditing(container, 'demo_dataset', currentDataTypes);

        expect(titleField.querySelector('input')?.value).toBe('Matkatarjous');
        expect(keywordTag.querySelector('input, textarea, select')).toBeNull();
        expect(keywordTag.textContent).toBe('risteilyt');

        titleField.querySelector('input').value = 'Matkatarjous päivitetty';
        const updates = disableEditing(container);

        expect(JSON.parse(updates.title)).toEqual({
            fi: 'Matkatarjous päivitetty',
            en: 'Travel deal',
        });
        expect(updates).not.toHaveProperty('keywords');
    });

    test('restores localized read-mode text after save instead of showing the raw multilingual JSON blob', () => {
        getLanguageWithBrowserFallbackMock.mockReturnValue('en');
        const container = buildMultilangContainer();

        enableEditing(container, 'demo_dataset', currentDataTypes);

        const titleField = container.querySelector('[data-column="title"]');
        const titleInput = titleField.querySelector('input');
        titleInput.value = 'Hello updated';

        const updatedValues = disableEditing(container);

        expect(JSON.parse(updatedValues.title)).toEqual({ fi: 'Hei', en: 'Hello updated' });
        expect(titleField.textContent).toBe('Hello updated');
        expect(titleField.getAttribute('data-raw-value')).toBe(updatedValues.title);

        enableEditing(container, 'demo_dataset', currentDataTypes);

        expect(titleField.querySelector('input')?.value).toBe('Hello updated');
    });

    test('source details preserve line breaks through edit, cancel and save', () => {
        const raw = 'A · https://a.example\nB · https://b.example';
        const container = document.createElement('div');
        const field = createEditableField('sources', raw);
        field.dataset.httpLinkList = 'block';
        container.append(field);
        const types = { sources: { editable_in_ui: true, data_type: 'text', is_multilingual: false } };
        enableEditing(container, 'demo_dataset', types);
        expect(field.querySelector('textarea').value).toBe(raw);
        field.querySelector('textarea').value = 'discard';
        cancelEditing(container);
        expect(field.querySelectorAll('li')).toHaveLength(2);
        expect(field.dataset.rawValue).toBe(raw);
        enableEditing(container, 'demo_dataset', types);
        field.querySelector('textarea').value = raw.replace('A ·', 'C ·');
        disableEditing(container);
        expect(field.querySelector('a').textContent).toBe('C');
        expect(field.dataset.rawValue).toBe(raw.replace('A ·', 'C ·'));
    });

    test('canceling edit mode discards unsaved multilingual changes and restores the original display', () => {
        const container = buildMultilangContainer();
        const originalTitleValue = JSON.stringify({ fi: 'Hei', en: 'Hello' });

        enableEditing(container, 'demo_dataset', currentDataTypes);

        const titleField = container.querySelector('[data-column="title"]');
        const titleInput = titleField.querySelector('input');
        titleInput.value = 'Muokattu suomi';

        const englishCheckbox = container.querySelector('.multilang-selector input[value="en"]');
        englishCheckbox.checked = true;
        englishCheckbox.dispatchEvent(new Event('change', { bubbles: true }));
        titleInput.value = 'Changed english';

        cancelEditing(container);

        expect(container.querySelector('.multilang-selector')).toBeNull();
        expect(titleField.textContent).toBe('Hei');
        expect(titleField.getAttribute('data-raw-value')).toBe(originalTitleValue);

        enableEditing(container, 'demo_dataset', currentDataTypes);

        expect(titleField.querySelector('input')?.value).toBe('Hei');
        expect(titleField.getAttribute('data-multilang-edit-lang')).toBe('fi');
    });

    test('keeps service catalog moderation fields read-only for non-admin actors', () => {
        setColumnDetails([
            {
                table_name: 'app_service_catalog',
                column_name: 'admin_approved',
                editable_in_ui: true,
                data_type: 'boolean',
                is_multilingual: false,
            },
        ]);
        sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/table']));

        const container = document.createElement('div');
        container.appendChild(createEditableField('admin_approved', 'false'));

        enableEditing(container, 'app_service_catalog', currentDataTypes);

        expect(container.querySelector('[data-column="admin_approved"] input')).toBeNull();
        expect(container.querySelector('[data-column="admin_approved"]')?.textContent).toBe('false');
    });

    test('allows non-admin owners to edit their own published flag in service catalog cards', () => {
        setColumnDetails([
            {
                table_name: 'app_service_catalog',
                column_name: 'published',
                editable_in_ui: true,
                data_type: 'boolean',
                is_multilingual: false,
            },
        ]);
        sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/table']));

        const container = document.createElement('div');
        container.appendChild(createEditableField('published', 'false'));

        enableEditing(container, 'app_service_catalog', currentDataTypes);

        expect(container.querySelector('[data-column="published"] input[type="checkbox"]')).not.toBeNull();
    });

    test('allows admins to edit service catalog moderation fields', () => {
        setColumnDetails([
            {
                table_name: 'app_service_catalog',
                column_name: 'admin_approved',
                editable_in_ui: true,
                data_type: 'boolean',
                is_multilingual: false,
            },
        ]);
        sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/admin/service_catalog_moderation']));

        const container = document.createElement('div');
        container.appendChild(createEditableField('admin_approved', 'false'));

        enableEditing(container, 'app_service_catalog', currentDataTypes);

        expect(container.querySelector('[data-column="admin_approved"] input[type="checkbox"]')).not.toBeNull();
    });

    test('returns only changed fields when saving article-card edits', () => {
        setColumnDetails([
            {
                table_name: 'dev_agent_tasks',
                column_name: 'status',
                editable_in_ui: true,
                data_type: 'text',
                is_multilingual: false,
            },
            {
                table_name: 'dev_agent_tasks',
                column_name: 'title',
                editable_in_ui: true,
                data_type: 'text',
                is_multilingual: false,
            },
        ]);
        const container = document.createElement('div');
        container.appendChild(createEditableField('status', 'in_progress'));
        container.appendChild(createEditableField('title', 'Aborted status acceptance test'));

        enableEditing(container, 'dev_agent_tasks', currentDataTypes);

        const statusSelect = container.querySelector('[data-column="status"] select');
        const titleInput = container.querySelector('[data-column="title"] input');
        statusSelect.value = 'aborted';

        const updatedValues = disableEditing(container);

        expect(updatedValues).toEqual({ status: 'aborted' });
        expect(titleInput).not.toBeNull();
        expect(container.querySelector('[data-column="title"]')?.textContent)
            .toBe('Aborted status acceptance test');
    });

    test('updates editable ticket status badge tone after saving', () => {
        setColumnDetails([
            {
                table_name: 'dev_agent_tasks',
                column_name: 'status',
                editable_in_ui: true,
                data_type: 'text',
                is_multilingual: false,
            },
        ]);
        const container = document.createElement('div');
        const statusBadge = createEditableField('status', 'in_progress');
        statusBadge.classList.add('ticket_status_badge');
        statusBadge.dataset.statusTone = 'progress';
        statusBadge.title = 'in_progress';
        container.appendChild(statusBadge);

        enableEditing(container, 'dev_agent_tasks', currentDataTypes);

        const statusSelect = container.querySelector('[data-column="status"] select');
        statusSelect.value = 'aborted';

        const updatedValues = disableEditing(container);

        expect(updatedValues).toEqual({ status: 'aborted' });
        expect(statusBadge.textContent).toBe('aborted');
        expect(statusBadge.dataset.statusTone).toBe('aborted');
        expect(statusBadge.title).toBe('aborted');
    });

    test('renders timestamp key-value fields without visible seconds and with precise hover text', () => {
        const element = createKeyValueElement(
            'Created',
            '2026-06-15T21:36:10',
            'created',
            false,
            'card_value',
            '2026-06-15T21:36:10',
            { data_type: 'timestamp with time zone' },
        );

        const value = element.querySelector('[data-column="created"]');

        expect(value?.textContent).toBe(displayDateTime('2026-06-15', '21:36'));
        expect(value?.title).toBe('2026-06-15 21:36:10');
        expect(value?.getAttribute('data-raw-value')).toBe('2026-06-15T21:36:10');
    });

    test('keeps DATE and naive TIMESTAMP article-card editors stable on no-op save', () => {
        setColumnDetails([
            {
                table_name: 'demo_dataset',
                column_name: 'due_date',
                editable_in_ui: true,
                data_type: 'date',
            },
            {
                table_name: 'demo_dataset',
                column_name: 'scheduled_at',
                editable_in_ui: true,
                data_type: 'timestamp without time zone',
            },
        ]);
        const container = document.createElement('div');
        container.appendChild(createEditableField('due_date', '2026-01-15'));
        container.appendChild(createEditableField('scheduled_at', '2026-06-14 09:30:00'));

        enableEditing(container, 'demo_dataset', currentDataTypes);

        expect(container.querySelector('[data-column="due_date"] input')?.value).toBe('2026-01-15');
        expect(container.querySelector('[data-column="scheduled_at"] input')?.value).toBe('2026-06-14T09:30');
        expect(disableEditing(container)).toEqual({});
        expect(container.querySelector('[data-column="due_date"]')?.getAttribute('data-raw-value')).toBe('2026-01-15');
        expect(container.querySelector('[data-column="scheduled_at"]')?.getAttribute('data-raw-value'))
            .toBe('2026-06-14 09:30:00');
    });

    test('serializes an explicit article-card TIMESTAMP edit without timezone conversion', () => {
        setColumnDetails([
            {
                table_name: 'demo_dataset',
                column_name: 'scheduled_at',
                editable_in_ui: true,
                data_type: 'timestamp without time zone',
            },
        ]);
        const container = document.createElement('div');
        const field = createEditableField('scheduled_at', '2026-06-14 09:30:00');
        field.title = '2026-06-14 09:30:00';
        container.appendChild(field);

        enableEditing(container, 'demo_dataset', currentDataTypes);
        const input = container.querySelector('[data-column="scheduled_at"] input');
        input.value = '2026-06-15T14:30';

        expect(disableEditing(container)).toEqual({
            scheduled_at: '2026-06-15 14:30:00',
        });
        expect(field.textContent).toBe(displayDateTime('2026-06-15', '14:30'));
        expect(field.title).toBe('2026-06-15 14:30:00');
    });

    test('keeps TIMESTAMPTZ seconds and raw instant on no-op, then serializes an explicit local edit', () => {
        setColumnDetails([
            {
                table_name: 'demo_dataset',
                column_name: 'published_at',
                editable_in_ui: true,
                data_type: 'timestamp with time zone',
            },
        ]);
        const container = document.createElement('div');
        const field = createEditableField('published_at', '2026-06-14T01:30:45Z');
        container.appendChild(field);

        enableEditing(container, 'demo_dataset', currentDataTypes);
        expect(field.querySelector('input')?.value).toBe('2026-06-14T09:30');
        expect(disableEditing(container)).toEqual({});
        expect(field.getAttribute('data-raw-value')).toBe('2026-06-14T01:30:45Z');

        enableEditing(container, 'demo_dataset', currentDataTypes);
        const input = field.querySelector('input');
        input.value = '2026-06-14T10:30';

        expect(disableEditing(container)).toEqual({
            published_at: '2026-06-14T02:30:00.000Z',
        });
    });

    test('treats an invalid temporal card value as a no-op instead of returning the original value as an update', () => {
        setColumnDetails([
            {
                table_name: 'demo_dataset',
                column_name: 'scheduled_at',
                editable_in_ui: true,
                data_type: 'timestamp without time zone',
            },
        ]);
        const container = document.createElement('div');
        const field = createEditableField('scheduled_at', '2026-06-14 09:30:45');
        container.appendChild(field);

        enableEditing(container, 'demo_dataset', currentDataTypes);
        const input = field.querySelector('input');
        input.value = '';

        expect(disableEditing(container)).toEqual({});
        expect(field.getAttribute('data-raw-value')).toBe('2026-06-14 09:30:45');
    });

    test('collects card drafts without leaving edit mode or replacing live inputs', () => {
        const container = buildMultilangContainer();
        enableEditing(container, 'demo_dataset', currentDataTypes);
        const titleInput = container.querySelector('[data-column="title"] input');
        titleInput.value = 'Luonnos';

        const updates = collectCardUpdates(container);

        expect(JSON.parse(updates.title)).toEqual({ fi: 'Luonnos', en: 'Hello' });
        expect(container.querySelector('[data-column="title"] input')).toBe(titleInput);
        expect(titleInput.value).toBe('Luonnos');
        expect(container.querySelector('.multilang-selector')).not.toBeNull();
    });

    test('keeps the primary key read-only and never collects it as an article update', () => {
        setColumnDetails([
            { table_name: 'dev_agent_tasks', column_name: 'id', editable_in_ui: true, data_type: 'integer' },
            { table_name: 'dev_agent_tasks', column_name: 'title', editable_in_ui: true, data_type: 'text' },
        ]);
        const container = document.createElement('div');
        container.append(createEditableField('id', '869'), createEditableField('title', 'Original'));

        enableEditing(container, 'dev_agent_tasks', currentDataTypes);
        expect(container.querySelector('[data-column="id"] input')).toBeNull();
        container.querySelector('[data-column="title"] input').value = 'Updated';
        expect(collectCardUpdates(container)).toEqual({ title: 'Updated' });
    });

    test('keeps an unchanged nullable numeric field out of article updates', () => {
        setColumnDetails([
            { table_name: 'dev_agent_tasks', column_name: 'assigned_to', editable_in_ui: true, data_type: 'integer' },
        ]);
        const container = document.createElement('div');
        container.append(createKeyValueElement('Assigned to', null, 'assigned_to', false));

        enableEditing(container, 'dev_agent_tasks', currentDataTypes);

        expect(container.querySelector('[data-column="assigned_to"] input')?.value).toBe('');
        expect(collectCardUpdates(container)).toEqual({});
    });

    test('unwraps selection values and rejects unknown objects before updateRow', async () => {
        endpointRouterMock.mockResolvedValue({ ok: true });

        let caughtError;
        try {
            await sendCardUpdates('dev_agent_tasks', 869, {
                id: '',
                priority: { value: 'normal', label: 'Normal' },
                assigned_to: { unexpected: 'shape' },
                title: 'Saved title',
            });
        } catch (error) {
            caughtError = error;
        }

        expect(endpointRouterMock).toHaveBeenCalledTimes(2);
        expect(endpointRouterMock.mock.calls[0][1].body_data).toEqual({
            id: 869, column: 'priority', value: 'normal',
        });
        expect(endpointRouterMock.mock.calls[1][1].body_data).toEqual({
            id: 869, column: 'title', value: 'Saved title',
        });
        expect(caughtError).toMatchObject({
            name: 'CardUpdateError',
            successfulFields: ['priority', 'title'],
        });
        expect(caughtError.failedFields).toEqual([
            expect.objectContaining({ column: 'assigned_to', attempted: false }),
        ]);
    });

    test('throws a structured partial-failure result instead of swallowing a field error', async () => {
        endpointRouterMock
            .mockResolvedValueOnce({ ok: true })
            .mockRejectedValueOnce(new Error('validation failed'))
            .mockResolvedValueOnce({ ok: true });

        let caughtError;
        try {
            await sendCardUpdates('demo_dataset', 17, {
                title: 'Saved title',
                summary: 'Rejected summary',
                status: 'Saved status',
            });
        } catch (error) {
            caughtError = error;
        }

        expect(caughtError).toMatchObject({
            name: 'CardUpdateError',
            isCardUpdateFailure: true,
            successfulFields: ['title', 'status'],
        });
        expect(caughtError.failedFields).toEqual([
            expect.objectContaining({ column: 'summary', attempted: true }),
        ]);
        expect(endpointRouterMock).toHaveBeenCalledTimes(3);
    });

    test('stops after a typed 503 and reports untouched fields for safe retry', async () => {
        const unavailableError = Object.assign(new Error('maintenance'), {
            status: 503,
            isServiceUnavailable: true,
        });
        endpointRouterMock
            .mockResolvedValueOnce({ ok: true })
            .mockRejectedValueOnce(unavailableError);

        let caughtError;
        try {
            await sendCardUpdates('demo_dataset', 17, {
                title: 'Saved title',
                summary: 'Draft summary',
                status: 'Draft status',
            });
        } catch (error) {
            caughtError = error;
        }

        expect(caughtError).toMatchObject({
            status: 503,
            isServiceUnavailable: true,
            isRetryable: true,
            successfulFields: ['title'],
        });
        expect(caughtError.failedFields).toEqual([
            expect.objectContaining({ column: 'summary', attempted: true }),
            expect.objectContaining({ column: 'status', attempted: false }),
        ]);
        expect(endpointRouterMock).toHaveBeenCalledTimes(2);
    });
});
