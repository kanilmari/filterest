// card_reading_language.test.js
// Proves which result-card texts are hyphenated, in whose language and how far.
// Connects the real card builders to the shipped FI/EN hyphenation patterns.
// Keeps unknown languages, hidden text and authored words untouched.
// @vitest-environment jsdom

import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { createSingleCard } from './card_row_builder.js';
import { createKeyValueElement, cancelEditing, disableEditing, enableEditing } from './card_field_formatter.js';
import { CARD_READING_LIMITS, markCardReadingLabel, markCardReadingPair, markCardReadingValue } from './card_reading_language.js';
import { renderModernCardDetails } from './card_detail_tile_builder.js';
import { renderSingleLineCardDetails } from './card_detail_single_line_helpers.js';
import { renderCardDetailsSection } from './card_row_presentation.js';
import { decorateStandardCardDetailKey } from './card_detail_standard_key_decorator.js';
import { disposeCardResources } from './card_resource_lifecycle.js';
import { refreshReadingHyphenation, setReadingHyphenation } from '../../../reusable_components/reading_hyphenation/reading_hyphenation.js';

vi.mock('../../endpoints/endpoint_router.js', () => ({ endpoint_router: vi.fn(async () => ({})) }));
vi.mock('./card_view_printer.js', () => ({ refreshCardLanguages: vi.fn() }));
vi.mock('../../dev_tools/function_counter.js', () => ({ count_this_function: vi.fn() }));

const FI = 'tietojenkäsittelyjärjestelmä';
const EN = 'internationalization';
const map = value => JSON.stringify(value);
const field = (card_element, extra = {}) => ({ card_element, show_value_on_card: true, show_key_on_card: true,
    data_type: 'text', is_multilingual: false, ...extra });
const multilingual = card_element => field(card_element, { data_type: 'jsonb', is_multilingual: true });
const types = {
    name: multilingual('header'),
    body: multilingual('description'),
    plain_body: field('description2'),
    notes: multilingual('details1'),
    plain_notes: field('details2'),
    generic: { ...multilingual(''), data_type: 'character varying' },
    plain_generic: field(''),
    other: multilingual('extra'),
    copy: field('+lang_key'),
};
const row = {
    id: 1,
    name: map({ fi: FI, en: EN }),
    body: map({ fi: `<p>${FI}</p>`, en: `<p>${EN}</p>` }),
    plain_body: `<p>${FI}</p><ul><li>${FI}</li></ul>`,
    notes: map({ fi: FI, en: EN }),
    plain_notes: FI,
    generic: map({ en: EN }),
    plain_generic: `<p>${FI}</p>`,
    other: map({ fi: FI }),
    copy: 'some_copy_key',
};
const context = { hasDeleteRight: false, canManageRowAccess: false, canManageRowGroups: false,
    tableHasImageRole: false, timestampDisplayOptions: {} };
let mounted = [];

async function mountCard(language, { style = 'modern', layout = 'conditional_multiline', rowItem = row } = {}) {
    document.documentElement.lang = language;
    localStorage.setItem('chosen_language', language);
    localStorage.setItem('demo_tableMeta', JSON.stringify({ card_style_variant: style, card_details_layout: layout }));
    const card = await createSingleCard(rowItem, Object.keys(types), 'demo', types, context, 0, language);
    document.body.append(card);
    mounted.push(card);
    await refreshReadingHyphenation(card);
    return card;
}
const marks = element => element.querySelectorAll('.reading-hyphen').length;
const owner = element => element.dataset.readingLanguage;

beforeEach(() => {
    localStorage.clear();
    sessionStorage.clear();
    setReadingHyphenation({ fi: true, en: true });
});
afterEach(() => {
    mounted.forEach(card => disposeCardResources(card));
    mounted = [];
    document.body.replaceChildren();
    document.documentElement.removeAttribute('lang');
    setReadingHyphenation({ fi: true, en: false });
});

