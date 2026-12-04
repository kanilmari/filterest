// @vitest-environment jsdom
// Proves the Page picture's browsing (owner K64): the whole picture with the article's arrows, position,
// keys and swipes, its caption and the reader's choice following it, and no box for failed media.

import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

vi.mock("../../lang/translation_handler.js", () => ({
    getTranslationForKey: vi.fn(key => ({ next_image: "Next image", previous_image: "Previous image" })[key] || ""),
}));

import { buildRowArticlePageImage } from "./row_article_page_image.js";
import { disposeCardResources } from "./card_resource_lifecycle.js";

const rows = [
    { id: 1, filename: "one.jpg", alt: "One", description: { en: "First picture" } },
    { id: 2, filename: "two.jpg", alt: "Two", description: { en: "Second picture" } },
    { id: 3, filename: "three.jpg", alt: "Three", description: { en: "Third picture" } },
];
let pictures;

function build(options = {}) {
    const onSelect = vi.fn();
    const result = buildRowArticlePageImage({ imageRow: rows[1], imageRows: rows, resolvePath: name => `/storage/${name}`,
        resolveAlt: row => row.alt, onSelect, ...options });
    document.body.append(result.element);
    const q = id => result.element.querySelector(`[data-testid="${id}"]`);
    const request = () => pictures.at(-1);
    const load = (width = 800, height = 600) => {
        const image = request();
        Object.defineProperties(image, { naturalWidth: { value: width, configurable: true }, naturalHeight: { value: height, configurable: true } });
        image.dispatchEvent(new Event("load"));
    };
    return { ...result, onSelect, get image() { return result.element.querySelector("img"); }, request, load,
        previous: q("row-article-image-previous"), next: q("row-article-image-next"),
        position: q("row-article-image-position"), frame: q("row-article-inline-media"), caption: q("row-article-page-image-caption") };
}

beforeEach(() => {
    document.body.replaceChildren();
    localStorage.setItem("chosen_language", "en");
    pictures = [];
    const createElement = document.createElement.bind(document);
    vi.spyOn(document, "createElement").mockImplementation((tag, ...options) => {
        const node = createElement(tag, ...options);
        if (tag === "img") pictures.push(node);
        return node;
    });
});
afterEach(() => vi.restoreAllMocks());

