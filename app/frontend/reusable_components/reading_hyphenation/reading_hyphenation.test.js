// @vitest-environment jsdom
// reading_hyphenation.test.js
// Exercises shipped FI/EN patterns, source-text integrity and presentation-only scopes.
import { expect, test, vi } from 'vitest';
import { hyphenateReadingField, setReadingHyphenation, setReadingLanguage, observeReadingHyphenation, refreshReadingHyphenation } from './reading_hyphenation.js';
import { resolveLangValue } from '../lang_value_reader.js';

const breaks = field => [...(field.querySelector('[data-hyphenated-run]') || field).childNodes].map(node => node.nodeType === 3 ? node.data : '|').join('');

test.each([
    ['fi-FI', { fi: 'tietojenkäsittelyjärjestelmä' }, 'fi', 'tie|to|jen|kä|sit|te|ly|jär|jes|tel|mä'],
    ['fi', { en: 'internationalization' }, 'en', 'in|ter|na|tion|al|iza|tion'],
])('uses the selected field language for %s', async (ui, raw, expectedLanguage, expected) => {
    setReadingHyphenation({ fi: true, en: true });
    const { text, language } = resolveLangValue(raw, ui, true);
    const field = document.createElement('div');
    field.textContent = text;
    await hyphenateReadingField(field, language);
    expect(field.lang).toBe(expectedLanguage);
    expect(field.textContent).toBe(text);
    expect(breaks(field)).toBe(expected);
});

test('retains rich markup, addresses, literal soft hyphens, preformatted text and edit controls', async () => {
    const field = document.createElement('div');
    field.innerHTML = '<em>tietojenkäsittely</em> https://esimerkki.fi tieto@esimerkki.fi esimerkki.fi foo/bar ' +
        'oma\u00adsana <a href="/x">tietojenkäsittely</a> <pre>tietojenkäsittely</pre> ' +
        '<textarea>tietojenkäsittely</textarea>';
    const original = field.textContent;
    const em = field.firstElementChild;
    await hyphenateReadingField(field, 'fi');
    expect(field.firstElementChild).toBe(em);
    expect(em.querySelector('.reading-hyphen')).toBeTruthy();
    expect(field.querySelectorAll('.reading-hyphen')).toHaveLength(em.querySelectorAll('.reading-hyphen').length);
    expect(field.textContent).toBe(original);
    expect(field.querySelector('a').getAttribute('href')).toBe('/x');
});

test.each(['sv', '', undefined])('passes %s through', async language => {
    const field = document.createElement('div');
    field.textContent = 'internationalization';
    await hyphenateReadingField(field, language);
    expect(field.innerHTML).toBe('internationalization');
});

test.each(['en', 'fi'])('hyphenation in %s keeps article words out of the shared exception dictionary', async language => {
    setReadingHyphenation({ fi: true, en: true });
    const { default: patterns } = language === 'fi' ? await import('./vendor/fi.js') : await import('./vendor/en-us.js');
    const original = structuredClone(patterns[2]);
    const field = document.createElement('div');
    field.textContent = 'Confidentialreadingexample';
    await hyphenateReadingField(field, language);
    expect(field.querySelector('.reading-hyphen')).toBeTruthy();
    expect(patterns[2]).toEqual(original);
});

test('a rejected pattern download preserves the original field and markup', async () => {
    vi.doMock('./vendor/fi.js', () => { throw new Error('unavailable'); });
    try {
        const field = document.createElement('div');
        field.innerHTML = '<em>tietojenkäsittelyjärjestelmä</em>';
        const original = field.firstChild;
        await hyphenateReadingField(field, 'fi');
        expect(field.innerHTML).toBe('<em>tietojenkäsittelyjärjestelmä</em>');
        expect(field.firstChild).toBe(original);
    } finally {
        vi.doUnmock('./vendor/fi.js');
    }
});

