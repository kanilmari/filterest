// Exercise the lifecycle and real fitting pass with deterministic browser geometry.
import { afterEach, expect, test, vi } from 'vitest';
import { bindCardHeading } from './card_heading_fitter.js';
import { disposeCardResources } from './card_resource_lifecycle.js';

const multi = 'beside_image_multi_line';
const single = 'full_width_single_line';
let resize;
const frames = [];
afterEach(() => {
    disposeCardResources(document.body.firstChild);
    document.body.replaceChildren();
    frames.length = 0;
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
});

function fixture(count = 1) {
    vi.stubGlobal('requestAnimationFrame', callback => frames.push(callback));
    vi.stubGlobal('ResizeObserver', class {
        constructor(callback) { resize = callback; }
        observe() {}
        unobserve() {}
    });
    const card = document.body.appendChild(document.createElement('div'));
    card.className = 'card card--modern';
    const block = card.appendChild(document.createElement('div'));
    block.innerHTML = '<div class="card_header"><span class="header_value" style="line-height:20px">Title</span></div>'.repeat(count);
    const titles = [...block.children];
    const title = titles[0];
    const geometry = { lines: 1, width: 300, text: 120 };
    for (const node of titles) {
        Object.defineProperty(node, 'clientWidth', { get: () => geometry.width });
        const field = node.firstChild;
        Object.defineProperties(field, {
            clientWidth: { get: () => geometry.width - (node.dataset.headingIcon === 'shown' ? 50 : 0) },
            clientHeight: { get: () => geometry.lines * 20 },
        });
    }
    vi.spyOn(document, 'createRange').mockImplementation(() => ({
        selectNodeContents() {},
        getClientRects: () => Array.from({ length: Math.max(geometry.lines, Math.ceil(geometry.text / title.firstChild.clientWidth)) },
            (_, line) => ({ top: line * 20, width: 100 })),
    }));
    bindCardHeading(card, block);
    card.dispatchEvent(new Event('easelect:card-mounted'));
    return { titles, title, geometry, refresh: card._refreshHeading };
}

test('disabled in either layout and immediate for an enabled single-line title', () => {
    const { refresh, title } = fixture();
    refresh(single);
    expect(title.dataset.headingIcon).toBe('off');
    refresh(single, true);
    expect(title.dataset.headingIcon).toBe('shown');
    expect(frames).toHaveLength(0);
    refresh(multi);
    frames.shift()();
    expect(title.dataset.headingIcon).toBe('off');
});

test.each([single, multi])('multiple title rows suppress every symbol in %s', layout => {
    const { refresh, titles } = fixture(2);
    refresh(layout, true);
    if (layout === multi) frames.shift()();
    expect(titles.map(node => node.dataset.headingIcon)).toEqual(['multiline', 'multiline']);
});

test('wraps hide the icon, including a title that only fits without the icon column', () => {
    const { refresh, title, geometry } = fixture();
    geometry.lines = 3;
    refresh(multi, true);
    frames.shift()();
    expect(title.dataset.headingIcon).toBe('multiline');
    geometry.lines = 1;
    geometry.width = 150;
    resize([{ target: title, contentRect: { width: geometry.width } }]);
    frames.shift()();
    expect(title.dataset.headingIcon).toBe('multiline');
    geometry.width = 260;
    resize([{ target: title, contentRect: { width: geometry.width } }]);
    frames.shift()();
    expect(title.dataset.headingIcon).toBe('shown');
    const writes = vi.spyOn(title.style, 'setProperty');
    geometry.width = 110;
    resize([{ target: title, contentRect: { width: geometry.width } }]);
    frames.shift()();
    expect(title.dataset.headingIcon).toBe('multiline');
    expect(writes).toHaveBeenCalledTimes(2);
    resize([{ target: title, contentRect: { width: geometry.width } }]);
    expect(frames).toHaveLength(0);
});

test('editing a mounted title and disabling the setting recheck the same header', async () => {
    const { refresh, title, geometry } = fixture();
    refresh(multi, true);
    frames.shift()();
    expect(title.dataset.headingIcon).toBe('shown');
    geometry.lines = 2;
    title.firstChild.textContent = 'A longer title';
    await Promise.resolve();
    frames.shift()();
    expect(title.dataset.headingIcon).toBe('multiline');
    refresh(multi, false);
    geometry.lines = 1;
    frames.shift()();
    expect(title.dataset.headingIcon).toBe('off');
});
