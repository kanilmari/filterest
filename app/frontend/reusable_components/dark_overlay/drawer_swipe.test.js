// drawer_swipe.test.js
// Exercises real drawer owners with the filter bar builder's jsdom fixture.
// Keeps gesture previews separate from persisted choices and overlay order.
// Covers physical clicks, keyboard dismissal and cancellation across both edges.
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import {
    cleanupFilterBarBuilderTestDom, resetFilterBarBuilderTestDom,
} from '../../core_components/filterbar/filter_bar_builder_test_setup.js';

beforeEach(() => {
    resetFilterBarBuilderTestDom();
    vi.doUnmock('../../core_components/navigation/menu_button/navbar_visibility_handler.js');
    vi.doUnmock('../../core_components/filterbar/filterbar_engine/filterbar_visibility_handler.js');
    vi.doUnmock('../../core_components/filterbar/filterbar_visibility_memory.js');
    vi.doUnmock('../../core_components/filterbar/filterbar_visibility_resolver.js');
    vi.stubGlobal('innerWidth', 768);
    vi.stubGlobal('PointerEvent', MouseEvent);
    localStorage.clear();
    localStorage.setItem('demo_filterbar_visible', 'false');
    localStorage.setItem('navVisibleNarrow', 'false');
    vi.doMock('../../core_components/endpoints/endpoint_router.js', () => ({ endpoint_router: async () => ({}) }));
});
afterEach(() => {
    cleanupFilterBarBuilderTestDom();
    vi.unstubAllGlobals();
});

async function mount() {
    document.body.insertAdjacentHTML('beforeend', '<div id="tabs_container"></div>');
    const { initNavbar } = await import('../../core_components/navigation/menu_button/navbar_visibility_handler.js');
    initNavbar();
    const { create_filter_bar } = await import('../../core_components/filterbar/filter_bar_builder.js');
    const filter = create_filter_bar('demo', 'demo_uid', ['id'], { id: 'integer' }, 1, false, 'card');
    const menu = document.getElementById('navbar');
    for (const panel of [filter, menu]) panel.getBoundingClientRect = () => ({ width: 300 });
    return {
        filter: { panel: filter, toggle: document.querySelector('.filterbar-fixed-toggle'), key: 'demo_filterbar_visible', sign: -1 },
        menu: { panel: menu, toggle: document.querySelector('#showMenuButton'), key: 'navVisibleNarrow', sign: 1 },
        backdrop: document.querySelector('.mfo-overlay'),
    };
}

function pointer(target, type, x, y = 0, pointerType = 'touch') {
    target.dispatchEvent(Object.assign(new MouseEvent('pointer' + type, {
        bubbles: true, clientX: x, clientY: y,
    }), { pointerType, pointerId: 7, isPrimary: true }));
}

function drag(target, dx, dy = 0, type = 'touch') {
    pointer(target, 'down', 0, 0, type);
    pointer(target, 'move', dx, dy, type);
    pointer(target, 'up', dx, dy, type);
}

function expectClean(panel) {
    expect(panel.classList.contains('drawer-swiping')).toBe(false);
    expect(panel.style.getPropertyValue('--drawer-swipe-x')).toBe('');
    expect(panel.style.transform).toBe('');
    expect(panel.style.transition).toBe('');
}

for (const name of ['filter', 'menu']) {
    test(name + ' previews, clamps, snaps back and persists only committed drags', async () => {
        const drawers = await mount();
        const { panel, toggle, key, sign } = drawers[name];
        const visible = () => drawers.backdrop.classList.contains('mfo-overlay--visible');
        const click = () => toggle.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 }));
        pointer(toggle, 'down', 0);
        pointer(toggle, 'move', sign * 7);
        expectClean(panel);
        pointer(toggle, 'up', sign * 7);
        drag(toggle, sign * 30);
        click();
        expectClean(panel);
        expect(visible()).toBe(false);
        expect(localStorage.getItem(key)).toBe('false');
        pointer(toggle, 'down', 0);
        pointer(toggle, 'move', sign * 75);
        expect(panel.style.getPropertyValue('--drawer-swipe-x')).toBe(-sign * 225 + 'px');
        expect(visible()).toBe(false);
        pointer(toggle, 'move', sign * 400);
        expect(panel.style.getPropertyValue('--drawer-swipe-x')).toBe('0px');
        pointer(toggle, 'up', sign * 400);
        click();
        expectClean(panel);
        expect(visible()).toBe(true);
        expect(toggle.getAttribute('aria-expanded')).toBe('true');
        expect(localStorage.getItem(key)).toBe('true');
        drag(panel, -sign * 25);
        expectClean(panel);
        expect(visible()).toBe(true);
        drag(panel, -sign * 64);
        expect(visible()).toBe(false);
        expect(localStorage.getItem(key)).toBe('false');
        expect(toggle.getAttribute('aria-expanded')).toBe('false');
        drag(toggle, 2);
        click();
        expect(visible()).toBe(true);
    });

    test(name + ' ignores mouse, wrong direction and vertical starts, and restores after cancel', async () => {
        const { panel, toggle, sign } = (await mount())[name];
        drag(toggle, sign * 90, 0, 'mouse');
        drag(toggle, -sign * 90);
        expect(toggle.getAttribute('aria-expanded')).toBe('false');
        toggle.click();
        pointer(panel, 'down', 0);
        pointer(panel, 'move', -sign * 12, 40);
        pointer(panel, 'move', -sign * 120, 45);
        expectClean(panel);
        pointer(panel, 'up', -sign * 120, 45);
        pointer(panel, 'down', 0);
        pointer(panel, 'move', -sign * 90);
        expect(panel.classList.contains('drawer-swiping')).toBe(true);
        pointer(panel, 'cancel', -sign * 90);
        expectClean(panel);
        expect(toggle.getAttribute('aria-expanded')).toBe('true');
    });
}