test('card values follow their own stored language, and an unknown one is left alone', async () => {
    const card = await mountCard('fi');
    const value = column => card.querySelector(`.description_value[data-column="${column}"], .card_value[data-column="${column}"], .card_details[data-column="${column}"]`);
    expect(owner(value('body'))).toBe('fi');
    expect(marks(value('body'))).toBeGreaterThan(5);
    // Rich paragraphs of a one-language column no longer take the page's patterns.
    expect(owner(value('plain_body'))).toBe('');
    expect(value('plain_body').querySelector('p').innerHTML).toBe(FI);
    expect(marks(value('plain_body'))).toBe(0);
    expect(owner(value('plain_generic'))).toBe('');
    expect(marks(value('plain_generic'))).toBe(0);
    expect(owner(value('other'))).toBe('fi');
    expect(marks(value('other'))).toBeGreaterThan(5);
    // An English fallback in the Finnish interface gets English patterns, never Finnish ones.
    expect(owner(value('generic'))).toBe('en');
    expect(value('generic').querySelector('[data-hyphenated-run]').dataset.hyphenatedRun).toBe('en');
    expect(value('generic').textContent).toBe(EN);
    setReadingHyphenation({ fi: true, en: false });
    await refreshReadingHyphenation(card);
    expect(value('generic').innerHTML).toBe(EN);
    // Titles stay on one line and are not reading text.
    expect(marks(card.querySelector('.header_value'))).toBe(0);
    expect(card.querySelector('.header_value').hasAttribute('data-reading-language')).toBe(false);
    // Each value states its budget and takes no lang attribute of its own.
    expect(value('body').dataset.readingLimit).toBe(String(CARD_READING_LIMITS.description));
    expect(value('generic').dataset.readingLimit).toBe(String(CARD_READING_LIMITS.value));
    expect(card.querySelectorAll('[lang]')).toHaveLength(0);
    // Only the card itself waits for the screen, in the element its list scrolls in.
    expect(card.dataset.readingNear).toBe('.scrollable_content');
    expect(card.querySelectorAll('[data-reading-near]')).toHaveLength(0);
});

test('a translation key and the field names hyphenate in the page language', async () => {
    const card = await mountCard('fi');
    const copy = card.querySelector('.card_value[data-column="copy"], .card_details[data-column="copy"]');
    expect(copy.dataset.langKey).toBe('some_copy_key');
    expect(copy.classList.contains('reading-hyphenate')).toBe(true);
    expect(copy.hasAttribute('data-reading-language')).toBe(false);
    copy.textContent = FI;
    // The title's own name belongs to the one-line title and stays out.
    const names = [...card.querySelectorAll('.kv_label, .card_detail_tile_label')].filter(name => name.dataset.langKey !== 'name');
    expect(names.map(name => name.dataset.langKey).sort()).toEqual(['generic', 'notes', 'other', 'plain_notes']);
    names.forEach(name => {
        expect(name.classList.contains('reading-hyphenate')).toBe(true);
        name.textContent = FI;
    });
    await refreshReadingHyphenation(card);
    for (const element of [copy, ...names]) {
        expect(marks(element)).toBeGreaterThan(5);
        expect(element.textContent).toBe(FI);
    }
});

const entries = [
    { column: 'notes', label: 'Notes', rawValue: FI, readingLanguage: 'fi' },
    { column: 'plain_notes', label: 'Plain', rawValue: FI, readingLanguage: '' },
    { column: 'fallback', label: 'Fallback', rawValue: EN, readingLanguage: 'en' },
    { column: 'link', label: 'Link', rawValue: 'https://example.test/' + FI, readingLanguage: 'fi', isLink: true },
    { column: 'empty', label: 'Empty', rawValue: '', readingLanguage: '' },
    { column: 'undeclared', label: 'Undeclared', rawValue: FI },
];
test.each([
    ['modern tiles', 'modern', 'conditional_multiline', '.card_detail_tile_value', '.card_detail_tile_label'],
    ['standard pairs', 'standard', 'conditional_multiline', '.kv-value', '.card_detail_row_label_text'],
    ['stacked pairs', 'standard', 'stacked', '.kv-value', '.card_detail_row_label_text'],
    ['single line', 'standard', 'single_line', '.card_detail_row_value', '.card_detail_row_label_text'],
])('%s carry each detail value\'s language and mark its name', async (_name, style, layout, valueSelector, labelSelector) => {
    const host = document.createElement('div');
    document.body.append(host);
    renderCardDetailsSection(host, entries, {}, layout, style, { detailColumns: 1 });
    const values = [...host.querySelectorAll(valueSelector)];
    expect(values).toHaveLength(entries.length);
    if (valueSelector === '.kv-value') {
        // The reusable renderer stays untouched for a caller that names no language.
        expect(values.map(owner)).toEqual(['fi', '', 'en', 'fi', '', undefined]);
    } else {
        expect(values.map(owner)).toEqual(['fi', '', 'en', 'fi', '', '']);
        values.forEach(value => expect(value.dataset.readingLimit).toBe('300'));
    }
    const labels = host.querySelectorAll(labelSelector);
    expect(labels).toHaveLength(entries.length);
    labels.forEach(label => expect(label.classList.contains('reading-hyphenate')).toBe(true));
    await refreshReadingHyphenation(host);
    expect(values.map(value => marks(value) > 0)).toEqual([true, false, true, false, false, false]);
    expect(values[0].textContent).toBe(FI);
    expect(values[3].querySelector('a').innerHTML).toBe(entries[3].rawValue);
});

test.each([
    ['modern', 'conditional_multiline', '.card_detail_tile_value'],
    ['standard', 'conditional_multiline', '.card_details_kv .kv-value'],
    ['standard', 'single_line', '.card_detail_row_value'],
])('a built card hands its details their languages (%s / %s)', async (style, layout, selector) => {
    const card = await mountCard('fi', { style, layout });
    const values = [...card.querySelectorAll(selector)];
    expect(values.map(value => value.textContent.toLowerCase())).toEqual([FI, FI]);
    expect(values.map(owner)).toEqual(['fi', '']);
    expect(values.map(value => marks(value) > 0)).toEqual([true, false]);
    expect(values[0].dataset.readingLimit).toBe('300');
});

