// drawer_swipe.js
// Previews a touch or pen drag from a corner opener or its open panel.
// Leaves visibility, persistence and backdrop order with the drawer owner.
// Only the preview moves until a horizontal gesture crosses the release threshold.

const DEADZONE = 10;
const HORIZONTAL_RATIO = 1.5;
const COMMIT_FRACTION = 0.3;
const MAX_COMMIT_DISTANCE = 64;
const EXCLUDED = 'input, textarea, select, [contenteditable]:not([contenteditable="false"]), [role="slider"], [role="textbox"], [draggable="true"]';

// Touch can synthesize a click even after a short drag. A fresh press or
// keyboard activation must still work if that compatibility click never comes.
function guardTrailingClick(surface) {
    const guard = new AbortController();
    const options = { capture: true, signal: guard.signal };
    const clear = () => guard.abort();
    window.addEventListener('pointerdown', clear, options);
    window.addEventListener('touchstart', clear, options);
    window.addEventListener('click', event => {
        clear();
        if (!surface.contains(event.target) || (!event.detail && !event.pointerType)) return;
        event.preventDefault();
        event.stopImmediatePropagation();
    }, options);
    window.setTimeout(clear, 500);
}

/** The menu delegates to dynamically mounted openers. Dataset buttons move with their toolbar. */
export function bindDrawerSwipe({ panel, edge, opener, openerSelector, isHidden, toggle, signal }) {
    const pointer = Boolean(window.PointerEvent);
    const [down, move, up, cancel] = pointer
        ? ['pointerdown', 'pointermove', 'pointerup', 'pointercancel']
        : ['touchstart', 'touchmove', 'touchend', 'touchcancel'];
    const outward = edge === 'right' ? 1 : -1;

    function start(event) {
        if (!panel.isConnected || panel.closest('.hidden, [hidden]')) return;
        if (pointer ? (!['touch', 'pen'].includes(event.pointerType) || event.isPrimary === false || event.button !== 0)
            : event.touches.length !== 1) return;
        const opening = isHidden();
        const surface = opening ? (opener || event.target.closest(openerSelector)) : panel;
        if (!surface?.contains(event.target) || (!opening && event.target.closest(EXCLUDED))) return;

        const origin = pointer ? event : event.touches[0];
        const direction = opening ? -outward : outward;
        const gesture = new AbortController();
        const options = { capture: true, signal: gesture.signal };
        let width = 0;

        function finish(commit = false, released = false) {
            gesture.abort();
            signal?.removeEventListener('abort', reset);
            if (!width) return;
            panel.classList.remove('drawer-swiping');
            panel.style.removeProperty('--drawer-swipe-x');
            if (released) guardTrailingClick(surface);
            if (commit && panel.isConnected && !panel.closest('.hidden, [hidden]') && opening === isHidden()) toggle();
        }
        function reset() { finish(); }

        function track(next) {
            if (!pointer && (next.type === cancel || next.touches.length > 1)) return reset();
            const point = pointer ? next : next.changedTouches[0];
            if (!point) return reset();
            if (pointer ? point.pointerId !== origin.pointerId : point.identifier !== origin.identifier) return;
            if (next.type === cancel || opening !== isHidden()) return reset();
            const distance = (point.clientX - origin.clientX) * direction;
            if (next.type === up) {
                finish(distance >= Math.min(width * COMMIT_FRACTION, MAX_COMMIT_DISTANCE), true);
                return;
            }
            if (!width) {
                const vertical = Math.abs(point.clientY - origin.clientY);
                if (Math.max(Math.abs(distance), vertical) < DEADZONE) return;
                if (distance <= vertical * HORIZONTAL_RATIO) return reset();
                const selection = window.getSelection();
                if (selection && !selection.isCollapsed && selection.containsNode(panel, true)) return reset();
                panel.classList.add('drawer-swiping');
                width = panel.getBoundingClientRect().width;
                if (!width) {
                    panel.classList.remove('drawer-swiping');
                    return reset();
                }
            }
            if (!pointer && next.cancelable) next.preventDefault();
            const offset = Math.min(width, Math.max(0, opening ? width - distance : distance));
            panel.style.setProperty('--drawer-swipe-x', outward * offset + 'px');
        }

        // Touch and pen have implicit capture. Track on window in case the
        // original target moves or a child stops propagation during the drag.
        window.addEventListener(move, track, { ...options, passive: pointer });
        window.addEventListener(up, track, options);
        window.addEventListener(cancel, track, options);
        window.addEventListener(down, reset, options);
        window.addEventListener('blur', reset, { signal: gesture.signal });
        window.addEventListener('resize', reset, options);
        signal?.addEventListener('abort', reset, { once: true });
    }

    const options = { signal, passive: true, capture: true };
    if (opener) {
        opener.addEventListener(down, start, options);
        panel.addEventListener(down, start, options);
    } else {
        document.addEventListener(down, start, options);
    }
}
