// front_page_desktop_search_controller.test.js
// Proves desktop modes, focus, anchoring and delegation to the phone runner.
// Connects real DOM events and the unchanged fitter to controlled geometry.
// Browsers G19/G26 supply actual flex layout, theme and viewport evidence.
// @vitest-environment jsdom
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

const mocks = vi.hoisted(() => ({ create: vi.fn(), destroy: vi.fn(), endpoint: vi.fn() }));
vi.mock('./front_page_search_runner.js', () => ({ createFrontPageSearchRunner: mocks.create }));
vi.mock('../endpoints/endpoint_router.js', () => ({ endpoint_router: mocks.endpoint }));
vi.mock('../navigation/main_tabs/main_dataset_tabs.js', () => ({
    getMainDatasetTabs: () => [{ dataset: 'app_travel', text: 'Matkat' }],
    subscribeMainDatasetTabs: () => () => {},
}));
vi.mock('../table_views/compact_dataset_group.js', () => ({
    createSupplementalDatasetGroup: () => {
        const element = document.createElement('section');
        return { element, render: rows => { element.textContent = rows[0]?.title; } };
    },
}));
vi.mock('../lang/translation_handler.js', () => ({ getTranslationForKey: key => ({
    front_page_search_site: 'Hae sivustolta', front_page_search_title: 'Haku',
    front_page_search_close: 'Sulje haku', front_page_search_searching: 'Haetaan…',
}[key] || key) }));
import { getFrontPageSearchMode, mountFrontPageDesktopSearch } from './front_page_desktop_search_controller.js';
import { createNavigationFitController } from '../navigation/main_tabs/navigation_fit_controller.js';
import { LAYOUT_BREAKPOINTS } from '../../ui_config.js';

const { phone, tablet } = LAYOUT_BREAKPOINTS;

let mount, row, home, input, button, push, back;
const panel = () => document.querySelector('#front-page-desktop-search-panel');
function resize(width) {
    Object.defineProperty(window, 'innerWidth', { value: width, configurable: true });
    window.dispatchEvent(new Event('resize'));
}
function type(query) { input.value = query; input.dispatchEvent(new Event('input', { bubbles: true })); }
function start(width = 1440) {
    resize(width);
    mount = mountFrontPageDesktopSearch(row, row.querySelector('.filterbar-inline-hero__actions'));
    input = row.querySelector('input');
    button = row.querySelector('.front-page-desktop-search__button');
}
beforeEach(() => {
    vi.useFakeTimers();
    document.body.innerHTML = '<main class="front-page"><div class="front-page-top-row">'
        + '<div class="front-page-top-row__identity"><span class="front-page-site-name">Sivuston nimi</span></div>'
        + '<nav class="hero-dataset-tabs"></nav>'
        + '<div class="filterbar-inline-hero__actions"><button>Settings</button></div></div><article>Home</article></main>';
    home = document.querySelector('main'); row = home.querySelector('.front-page-top-row');
    vi.spyOn(home, 'getBoundingClientRect').mockReturnValue({ left: 250, right: 1440 });
    mocks.create.mockReset().mockReturnValue({ destroy: mocks.destroy });
    mocks.destroy.mockClear(); mocks.endpoint.mockReset();
    push = vi.spyOn(history, 'pushState'); back = vi.spyOn(history, 'back');
});
afterEach(() => {
    mount?.destroy(); mount = null;
    document.head.replaceChildren(); document.body.replaceChildren();
    vi.restoreAllMocks(); vi.useRealTimers();
});

test.each([[tablet + 1, 'field'], [tablet, 'button'], [phone + 1, 'button'], [phone, 'phone']])(
    '%i uses %s and creates no competing phone host', (width, mode) => {
        expect(getFrontPageSearchMode(width)).toBe(mode);
        start(width);
        const host = row.querySelector('.front-page-desktop-search');
        if (mode === 'phone') { expect(host).toBeNull(); expect(panel()).toBeNull(); return; }
        expect(host.dataset.mode).toBe(mode);
        expect(input.hidden).toBe(false);
        expect(input.closest('.dataset-search-input-row').hidden).toBe(mode !== 'field');
        expect(button.hidden).toBe(mode !== 'button');
        expect(host.previousElementSibling.className).toBe('hero-dataset-tabs');
        expect(host.nextElementSibling.className).toBe('filterbar-inline-hero__actions');
    });