test('a description hyphenates only the start that a card can show', async () => {
    const text = `${FI} `.repeat(1000).trim();
    for (const fi of [`<p>${text}</p>`, Array.from({ length: 1000 }, () => `<p>${FI}</p>`).join(''), text]) {
        const card = await mountCard('fi', { rowItem: { ...row, body: map({ fi }) } });
        const description = card.querySelector('.description_value[data-column="body"]');
        const authored = description.textContent;
        expect(authored.length).toBeGreaterThan(27000);
        let read = 0, last = 0;
        const walker = document.createTreeWalker(description, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
        while (walker.nextNode()) {
            if (walker.currentNode.nodeType === Node.TEXT_NODE) read += walker.currentNode.data.length;
            else if (walker.currentNode.matches('.reading-hyphen')) last = read;
        }
        expect(marks(description)).toBeGreaterThan(300);
        expect(marks(description)).toBeLessThan(500);
        expect(last).toBeLessThan(CARD_READING_LIMITS.description);
        expect(read).toBe(authored.length);
    }
});

test('a language switch rebuilds the card without doubled breaks or changed text', async () => {
    const texts = {};
    for (const language of ['fi', 'en', 'fi']) {
        const card = await mountCard(language);
        const description = card.querySelector('.description_value[data-column="body"]');
        expect(owner(description)).toBe(language);
        expect(description.querySelector('p').textContent).toBe(language === 'fi' ? FI : EN);
        texts[language] ??= description.innerHTML;
        expect(description.innerHTML).toBe(texts[language]);
        await refreshReadingHyphenation(card);
        await refreshReadingHyphenation(document.body);
        expect(description.innerHTML).toBe(texts[language]);
        expect(description.textContent).not.toContain('­');
    }
});

test('an in-place edit shows the authored words and the saved text takes its new language', async () => {
    localStorage.setItem('chosen_language', 'fi');
    const metadata = { body: { data_type: 'jsonb', editable_in_ui: true, is_multilingual: true } };
    const host = document.createElement('div');
    document.body.append(host);
    const build = raw => {
        host.replaceChildren(markCardReadingPair(createKeyValueElement('Body', raw, 'body', false,
            'card_value', JSON.parse(raw).fi ?? JSON.parse(raw).en, metadata.body), JSON.parse(raw).fi ? 'fi' : 'en'));
        return host.querySelector('[data-column="body"]');
    };
    let value = build(map({ fi: FI, en: EN }));
    await refreshReadingHyphenation(host);
    expect(marks(value)).toBeGreaterThan(5);
    enableEditing(host, 'demo', metadata);
    expect(value.querySelector('input, textarea').value).toBe(FI);
    cancelEditing(host);
    expect(value.textContent).toBe(FI);
    expect(owner(value)).toBe('fi');

    // Only English was stored; the first Finnish text replaces the fallback.
    value = build(map({ en: EN }));
    expect(owner(value)).toBe('en');
    enableEditing(host, 'demo', metadata);
    const input = value.querySelector('input, textarea');
    value.setAttribute('data-multilang-edit-lang', 'fi');
    input.value = FI;
    expect(disableEditing(host)).toEqual({ body: expect.stringContaining(FI) });
    expect(value.textContent).toBe(FI);
    expect(owner(value)).toBe('fi');
    expect(value.dataset.readingLimit).toBe('300');
    await refreshReadingHyphenation(host);
    expect(marks(value)).toBeGreaterThan(5);
});

test('the markers of one value and one name are plain, additive attributes', () => {
    const value = document.createElement('div');
    markCardReadingValue(value, 'fi');
    expect(value.outerHTML).toBe('<div data-reading-language="fi" data-reading-limit="300"></div>');
    const copy = document.createElement('div');
    markCardReadingValue(copy, null, 'description');
    expect(copy.outerHTML).toBe('<div class="reading-hyphenate" data-reading-limit="1200"></div>');
    expect(() => markCardReadingLabel(null)).not.toThrow();
    const pair = document.createElement('div');
    expect(markCardReadingPair(pair, 'fi')).toBe(pair);
    const key = document.createElement('div');
    key.textContent = 'Nimi';
    decorateStandardCardDetailKey(key, { key: 'name', labelText: 'Nimi', labelMeta: {} });
    expect(key.querySelector('.reading-hyphenate').textContent).toBe('Nimi');
    for (const render of [renderModernCardDetails, renderSingleLineCardDetails]) {
        const host = document.createElement('div');
        render(host, [{ column: 'a', label: 'A', rawValue: 'x' }]);
        expect(host.querySelector('[data-reading-language]').dataset.readingLanguage).toBe('');
    }
});
