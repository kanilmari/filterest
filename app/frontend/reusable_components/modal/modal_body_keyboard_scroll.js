// modal_body_keyboard_scroll.js
// Makes a dialog's scrolling sheet a named tab stop while its content overflows.
// Between the shared modal builders (modal_builder.js) and keyboard-only readers.
// Exists because a long text such as a privacy notice holds no control of its own.

/**
 * Keeps a dialog's scrolling sheet reachable from the keyboard.
 * Between the dialog's sheet (.modal_body) and keyboard-only readers.
 * A long text such as a privacy notice holds no control of its own, so the
 * sheet itself becomes a named tab stop while, and only while, it scrolls.
 * Returns the check itself and a function that stops watching the sheet.
 */
export function keepScrollableModalBodyKeyboardReachable(body, labelledById, fallbackLabel) {
    const sync = () => {
        const scrolls = body.scrollHeight > body.clientHeight + 1;
        if (!scrolls) {
            body.removeAttribute("tabindex");
            body.removeAttribute("role");
            body.removeAttribute("aria-labelledby");
            body.removeAttribute("aria-label");
            return;
        }
        body.tabIndex = 0;
        body.setAttribute("role", "region");
        if (labelledById) {
            body.setAttribute("aria-labelledby", labelledById);
        } else {
            body.setAttribute("aria-label", fallbackLabel);
        }
    };
    sync();
    if (typeof ResizeObserver !== "function") {
        return { sync, release: () => {} };
    }
    // The sheet's own box stops growing at its height limit, so its content is
    // watched too: late text or images can make a short sheet scroll.
    const observer = new ResizeObserver(sync);
    observer.observe(body);
    Array.from(body.children).forEach((child) => observer.observe(child));
    return { sync, release: () => observer.disconnect() };
}
