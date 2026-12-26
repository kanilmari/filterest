// drawer_swipe.test.js
// Unit-tests the reusable drawer swipe library against plain DOM fixtures.
// Supplies the owner callbacks (hidden state, toggle, opener) as test doubles.
// Keeps the library free of core_components imports; owner integration lives beside the menu owner.
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { bindDrawerSwipe } from './drawer_swipe.js';

let lifecycle;

beforeEach(() => {
    vi.stubGlobal('PointerEvent', MouseEvent);
    document.body.innerHTML = '';
    lifecycle = new AbortController();
});
afterEach(() => {
    lifecycle.abort();
    vi.unstubAllGlobals();
    vi.useRealTimers();
    document.body.innerHTML = '';
});

/** Builds a detached drawer with its own opener; the owner state is a plain boolean. */
function mountDrawer({ edge = 'right', hidden = true, width = 300, delegated = false } = {}) {
    const panel = document.createElement('aside');
    panel.innerHTML = '<div class="body">text</div><input type="range"><span contenteditable="true"></span>';
    panel.getBoundingClientRect = () => ({ width });
    const opener = document.createElement('button');
    const other = document.createElement('button');
    other.className = 'other';
    document.body.append(panel, opener, other);
    const state = { hidden };
    const toggle = vi.fn(() => { state.hidden = !state.hidden; });
    bindDrawerSwipe({
        panel, edge, toggle, signal: lifecycle.signal,
        isHidden: () => state.hidden,
        ...(delegated ? { openerSelector: 'button:not(.other)' } : { opener }),
    });
    return { panel, opener, other, state, toggle, outward: edge === 'right' ? 1 : -1 };
}

function pointer(target, type, x, y = 0, pointerType = 'touch', extra = {}) {
    target.dispatchEvent(Object.assign(new MouseEvent('pointer' + type, {
        bubbles: true, cancelable: true, clientX: x, clientY: y,
    }), { pointerType, pointerId: 7, isPrimary: true, ...extra }));
}

function drag(target, dx, dy = 0, type = 'touch') {
    pointer(target, 'down', 0, 0, type);
    pointer(target, 'move', dx, dy, type);
    pointer(target, 'up', dx, dy, type);
}

function offset(panel) {
    return panel.style.getPropertyValue('--drawer-swipe-x');
}

function expectClean(panel) {
    expect(panel.classList.contains('drawer-swiping')).toBe(false);
    expect(offset(panel)).toBe('');
}

for (const edge of ['right', 'left']) {
    test(edge + ' edge opens inward past the threshold and closes outward past it', () => {
        const { panel, opener, state, toggle, outward } = mountDrawer({ edge });
        const inward = -outward;
        pointer(opener, 'down', 0);
        pointer(opener, 'move', inward * 7);
        expectClean(panel);
        pointer(opener, 'move', inward * 75);
        expect(panel.classList.contains('drawer-swiping')).toBe(true);
        expect(offset(panel)).toBe(outward * 225 + 'px');
        expect(toggle).not.toHaveBeenCalled();
        pointer(opener, 'move', inward * 400);
        expect(offset(panel)).toBe('0px');
        pointer(opener, 'up', inward * 400);
        expect(toggle).toHaveBeenCalledTimes(1);
        expect(state.hidden).toBe(false);
        expectClean(panel);

        drag(panel, outward * 25);
        expect(toggle).toHaveBeenCalledTimes(1);
        expectClean(panel);
        drag(panel, outward * 64);
        expect(toggle).toHaveBeenCalledTimes(2);
        expect(state.hidden).toBe(true);
    });

    test(edge + ' edge ignores mouse drags, the wrong direction and vertical starts', () => {
        const { panel, opener, toggle, outward } = mountDrawer({ edge });
        const inward = -outward;
        drag(opener, inward * 90, 0, 'mouse');
        drag(opener, outward * 90);
        expect(toggle).not.toHaveBeenCalled();
        pointer(opener, 'down', 0);
        pointer(opener, 'move', inward * 12, 40);
        pointer(opener, 'move', inward * 120, 45);
        expectClean(panel);
        pointer(opener, 'up', inward * 120, 45);
        expect(toggle).not.toHaveBeenCalled();
    });
}

test('a short panel commits at thirty percent of its width', () => {
    const { opener, state } = mountDrawer({ width: 180 });
    drag(opener, -53);
    expect(state.hidden).toBe(true);
    drag(opener, -54);
    expect(state.hidden).toBe(false);
});

