// @vitest-environment jsdom
// scroll_passthrough.test.js
// Verifies wheel forwarding from fixed panels to the main content, and the split
// menu's rule: a wheel over its fixed controls row moves its scrolling region.
import { beforeEach, describe, expect, test, vi } from 'vitest';
import { setupScrollPassthrough } from './scroll_passthrough.js';

function setHeights(element, scrollHeight, clientHeight) {
    Object.defineProperty(element, 'scrollHeight', { value: scrollHeight, configurable: true });
    Object.defineProperty(element, 'clientHeight', { value: clientHeight, configurable: true });
}

function wheel(target, init = {}) {
    const event = new WheelEvent('wheel', { deltaY: 90, deltaX: 3, bubbles: true, cancelable: true, ...init });
    target.dispatchEvent(event);
    return event;
}

let panel, row, region, item, content;

beforeEach(() => {
    document.body.innerHTML = '<div id="panel"><div id="row"><button id="rowButton"></button></div>'
        + '<div id="region"><div id="item"><button id="itemButton"></button></div></div></div>'
        + '<div id="content"></div>';
    panel = document.getElementById('panel');
    row = document.getElementById('row');
    region = document.getElementById('region');
    item = document.getElementById('item');
    content = document.getElementById('content');
    content.scrollBy = vi.fn();
    region.scrollBy = vi.fn();
});

describe('a whole-panel scroller (default host)', () => {
    test('forwards the wheel to the content while the panel fits', () => {
        setupScrollPassthrough(panel, { getScrollTarget: () => content });
        const event = wheel(document.getElementById('itemButton'));
        expect(event.defaultPrevented).toBe(true);
        expect(content.scrollBy).toHaveBeenCalledWith({ top: 90, left: 3 });
    });

    test('leaves native scrolling to a panel that can scroll, and to an inner scrollable', () => {
        setupScrollPassthrough(panel, { getScrollTarget: () => content });
        item.style.overflowY = 'auto';
        setHeights(item, 300, 100);
        expect(wheel(document.getElementById('itemButton')).defaultPrevented).toBe(false);
        setHeights(panel, 1000, 400);
        expect(wheel(row).defaultPrevented).toBe(false);
        expect(content.scrollBy).not.toHaveBeenCalled();
    });

    test('does nothing while the guard says pass-through is off', () => {
        setupScrollPassthrough(panel, { getScrollTarget: () => content, isActive: () => false });
        expect(wheel(row).defaultPrevented).toBe(false);
        expect(content.scrollBy).not.toHaveBeenCalled();
    });
});

describe('a split panel (the menu: fixed controls row, scrolling region)', () => {
    test('a wheel over the fixed row moves a region that can scroll, even with pass-through off', () => {
        setHeights(region, 1000, 400);
        setupScrollPassthrough(panel, { getScrollTarget: () => content, isActive: () => false, scrollHost: region });
        const event = wheel(document.getElementById('rowButton'));
        expect(event.defaultPrevented).toBe(true);
        expect(region.scrollBy).toHaveBeenCalledWith({ top: 90 });
        expect(content.scrollBy).not.toHaveBeenCalled();
    });

    test('a wheel inside a region that can scroll stays native', () => {
        setHeights(region, 1000, 400);
        setupScrollPassthrough(panel, { getScrollTarget: () => content, scrollHost: region });
        expect(wheel(document.getElementById('itemButton')).defaultPrevented).toBe(false);
        expect(region.scrollBy).not.toHaveBeenCalled();
        expect(content.scrollBy).not.toHaveBeenCalled();
    });

    test("the region's capacity, not the clipped outer panel's, decides pass-through", () => {
        // The outer menu clips exactly; its own heights never show overflow.
        setHeights(panel, 400, 400);
        setupScrollPassthrough(panel, { getScrollTarget: () => content, scrollHost: region });
        setHeights(region, 1000, 330);
        expect(wheel(document.getElementById('itemButton')).defaultPrevented).toBe(false);
        setHeights(region, 330, 330);
        const event = wheel(document.getElementById('rowButton'));
        expect(event.defaultPrevented).toBe(true);
        expect(content.scrollBy).toHaveBeenCalledWith({ top: 90, left: 3 });
        expect(region.scrollBy).not.toHaveBeenCalled();
    });

    test('line and page wheel units over the row become pixels, as native scrolling would read them', () => {
        setHeights(region, 1000, 400);
        region.style.fontSize = '20px';
        region.style.lineHeight = '30px';
        setupScrollPassthrough(panel, { getScrollTarget: () => content, scrollHost: region });
        wheel(row, { deltaY: 3, deltaMode: 1 });
        expect(region.scrollBy).toHaveBeenLastCalledWith({ top: 90 });
        region.style.lineHeight = 'normal';
        wheel(row, { deltaY: 3, deltaMode: 1 });
        expect(region.scrollBy).toHaveBeenLastCalledWith({ top: 72 });
        wheel(row, { deltaY: -1, deltaMode: 2 });
        expect(region.scrollBy).toHaveBeenLastCalledWith({ top: -400 });
    });

    test('ctrl+wheel over the row stays the browser zoom', () => {
        setHeights(region, 1000, 400);
        setupScrollPassthrough(panel, { getScrollTarget: () => content, isActive: () => false, scrollHost: region });
        expect(wheel(row, { ctrlKey: true }).defaultPrevented).toBe(false);
        expect(region.scrollBy).not.toHaveBeenCalled();
    });
});