test('the field opens at two characters with exactly one shared runner and a polite labelled dialog', () => {
    start(); input.focus(); expect(panel()).toBeNull();
    type('h'); expect(panel()).toBeNull(); expect(mocks.create).not.toHaveBeenCalled();
    type('he');
    expect(panel().getAttribute('role')).toBe('dialog');
    expect(panel().getAttribute('aria-modal')).toBe('false');
    expect(panel().getAttribute('aria-label')).toBe('Haku');
    expect(panel().querySelector('input')).toBeNull();
    expect(input.getAttribute('aria-label')).toBe('Haku');
    expect(input.getAttribute('aria-controls')).toBe(panel().id);
    expect(input.getAttribute('aria-expanded')).toBe('true');
    // aria-expanded is allowed on the field only as a combobox (axe aria-allowed-attr).
    expect(input.getAttribute('role')).toBe('combobox');
    expect(panel().querySelector('[role="status"]').getAttribute('aria-live')).toBe('polite');
    expect(mocks.create).toHaveBeenCalledExactlyOnceWith(input,
        panel().querySelector('.site-search-panel__results > div'), panel().querySelector('[role="status"]'));
    type('hel'); expect(mocks.create).toHaveBeenCalledOnce(); expect(document.activeElement).toBe(input);
});

test.each([1440, 1000])('close, Escape and outside click at %i restore the initiating control without history', width => {
    start(width);
    const trigger = width > tablet ? input : button;
    function open() { if (width > tablet) { input.focus(); type('Helsinki'); } else button.click(); }
    for (const gesture of ['close', 'escape', 'outside']) {
        open(); expect(panel()).not.toBeNull();
        if (width <= tablet) {
            expect(panel().querySelector('input')).toBeNull();
            expect(row.querySelector('.front-page-top-row__identity input')).toBe(input);
            expect(document.activeElement).toBe(input);
        }
        if (gesture === 'close') panel().querySelector('button').click();
        if (gesture === 'escape') document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
        if (gesture === 'outside') home.querySelector('article').click();
        expect(panel()).toBeNull(); expect(document.activeElement).toBe(trigger);
        expect(trigger.getAttribute('aria-expanded')).toBe('false');
    }
    expect(mocks.destroy).toHaveBeenCalledTimes(3);
    expect(push).not.toHaveBeenCalled(); expect(back).not.toHaveBeenCalled();
});

test('button mode covers only the site name, keeps one field and restores the name and field on toggle', () => {
    start(1000);
    const name = row.querySelector('.front-page-site-name');
    name.setAttribute('aria-hidden', 'false');
    const nameRect = vi.spyOn(name, 'getBoundingClientRect').mockReturnValue({ width: 310 });
    vi.spyOn(name, 'offsetLeft', 'get').mockReturnValue(54);
    vi.spyOn(row, 'getBoundingClientRect').mockReturnValue({ right: 1000, bottom: 90 });
    vi.spyOn(input.closest('.dataset-search-input-row'), 'getBoundingClientRect').mockReturnValue({ left: 304, right: 614, bottom: 55 });
    const actions = row.lastElementChild;
    button.click();
    expect(name.getAttribute('aria-hidden')).toBe('true');
    expect(name.classList.contains('front-page-desktop-search__covered-name')).toBe(true);
    expect(input.closest('.dataset-search-input-row').style.left).toBe('54px');
    expect(input.closest('.dataset-search-input-row').style.width).toBe('310px');
    expect(panel().style.left).toBe('304px');
    expect(panel().style.top).toBe('63px');
    expect(row.querySelectorAll('input')).toHaveLength(1);
    expect(panel().querySelector('input')).toBeNull();
    expect(document.activeElement).toBe(input);
    input.click(); expect(panel()).not.toBeNull();
    nameRect.mockReturnValue({ width: 290 }); home.dispatchEvent(new Event('scroll'));
    expect(input.closest('.dataset-search-input-row').style.width).toBe('290px');
    button.click();
    expect(panel()).toBeNull(); expect(document.activeElement).toBe(button);
    expect(name.getAttribute('aria-hidden')).toBe('false');
    expect(name.classList.contains('front-page-desktop-search__covered-name')).toBe(false);
    expect(input.closest('.dataset-search-input-row').parentElement.className).toBe('front-page-desktop-search');
    expect(input.closest('.dataset-search-input-row').hidden).toBe(true); expect(input.closest('.dataset-search-input-row').style.width).toBe('');
    expect(row.lastElementChild).toBe(actions);
});

