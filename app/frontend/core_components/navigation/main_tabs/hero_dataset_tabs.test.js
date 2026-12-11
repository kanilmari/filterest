// hero_dataset_tabs.test.js
// Proves shared destinations, navigation, language and always-rounded top buttons.
// Connects the approved tab projection and shell media flag to the hero and Home.
// Keeps translated labels and interaction styles intact over presentation media.
// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
const mocks = vi.hoisted(() => ({
    snapshot: [], listeners: new Set(), unsubscribe: vi.fn(), open: vi.fn(),
}));
vi.mock('./main_dataset_tabs.js', () => ({
    getMainDatasetTabs: () => mocks.snapshot,
    subscribeMainDatasetTabs: (listener) => {
        mocks.listeners.add(listener);
        return () => { mocks.unsubscribe(); mocks.listeners.delete(listener); };
    },
}));
vi.mock('./main_tab_printer.js', () => ({ openNavTab: mocks.open }));
// The dataset catalogue has loaded; links get their addresses only then.
vi.mock('../nav_engine/dataset_access_registry.js', async importOriginal => ({
    ...await importOriginal(),
    hasDatasetAccessSnapshot: () => true,
}));
vi.mock('../../lang/translation_handler.js', () => ({
    getTranslationForKey: (key, { fallback }) => {
        const copies = { fi: { places: 'Paikat', articles: 'Artikkelit' },
            en: { places: 'Places', articles: 'Articles' } };
        return copies[document.documentElement.lang]?.[key] || fallback;
    },
}));
import { createHeroDatasetTabs } from './hero_dataset_tabs.js';
const directory = dirname(fileURLToPath(import.meta.url));
const heroCss = readFileSync(resolve(directory, 'hero_dataset_tabs.css'), 'utf8');
const homeCss = readFileSync(resolve(directory, '../../front_page/top_nav_home_button.css'), 'utf8');

const tab = (dataset, extras = {}) => Object.freeze({
    id: dataset, dataset, text: dataset, langKey: dataset, iconKey: 'table', ...extras,
});
const publish = (snapshot) => {
    mocks.snapshot = Object.freeze(snapshot);
    for (const listener of mocks.listeners) listener(mocks.snapshot);
};
let controls;
beforeEach(() => {
    document.body.replaceChildren();
    document.body.removeAttribute('data-side-menu-tab-shape');
    document.documentElement.lang = 'fi';
    mocks.listeners.clear();mocks.unsubscribe.mockClear();mocks.open.mockReset();
    mocks.open.mockResolvedValue(undefined);
    mocks.snapshot = Object.freeze([tab('places'), tab('articles')]);
    controls = [];
});
afterEach(() => { for (const control of controls) control.destroy(); });
function mount(active = 'places') {
    const control = createHeroDatasetTabs(active);controls.push(control);
    document.body.appendChild(control.element);return control;
}
// The dataset destinations; they are links (search engines, new tabs).
const buttons = (control) => [...control.element.querySelectorAll('.hero-dataset-tabs__button[data-dataset]')];

