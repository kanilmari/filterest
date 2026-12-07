// @vitest-environment jsdom
// mobile_topbar_search_results.test.js
// Proves the dataset top bar opens Home's results panel as the reader types (K101).
// Connects the topbar controller, the shared panel and its runner through real DOM events.
// Browsers (the K101 proof run) supply real geometry, themes and the phone margin.
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

const mocks = vi.hoisted(() => ({ create: vi.fn(), destroy: vi.fn() }));
vi.mock('../front_page/front_page_search_runner.js', () => ({ createFrontPageSearchRunner: mocks.create }));
vi.mock('../state_stores/lang_preference_reader.js', () => ({ getLanguageWithBrowserFallback: () => 'en' }));
vi.mock('../lang/translation_handler.js', () => ({ getTranslationForKey: (key, options = {}) => ({
    front_page_search_title: 'Search', front_page_search_close: 'Close search',
}[key] || options.fallback || key) }));
import { createMobileTopbarSearchController } from './mobile_topbar_search_controller.js';

let controller;
const panel = () => document.getElementById('app_demo_site_search_panel');
beforeEach(() => {
    vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} });
    mocks.create.mockReset().mockReturnValue({ destroy: mocks.destroy });
    mocks.destroy.mockClear();
});
afterEach(() => {
    controller?.destroy(); controller = null;
    document.body.replaceChildren();
    vi.unstubAllGlobals();
});

function fixture(mode, dataset = 'app_demo') {
    document.body.innerHTML = `<div class="dataset-shared-topbar" data-filterbar-shared-topbar-for="${dataset}">
        <div class="dataset-shared-topbar__inner">
            <div class="dataset-shared-topbar__slot--start"><div class="dataset-shared-topbar__dataset-title">Matkat</div></div>
            <div class="dataset-shared-topbar__center">
                <div class="dataset-shared-topbar__site-identity"></div>
                <div class="dataset-search-panel"><div class="dataset-search-input-row">
                    <div class="dataset-search-input-shell"><input class="dataset-search-input" value="">
                        <button class="dataset-search-clear-button" hidden></button></div>
                    <button class="dataset-search-submit-button">Search</button>
                </div></div>
            </div>
            <div class="dataset-shared-topbar__slot--end"><button class="after-search">Filters</button></div>
        </div></div>
        <input class="filter-field"><input class="hero-field" data-dataset-search-input="${dataset}">`;
    const bar = document.body.firstElementChild;
    const input = bar.querySelector('.dataset-search-input');
    const row = bar.querySelector('.dataset-search-input-row');
    // jsdom has no layout: give the bar, field row and controls real-looking boxes.
    bar.getBoundingClientRect = () => ({ left: 0, right: 412, top: 0, bottom: 48, width: 412 });
    row.getBoundingClientRect = () => ({ left: 600, right: 1200, top: 12, bottom: 56, width: 600 });
    bar.querySelector('.dataset-shared-topbar__inner').getBoundingClientRect = () => ({ width: mode === 'field' ? 2000 : 800 });
    for (const node of bar.querySelectorAll('input, button')) node.getClientRects = () => [{}];
    controller = createMobileTopbarSearchController(bar);
    controller.sync({ phone: mode === 'phone', active: true });
    const toggle = bar.querySelector('.dataset-shared-topbar__search-toggle');
    toggle.getClientRects = () => [{}];
    document.querySelector('.hero-field').getClientRects = () => [{}];
    return { bar, input, row, toggle };
}
function type(input, value) {
    input.value = value;
    input.dispatchEvent(new Event('input', { bubbles: true }));
}

test('phone: two characters open the panel as a sheet under the bar; Escape closes results and field', () => {
    const { bar, input, toggle } = fixture('phone');
    toggle.click();
    expect(bar.dataset.topbarSearchOpen).toBe('true');
    expect(document.activeElement).toBe(input);
    type(input, 't');
    expect(panel()).toBeNull();
    type(input, 'te');
    expect(panel()).not.toBeNull();
    // One runner on the field, rendering into the shared results surface.
    expect(mocks.create).toHaveBeenCalledOnce();
    expect(mocks.create.mock.calls[0][0]).toBe(input);
    expect(panel().classList.contains('site-search-panel--sheet')).toBe(true);
    expect(panel().querySelector('.site-search-results')).not.toBeNull();
    expect(panel().style.top).toBe('48px');
    expect(panel().style.left).toBe('0px');
    expect(input.getAttribute('aria-expanded')).toBe('true');
    expect(input.getAttribute('aria-controls')).toBe('app_demo_site_search_panel');
    expect(input.getAttribute('role')).toBe('combobox');
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    expect(panel()).toBeNull();
    expect(mocks.destroy).toHaveBeenCalledOnce();
    // As on Home's phone sheet, dismissing the results ends the toggled search.
    expect(bar.dataset.topbarSearchOpen).toBe('false');
    expect(document.activeElement).toBe(toggle);
});