test('toggles the actual content language, honors opt-out over opt-in and handles new content once', async () => {
    setReadingHyphenation({ fi: true, en: false });
    const main = document.createElement('main');
    main.lang = 'fi';
    main.innerHTML = '<h2>tietojenkäsittelyjärjestelmä</h2><p lang="en">internationalization</p>' +
        '<div class="reading-no-hyphenate"><div class="reading-hyphenate">tietojenkäsittelyjärjestelmä</div></div>' +
        '<a href="/"><p>tietojenkäsittelyjärjestelmä</p></a><div lang="">tietojenkäsittelyjärjestelmä</div>';
    document.body.append(main);
    const observer = observeReadingHyphenation(main);
    try {
        const h2 = main.querySelector('h2');
        const p = main.querySelector('p');
        await vi.waitFor(() => expect(h2.querySelector('.reading-hyphen')).toBeTruthy());
        expect(main.querySelectorAll('[data-hyphenated-run]')).toHaveLength(1);
        const before = h2.innerHTML;
        await refreshReadingHyphenation(main);
        expect(h2.innerHTML).toBe(before);
        setReadingHyphenation({ fi: false, en: true });
        await vi.waitFor(() => expect(p.querySelector('.reading-hyphen')).toBeTruthy());
        expect(h2.innerHTML).toBe('tietojenkäsittelyjärjestelmä');
        const extra = document.createElement('div');
        extra.lang = 'en';
        extra.className = 'reading-hyphenate';
        extra.textContent = 'internationalization';
        main.append(extra);
        await vi.waitFor(() => expect(extra.querySelector('.reading-hyphen')).toBeTruthy());
        extra.classList.add('reading-no-hyphenate');
        await vi.waitFor(() => expect(extra.innerHTML).toBe('internationalization'));
        expect(main.querySelector('a [data-hyphenated-run]')).toBeNull();
    } finally {
        observer.disconnect();
        main.remove();
        setReadingHyphenation({ fi: true, en: false });
    }
});

const word = 'tietojenkäsittelyjärjestelmä';
/** Offsets, in the authored text, of every optional break inside the field. */
const breakOffsets = field => {
    const offsets = [];
    const walker = document.createTreeWalker(field, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT);
    for (let read = 0; walker.nextNode();) {
        if (walker.currentNode.nodeType === Node.TEXT_NODE) read += walker.currentNode.data.length;
        else if (walker.currentNode.matches('.reading-hyphen')) offsets.push(read);
    }
    return offsets;
};
const paragraph = (length, text = `${word} `) => text.repeat(Math.ceil(length / text.length)).slice(0, length);

function readingPage(html) {
    document.documentElement.lang = 'fi';
    const main = document.createElement('main');
    main.innerHTML = html;
    document.body.append(main);
    return main;
}

test('a declared language replaces the page language, and an unknown one blocks it', async () => {
    const main = readingPage(`<p id="page">${word}</p><div id="unknown"><p>${word}</p></div>`
        + '<div id="english">internationalization</div><div id="finnish">' + word + '</div>');
    try {
        setReadingLanguage(main.querySelector('#unknown'), '');
        setReadingLanguage(main.querySelector('#english'), 'en');
        setReadingLanguage(main.querySelector('#finnish'), 'fi', { limit: 300 });
        await refreshReadingHyphenation(main);
        expect(main.querySelector('#page .reading-hyphen')).toBeTruthy();
        expect(main.querySelector('#unknown').innerHTML).toBe(`<p>${word}</p>`);
        // English is off in the site's policy by default, and it never takes the page's Finnish patterns.
        expect(main.querySelector('#english').innerHTML).toBe('internationalization');
        expect(main.querySelector('#finnish .reading-hyphen')).toBeTruthy();
        expect(main.querySelector('#unknown').hasAttribute('lang')).toBe(false);
        expect(main.querySelector('#unknown').dataset.readingLanguage).toBe('');
        expect(main.querySelector('#finnish').dataset.readingLimit).toBe('300');
        setReadingLanguage(main.querySelector('#finnish'), undefined);
        expect(main.querySelector('#finnish').dataset).toMatchObject({ readingLanguage: '', readingLimit: '300' });
    } finally {
        main.remove();
        document.documentElement.removeAttribute('lang');
    }
});

test('a preview limit stops inside one long text node and keeps the rest as authored', async () => {
    const text = paragraph(29000);
    const main = readingPage('<div id="field"></div>');
    try {
        const field = main.querySelector('#field');
        field.innerHTML = `<p>${text}</p>`;
        setReadingLanguage(field, 'fi', { limit: 1200 });
        await refreshReadingHyphenation(main);
        const offsets = breakOffsets(field);
        expect(offsets.length).toBeGreaterThan(300);
        expect(Math.max(...offsets)).toBeLessThan(1200);
        expect(Math.max(...offsets)).toBeGreaterThan(1200 - 2 * word.length);
        expect(field.textContent).toBe(text);
    } finally {
        main.remove();
    }
});