test('the body-mounted results take spacing from the current Home visit at open and on preview', () => {
    home.style.setProperty('--home-box-heading-gap', '30px');
    home.style.setProperty('--home-box-row-gap', '19.1px');
    start(1000);
    button.click();
    expect(panel().parentElement).toBe(document.body);
    expect(panel().style.getPropertyValue('--home-box-heading-gap')).toBe('30px');
    expect(panel().style.getPropertyValue('--home-box-row-gap')).toBe('19.1px');
    home.style.setProperty('--home-box-heading-gap', '5px');
    home.style.removeProperty('--home-box-row-gap');
    mount.syncPresentation();
    expect(panel().style.getPropertyValue('--home-box-heading-gap')).toBe('5px');
    expect(panel().style.getPropertyValue('--home-box-row-gap')).toBe('');
    button.click();
    home.style.setProperty('--home-box-heading-gap', '8px');
    button.click();
    expect(panel().style.getPropertyValue('--home-box-heading-gap')).toBe('8px');
});

test.each([
    [1000, 0, 109, 109],
    [701, 0, 109, 45],
    [1000, 250, 109, 266],
])('button mode at %i anchors results to the opened field within Home gutters (%i, %i)', (width, homeLeft, fieldLeft, left) => {
    start(width);
    vi.mocked(home.getBoundingClientRect).mockReturnValue({ left: homeLeft, right: width });
    vi.spyOn(input.closest('.dataset-search-input-row'), 'getBoundingClientRect').mockReturnValue({ left: fieldLeft, right: fieldLeft + 386, bottom: 55 });
    vi.spyOn(button, 'getBoundingClientRect').mockReturnValue({ right: width - 100, bottom: 64 });
    vi.spyOn(row, 'getBoundingClientRect').mockReturnValue({ bottom: 68 });
    button.click();
    expect(panel().style.width).toBe('640px');
    expect(panel().style.left).toBe(`${left}px`);
    expect(panel().style.top).toBe('63px');
});

test.each([[1440, 760, 468], [tablet + 1, 545, 269]])('field mode at %i keeps right alignment and gutter bounds on resize/scroll', (width, left, dockedWidth) => {
    start(width);
    const rect = vi.spyOn(input.closest('.dataset-search-input-row'), 'getBoundingClientRect').mockReturnValue({ right: 1400, bottom: 60 });
    type('he');
    expect(panel().style.width).toBe('640px'); expect(panel().style.left).toBe(`${left}px`);
    expect(panel().style.top).toBe('68px'); expect(parseFloat(panel().style.maxHeight)).toBeLessThanOrEqual(innerHeight - 84);
    vi.mocked(home.getBoundingClientRect).mockReturnValue({ left: 900, right: 1400 });
    rect.mockReturnValue({ right: 1200, bottom: 100 });
    home.dispatchEvent(new Event('scroll'));
    expect(panel().style.width).toBe(`${dockedWidth}px`); expect(panel().style.left).toBe('916px');
    expect(panel().style.top).toBe('108px');
});

test('an outside pointer click returns focus even when its destination takes focus before click', () => {
    start(); input.focus(); type('he');
    const outside = row.querySelector('.filterbar-inline-hero__actions button');
    outside.dispatchEvent(new Event('pointerdown', { bubbles: true }));
    outside.focus(); outside.click();
    expect(panel()).toBeNull(); expect(document.activeElement).toBe(input);
});

