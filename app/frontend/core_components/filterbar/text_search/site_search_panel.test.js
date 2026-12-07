// @vitest-environment jsdom
// site_search_panel.test.js
// Proves the shared results panel's lifecycle apart from its Home and dataset owners (K101).
// Connects one field, the mocked Home runner and document-level dismissal listeners.
// Owner behaviour is covered by the Home desktop and dataset top-bar controller tests.
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

const mocks = vi.hoisted(() => ({ create: vi.fn(), destroy: vi.fn() }));
vi.mock('../../front_page/front_page_search_runner.js', () => ({ createFrontPageSearchRunner: mocks.create }));
vi.mock('../../lang/translation_handler.js', () => ({ getTranslationForKey: key => ({
    front_page_search_title: 'Haku', front_page_search_close: 'Sulje haku',
}[key] || key) }));
import { createSiteSearchPanel, hasSiteSearchQuery } from './site_search_panel.js';

let input;
let anchor;
let onClose;
beforeEach(() => {
    document.body.innerHTML = '<div class="row"><input></div><button class="elsewhere">Elsewhere</button>';
    input = document.querySelector('input');
    anchor = document.querySelector('.row');
    anchor.getBoundingClientRect = () => ({ left: 700, right: 1000, top: 10, bottom: 54 });
    onClose = vi.fn();
    mocks.create.mockReset().mockReturnValue({ destroy: mocks.destroy });
    mocks.destroy.mockClear();
    Object.defineProperty(window, 'innerWidth', { value: 1280, configurable: true });
    Object.defineProperty(window, 'innerHeight', { value: 800, configurable: true });
});
afterEach(() => document.body.replaceChildren());

function create(options = {}) {
    return createSiteSearchPanel({
        input, id: 'demo-panel', getAnchor: () => anchor,
        getBounds: () => ({ left: 0, right: 1280 }), onClose, ...options,
    });
}

test('the floating panel is a labelled nonmodal dialog with one runner, removed with its listeners', () => {
    const panel = create();
    expect(input.getAttribute('aria-controls')).toBe('demo-panel');
    expect(input.getAttribute('aria-expanded')).toBe('false');
    panel.open();
    panel.open();
    const element = document.getElementById('demo-panel');
    expect(mocks.create).toHaveBeenCalledOnce();
    expect(element.getAttribute('role')).toBe('dialog');
    expect(element.getAttribute('aria-modal')).toBe('false');
    expect(element.getAttribute('aria-label')).toBe('Haku');
    expect(element.querySelector('.site-search-panel__close').getAttribute('aria-label')).toBe('Sulje haku');
    expect(element.querySelector('.site-search-results [role="status"]')).not.toBeNull();
    expect(input.getAttribute('aria-expanded')).toBe('true');
    // End alignment: right edge on the field's right edge, 8 px below it.
    expect(element.style).toMatchObject({ width: '640px', left: '360px', top: '62px' });
    element.querySelector('.site-search-panel__close').click();
    expect(document.getElementById('demo-panel')).toBeNull();
    expect(mocks.destroy).toHaveBeenCalledOnce();
    expect(onClose).toHaveBeenCalledWith(true, 'dismiss');
    expect(input.getAttribute('aria-expanded')).toBe('false');
    // Disposed listeners: a later Escape no longer reaches a closed panel.
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    expect(onClose).toHaveBeenCalledOnce();
});

test('the sheet spans the viewport under the bar and its backdrop follows the outside-click choice', () => {
    const panel = create({ isSheet: () => true, getSheetTop: () => 48, restoreOnOutsideClick: false });
    panel.open();
    const element = panel.element;
    expect(element.classList.contains('site-search-panel--sheet')).toBe(true);
    expect(element.style).toMatchObject({ left: '0px', top: '48px', width: '1280px', height: '752px' });
    element.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    expect(panel.isOpen()).toBe(false);
    expect(onClose).toHaveBeenCalledWith(false, 'dismiss');
});

test('outside clicks restore the trigger only when the owner asks; owner controls count as inside', () => {
    const elsewhere = document.querySelector('.elsewhere');
    const panel = create({ contains: target => anchor.contains(target) });
    panel.open();
    input.click();
    expect(panel.isOpen()).toBe(true);
    elsewhere.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    elsewhere.click();
    expect(panel.isOpen()).toBe(false);
    expect(onClose).toHaveBeenLastCalledWith(true, 'dismiss');
    const quiet = create({ restoreOnOutsideClick: false });
    quiet.open();
    elsewhere.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
    elsewhere.click();
    expect(onClose).toHaveBeenLastCalledWith(false, 'dismiss');
});

test('two characters, not one or white space, make a query', () => {
    input.value = ' a ';
    expect(hasSiteSearchQuery(input)).toBe(false);
    input.value = 'ab';
    expect(hasSiteSearchQuery(input)).toBe(true);
});