test('editing and slider controls keep their horizontal input', async () => {
    const { filter } = await mount();
    filter.toggle.click();
    const controls = document.createElement('div');
    controls.innerHTML = '<input type="range"><input><textarea></textarea><select></select>' +
        '<span contenteditable="true"></span><span role="slider"></span>';
    filter.panel.append(controls);
    for (const control of controls.children) {
        drag(control, 100);
        expect(filter.toggle.getAttribute('aria-expanded')).toBe('true');
    }
});

test('hosted menu and filter share one backdrop and preserve Escape ordering', async () => {
    const { filter, menu, backdrop } = await mount();
    drag(document.querySelector('[data-navbar-menu-button="true"]'), 90, 0, 'pen');
    drag(filter.toggle, -90);
    expect(menu.toggle.getAttribute('aria-expanded')).toBe('true');
    expect(filter.toggle.getAttribute('aria-expanded')).toBe('true');
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    expect(filter.toggle.getAttribute('aria-expanded')).toBe('false');
    expect(backdrop.classList.contains('mfo-overlay--visible')).toBe(true);
    backdrop.click();
    expect(menu.toggle.getAttribute('aria-expanded')).toBe('false');
    expect(backdrop.classList.contains('mfo-overlay--visible')).toBe(false);
});

test('only the direct article index menu opener claims a swipe outside the drawers', async () => {
    const { menu } = await mount();
    const host = document.createElement('div');
    host.innerHTML = '<button class="row_article_page_topbar__menu"></button>';
    document.body.append(host);
    drag(document.body, 110);
    drag(host.firstChild, 110);
    expect(menu.toggle.getAttribute('aria-expanded')).toBe('false');
    host.className = 'public_articles_host';
    drag(host.firstChild, 110);
    expect(menu.toggle.getAttribute('aria-expanded')).toBe('true');
});

test('a short panel uses the proportional threshold and shares filter memory', async () => {
    const { filter } = await mount();
    filter.panel.getBoundingClientRect = () => ({ width: 180 });
    drag(filter.toggle, -54);
    expect(localStorage.getItem('filterbar_shared_visible:guest')).toBe('true');
    drag(filter.panel, 54);
    expect(localStorage.getItem('filterbar_shared_visible:guest')).toBe('false');
});

test('a second contact or a dataset teardown releases an active preview', async () => {
    const { filter } = await mount();
    pointer(filter.toggle, 'down', 0);
    pointer(filter.toggle, 'move', -100);
    window.dispatchEvent(Object.assign(new MouseEvent('pointerdown'), { pointerId: 8, isPrimary: false }));
    expectClean(filter.panel);
    pointer(filter.toggle, 'up', -100);
    expect(filter.toggle.getAttribute('aria-expanded')).toBe('false');
    pointer(filter.toggle, 'down', 0);
    pointer(filter.toggle, 'move', -100);
    filter.panel.destroy();
    expectClean(filter.panel);
});

test('touch fallback cancels an opening preview and allows a new drag', async () => {
    vi.stubGlobal('PointerEvent', undefined);
    const { menu } = await mount();
    function touch(type, clientX) {
        const point = { identifier: 1, clientX, clientY: 0 };
        menu.toggle.dispatchEvent(Object.assign(new Event(type, { bubbles: true }), {
            touches: [point], changedTouches: [point],
        }));
    }
    touch('touchstart', 0);
    touch('touchmove', 100);
    expect(menu.panel.classList.contains('drawer-swiping')).toBe(true);
    touch('touchcancel', 100);
    expectClean(menu.panel);
    expect(menu.toggle.getAttribute('aria-expanded')).toBe('false');
    touch('touchstart', 0);
    touch('touchmove', 90);
    touch('touchend', 90);
    expect(menu.toggle.getAttribute('aria-expanded')).toBe('true');
});
