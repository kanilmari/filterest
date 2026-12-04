// @vitest-environment jsdom
// Proves the one picture navigator shared by the article carousel, the image-first stage and the Page
// picture (#188 E4, owner K64): which keys and swipes move, and which belong to something else.

import { beforeEach, describe, expect, test, vi } from "vitest";
import { bindRowArticleImageNavigation, IMAGE_SWIPE_MIN_PX } from "./row_article_image_navigator.js";

let surface;
let step;
beforeEach(() => {
    document.body.innerHTML = '<div id="surface" tabindex="0"><img alt=""><button type="button">Next</button>'
        + '<a href="#credit">Photographer</a><input aria-label="Field"><span contenteditable="true">Note</span></div>';
    surface = document.getElementById("surface");
    step = vi.fn();
});

const press = (target, key, init = {}) => {
    const event = new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true, ...init });
    target.dispatchEvent(event);
    return event;
};
const touch = (target, kind, touches, changedTouches = []) => {
    const event = new Event(kind, { bubbles: true });
    Object.defineProperties(event, { touches: { value: touches }, changedTouches: { value: changedTouches } });
    target.dispatchEvent(event);
};
const swipe = (target, from, to) => {
    touch(target, "touchstart", [from]);
    touch(target, "touchend", [], [to]);
};

describe("picture navigator", () => {
    test("arrow keys move one picture and keep the key from the page behind", () => {
        bindRowArticleImageNavigation(surface, { step });
        const outside = vi.fn();
        document.addEventListener("keydown", outside);
        const right = press(surface, "ArrowRight");
        const left = press(surface.querySelector("img"), "ArrowLeft");
        expect(step.mock.calls).toEqual([[1], [-1]]);
        expect(right.defaultPrevented && left.defaultPrevented).toBe(true);
        expect(outside).not.toHaveBeenCalled();
        press(surface, "Enter");
        expect(step).toHaveBeenCalledTimes(2);
        document.removeEventListener("keydown", outside);
    });

    test.each([["Alt", { altKey: true }], ["Ctrl", { ctrlKey: true }], ["Meta", { metaKey: true }]])(
        "leaves %s with an arrow key to the browser", (_, modifier) => {
            bindRowArticleImageNavigation(surface, { step });
            const event = press(surface, "ArrowRight", modifier);
            expect(step).not.toHaveBeenCalled();
            expect(event.defaultPrevented).toBe(false);
        });

    test.each(["a", "input", "[contenteditable]"])("leaves arrow keys typed in %s to it", (selector) => {
        bindRowArticleImageNavigation(surface, { step });
        const event = press(surface.querySelector(selector), "ArrowLeft");
        expect(step).not.toHaveBeenCalled();
        expect(event.defaultPrevented).toBe(false);
    });

    test("a horizontal swipe moves the other way from the finger, a short one does not", () => {
        bindRowArticleImageNavigation(surface, { step });
        swipe(surface, { clientX: 200, clientY: 100 }, { clientX: 200 - IMAGE_SWIPE_MIN_PX, clientY: 104 });
        swipe(surface, { clientX: 100, clientY: 100 }, { clientX: 190, clientY: 90 });
        swipe(surface, { clientX: 100, clientY: 100 }, { clientX: 100 + IMAGE_SWIPE_MIN_PX - 1, clientY: 100 });
        expect(step.mock.calls).toEqual([[1], [-1]]);
    });

    test("a mostly vertical swipe scrolls the page and moves no picture", () => {
        bindRowArticleImageNavigation(surface, { step });
        swipe(surface, { clientX: 100, clientY: 100 }, { clientX: 160, clientY: 220 });
        expect(step).not.toHaveBeenCalled();
    });

    test("a second finger cancels the swipe and prevents a pinch from changing pictures", () => {
        bindRowArticleImageNavigation(surface, { step });
        const first = { identifier: 1, clientX: 100, clientY: 100 };
        const second = { identifier: 2, clientX: 200, clientY: 100 };
        touch(surface, "touchstart", [first]);
        touch(surface, "touchstart", [first, second]);
        touch(surface, "touchend", [first], [{ ...second, clientX: 280 }]);
        touch(surface, "touchend", [], [{ ...first, clientX: 40 }]);
        expect(step).not.toHaveBeenCalled();
        swipe(surface, first, { ...first, clientX: 40 });
        expect(step.mock.calls).toEqual([[1]]);
    });

    test("a swipe must end with the same touch, and a cancelled swipe cannot finish later", () => {
        bindRowArticleImageNavigation(surface, { step });
        const first = { identifier: 1, clientX: 100, clientY: 100 };
        touch(surface, "touchstart", [first]);
        touch(surface, "touchend", [], [{ ...first, identifier: 2, clientX: 170 }]);
        touch(surface, "touchstart", [first]);
        touch(surface, "touchcancel", [], [first]);
        touch(surface, "touchend", [], [{ ...first, clientX: 170 }]);
        expect(step).not.toHaveBeenCalled();
    });

    test("notices a second finger outside the surface as soon as the swipe moves", () => {
        bindRowArticleImageNavigation(surface, { step });
        const first = { identifier: 1, clientX: 100, clientY: 100 };
        const second = { identifier: 2, clientX: 180, clientY: 100 };
        touch(surface, "touchstart", [first]);
        touch(surface, "touchmove", [{ ...first, clientX: 40 }, second]);
        touch(surface, "touchend", [], [{ ...first, clientX: 30 }]);
        expect(step).not.toHaveBeenCalled();
    });

    test.each(["button", "a"])("a swipe that starts on a %s is that control's", (selector) => {
        bindRowArticleImageNavigation(surface, { step });
        swipe(surface.querySelector(selector), { clientX: 100, clientY: 100 }, { clientX: 220, clientY: 100 });
        expect(step).not.toHaveBeenCalled();
    });

    test("does nothing while the surface may not act, and stops with its signal", () => {
        let allowed = false;
        const controller = new AbortController();
        bindRowArticleImageNavigation(surface, { step, canInteract: () => allowed, signal: controller.signal });
        press(surface, "ArrowRight");
        swipe(surface, { clientX: 100, clientY: 100 }, { clientX: 220, clientY: 100 });
        expect(step).not.toHaveBeenCalled();
        allowed = true;
        press(surface, "ArrowRight");
        expect(step).toHaveBeenCalledTimes(1);
        controller.abort();
        press(surface, "ArrowRight");
        swipe(surface, { clientX: 100, clientY: 100 }, { clientX: 220, clientY: 100 });
        expect(step).toHaveBeenCalledTimes(1);
    });
});
