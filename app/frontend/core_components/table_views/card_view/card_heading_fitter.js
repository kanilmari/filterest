// card_heading_fitter.js
// Fit mounted result titles together without rescheduling on height changes.
// The layout setting controls symbol visibility across all mounted cards.
// Font fitting never measures a title to decide whether to show its symbol.
import { addCardResourceListener, registerCardResource } from './card_resource_lifecycle.js';

const pending = new Set();
const widths = new WeakMap();
let observer, frame;

function fit() {
    frame = null;
    const titles = [...pending].filter(title => title.isConnected && title.clientWidth);
    pending.clear();
    fitFonts(titles);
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
            const available = showIcon && !enabled && titles.length === 1 && hasSymbol;
            title.dataset.headingIcon = available ? 'shown' : 'off';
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