test('pen input is accepted and a non-primary pointer is ignored', () => {
    const { opener, state } = mountDrawer();
    drag(opener, -90, 0, 'pen');
    expect(state.hidden).toBe(false);
    state.hidden = true;
    pointer(opener, 'down', 0, 0, 'touch', { isPrimary: false });
    pointer(opener, 'move', -90);
    pointer(opener, 'up', -90);
    expect(state.hidden).toBe(true);
});

test('opening starts only on the opener, including a delegated opener selector', () => {
    const direct = mountDrawer();
    drag(direct.panel.querySelector('.body'), -90);
    drag(document.body, -90);
    expect(direct.toggle).not.toHaveBeenCalled();

    const delegated = mountDrawer({ delegated: true });
    drag(delegated.other, -90);
    expect(delegated.toggle).not.toHaveBeenCalled();
    drag(delegated.opener, -90);
    expect(delegated.state.hidden).toBe(false);
});

test('editing and slider controls inside an open panel keep their horizontal drag', () => {
    const { panel, toggle } = mountDrawer({ hidden: false });
    for (const control of [panel.querySelector('input'), panel.querySelector('[contenteditable]')]) {
        drag(control, 100);
    }
    expect(toggle).not.toHaveBeenCalled();
    drag(panel.querySelector('.body'), 100);
    expect(toggle).toHaveBeenCalledTimes(1);
});

test('cancel, blur, resize, a second pointer and the owner signal release an active preview', () => {
    const { panel, opener, toggle } = mountDrawer();
    const startPreview = () => {
        pointer(opener, 'down', 0);
        pointer(opener, 'move', -100);
        expect(panel.classList.contains('drawer-swiping')).toBe(true);
    };
    startPreview();
    pointer(opener, 'cancel', -100);
    expectClean(panel);
    startPreview();
    window.dispatchEvent(new Event('blur'));
    expectClean(panel);
    startPreview();
    window.dispatchEvent(new Event('resize'));
    expectClean(panel);
    startPreview();
    window.dispatchEvent(Object.assign(new MouseEvent('pointerdown'), { pointerId: 8, isPrimary: false }));
    expectClean(panel);
    pointer(opener, 'up', -100);
    startPreview();
    lifecycle.abort();
    expectClean(panel);
    expect(toggle).not.toHaveBeenCalled();
});

test('a hidden or detached panel does not start a gesture', () => {
    const { panel, toggle } = mountDrawer({ hidden: false });
    panel.hidden = true;
    drag(panel, 100);
    panel.hidden = false;
    panel.remove();
    drag(panel, 100);
    expect(toggle).not.toHaveBeenCalled();
});

test('the trailing compatibility click is swallowed but keyboard activation still passes', () => {
    const { opener, state } = mountDrawer();
    const clicks = vi.fn();
    opener.addEventListener('click', clicks);
    drag(opener, -90);
    expect(state.hidden).toBe(false);
    opener.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 }));
    expect(clicks).not.toHaveBeenCalled();

    state.hidden = true;
    drag(opener, -90);
    opener.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 0 }));
    expect(clicks).toHaveBeenCalledTimes(1);
});

test('a fresh press clears the trailing click guard', () => {
    const { opener } = mountDrawer();
    const clicks = vi.fn();
    opener.addEventListener('click', clicks);
    drag(opener, -90);
    pointer(opener, 'down', 0);
    pointer(opener, 'up', 0);
    opener.dispatchEvent(new MouseEvent('click', { bubbles: true, detail: 1 }));
    expect(clicks).toHaveBeenCalledTimes(1);
});

test('without PointerEvent the touch fallback previews, cancels and commits', () => {
    vi.stubGlobal('PointerEvent', undefined);
    const { panel, opener, state } = mountDrawer({ edge: 'left' });
    function touch(type, clientX, count = 1) {
        const point = { identifier: 1, clientX, clientY: 0 };
        opener.dispatchEvent(Object.assign(new Event(type, { bubbles: true, cancelable: true }), {
            touches: Array.from({ length: count }, () => point), changedTouches: [point],
        }));
    }
    touch('touchstart', 0);
    touch('touchmove', 100);
    expect(panel.classList.contains('drawer-swiping')).toBe(true);
    touch('touchcancel', 100);
    expectClean(panel);
    expect(state.hidden).toBe(true);
    touch('touchstart', 0);
    touch('touchmove', 100, 2);
    expectClean(panel);
    touch('touchstart', 0);
    touch('touchmove', 90);
    touch('touchend', 90);
    expect(state.hidden).toBe(false);
});
