// @vitest-environment jsdom
// Exercises the frosted bars' wide-screen picture layer: reading the displayed dataset's picture,
// publishing it on the shell, and following view changes only while the look is frosted.
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';
import { BAR_BACKDROP_ATTRIBUTE, followBarBackdrop, syncBarBackdrop } from './bar_surface_backdrop.js';
import { resolveViewPresentationBackdrop } from '../navigation/main_tabs/view_presentation_media_resolver.js';

const picture = { image: 'url("https://example.test/a.png")', position: '50% 0%', opacity: '0.2' };
const PROPERTIES = ['--bar-backdrop-image', '--bar-backdrop-position', '--bar-backdrop-opacity'];

function shell() {
    const content = document.body.appendChild(document.createElement('div'));
    content.className = 'body_content';
    return content;
}

function datasetView(hidden = false) {
    const view = document.body.appendChild(document.createElement('div'));
    view.className = hidden ? 'content_div hidden' : 'content_div';
    const area = view.appendChild(document.createElement('div'));
    area.className = 'tab-content-area tab-content-area--has-dataset-background';
    return area;
}

// jsdom does not compute pseudo-elements; the view's own CSS decides these values in a browser.
const layers = (values) => (element, pseudo) => ({ ...getComputedStyle(element), ...values[pseudo] });

beforeEach(() => document.body.replaceChildren());
afterEach(() => { followBarBackdrop(false); vi.unstubAllGlobals(); });

describe('reading the displayed picture', () => {
    test('a dataset view gives its background layer\'s picture, position and strength', () => {
        datasetView();
        const computed = layers({ '::before': { backgroundImage: picture.image, backgroundPosition: '50% 0%', opacity: '0.2' } });
        expect(resolveViewPresentationBackdrop(computed)).toEqual(picture);
    });

    test('a hidden dataset view, a missing picture or a zero strength gives nothing', () => {
        datasetView(true);
        const visible = layers({ '::before': { backgroundImage: picture.image, opacity: '0.2' } });
        expect(resolveViewPresentationBackdrop(visible)).toBeNull();
        document.body.replaceChildren();
        datasetView();
        expect(resolveViewPresentationBackdrop(layers({ '::before': { backgroundImage: 'none', opacity: '0.2' } }))).toBeNull();
        expect(resolveViewPresentationBackdrop(layers({ '::before': { backgroundImage: picture.image, opacity: '0' } }))).toBeNull();
    });

    test('a shown Home gives nothing: its own picture or video reaches beneath the docked menu (#189)', () => {
        datasetView();
        const computed = layers({ '::before': { backgroundImage: picture.image, backgroundPosition: '50% 0%', opacity: '0.2' } });
        const home = document.body.appendChild(document.createElement('div'));
        home.id = 'front_page_container';
        home.appendChild(document.createElement('div')).className = 'front-page-background';
        expect(resolveViewPresentationBackdrop(computed)).toBeNull();
        home.classList.add('hidden');
        expect(resolveViewPresentationBackdrop(computed)).toEqual(picture);
    });
});

describe('publishing on the shell', () => {
    test('a picture sets the layer\'s values and marks the shell; nothing clears both', () => {
        const target = shell();
        expect(syncBarBackdrop(target, () => picture)).toBe(picture);
        expect(target.hasAttribute(BAR_BACKDROP_ATTRIBUTE)).toBe(true);
        expect(target.style.getPropertyValue('--bar-backdrop-image')).toBe(picture.image);
        expect(target.style.getPropertyValue('--bar-backdrop-opacity')).toBe('0.2');
        syncBarBackdrop(target, () => null);
        expect(target.hasAttribute(BAR_BACKDROP_ATTRIBUTE)).toBe(false);
        for (const property of PROPERTIES) expect(target.style.getPropertyValue(property)).toBe('');
    });

    test('follows a view change while frosted, and turning it off removes the layer', async () => {
        vi.stubGlobal('requestAnimationFrame', (callback) => setTimeout(callback, 0));
        vi.stubGlobal('cancelAnimationFrame', (id) => clearTimeout(id));
        const target = shell();
        const area = datasetView();
        const resolve = vi.fn(() => (area.closest('.content_div').classList.contains('hidden') ? null : picture));
        followBarBackdrop(true, resolve);
        await vi.waitFor(() => expect(target.hasAttribute(BAR_BACKDROP_ATTRIBUTE)).toBe(true));
        area.closest('.content_div').classList.add('hidden');
        await vi.waitFor(() => expect(target.hasAttribute(BAR_BACKDROP_ATTRIBUTE)).toBe(false));
        area.closest('.content_div').classList.remove('hidden');
        await vi.waitFor(() => expect(target.hasAttribute(BAR_BACKDROP_ATTRIBUTE)).toBe(true));
        followBarBackdrop(false);
        expect(target.hasAttribute(BAR_BACKDROP_ATTRIBUTE)).toBe(false);
        const calls = resolve.mock.calls.length;
        area.closest('.content_div').classList.add('hidden');
        await new Promise((done) => setTimeout(done, 5));
        expect(resolve.mock.calls.length).toBe(calls);
    });

    test('its own writes on the shell do not wake it again', async () => {
        vi.stubGlobal('requestAnimationFrame', (callback) => setTimeout(callback, 0));
        vi.stubGlobal('cancelAnimationFrame', (id) => clearTimeout(id));
        shell();
        const resolve = vi.fn(() => picture);
        followBarBackdrop(true, resolve);
        await vi.waitFor(() => expect(resolve).toHaveBeenCalledTimes(1));
        await new Promise((done) => setTimeout(done, 10));
        expect(resolve).toHaveBeenCalledTimes(1);
    });
});
