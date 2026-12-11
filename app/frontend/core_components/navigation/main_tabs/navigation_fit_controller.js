// navigation_fit_controller.js
// Hides complete trailing destinations when their measured row no longer fits.
// Connects the existing tab projection to container, font and copy changes.
// Keeps the full navigation model in the menu and removes hidden buttons from tab order.

const NAVIGATION_EDGE_GAP = 20;

/** Count a prefix that fits without shrinking labels or leaving half a button. */
export function countFittingNavigationButtons(widths, availableWidth, gap = 0) {
    let occupied = 0;
    let count = 0;
    for (const width of widths) {
        const next = occupied + (count ? gap : 0) + width;
        if (next > availableWidth) break;
        occupied = next;
        count++;
    }
    return count;
}

// Keep fitting against the original nav box. Only the painted buttons move.
function navigationGroupOffset(element, groupWidth, allFit, watch) {
    const homeRow = element.closest('.front-page > .front-page-top-row');
    const bar = homeRow || element.closest('.dataset-shared-topbar[data-topbar-mode="hero"]')
        ?.querySelector('.dataset-shared-topbar__inner');
    if (!bar) return 0;
    const barBox = bar.getBoundingClientRect();
    const navBox = element.getBoundingClientRect();
    let leftLimit = navBox.left;
    let rightLimit = navBox.right;
    if (homeRow) {
        watch(homeRow);
        // Only occupied Home controls on this flex line need clearance. A wrapped
        // sibling leaves the original nav edge and the row's outer padding in place.
        for (const edge of homeRow.children) {
            if (edge === element) continue;
            watch(edge);
            const box = edge.getBoundingClientRect();
            if (!box.width || box.bottom <= navBox.top || box.top >= navBox.bottom) continue;
            if (box.right <= navBox.left) leftLimit = Math.max(leftLimit, box.right + NAVIGATION_EDGE_GAP);
            if (box.left >= navBox.right) rightLimit = Math.min(rightLimit, box.left - NAVIGATION_EDGE_GAP);
        }
    } else {
        const start = bar.querySelector('.dataset-shared-topbar__slot--start');
        const end = bar.querySelector('.dataset-shared-topbar__slot--end');
        if (!start || !end) return 0;
        // Swapping equally wide edge controls can leave the nav width unchanged.
        watch(start);
        watch(end);
        leftLimit = start.getBoundingClientRect().right + NAVIGATION_EDGE_GAP;
        rightLimit = end.getBoundingClientRect().left - NAVIGATION_EDGE_GAP;
        // The site's article links share the row to the tabs' right; centred tabs never cover them.
        const articles = element.parentElement?.querySelector(':scope > .site-article-buttons:not([hidden])');
        if (articles) {
            watch(articles);
            const box = articles.getBoundingClientRect();
            if (box.width) rightLimit = Math.min(rightLimit, box.left - NAVIGATION_EDGE_GAP);
        }
    }
    if (!allFit || groupWidth > rightLimit - leftLimit) return 0;
    const centeredLeft = barBox.left + (barBox.width - groupWidth) / 2;
    const left = Math.max(leftLimit, Math.min(centeredLeft, rightLimit - groupWidth));
    return left - (navBox.left + (navBox.width - groupWidth) / 2);
}

function applyNavigationOffset(element, offset) {
    element.classList.toggle('hero-dataset-tabs--centered', offset !== 0);
    if (offset) element.style.setProperty('--dataset-navigation-offset', `${offset}px`);
    else element.style.removeProperty('--dataset-navigation-offset');
}

/**
 * Measure original nodes synchronously; temporary measuring styles never paint.
 * onMeasure receives every destination's natural width, hidden ones included, so
 * an owner can size the row from them without depending on what fitting hid.
 */