test.each([1440, 1000])('portalled links at %i keep activation, ArrowDown and Tab reach results/end actions without a trap', width => {
    start(width); if (width <= tablet) button.click(); else type('he');
    const groups = mocks.create.mock.calls[0][1];
    groups.innerHTML = '<h2><a href="/app_travel?search=he">Travel</a></h2>'
        + '<ul><li><a data-row-id="1" href="/app_travel/1?search=he">Row</a></li></ul>'
        + '<a href="/app_travel?search=he">All</a>';
    const close = panel().querySelector('button');
    const [heading, result, all] = groups.querySelectorAll('a[href]');
    // K101: typed text shows the shared clear control, the field's last stop before the panel.
    const clear = input.closest('.dataset-search-input-row').querySelector('.dataset-search-clear-button');
    const fieldLast = clear.hidden ? input : clear;
    expect(fieldLast).toBe(width > tablet ? clear : input);
    for (const node of [close, heading, result, all, input, clear, button, row.querySelector('.filterbar-inline-hero__actions button')]) {
        vi.spyOn(node, 'getClientRects').mockReturnValue([{}]);
    }
    fieldLast.focus(); fieldLast.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }));
    expect(document.activeElement).toBe(close);
    close.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true, cancelable: true }));
    expect(document.activeElement).toBe(fieldLast);
    input.focus();
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }));
    expect(document.activeElement).toBe(result);
    all.focus(); all.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }));
    expect(panel()).toBeNull(); expect(document.activeElement.textContent).toBe('Settings');
    if (width <= tablet) button.click(); else type('he');
    const link = document.createElement('a'); link.href = '/app_travel?search=he';
    mocks.create.mock.calls.at(-1)[1].append(link);
    const activate = vi.fn(event => { event.preventDefault(); expect(panel()).toBeNull(); });
    link.addEventListener('click', activate); link.click(); expect(activate).toHaveBeenCalledOnce();
});

test('Shift+Tab from the over-name field closes to the button without trapping focus', () => {
    start(1000); button.click();
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true, cancelable: true }));
    expect(panel()).toBeNull(); expect(document.activeElement).toBe(button);
    expect(row.querySelector('.front-page-site-name').hasAttribute('aria-hidden')).toBe(false);
});

test('focus leaving and ordinary Back close; crossing modes disposes the runner and focuses the new trigger', async () => {
    start(); input.focus(); type('he');
    row.querySelector('.filterbar-inline-hero__actions button').focus(); expect(panel()).toBeNull();
    type('he'); window.dispatchEvent(new PopStateEvent('popstate')); expect(panel()).toBeNull();
    type('he'); resize(tablet); await vi.advanceTimersByTimeAsync(20);
    expect(panel()).toBeNull(); expect(document.activeElement).toBe(button);
    button.click();
    resize(tablet + 1); await vi.advanceTimersByTimeAsync(20);
    expect(panel()).toBeNull(); expect(document.activeElement).toBe(input);
    type('he'); resize(phone + 1); await vi.advanceTimersByTimeAsync(20);
    expect(panel()).toBeNull(); expect(document.activeElement).toBe(button);
    button.click();
    const phoneButton = document.createElement('button'); phoneButton.className = 'front-page-search-button'; home.append(phoneButton);
    resize(phone); await vi.advanceTimersByTimeAsync(20);
    expect(panel()).toBeNull(); expect(row.querySelector('.front-page-desktop-search')).toBeNull();
    expect(document.activeElement).toBe(phoneButton);
    resize(tablet + 1); await vi.advanceTimersByTimeAsync(20); expect(document.activeElement).toBe(input);
    type('he'); mount.destroy();
    expect(panel()).toBeNull(); expect(push).not.toHaveBeenCalled(); expect(back).not.toHaveBeenCalled();
});

test.each([
    ['sheet input', '<section class="front-page-search-sheet"><input type="search"></section>', '.front-page-search-sheet input'],
    ['magnifier', '<button class="front-page-search-button"></button>', '.front-page-search-button'],
])('a phone %s unrendered before resize transfers focus to the desktop button', async (_name, markup, selector) => {
    start(phone);
    home.insertAdjacentHTML('beforeend', markup);
    const control = home.querySelector(selector);
    vi.spyOn(control, 'getClientRects').mockReturnValue([]);
    control.focus(); expect(document.activeElement).toBe(control);
    control.blur(); expect(document.activeElement).toBe(document.body);
    resize(phone + 1); await vi.advanceTimersByTimeAsync(20);
    expect(document.activeElement).toBe(row.querySelector('.front-page-desktop-search__button'));
});