describe("Page picture browsing", () => {
    test("opens on the chosen picture with the article's frame, arrows and position", () => {
        const page = build();
        page.load();
        expect(page.element.hidden).toBe(false);
        expect(page.image.getAttribute("src")).toBe("/storage/two.jpg");
        expect(page.position.textContent).toBe("2 / 3");
        expect([page.previous.disabled, page.next.disabled]).toEqual([false, false]);
        expect(page.frame.classList.contains("row_article_inline_media")).toBe(true);
        expect(page.frame.getAttribute("aria-roledescription")).toBe("carousel");
        expect(page.next.getAttribute("aria-label")).toBe("Next image");
        // The figure keeps the picture's own shape, so a portrait stays narrower than the column.
        expect(page.element.style.getPropertyValue("--page-image-ratio")).toBe(String(800 / 600));
    });

    test("an arrow, an arrow key and a swipe change the picture, its caption and the reader's choice", () => {
        const page = build();
        page.load();
        page.next.click();
        page.load();
        expect(page.image.getAttribute("src")).toBe("/storage/three.jpg");
        expect(page.image.alt).toBe("Three");
        expect(page.caption.textContent).toBe("Third picture");
        expect(page.position.textContent).toBe("3 / 3");
        expect(page.next.disabled).toBe(true);
        // The last picture does not wrap around to the first.
        page.frame.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true, cancelable: true }));
        expect(page.position.textContent).toBe("3 / 3");
        page.frame.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowLeft", bubbles: true, cancelable: true }));
        const start = new Event("touchstart", { bubbles: true });
        Object.defineProperty(start, "touches", { value: [{ clientX: 300, clientY: 200 }] });
        page.frame.dispatchEvent(start);
        const end = new Event("touchend", { bubbles: true });
        Object.defineProperty(end, "changedTouches", { value: [{ clientX: 380, clientY: 210 }] });
        page.frame.dispatchEvent(end);
        expect(page.request().getAttribute("src")).toBe("/storage/one.jpg");
        expect(page.previous.disabled).toBe(true);
        expect(page.onSelect.mock.calls.map(([row]) => row.id)).toEqual([3, 2, 1]);
    });

    test("the previous picture keeps its caption and credit until the next one has loaded", () => {
        const page = build();
        page.load();
        page.next.click();
        // The position and the reader's choice follow at once; the shown photograph keeps its own words.
        expect(page.position.textContent).toBe("3 / 3");
        expect(page.image.hidden).toBe(false);
        expect(page.image.getAttribute("src")).toBe("/storage/two.jpg");
        expect(page.request().getAttribute("src")).toBe("/storage/three.jpg");
        expect(page.request().isConnected).toBe(false);
        expect([page.caption.textContent, page.image.alt]).toEqual(["Second picture", "Two"]);
        page.load(400, 800);
        expect([page.caption.textContent, page.image.alt]).toEqual(["Third picture", "Three"]);
        expect(page.element.style.getPropertyValue("--page-image-ratio")).toBe(String(400 / 800));
    });

    test("a single picture shows 1 / 1 with both arrows disabled, as the article does", () => {
        const page = build({ imageRow: rows[0], imageRows: [rows[0]] });
        expect(page.position.textContent).toBe("1 / 1");
        expect([page.previous.disabled, page.next.disabled]).toEqual([true, true]);
    });

    test("an opened picture the list does not name is still the one shown first", () => {
        const opened = { filename: "card.jpg", alt: "Card" };
        const page = build({ imageRow: opened });
        expect(page.image.getAttribute("src")).toBe("/storage/card.jpg");
        expect(page.position.textContent).toBe("1 / 4");
    });

    test("a failed opening picture leaves no box; a later failure keeps the arrows but paints nothing", async () => {
        const failed = build();
        failed.image.dispatchEvent(new Event("error"));
        expect(failed.element.isConnected).toBe(false);

        const page = build();
        page.load();
        page.frame.getBoundingClientRect = () => ({ height: 320.4 });
        page.next.click();
        // By the time the error arrives, the failing picture has already been laid out smaller.
        page.frame.getBoundingClientRect = () => ({ height: 24 });
        page.request().dispatchEvent(new Event("error"));
        expect(page.element.isConnected).toBe(true);
        expect(page.image.hidden).toBe(true);
        // The frame keeps the shown picture's height, so its arrows stay put; nothing is credited.
        expect(page.frame.style.minHeight).toBe("320px");
        expect([page.caption.hidden, page.caption.textContent]).toEqual([true, ""]);
        const { refreshLocalizedDatasetValues } = await import("../dataset_value_localizer.js");
        await refreshLocalizedDatasetValues("fi");
        await refreshLocalizedDatasetValues("en");
        expect(page.caption.hidden).toBe(true);
        page.previous.click();
        page.load();
        expect(page.image.hidden).toBe(false);
        expect(page.frame.style.minHeight).toBe("");
        expect([page.caption.hidden, page.caption.textContent]).toEqual([false, "Second picture"]);
    });

    test("a superseded or disposed request cannot replace the mounted picture", () => {
        const page = build();
        page.load();
        page.next.click();
        const superseded = page.request();
        page.previous.click();
        superseded.dispatchEvent(new Event("load"));
        superseded.dispatchEvent(new Event("error"));
        expect(page.image.alt).toBe("Two");
        expect(page.image.hidden).toBe(false);
        page.next.click();
        const closing = page.request();
        disposeCardResources(page.element);
        closing.dispatchEvent(new Event("load"));
        expect(page.image.alt).toBe("Two");
        expect(page.caption.textContent).toBe("Second picture");
    });

    test("closing the view releases the controls' idle timer", () => {
        vi.useFakeTimers();
        try {
            const page = build();
            page.frame.dispatchEvent(new Event("pointermove"));
            expect(page.frame.classList.contains("article-image-controls-active")).toBe(true);
            disposeCardResources(page.element);
            expect(page.frame.classList.contains("article-image-controls-active")).toBe(false);
            expect(vi.getTimerCount()).toBe(0);
        } finally {
            vi.useRealTimers();
        }
    });
});
