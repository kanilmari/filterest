// @vitest-environment jsdom
// reading_hyphenation_near.test.js
// Proves when a container that waits for the screen is hyphenated, and when its text is left alone.
// Connects the engine and the app-wide MutationObserver to a stubbed IntersectionObserver.
// Keeps text that a reader is looking at, has found or has selected from being rewritten.
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

const word = 'tietojenkäsittelyjärjestelmä';
const observers = [];
let engine, main, list, reading, now;

/** Report a container's place to the observer that watches it; nothing happens when none does. */
function report(container, { near = true, top = 100, height = 400 } = {}) {
    const observer = observers.find(candidate => candidate.targets.has(container));
    observer?.callback([{ target: container, isIntersecting: near && height > 0,
        boundingClientRect: { top, bottom: top + height, height } }], observer);
    return Boolean(observer);
}
const offScreen = () => ({ top: window.innerHeight + 300 });
const marks = element => element.querySelectorAll('.reading-hyphen').length;
const settle = () => new Promise(resolve => setTimeout(resolve, 20));

function addCard(text = word) {
    const card = document.createElement('article');
    card.dataset.readingNear = '.list';
    card.innerHTML = `<div class="value">${text}</div>`;
    engine.setReadingLanguage(card.firstElementChild, 'fi', { limit: 300 });
    list.append(card);
    return card;
}

beforeEach(async () => {
    observers.length = 0;
    vi.stubGlobal('IntersectionObserver', class {
        constructor(callback, options) { Object.assign(this, { callback, options, targets: new Set() }); observers.push(this); }
        observe(target) { this.targets.add(target); }
        unobserve(target) { this.targets.delete(target); }
    });
    now = 1000;
    vi.spyOn(performance, 'now').mockImplementation(() => now);
    vi.resetModules();
    engine = await import('./reading_hyphenation.js');
    engine.setReadingHyphenation({ fi: true, en: false });
    main = document.createElement('main');
    main.innerHTML = '<section class="list"></section>';
    list = main.firstElementChild;
    document.body.append(main);
    reading = engine.observeReadingHyphenation(main);
});
afterEach(() => {
    reading.disconnect();
    document.getSelection().removeAllRanges();
    main.remove();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
});

test('a container waits until it is near, and one observer serves its whole list', async () => {
    const cards = [addCard(), addCard()];
    const other = document.createElement('p');
    other.innerHTML = `<span class="reading-hyphenate">${word}</span>`;
    engine.setReadingLanguage(other, 'fi');
    main.append(other);
    await vi.waitFor(() => expect(marks(other)).toBeGreaterThan(5));
    cards.forEach(card => expect(card.firstElementChild.innerHTML).toBe(word));
    expect(observers).toHaveLength(1);
    expect(observers[0].options).toEqual({ root: list, rootMargin: '800px 0px' });
    report(cards[0], { near: false, ...offScreen() });
    await settle();
    expect(marks(cards[0])).toBe(0);
    report(cards[0], offScreen());
    await vi.waitFor(() => expect(marks(cards[0])).toBeGreaterThan(5));
    expect(cards[0].textContent).toBe(word);
    expect(marks(cards[1])).toBe(0);
    // Released for good: nothing watches it, and a redraw inside it is handled at once.
    expect(report(cards[0])).toBe(false);
    cards[0].firstElementChild.textContent = `${word} ${word}`;
    await vi.waitFor(() => expect(marks(cards[0])).toBeGreaterThan(15));
});

test('a container is hyphenated on screen while it is new, and never later', async () => {
    const [first, later] = [addCard(), addCard()];
    await settle();
    report(first);
    await vi.waitFor(() => expect(marks(first)).toBeGreaterThan(5));
    report(later, { near: false, ...offScreen() });
    now += 3000;
    // A jump, a native find or a text fragment brings it straight onto the screen.
    report(later);
    await settle();
    expect(later.firstElementChild.innerHTML).toBe(word);
    // Away, and near again: now it changes outside the visible area.
    report(later, { near: false, ...offScreen() });
    expect(report(later, offScreen())).toBe(true);
    await vi.waitFor(() => expect(marks(later)).toBeGreaterThan(5));
});

