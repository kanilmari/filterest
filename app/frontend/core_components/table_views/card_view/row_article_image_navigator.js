// row_article_image_navigator.js
// Moves between one surface's pictures with the arrow keys and horizontal swipes.
// Serves the ordinary article's carousel, the image-first stage and the Page picture (#188 E4, owner K64).
// Keeps one rule for keys in links and fields, modifier keys, swipes that start on a control and diagonal swipes.

// A swipe moves to the next picture only after this much horizontal travel.
export const IMAGE_SWIPE_MIN_PX = 44;

// Keys typed here belong to the link or field, not to the pictures.
const OWN_KEY_TARGETS = "a, input, textarea, select, [contenteditable]:not([contenteditable='false'])";

/**
 * Binds ArrowLeft/ArrowRight and horizontal swipes on `surface` to `step(-1 | 1)`.
 * A key with Alt, Ctrl or Meta, or typed in a link or field, is left to the browser.
 * Only one uncancelled finger can swipe. Pinches, swipes that start on a
 * button or link, and mostly vertical swipes leave the picture unchanged.
 * `canInteract` gates keys and swipes; `signal` removes the listeners.
 */
export function bindRowArticleImageNavigation(surface, { step, canInteract = () => true, signal } = {}) {
    if (!(surface instanceof HTMLElement) || typeof step !== "function") return;
    const options = signal ? { signal } : {};
    surface.addEventListener("keydown", (event) => {
        if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
        if (!canInteract() || event.altKey || event.ctrlKey || event.metaKey) return;
        if (event.target instanceof Element && event.target.closest(OWN_KEY_TARGETS)) return;
        event.preventDefault();
        event.stopPropagation();
        step(event.key === "ArrowLeft" ? -1 : 1);
    }, options);
    let start = null;
    const touchOptions = { ...options, passive: true };
    surface.addEventListener("touchstart", (event) => {
        start = event.touches?.length === 1 && canInteract()
            && !(event.target instanceof Element && event.target.closest("button, a"))
            ? event.touches[0] : null;
    }, touchOptions);
    surface.addEventListener("touchmove", (event) => {
        if (event.touches?.length > 1) start = null;
    }, touchOptions);
    surface.addEventListener("touchcancel", () => { start = null; }, touchOptions);
    surface.addEventListener("touchend", (event) => {
        const end = event.changedTouches?.[0];
        const from = start;
        start = null;
        if (!from || !end || event.touches?.length || event.changedTouches?.length !== 1
            || end.identifier !== from.identifier || !canInteract()) return;
        const deltaX = end.clientX - from.clientX;
        if (Math.abs(deltaX) >= IMAGE_SWIPE_MIN_PX && Math.abs(deltaX) > Math.abs(end.clientY - from.clientY)) {
            step(deltaX > 0 ? -1 : 1);
        }
    }, touchOptions);
}