test('a preview limit runs across the text nodes of its field and stays correct after each change', async () => {
    setReadingHyphenation({ fi: true, en: false });
    const main = readingPage(`<div id="field"><p>${paragraph(200)}</p><p><em>${paragraph(200)}</em></p><p>${paragraph(200)}</p></div>`);
    const field = main.querySelector('#field');
    const paragraphs = field.querySelectorAll('p');
    const marked = node => node.querySelectorAll('.reading-hyphen').length;
    const reading = observeReadingHyphenation(main);
    try {
        setReadingLanguage(field, 'fi', { limit: 420 });
        await vi.waitFor(() => expect(marked(paragraphs[0])).toBeGreaterThan(0));
        expect(Math.max(...breakOffsets(field))).toBeLessThan(420);
        expect(marked(paragraphs[1])).toBeGreaterThan(0);
        expect(marked(paragraphs[2])).toBe(0);
        // Finished work is not repeated.
        const before = field.innerHTML;
        await refreshReadingHyphenation(field);
        await refreshReadingHyphenation(main);
        expect(field.innerHTML).toBe(before);
        // A longer first paragraph leaves nothing for the second one.
        paragraphs[0].textContent = paragraph(600);
        await vi.waitFor(() => expect(marked(paragraphs[1])).toBe(0));
        await vi.waitFor(() => expect(marked(paragraphs[0])).toBeGreaterThan(0));
        expect(Math.max(...breakOffsets(field))).toBeLessThan(420);
        // Removing it brings the second one back into the limit.
        paragraphs[0].remove();
        await vi.waitFor(() => expect(marked(paragraphs[1])).toBeGreaterThan(0));
        expect(Math.max(...breakOffsets(field))).toBeGreaterThan(300);
        paragraphs[1].before(paragraphs[0]);
        await vi.waitFor(() => expect(marked(paragraphs[1])).toBe(0));
        await vi.waitFor(() => expect(marked(paragraphs[0])).toBeGreaterThan(0));
        // Another limit, and no limit at all.
        field.dataset.readingLimit = '60';
        await vi.waitFor(() => expect(Math.max(...breakOffsets(field))).toBeLessThan(60));
        field.dataset.readingLimit = 'none';
        await vi.waitFor(() => expect(marked(paragraphs[2])).toBeGreaterThan(0));
        expect(field.textContent).toBe(paragraph(600) + paragraph(200) + paragraph(200));
    } finally {
        reading.disconnect();
        main.remove();
    }
});

test('hyphenates a text that other code writes into a finished run', async () => {
    setReadingHyphenation({ fi: true, en: false });
    const main = readingPage(`<div class="reading-hyphenate">${word}</div>`);
    const label = main.firstElementChild;
    const reading = observeReadingHyphenation(main);
    try {
        await vi.waitFor(() => expect(label.querySelector('.reading-hyphen')).toBeTruthy());
        // The page translator writes into the last child of an element that holds a span.
        for (const write of [
            () => { label.lastChild.textContent = 'Matkustusasiakirjat'; },
            () => { label.lastChild.textContent = 'Majoituspaikkakunta'; main.append(label); },
        ]) {
            write();
            await vi.waitFor(() => expect(label.querySelectorAll('.reading-hyphen').length).toBeGreaterThan(3));
            expect(label.querySelectorAll('[data-hyphenated-run]')).toHaveLength(1);
            expect(label.textContent).toMatch(/^Maj?[a-z]+$/);
        }
        expect(label.textContent).toBe('Majoituspaikkakunta');
        // A browser's page translation wraps the pieces in its own elements; they stay.
        const run = label.firstElementChild;
        const wrapped = document.createElement('font');
        wrapped.textContent = 'Place';
        run.replaceChildren(wrapped, document.createElement('span'));
        await refreshReadingHyphenation(run);
        expect(label.firstElementChild).toBe(run);
        expect(run.firstElementChild).toBe(wrapped);
    } finally {
        reading.disconnect();
        main.remove();
        document.documentElement.removeAttribute('lang');
    }
});

test('a browser translation inside a limited field survives a change in a sibling paragraph', async () => {
    setReadingHyphenation({ fi: true, en: false });
    const main = readingPage(`<div id="field"><p>${word}</p><p>${word}</p></div>`);
    const field = main.querySelector('#field');
    const [translated, sibling] = field.querySelectorAll('p');
    const reading = observeReadingHyphenation(main);
    try {
        setReadingLanguage(field, 'fi', { limit: 300 });
        await vi.waitFor(() => expect(field.querySelectorAll('.reading-hyphen').length).toBeGreaterThan(10));
        const run = translated.firstElementChild;
        const wrapped = document.createElement('font');
        wrapped.textContent = 'information system';
        run.replaceChildren(wrapped);
        sibling.textContent = `${word} ${word}`;
        await vi.waitFor(() => expect(sibling.querySelectorAll('.reading-hyphen').length).toBeGreaterThan(10));
        await refreshReadingHyphenation(main);
        expect(translated.firstElementChild).toBe(run);
        expect(run.innerHTML).toBe('<font>information system</font>');
    } finally {
        reading.disconnect();
        main.remove();
        document.documentElement.removeAttribute('lang');
    }
});