test.each([[true, 'changes'], [false, 'is left alone']])('with scroll anchoring %s, a container above the screen %s', async (anchoring, _what) => {
    vi.stubGlobal('CSS', { supports: (property, value) => anchoring && property === 'overflow-anchor' && value === 'auto' });
    const card = addCard();
    await settle();
    report(card, { near: false, top: -5000 });
    now += 5000;
    report(card, { top: -399, height: 400 });
    await settle();
    expect(marks(card)).toBe(0);
    report(card, { top: -500, height: 400 });
    await settle();
    if (anchoring) expect(marks(card)).toBeGreaterThan(5);
    else expect(card.firstElementChild.innerHTML).toBe(word);
    report(card, offScreen());
    if (!anchoring) await vi.waitFor(() => expect(marks(card)).toBeGreaterThan(5));
});

test('a list that was mounted hidden counts as new when it is shown', async () => {
    const card = addCard();
    await settle();
    report(card, { near: false, height: 0 });
    now += 60000;
    report(card, { near: true, height: 0 });
    await settle();
    expect(marks(card)).toBe(0);
    report(card);
    await vi.waitFor(() => expect(marks(card)).toBeGreaterThan(5));
});

test('a container that holds an end of the selection is left alone until it is offered again', async () => {
    const card = addCard();
    await settle();
    report(card, { near: false, ...offScreen() });
    now += 5000;
    const selection = document.getSelection();
    selection.selectAllChildren(card.firstElementChild);
    report(card, offScreen());
    await settle();
    expect(card.firstElementChild.innerHTML).toBe(word);
    expect(selection.toString()).toBe(word);
    selection.removeAllRanges();
    report(card, offScreen());
    await vi.waitFor(() => expect(marks(card)).toBeGreaterThan(5));
});

test('a slow first pattern load still finishes a released container', async () => {
    let load;
    const pending = new Promise(resolve => { load = resolve; });
    vi.resetModules();
    vi.doMock('./vendor/fi.js', async importOriginal => { await pending; return importOriginal(); });
    try {
        reading.disconnect();
        engine = await import('./reading_hyphenation.js');
        engine.setReadingHyphenation({ fi: true, en: false });
        reading = engine.observeReadingHyphenation(main);
        const card = addCard();
        await settle();
        report(card);
        now += 10000;
        await settle();
        expect(marks(card)).toBe(0);
        load();
        await vi.waitFor(() => expect(marks(card)).toBeGreaterThan(5));
    } finally {
        vi.doUnmock('./vendor/fi.js');
    }
});

test('a policy change reaches released containers and starts nothing in waiting ones', async () => {
    const [done, waiting] = [addCard(), addCard()];
    await settle();
    report(done);
    await vi.waitFor(() => expect(marks(done)).toBeGreaterThan(5));
    engine.setReadingHyphenation({ fi: false, en: false });
    await vi.waitFor(() => expect(done.firstElementChild.innerHTML).toBe(word));
    engine.setReadingHyphenation({ fi: true, en: false });
    await vi.waitFor(() => expect(marks(done)).toBeGreaterThan(5));
    expect(marks(waiting)).toBe(0);
    // A waiting copy that already holds runs still loses them when its language is switched off.
    const copy = done.cloneNode(true);
    list.append(copy);
    await settle();
    expect(marks(copy)).toBeGreaterThan(5);
    engine.setReadingHyphenation({ fi: false, en: false });
    await vi.waitFor(() => expect(copy.firstElementChild.innerHTML).toBe(word));
});

test('a container that moves to another list is watched there', async () => {
    const card = addCard();
    await settle();
    const other = document.createElement('section');
    other.className = 'list';
    main.append(other);
    other.append(card);
    await settle();
    expect(observers).toHaveLength(2);
    expect(observers[0].targets.has(card)).toBe(false);
    expect(observers[1].targets.has(card)).toBe(true);
    report(card);
    await vi.waitFor(() => expect(marks(card)).toBeGreaterThan(5));
});

test.each([
    ['without an observer', () => vi.stubGlobal('IntersectionObserver', undefined), '.list'],
    ['outside the stated scroller', () => {}, '.somewhere-else'],
])('%s a container is hyphenated at once', async (_name, prepare, selector) => {
    prepare();
    const card = document.createElement('article');
    card.dataset.readingNear = selector;
    card.innerHTML = `<div>${word}</div>`;
    engine.setReadingLanguage(card.firstElementChild, 'fi');
    list.append(card);
    await vi.waitFor(() => expect(marks(card)).toBeGreaterThan(5));
});