export function createNavigationFitController(element, { onMeasure } = {}) {
    let destroyed = false;
    let frame = 0;
    const view = element.ownerDocument.defaultView;
    function sync() {
        if (destroyed) return;
        // Dataset destinations are links (hero_dataset_tabs.js); Home is measured on its own below.
        const buttons = [...element.querySelectorAll(':scope > :is(button, a):not(.top-nav-home-button)')];
        // Only Home's phone layout restores every destination, including buttons
        // hidden before crossing 700px. Dataset projections keep their fit rule.
        if (element.closest('.front-page-scroller > .front-page-top-row')) {
            buttons.forEach(button => { button.hidden = false; });
            applyNavigationOffset(element, 0);
            return;
        }
        const availableWidth = element.clientWidth;
        if (!availableWidth) return; // An inactive view is measured when it becomes visible.
        const widths = buttons.map(button => {
            const previousStyle = button.getAttribute('style');
            const wasHidden = button.hidden;
            button.style.cssText += ';position:absolute;visibility:hidden;display:inline-flex;width:max-content;max-width:none;';
            button.hidden = false;
            const width = button.getBoundingClientRect().width;
            button.hidden = wasHidden;
            // Restore through CSSOM: the page's CSP rejects style-attribute writes.
            // Clear the measuring rules before removing an originally absent attribute.
            button.style.cssText = previousStyle || '';
            if (previousStyle === null) button.removeAttribute('style');
            return width;
        });
        const gap = Number.parseFloat(view.getComputedStyle(element).columnGap) || 0;
        const home = element.querySelector(':scope > .top-nav-home-button');
        // The owner sizes the row from full widths, so Home is measured uncompacted too.
        home?.classList.remove('top-nav-home-button--compact');
        onMeasure?.(widths, gap);
        if (home) {
            // Keep Home and the first dataset together when translated labels
            // exhaust the row; retain the full accessible name on the link.
            home.classList.toggle('top-nav-home-button--compact',
                home.getBoundingClientRect().width + (widths[0] || 0) + (buttons.length ? gap : 0) > availableWidth);
        }
        const reserved = home ? home.getBoundingClientRect().width + (buttons.length ? gap : 0) : 0;
        const count = countFittingNavigationButtons(widths, availableWidth - reserved, gap);
        buttons.forEach((button, index) => {
            const hidden = index >= count;
            if (hidden && button === element.ownerDocument.activeElement) {
                // The menu is the durable route to every hidden destination.
                // Home follows the same visible opener/closer selection as datasets.
                const menu = element.closest('.dataset-shared-topbar')?.querySelector('[data-navbar-menu-button="true"][aria-hidden="false"]')
                    || element.ownerDocument.querySelector('[data-navbar-menu-button="true"][aria-hidden="false"], #hideMenuButton[aria-hidden="false"]')
                    || element.ownerDocument.getElementById('showMenuButton');
                menu?.focus({ preventScroll: true });
            }
            button.hidden = hidden;
        });
        if (element.classList.contains('hero-dataset-tabs')) {
            const groupWidth = reserved + widths.reduce((sum, width) => sum + width, 0)
                + Math.max(0, widths.length - 1) * gap;
            const allFit = count === buttons.length && !home?.classList.contains('top-nav-home-button--compact');
            applyNavigationOffset(element, navigationGroupOffset(element, groupWidth, allFit, watch));
        }
    }
    function schedule() {
        if (frame || destroyed) return;
        frame = view.requestAnimationFrame(() => { frame = 0; sync(); });
    }
    // A resize callback runs after layout and before paint. Fitting there, not one
    // frame later, keeps the previous offset from painting on the new row: Home's
    // menu slot appears or disappears in a single frame (owner, 21.11.2026).
    function syncBeforePaint() {
        if (frame) view.cancelAnimationFrame(frame);
        frame = 0;
        const before = [...observed].map(target => [target, sizeOf(target)]);
        sync();
        // Hiding the last visible or a squeezed destination can resize this row or the
        // Home row around it. The observer would skip that change and report a
        // resize-loop error, so a resized element is observed afresh from the next
        // frame, which refits once more (Codex review, 21.11.2026).
        for (const [target, size] of before) {
            if (sizeOf(target) === size) continue;
            observer.unobserve(target);
            observeNextFrame(target);
        }
    }
    const observer = typeof view.ResizeObserver === 'function' ? new view.ResizeObserver(syncBeforePaint) : null;
    // Every element this controller observes: the row itself, then Home's row or the
    // dataset bar's edges once fitting has found them.
    const observed = new Set();
    function sizeOf(target) {
        const box = target.getBoundingClientRect();
        return `${box.width}x${box.height}`;
    }
    function observeNextFrame(target) {
        view.requestAnimationFrame(() => { if (!destroyed) observer.observe(target); });
    }
    if (observer) {
        observer.observe(element);
        observed.add(element);
    }
    // A bar or edge first observed inside that callback would also be skipped,
    // so it starts being observed next frame.
    function watch(target) {
        if (!observer || observed.has(target)) return;
        observed.add(target);
        observeNextFrame(target);
    }
    // Home can change hosts or its site-name label without resizing this row.
    // Refit after either change; fitting's style/hidden writes are not observed.
    const children = new view.MutationObserver(schedule);
    children.observe(element, { childList: true, subtree: true, characterData: true });
    view.addEventListener('resize', schedule);
    element.ownerDocument.fonts?.addEventListener('loadingdone', schedule);
    return {
        sync: schedule,
        destroy() {
            destroyed = true;
            observer?.disconnect();
            observed.clear();
            children.disconnect();
            if (frame) view.cancelAnimationFrame(frame);
            view.removeEventListener('resize', schedule);
            element.ownerDocument.fonts?.removeEventListener('loadingdone', schedule);
        },
    };
}
