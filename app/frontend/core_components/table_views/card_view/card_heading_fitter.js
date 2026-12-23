// Fit mounted result titles together. Height changes must never reschedule a fit.
import { addCardResourceListener, registerCardResource } from './card_resource_lifecycle.js';

const pending = new Set();
const widths = new WeakMap();
const iconCandidates = new WeakSet();
let observer, frame;

function fit() {
    frame = null;
    const titles = [...pending].filter(title => title.isConnected && title.clientWidth);
    pending.clear();
    fitFonts(titles);
    // Test the actual grid with its icon column reserved, in one batch before
    // paint. This handles rem scaling, padding, bidi runs and fractional widths
    // without duplicating CSS geometry or measuring a hidden icon.
    const candidates = titles.filter(title => iconCandidates.has(title));
    // Already wrapped at full width? Keep the existing fit without another pass.
    const probes = candidates.filter(title => title.dataset.headingIcon !== 'shown' && fitsOneLine(title));
    for (const title of probes) title.dataset.headingIcon = 'shown';
    const wrapped = candidates.filter(title => title.dataset.headingIcon === 'shown' && !fitsOneLine(title));
    for (const title of wrapped) title.dataset.headingIcon = 'multiline';
    if (wrapped.length) fitFonts(wrapped);
}

function fitsOneLine(title) {
    const field = title.querySelector('.header_value');
    if (!field || !field.clientWidth) return false;
    const lineHeight = parseFloat(getComputedStyle(field).lineHeight);
    if (field.clientHeight > lineHeight * 1.5 || field.scrollWidth > field.clientWidth + 1) return false;
    const range = document.createRange();
    range.selectNodeContents(field);
    if (!range.getClientRects) return field.clientHeight <= lineHeight * 1.5;
    const rects = [...range.getClientRects()].filter(rect => rect.width > 0);
    if (!rects.length) return field.clientHeight <= lineHeight * 1.5;
    const tolerance = Number.isFinite(lineHeight) ? lineHeight / 2 : 1;
    return rects.every(rect => Math.abs(rect.top - rects[0].top) < tolerance);
}

function fitFonts(titles) {
    for (const size of ['1.6rem', '1.4rem', '1.25rem', '1.1rem']) {
        for (const title of titles) title.style.setProperty('--card-heading-font-size', size);
        titles = titles.filter(title => {
            const field = title.querySelector('.header_value');
            return field && (field.scrollHeight > field.clientHeight + 1 || field.scrollWidth > field.clientWidth + 1);
        });
        if (!titles.length) break;
    }
}

function schedule(title) {
    pending.add(title);
    frame ??= requestAnimationFrame(fit);
}

export function bindCardHeading(card, block) {
    const titles = [...block.querySelectorAll('.card_header')];
    let enabled = false, mounted = false, previous;
    const mutations = new MutationObserver(() => titles.forEach(schedule));
    function stop() {
        mutations.disconnect();
        for (const title of titles) {
            observer?.unobserve(title);
            widths.delete(title);
            pending.delete(title);
            title.style.removeProperty('--card-heading-font-size');
        }
    }
    function start() {
        if (!enabled || !mounted || typeof ResizeObserver === 'undefined') return;
        observer ??= new ResizeObserver(entries => {
            for (const { target, contentRect } of entries) {
                if (!target.hasAttribute('data-multiline') || widths.get(target) === contentRect.width) continue;
                widths.set(target, contentRect.width);
                schedule(target);
            }
        });
        for (const title of titles) {
            observer.observe(title);
            schedule(title);
        }
        mutations.observe(block, { childList: true, subtree: true, characterData: true });
        document.fonts?.ready.then(() => { if (mounted && enabled) titles.forEach(schedule); });
    }
    card._refreshHeading = (layout, showIcon = false, style) => {
        const next = layout === 'beside_image_multi_line';
        const key = `${layout}:${showIcon}:${style}`;
        if (previous === key) return;
        previous = key;
        enabled = next;
        if (!enabled) stop();
        for (const title of titles) {
            const hasSymbol = card.classList.contains('card--modern') || title.classList.contains('card_header--with-dataset-icon');
            const available = showIcon && hasSymbol;
            if (available && titles.length === 1 && enabled) iconCandidates.add(title);
            else iconCandidates.delete(title);
            title.dataset.headingIcon = !available ? 'off' : enabled || titles.length > 1 ? 'multiline' : 'shown';
            title.toggleAttribute('data-multiline', enabled);
            const field = title.querySelector('.header_value');
            if (!field) continue;
            if (enabled) {
                field.dataset.readingLanguage = title.dataset.headingLanguage;
                field.dataset.readingLimit = '600';
            } else {
                delete field.dataset.readingLanguage;
                delete field.dataset.readingLimit;
                field.querySelectorAll('[data-hyphenated-run]').forEach(run => run.replaceWith(run.textContent));
            }
        }
        start();
    };
    addCardResourceListener(card, 'easelect:card-mounted', () => { mounted = true; start(); });
    registerCardResource(card, () => { mounted = false; stop(); delete card._refreshHeading; });
}