test('leaving a still rendered phone search input does not reclaim focus on resize', async () => {
    start(phone);
    home.insertAdjacentHTML('beforeend', '<section class="front-page-search-sheet"><input type="search"></section>');
    const control = home.querySelector('.front-page-search-sheet input');
    vi.spyOn(control, 'getClientRects').mockReturnValue([{}]);
    control.focus(); expect(document.activeElement).toBe(control);
    control.blur(); expect(document.activeElement).toBe(document.body);
    resize(phone + 1); await vi.advanceTimersByTimeAsync(20);
    expect(document.activeElement).toBe(document.body);
});

test('a crossing cancelled before its resize does not move focus at a later crossing', async () => {
    start(phone + 1);
    home.insertAdjacentHTML('beforeend', '<button class="front-page-search-button"></button>');
    vi.spyOn(button, 'getClientRects').mockReturnValue([]);
    button.focus(); expect(document.activeElement).toBe(button);
    button.blur(); expect(document.activeElement).toBe(document.body);
    resize(phone + 1); await vi.advanceTimersByTimeAsync(20);
    expect(document.activeElement).toBe(document.body);
    resize(phone); await vi.advanceTimersByTimeAsync(20);
    expect(document.activeElement).toBe(document.body);
});

test('destroy removes the long-lived focusout listener even when no desktop panel opened', () => {
    const add = vi.spyOn(document, 'addEventListener');
    const remove = vi.spyOn(document, 'removeEventListener');
    start(phone);
    expect(add).toHaveBeenCalledWith('focusout', expect.any(Function), true);
    const listener = add.mock.calls.find(([type]) => type === 'focusout')[1];
    mount.destroy(); mount = null;
    expect(remove).toHaveBeenCalledWith('focusout', listener, true);
});

test('the unchanged fitter measures the tabs after the CSS flex reservation, hiding whole destinations', async () => {
    const style = document.createElement('style');
    style.textContent = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), 'front_page_desktop_search.css'), 'utf8');
    document.head.append(style); start();
    const host = row.querySelector('.front-page-desktop-search'); const tabs = row.querySelector('nav');
    tabs.innerHTML = '<button>Matkat</button><button>Tiedotteet</button><button>Artikkelit</button>';
    // jsdom has no flex geometry: model only the remaining row width, then run the real fitter.
    vi.spyOn(tabs, 'clientWidth', 'get').mockImplementation(() => 500 - parseFloat(getComputedStyle(host).flexBasis));
    const buttons = [...tabs.children];
    buttons.forEach(node => vi.spyOn(node, 'getBoundingClientRect').mockReturnValue({ width: 130 }));
    const fitter = createNavigationFitController(tabs);
    try {
        expect(getComputedStyle(host).flexBasis).toBe('280px');
        fitter.sync(); await vi.advanceTimersByTimeAsync(25);
        expect(buttons.map(node => node.hidden)).toEqual([false, true, true]);
        resize(tablet); await vi.advanceTimersByTimeAsync(25);
        expect(getComputedStyle(host).flexBasis).toBe('44px');
        expect(buttons.map(node => node.hidden)).toEqual([false, false, false]);
    } finally { fitter.destroy(); }
});

