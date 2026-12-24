// card_heading_fitter.test.js
// Exercise heading layout changes on mounted result cards.
// Model field overflow independently of the selected symbol.
// Guard font fitting and layout-based visibility across resizes and edits.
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
    const geometry = { width: 300, overflow: false };
    for (const node of titles) {
        Object.defineProperty(node, 'clientWidth', { get: () => geometry.width });
        Object.defineProperties(node.firstChild, {
            clientWidth: { get: () => geometry.width },
            clientHeight: { value: 20 },
            scrollHeight: { get: () => geometry.overflow ? 120 : 20 },
        });
    }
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
    expect(titles.map(node => node.dataset.headingIcon)).toEqual(['off', 'off']);
});

test('multi-line layout suppresses even a short title while fonts still refit', async () => {
    const { refresh, title, geometry } = fixture();
    const range = vi.spyOn(document, 'createRange');
    const font = () => title.style.getPropertyValue('--card-heading-font-size');
    refresh(single, true);
    expect(title.dataset.headingIcon).toBe('shown');
    refresh(multi, true);
    expect(title.dataset.headingIcon).toBe('off');
    frames.shift()();
    expect(font()).toBe('1.6rem');
    for (const width of [150, 260, 110]) {
        geometry.width = width;
        resize([{ target: title, contentRect: { width } }]);
        frames.shift()();
        expect(title.dataset.headingIcon).toBe('off');
        resize([{ target: title, contentRect: { width } }]);
        expect(frames).toHaveLength(0);
    }
    geometry.overflow = true;
    title.firstChild.textContent = 'A longer title';
    await Promise.resolve();
    frames.shift()();
    expect(font()).toBe('1.1rem');
    expect(title.dataset.headingIcon).toBe('off');
    expect(range).not.toHaveBeenCalled();
    refresh(single, true);
    expect(font()).toBe('');
    expect(title.dataset.headingIcon).toBe('shown');
});
