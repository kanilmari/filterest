// @vitest-environment jsdom
// dataset_site_search_binding.test.js
// Proves any dataset search field, such as the inline hero's, opens Home's results (K101).
// Connects a plain field to the shared panel, the committed-search event and scrolling.
// The top bar's toggled-field rules are covered in mobile_topbar_search_results.test.js.
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

const mocks = vi.hoisted(() => ({ create: vi.fn(), destroy: vi.fn() }));
vi.mock('../../front_page/front_page_search_runner.js', () => ({ createFrontPageSearchRunner: mocks.create }));
vi.mock('../../lang/translation_handler.js', () => ({ getTranslationForKey: key => key }));
import { bindDatasetSiteSearch } from './dataset_site_search_binding.js';
import { DATASET_COMMITTED_SEARCH_CHANGED_EVENT } from './dataset_search_clearer.js';

let binding;
let input;
let row;
let box;
const panel = () => document.getElementById('hero_panel');
beforeEach(() => {
    document.body.innerHTML = '<div class="dataset-search-row"><div class="dataset-search-input-row">'
        + '<input class="dataset-search-input"><button class="submit">Search</button></div></div><button class="next">Next</button>';
    const root = document.querySelector('.dataset-search-row');
    row = root.firstElementChild;
    input = row.querySelector('input');
    box = { left: 100, right: 700, top: 200, bottom: 244 };
    row.getBoundingClientRect = () => box;
    for (const node of [root, row, input, ...document.querySelectorAll('button')]) node.getClientRects = () => [{}];
    Object.defineProperty(window, 'innerWidth', { value: 1280, configurable: true });
    Object.defineProperty(window, 'innerHeight', { value: 800, configurable: true });
    mocks.create.mockReset().mockReturnValue({ destroy: mocks.destroy });
    mocks.destroy.mockClear();
    binding = bindDatasetSiteSearch({ dataset: 'app_travel', input, row, root, id: 'hero_panel' });
});
afterEach(() => {
    binding.destroy();
    document.body.replaceChildren();
});
function type(value) {
    input.value = value;
    input.dispatchEvent(new Event('input', { bubbles: true }));
}

test('a hero field opens the panel below itself and Enter\'s committed search closes it', () => {
    input.focus();
    type('t');
    expect(panel()).toBeNull();
    type('te');
    expect(panel()).not.toBeNull();
    expect(input.getAttribute('role')).toBe('combobox');
    expect(panel().style.top).toBe('252px');
    window.dispatchEvent(new CustomEvent(DATASET_COMMITTED_SEARCH_CHANGED_EVENT, { detail: { dataset: 'app_other', committed: true } }));
    expect(panel()).not.toBeNull();
    window.dispatchEvent(new CustomEvent(DATASET_COMMITTED_SEARCH_CHANGED_EVENT, { detail: { dataset: 'app_travel', committed: true } }));
    expect(panel()).toBeNull();
    expect(mocks.destroy).toHaveBeenCalledOnce();
});

test('on a phone the field\'s results take the sheet layout directly under it', () => {
    Object.defineProperty(window, 'innerWidth', { value: 390, configurable: true });
    input.focus();
    type('test');
    expect(panel().classList.contains('site-search-panel--sheet')).toBe(true);
    expect(panel().style).toMatchObject({ top: '244px', left: '0px', width: '390px' });
});

test('the results follow scrolling and give up once the field leaves the view', () => {
    input.focus();
    type('test');
    box = { ...box, top: 100, bottom: 144 };
    document.dispatchEvent(new Event('scroll'));
    expect(panel().style.top).toBe('152px');
    box = { ...box, top: -80, bottom: -36 };
    document.dispatchEvent(new Event('scroll'));
    expect(panel()).toBeNull();
});

test('Escape returns to the field without reopening; Tab continues after the field', () => {
    input.focus();
    type('test');
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(input);
    type('tests');
    const groups = mocks.create.mock.calls.at(-1)[1];
    groups.innerHTML = '<a href="/app_travel/1" data-row-id="1">Row</a>';
    for (const node of panel().querySelectorAll('a, button')) node.getClientRects = () => [{}];
    const submit = row.querySelector('.submit');
    submit.focus();
    submit.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }));
    expect(document.activeElement).toBe(panel().querySelector('.site-search-panel__close'));
    const link = groups.firstElementChild;
    link.focus();
    link.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }));
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(document.querySelector('.next'));
});

test('crossing the phone boundary closes the results and keeps focus on the field', () => {
    input.focus();
    type('test');
    const close = panel().querySelector('.site-search-panel__close');
    close.getClientRects = () => [{}];
    close.focus();
    Object.defineProperty(window, 'innerWidth', { value: 390, configurable: true });
    window.dispatchEvent(new Event('resize'));
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(input);
    // The quiet landing does not reopen the results.
    expect(mocks.create).toHaveBeenCalledOnce();
});

test('a field clipped out of sight closes its results; focus lands on a search field still in view', () => {
    let notify;
    vi.stubGlobal('IntersectionObserver', class {
        constructor(callback) { notify = callback; }
        observe() {}
        disconnect() {}
    });
    binding.destroy();
    const root = document.querySelector('.dataset-search-row');
    binding = bindDatasetSiteSearch({ dataset: 'app_travel', input, row, root, id: 'hero_panel' });
    const topbarField = document.createElement('input');
    topbarField.dataset.datasetSearchInput = 'app_travel';
    topbarField.getClientRects = () => [{}];
    topbarField.getBoundingClientRect = () => ({ top: 10, bottom: 54 });
    document.body.append(topbarField);
    input.focus();
    type('test');
    const close = panel().querySelector('.site-search-panel__close');
    close.getClientRects = () => [{}];
    close.focus();
    // Clipped by the listing's scroller while its box is still inside the window.
    notify([{ isIntersecting: false }]);
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(topbarField);
    vi.unstubAllGlobals();
});
