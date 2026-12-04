// @vitest-environment jsdom
// image_first_view_block_reveal.test.js
// Proves how one image-first opening starts a block open and brings it into view.
// Exercises the opener's pure helpers without a modal, a fetch or a stored preference.
// Keeps the reader's own scrolling and closing ahead of the opening's request.
import { describe, expect, test, vi } from "vitest";
import { revealOpenedArticleBlock, withArticleBlocksOpen } from "./image_first_view_opener.js";

describe("a block asked open for one opening", () => {
    test.each([
        [{ details: false }, ['details'], { details: true }],
        [{ details: true }, ['details'], { details: true }],
        [{ details: false }, ['images', 'toString'], { details: false }],
        [{ details: false, images: false }, ['images'], { details: false, images: true }],
        [{}, ['details'], {}],
    ])('%j with %j starts as %j', (stored, blocks, expected) => {
        const result = withArticleBlocksOpen(Object.freeze(stored), blocks);
        expect(result).toEqual(expected);
        expect(Object.isFrozen(result)).toBe(true);
    });

    test.each([
        ['the reader closed it meanwhile', 'collapsed', true],
        ['the view was left before it finished entering', 'expanded', false],
    ])('is not scrolled to when %s', async (_case, state, wanted) => {
        const { sheet, shell, section } = placedBlock({ top: 300, bottom: 360 });
        section.dataset.disclosureState = state;
        await revealOpenedArticleBlock(shell, { whenReady: Promise.resolve() }, ['details'],
            { isWanted: () => wanted, reducedMotion: false });
        expect(sheet.scrollTo).not.toHaveBeenCalled();
        sheet.remove();
    });

    /** A shell inside a scrolling sheet 100 px high, with its Details block at the given place. */
    function placedBlock(box, { picture = null } = {}) {
        const sheet = document.createElement('div');
        sheet.className = 'modal_body';
        sheet.scrollTo = vi.fn();
        Object.defineProperty(sheet, 'clientHeight', { value: 100 });
        sheet.getBoundingClientRect = () => ({ top: 0 });
        const shell = document.createElement('div');
        const section = document.createElement('section');
        section.dataset.articleDisclosureKey = 'details';
        section.dataset.disclosureState = 'expanded';
        section.getBoundingClientRect = () => box;
        if (picture) shell.append(picture);
        shell.append(section); sheet.append(shell); document.body.append(sheet);
        return { sheet, shell, section };
    }

    test.each([
        [{ top: 300, bottom: 360 }, { top: 276, behavior: 'auto' }],
        // Taller than the sheet: it starts at its top instead.
        [{ top: 300, bottom: 900 }, { top: 284, behavior: 'auto' }],
        // Already in sight: nothing moves.
        [{ top: 10, bottom: 50 }, null],
    ])('a block at %j scrolls to %j when the reader prefers reduced motion', async (box, expected) => {
        const { sheet } = placedBlock(box);
        await revealOpenedArticleBlock(sheet.firstChild, {}, ['details'], { isWanted: () => true, reducedMotion: true });
        if (expected) expect(sheet.scrollTo).toHaveBeenCalledExactlyOnceWith(expected);
        else expect(sheet.scrollTo).not.toHaveBeenCalled();
        sheet.remove();
    });

    test("keeps the block's top below a bar stuck to the sheet's top", async () => {
        const { sheet } = placedBlock({ top: 300, bottom: 900 });
        await revealOpenedArticleBlock(sheet.firstChild, {}, ['details'], { isWanted: () => true, reducedMotion: true,
            topInset: () => 70 });
        // A tall block starts 16 px below Page's 70 px bar instead of under it.
        expect(sheet.scrollTo).toHaveBeenCalledExactlyOnceWith({ top: 214, behavior: 'auto' });
        sheet.remove();
    });

    test.each([
        ['scrolls the sheet', sheet => { sheet.scrollTop = 30; }],
        ['turns the wheel back to the same place', sheet => { sheet.dispatchEvent(new Event('wheel')); }],
        ['drags with a finger', sheet => { sheet.dispatchEvent(new Event('touchmove')); }],
    ])('leaves a reader who %s while the view is still entering', async (_case, act) => {
        const { sheet, shell } = placedBlock({ top: 300, bottom: 360 });
        let entered;
        const reveal = revealOpenedArticleBlock(shell, { whenReady: new Promise(resolve => { entered = resolve; }) }, ['details'],
            { isWanted: () => true, reducedMotion: false });
        act(sheet);
        entered();
        await reveal;
        expect(sheet.scrollTo).not.toHaveBeenCalled();
        sheet.remove();
    });

    test('finds the Details a language redraw put in place while a picture was loading', async () => {
        const picture = document.createElement('img');
        Object.defineProperty(picture, 'complete', { value: false });
        const { sheet, shell, section } = placedBlock({ top: 900, bottom: 960 }, { picture });
        const reveal = revealOpenedArticleBlock(shell, {}, ['details'], { isWanted: () => true, reducedMotion: false });
        await new Promise(resolve => setTimeout(resolve, 0));
        // The redraw keeps the picture and the open Details in a new article.
        const redrawn = section.cloneNode();
        redrawn.getBoundingClientRect = () => ({ top: 300, bottom: 360 });
        section.replaceWith(redrawn);
        picture.dispatchEvent(new Event('load'));
        await reveal;
        expect(sheet.scrollTo).toHaveBeenCalledExactlyOnceWith({ top: 276, behavior: 'smooth' });
        sheet.remove();
    });

    test('waits for a picture above the block to appear, and leaves a reader who scrolled meanwhile', async () => {
        for (const readerScrolls of [false, true]) {
            const picture = document.createElement('img');
            Object.defineProperty(picture, 'complete', { value: false });
            const { sheet, shell } = placedBlock({ top: 300, bottom: 360 }, { picture });
            const reveal = revealOpenedArticleBlock(shell, {}, ['details'], { isWanted: () => true, reducedMotion: false });
            await new Promise(resolve => setTimeout(resolve, 0));
            expect(sheet.scrollTo).not.toHaveBeenCalled();
            if (readerScrolls) sheet.scrollTop = 30;
            picture.dispatchEvent(new Event('load'));
            await reveal;
            if (readerScrolls) expect(sheet.scrollTo).not.toHaveBeenCalled();
            else expect(sheet.scrollTo).toHaveBeenCalledExactlyOnceWith({ top: 276, behavior: 'smooth' });
            sheet.remove();
        }
    });
});