describe('hero dataset tabs', () => {
    test('hero and Home buttons stay rounded with or without media while preserving selection and copy', () => {
        const style = document.createElement('style');
        // jsdom does not resolve custom-property fallbacks in border-radius.
        style.textContent = (heroCss + homeCss).replaceAll('var(--navigation-radius, 8px)', '8px');
        document.body.append(style);
        const control = mount();
        const home = document.createElement('a');
        home.className = 'navbar-front-page-link top-nav-home-button';
        home.setAttribute('aria-current', 'page');
        home.textContent = 'Etusivu';
        control.element.prepend(home);
        const destinations = [home, ...buttons(control)];
        const before = destinations.map(button => getComputedStyle(button).borderRadius);
        expect(before).toEqual(['8px', '8px', '8px']);
        document.body.setAttribute('data-side-menu-tab-shape', 'box');
        expect(destinations.map(button => getComputedStyle(button).borderRadius)).toEqual(before);
        expect(home.getAttribute('aria-current')).toBe('page');
        expect(buttons(control)[0].getAttribute('aria-current')).toBe('page');
        expect(buttons(control).map(button => button.textContent)).toEqual(['Paikat', 'Artikkelit']);
        document.body.setAttribute('data-side-menu-tab-shape', 'rounded');
        expect(destinations.map(button => getComputedStyle(button).borderRadius)).toEqual(before);
    });

    test('uses only the ordered shared snapshot and keeps navbar geometry classes separate', () => {
        const control = mount();
        expect(buttons(control).map(button => button.dataset.dataset)).toEqual(['places', 'articles']);
        expect(buttons(control).map(button => button.textContent)).toEqual(['Paikat', 'Artikkelit']);
        expect(control.element.querySelector('.navtablinks')).toBeNull();
        expect(control.element.getAttribute('aria-label')).toBe('Aineistot');
        expect(buttons(control)[0].getAttribute('aria-current')).toBe('page');
        expect(buttons(control)[1].hasAttribute('aria-current')).toBe(false);
        expect(mocks.open).not.toHaveBeenCalled();
    });

    test('updates snapshot order and removals while preserving reused focused buttons', () => {
        const control = mount();
        const focused = buttons(control)[1];focused.focus();
        publish([tab('articles'), tab('places'), tab('extra', { text: 'Extra' })]);
        expect(buttons(control)[0]).toBe(focused);
        expect(document.activeElement).toBe(focused);
        publish([tab('articles')]);
        expect(buttons(control)).toEqual([focused]);
        expect(document.activeElement).toBe(focused);
    });

    test('updates FI→EN→FI in place without navigation or losing focus', async () => {
        const control = mount();
        const focused = buttons(control)[1];focused.focus();
        document.documentElement.lang = 'en';await Promise.resolve();
        expect(focused.textContent).toBe('Articles');
        expect(control.element.getAttribute('aria-label')).toBe('Datasets');
        expect(document.activeElement).toBe(focused);
        document.documentElement.lang = 'fi';await Promise.resolve();
        expect(focused.textContent).toBe('Artikkelit');
        expect(document.activeElement).toBe(focused);
        expect(mocks.open).not.toHaveBeenCalled();
    });

    test.each([['ch','数据集'],['yue','資料集'],['fr','Datasets']])('has a safe navigation-label fallback for %s', (language, label) => {
        document.documentElement.lang = language;
        expect(mount().element.getAttribute('aria-label')).toBe(label);
    });

    test('delegates one click through openNavTab and never changes current state on dirty cancellation', async () => {
        mocks.open.mockResolvedValue({ abort: true, reason: 'dirty_check_failed' });
        const control = mount();
        buttons(control)[1].querySelector('span').click();await Promise.resolve();
        expect(mocks.open).toHaveBeenCalledExactlyOnceWith('articles');
        expect(buttons(control)[0].getAttribute('aria-current')).toBe('page');
        expect(buttons(control)[1].hasAttribute('aria-current')).toBe(false);
        expect(control.element.hasAttribute('aria-busy')).toBe(false);
        expect(buttons(control).map(link => [link.tagName, link.getAttribute('href')])).toEqual([['A', '/places'], ['A', '/articles']]);
    });

    test('does not duplicate navigation while the current dirty check is pending', async () => {
        let finish;
        mocks.open.mockReturnValue(new Promise(resolve => { finish = resolve; }));
        const control = mount();
        buttons(control)[1].click();buttons(control)[1].click();
        expect(mocks.open).toHaveBeenCalledTimes(1);
        expect(control.element.getAttribute('aria-busy')).toBe('true');
        finish({ abort: true });await Promise.resolve();
        buttons(control)[1].click();
        expect(mocks.open).toHaveBeenCalledTimes(2);
    });

    test('every ordinary click stays in the application, also while an earlier one is opening', () => {
        mocks.open.mockReturnValue(new Promise(() => {}));
        const control = mount();
        const press = () => {
            const event = new MouseEvent('click', { bubbles: true, cancelable: true });
            buttons(control)[1].dispatchEvent(event);
            return event.defaultPrevented;
        };
        // Without preventDefault the second press would load the whole page.
        expect([press(), press()]).toEqual([true, true]);
        expect(mocks.open).toHaveBeenCalledTimes(1);
    });

    test.each(['ctrlKey', 'metaKey', 'shiftKey', 'altKey'])('a press with %s is left to the browser', modifier => {
        const control = mount();
        const event = new MouseEvent('click', { bubbles: true, cancelable: true, [modifier]: true });
        buttons(control)[1].dispatchEvent(event);
        expect(event.defaultPrevented).toBe(false);
        expect(mocks.open).not.toHaveBeenCalled();
    });

    test('handles empty snapshots and uses safe text and metadata icon fallback', () => {
        mocks.snapshot = Object.freeze([]);
        const control = mount();expect(control.element.hidden).toBe(true);
        publish([tab('unknown', { text: '<img src=x onerror=alert(1)>', iconKey: '../bad.svg' })]);
        expect(control.element.hidden).toBe(false);
        expect(buttons(control)[0].textContent).toBe('<img src=x onerror=alert(1)>');
        expect(control.element.querySelector('img')).toBeNull();
        expect(control.element.querySelector('[data-symbol-key]').dataset.symbolKey).toBe('table');
        publish([]);expect(control.element.hidden).toBe(true);
    });

    test('destroy unsubscribes, disconnects language observation and ignores late updates/clicks', async () => {
        const control = mount();
        const oldButton = buttons(control)[1];
        control.destroy();control.destroy();
        expect(mocks.unsubscribe).toHaveBeenCalledTimes(1);
        expect(mocks.listeners.size).toBe(0);
        publish([tab('new')]);
        document.documentElement.lang = 'en';await Promise.resolve();
        oldButton.click();
        expect(oldButton.textContent).toBe('Artikkelit');
        expect(mocks.open).not.toHaveBeenCalled();
        expect(control.element.isConnected).toBe(false);
    });
});

// #176: the dataset bar caps the tabs' column at this width when article buttons share the row.
test('publishes the tabs\' full width on their row, Home included, with one spare pixel', async () => {
    const row = document.createElement('div');
    document.body.append(row);
    const control = createHeroDatasetTabs('places');
    controls.push(control);
    row.append(control.element);
    const home = document.createElement('a');
    home.className = 'top-nav-home-button';
    control.element.prepend(home);
    vi.spyOn(control.element, 'clientWidth', 'get').mockReturnValue(500);
    vi.spyOn(home, 'getBoundingClientRect').mockReturnValue({ width: 44 });
    for (const link of control.element.querySelectorAll('.hero-dataset-tabs__button')) {
        vi.spyOn(link, 'getBoundingClientRect').mockReturnValue({ width: 100.4 });
    }
    window.dispatchEvent(new Event('resize'));
    await new Promise(resolve => requestAnimationFrame(resolve));
    // 44 + 2 × 100.4 + 2 gaps of 0 = 244.8, rounded up, plus one.
    expect(row.style.getPropertyValue('--hero-dataset-tabs-natural')).toBe('246px');
});
