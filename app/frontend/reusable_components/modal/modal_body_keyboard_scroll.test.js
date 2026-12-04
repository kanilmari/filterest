// @vitest-environment jsdom
// modal_body_keyboard_scroll.test.js
// Proves a dialog's sheet is a named tab stop exactly while its content scrolls.
// Between the shared modal builder and keyboard-only readers of long texts.
// Guards the Fintravel finding: the privacy notice could not be scrolled from the keyboard.
import { afterEach, expect, test, vi } from 'vitest';
import { keepScrollableModalBodyKeyboardReachable } from './modal_body_keyboard_scroll.js';

function sheet(scrollHeight, clientHeight) {
    const body = document.createElement('div');
    Object.defineProperty(body, 'scrollHeight', { configurable: true, get: () => scrollHeight });
    Object.defineProperty(body, 'clientHeight', { configurable: true, get: () => clientHeight });
    document.body.appendChild(body);
    return body;
}

afterEach(() => {
    document.body.replaceChildren();
    vi.unstubAllGlobals();
});

test('a scrolling sheet becomes a region named by the dialog title and joins the tab order', () => {
    const body = sheet(1200, 400);
    keepScrollableModalBodyKeyboardReachable(body, 'custom_modal_title', 'Dialog');
    expect(body.tabIndex).toBe(0);
    expect(body.getAttribute('role')).toBe('region');
    expect(body.getAttribute('aria-labelledby')).toBe('custom_modal_title');
});

test('an untitled scrolling sheet carries the dialog label itself', () => {
    const body = sheet(1200, 400);
    keepScrollableModalBodyKeyboardReachable(body, '', 'Tietosuoja');
    expect(body.getAttribute('aria-label')).toBe('Tietosuoja');
});

test('a sheet that fits adds no tab stop, and loses it again when its content shrinks', () => {
    let height = 300;
    const body = sheet(0, 400);
    Object.defineProperty(body, 'scrollHeight', { configurable: true, get: () => height });
    const watcher = keepScrollableModalBodyKeyboardReachable(body, 'custom_modal_title', 'Dialog');
    expect(body.hasAttribute('tabindex')).toBe(false);
    height = 900;
    watcher.sync();
    expect(body.tabIndex).toBe(0);
    height = 300;
    watcher.sync();
    expect(body.hasAttribute('tabindex')).toBe(false);
    expect(body.hasAttribute('role')).toBe(false);
});

test('late content is watched until release', () => {
    const observed = [];
    const disconnect = vi.fn();
    vi.stubGlobal('ResizeObserver', class {
        observe(element) { observed.push(element); }
        disconnect() { disconnect(); }
    });
    const body = sheet(100, 400);
    body.appendChild(document.createElement('p'));
    const watcher = keepScrollableModalBodyKeyboardReachable(body, 'custom_modal_title', 'Dialog');
    expect(observed).toEqual([body, body.firstElementChild]);
    watcher.release();
    expect(disconnect).toHaveBeenCalledTimes(1);
});