test.each([tablet + 1, tablet])('phone base rules and the shared panel reset leave desktop cascade intact at %i', width => {
    const directory = dirname(fileURLToPath(import.meta.url));
    const paths = ['../filterbar/text_search/text_search.css', 'front_page_search_sheet.css',
        '../filterbar/text_search/site_search_panel.css', 'front_page_desktop_search.css'];
    const imports = readFileSync(resolve(directory, '../../styles/imports.css'), 'utf8');
    const sheets = paths.map(path => {
        const style = document.createElement('style');
        style.textContent = readFileSync(resolve(directory, path), 'utf8');
        document.head.append(style);
        return style;
    });
    expect(imports.indexOf('text_search.css')).toBeLessThan(imports.indexOf('site_search_panel.css'));
    expect(imports.indexOf('site_search_panel.css')).toBeLessThan(imports.indexOf('front_page_search_sheet.css'));
    expect(imports.indexOf('front_page_search_sheet.css')).toBeLessThan(imports.indexOf('front_page_desktop_search.css'));
    start(width);
    if (width > tablet) type('he'); else button.click();
    const groups = mocks.create.mock.calls[0][1];
    groups.innerHTML = '<div class="front-page-search-sheet__slot" aria-busy="true">'
        + '<section class="supplemental-dataset-group"><a class="supplemental-dataset-show-all" href="/app_travel">Näytä kaikki</a></section></div>';
    const host = row.querySelector('.front-page-desktop-search');
    const field = input.closest('.dataset-search-input-row');
    const nodes = [...new Set([host, ...host.querySelectorAll('*'), field, ...field.querySelectorAll('*'),
        panel(), ...panel().querySelectorAll('*')])];
    // Phone sheet component selectors match nothing here; the shared results
    // surface (site_search_panel.css) owns the runner's placeholder slot instead.
    const rules = [...sheets[1].sheet.cssRules].filter(rule => rule.selectorText);
    for (const node of nodes) {
        expect(rules.filter(rule => node.matches(rule.selectorText))).toHaveLength(0);
        expect(node.matches('.dataset-search-panel')).toBe(false);
    }
    expect(getComputedStyle(panel())).toMatchObject({ position: 'fixed', display: 'flex' });
    if (width <= tablet) {
        expect(getComputedStyle(field).getPropertyValue('--dataset-search-control-height')).toBe('44px');
        expect(getComputedStyle(field.querySelector('.dataset-search-submit-icon')).display).toBe('none');
    }
    expect(getComputedStyle(panel().querySelector('.site-search-panel__close'))).toMatchObject({ display: 'grid', width: '44px' });
    expect(getComputedStyle(panel().querySelector('.site-search-panel__results'))).toMatchObject({ padding: '0px 12px 12px', overflowY: 'auto' });
    const properties = ['display', 'position', 'width', 'height', 'min-height', 'padding', 'overflow-y', 'background', 'border'];
    const computed = () => nodes.map(node => properties.map(property => getComputedStyle(node).getPropertyValue(property)));
    const withPhone = computed();
    sheets[1].remove();
    expect(computed()).toEqual(withPhone);
    // The runner's slots take their reservation from the one shared results surface.
    const sharedRules = [...sheets[2].sheet.cssRules].filter(rule => rule.selectorText);
    const slot = groups.firstElementChild;
    for (const property of ['min-height', 'border-bottom']) {
        const winner = sharedRules.filter(rule => slot.matches(rule.selectorText) && rule.style.getPropertyValue(property)).at(-1);
        expect(winner.selectorText).toContain('.site-search-results .front-page-search-sheet__slot');
    }
});

test('the real 565 runner owns the first input debounce, GET parameters, result rendering and cancellation', async () => {
    const { createFrontPageSearchRunner } = await vi.importActual('./front_page_search_runner.js');
    mocks.create.mockImplementation(createFrontPageSearchRunner);
    mocks.endpoint.mockResolvedValue({ data: [{ title: 'Helsinki' }], columns: [], types: {} });
    start(); input.focus(); type('he');
    expect(panel().querySelector('[role="status"]').textContent).toBe('Haetaan…');
    await vi.advanceTimersByTimeAsync(299); expect(mocks.endpoint).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1); expect(mocks.endpoint).toHaveBeenCalledOnce();
    const [endpoint, options] = mocks.endpoint.mock.calls[0];
    expect(endpoint).toBe('getResults');
    expect(Object.fromEntries(new URLSearchParams(options.url_params))).toMatchObject({
        dataset: 'app_travel', search: 'he', limit: '3', view_key: 'card', include_card_support: '1',
    });
    expect(panel().textContent).toContain('Helsinki');
    type('hel'); panel().querySelector('button').click();
    await vi.advanceTimersByTimeAsync(300); expect(mocks.endpoint).toHaveBeenCalledOnce();
    expect(options.signal.aborted).toBe(true);
});