test('phone: reopening with text starts the search at once; closing by the toggle disposes it', () => {
    const { input, toggle } = fixture('phone');
    input.value = 'test';
    const restarted = vi.fn();
    input.addEventListener('input', restarted);
    toggle.click();
    expect(panel()).not.toBeNull();
    expect(restarted).toHaveBeenCalledOnce();
    toggle.click();
    expect(panel()).toBeNull();
    expect(mocks.destroy).toHaveBeenCalledOnce();
});

test('field mode: Enter commits this dataset, closing the results but keeping the field', () => {
    const { bar, input } = fixture('field');
    expect(bar.dataset.topbarSearchMode).toBe('field');
    input.focus();
    type(input, 'test');
    expect(panel().classList.contains('site-search-panel--sheet')).toBe(false);
    // The floating panel follows the field's end edge, 8 px below it, at most 640 px wide.
    expect(panel().style.top).toBe('64px');
    expect(panel().querySelector('.site-search-panel__close').getAttribute('aria-label')).toBe('Close search');
    window.dispatchEvent(new CustomEvent('dataset-committed-search-changed', { detail: { dataset: 'other', committed: true } }));
    expect(panel()).not.toBeNull();
    window.dispatchEvent(new CustomEvent('dataset-committed-search-changed', { detail: { dataset: 'app_demo', committed: true } }));
    expect(panel()).toBeNull();
    expect(bar.querySelector('.dataset-search-panel').hidden).toBe(false);
});

test('field mode: an outside click closes without taking focus from what was clicked', () => {
    const { input } = fixture('field');
    input.focus();
    type(input, 'test');
    const outside = document.querySelector('.filter-field');
    outside.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    outside.focus();
    expect(panel()).not.toBeNull();
    outside.click();
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(outside);
    // Escape inside the field mode returns to the field and does not reopen at once.
    input.focus();
    expect(panel()).not.toBeNull();
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(input);
});

test('field mode: Tab runs from the search button into the results and on to the next bar control', () => {
    const { bar, input } = fixture('field');
    input.focus();
    type(input, 'test');
    const groups = mocks.create.mock.calls[0][1];
    groups.innerHTML = '<a href="/app_a/1" data-row-id="1">Row</a><a href="/app_a?search=test">All</a>';
    for (const node of panel().querySelectorAll('a, button')) node.getClientRects = () => [{}];
    const submit = bar.querySelector('.dataset-search-submit-button');
    submit.focus();
    submit.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }));
    expect(document.activeElement).toBe(panel().querySelector('.site-search-panel__close'));
    const [, last] = groups.querySelectorAll('a');
    last.focus();
    last.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true }));
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(bar.querySelector('.after-search'));
});

test('crossing a mode boundary or leaving the bar disposes the results', () => {
    const { input } = fixture('field');
    input.focus();
    type(input, 'test');
    controller.sync({ phone: true, active: true });
    expect(panel()).toBeNull();
    controller.sync({ phone: false, active: true });
    input.focus();
    type(input, 'tests');
    expect(panel()).not.toBeNull();
    controller.sync({ phone: false, active: false });
    expect(panel()).toBeNull();
    expect(mocks.destroy).toHaveBeenCalledTimes(2);
});

test('phone: clearing below two characters removes the sheet but keeps the open field', () => {
    const { bar, input, toggle } = fixture('phone');
    toggle.click();
    type(input, 'test');
    expect(panel()).not.toBeNull();
    type(input, '');
    expect(panel()).toBeNull();
    expect(input.getAttribute('aria-expanded')).toBe('false');
    expect(bar.dataset.topbarSearchOpen).toBe('true');
    expect(bar.querySelector('.dataset-search-panel').hidden).toBe(false);
});

test('focus inside the results moves to the toggle when a resize ends the field mode', () => {
    const { input, toggle } = fixture('field');
    input.focus();
    type(input, 'test');
    const groups = mocks.create.mock.calls[0][1];
    groups.innerHTML = '<a href="/app_a/1" data-row-id="1">Row</a>';
    groups.firstElementChild.focus();
    expect(document.activeElement).toBe(groups.firstElementChild);
    controller.sync({ phone: true, active: true });
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(toggle);
});

test('when the inline hero takes the search over, focus in the results lands on its field', () => {
    const { input } = fixture('field');
    input.focus();
    type(input, 'test');
    const groups = mocks.create.mock.calls[0][1];
    groups.innerHTML = '<a href="/app_a/1" data-row-id="1">Row</a>';
    groups.firstElementChild.focus();
    controller.sync({ phone: false, active: true, hero: true });
    expect(panel()).toBeNull();
    expect(document.activeElement).toBe(document.querySelector('.hero-field'));
    // Landing by code does not reopen results anywhere.
    expect(document.querySelector('.site-search-panel')).toBeNull();
});

test('a system dataset keeps its own listing search without the site results', () => {
    const { input } = fixture('field', 'system_users');
    input.focus();
    type(input, 'test');
    expect(document.querySelector('.site-search-panel')).toBeNull();
    expect(input.hasAttribute('role')).toBe(false);
    expect(mocks.create).not.toHaveBeenCalled();
});
