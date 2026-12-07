// mobile_topbar_search_controller.js
// Toggles the existing dataset search field on phones and measured desktop button layouts.
// Connects translated button state to shared search input, results panel and view lifetime.
// Covers the name in the same row while keeping corner controls stationary.
import { createMaskIconSpan } from '../../icons/icon_mask_builder.js';
import { getLanguageWithBrowserFallback } from '../state_stores/lang_preference_reader.js';
import { getTranslationForKey } from '../lang/translation_handler.js';
import { syncMobileSiteIdentity } from './mobile_site_identity_builder.js';
import { bindDatasetSiteSearch } from './text_search/dataset_site_search_binding.js';
import { isSiteSearchDataset } from '../front_page/site_search_scope.js';

export const SEARCH_FIELD_MIN_WIDTH = 280;

/** Decide from full title and field-mode controls, independently of the current mode. */
export function shouldUseTopbarSearchButton({ innerWidth, titleWidth, startWidth, endWidth, columnGap }) {
    return titleWidth + startWidth + SEARCH_FIELD_MIN_WIDTH + endWidth + 2 * columnGap > innerWidth;
}

const COPY = {
    fi: ['Näytä haku', 'Piilota haku'],
    en: ['Show search', 'Hide search'],
    'zh-CN': ['显示搜索', '隐藏搜索'],
    'zh-TW': ['顯示搜尋', '隱藏搜尋'],
    'zh-HK': ['顯示搜尋', '隱藏搜尋'],
};

// Runtime observes this subtree. Unchanged renders must not enqueue another sync.
function setAttributeIfChanged(element, attribute, value) {
    if (element && element.getAttribute(attribute) !== value) element.setAttribute(attribute, value);
}
function setPropertyIfChanged(element, property, value) {
    if (element && element[property] !== value) element[property] = value;
}

/**
 * The toggle controls visibility only; submission stays with the existing search component.
 * Typing two characters also opens Home's results panel below the field (K101), in every mode.
 */
export function createMobileTopbarSearchController(bar) {
    const search = bar.querySelector('.dataset-search-panel');
    const identity = bar.querySelector('.dataset-shared-topbar__site-identity');
    const title = bar.querySelector('.dataset-shared-topbar__dataset-title');
    const inner = bar.querySelector('.dataset-shared-topbar__inner');
    const start = bar.querySelector('.dataset-shared-topbar__slot--start');
    const end = bar.querySelector('.dataset-shared-topbar__slot--end');
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'dataset-shared-topbar__search-toggle';
    button.dataset.testid = 'mobile-search-toggle';
    search.id ||= `${bar.dataset.filterbarSharedTopbarFor}_mobile_topbar_search`;
    button.setAttribute('aria-controls', search.id);
    const searchIcon = '/frontend/icons/general/dataset-search-icon.svg';
    let renderedIcon = searchIcon;
    button.append(createMaskIconSpan(searchIcon, ['filterbar-section-heading-icon']));
    end.append(button);
    const lifetime = new AbortController();
    const originalInputs = new WeakMap();
    let article = false;
    let hero = false;
    let phone = false;
    let active = false;
    let open = false;
    let buttonMode = false;
    let destroyed = false;
    let renderedMode = null;
    let rendering = false;
    const fieldRow = search.querySelector('.dataset-search-input-row');
    const field = search.querySelector('.dataset-search-input');
    const isToggled = () => phone || buttonMode;
    // Every dataset field's results panel (dataset_site_search_binding.js); the bar
    // adds Home's sheet geometry on phones and its toggled-field rules below.
    const siteSearch = field && fieldRow && isSiteSearchDataset(bar.dataset.filterbarSharedTopbarFor) ? bindDatasetSiteSearch({
        dataset: bar.dataset.filterbarSharedTopbarFor,
        input: field,
        row: fieldRow,
        root: search,
        id: `${bar.dataset.filterbarSharedTopbarFor}_site_search_panel`,
        isAvailable: () => active && !search.hidden && search.isConnected,
        isSheet: () => phone,
        getSheetTop: () => bar.getBoundingClientRect().bottom,
        getBounds: () => bar.getBoundingClientRect(),
        getAlign: () => buttonMode ? 'start' : 'end',
        contains: target => button.contains(target),
        tabScope: bar,
        onClose: onResultsClose,
    }) : null;

    // Dismissing the results of a toggled search, or following one of them, closes
    // the field as well, as Home's phone sheet and button-mode field do. Fewer than
    // two characters, a committed search or a field-mode bar keep the field.
    function onResultsClose(restore, reason) {
        const focusLeft = document.activeElement === document.body || search.contains(document.activeElement);
        const closesField = ['dismiss', 'focus', 'link'].includes(reason) && isToggled() && open && !rendering;
        if (!closesField) return false;
        open = false;
        render();
        if (restore || focusLeft) button.focus({ preventScroll: true });
        return true;
    }

    // Read occupied controls, not a stretched grid track. Excluding the toggle
    // also excludes its gap, so entering button mode cannot change the decision.
    function occupiedWidth(slot, excluded) {
        const style = getComputedStyle(slot);
        const number = value => Number.parseFloat(value) || 0;
        const children = [...slot.children].filter(child => child !== excluded
            && child.getBoundingClientRect().width > 0);
        return children.reduce((width, child) => {
            const childStyle = getComputedStyle(child);
            return width + child.getBoundingClientRect().width
                + number(childStyle.marginInlineStart) + number(childStyle.marginInlineEnd);
        }, 0) + Math.max(0, children.length - 1) * number(style.columnGap)
            + number(style.paddingInlineStart) + number(style.paddingInlineEnd);
    }

    function measure() {
        if (destroyed) return;
        const width = inner.getBoundingClientRect().width;
        let nextButtonMode = false;
        if (!phone && width > 0) {
            const columnGap = Number.parseFloat(getComputedStyle(inner).columnGap) || 0;
            const startWidth = occupiedWidth(start, title);
            const endWidth = Math.max(occupiedWidth(end, button), Number.parseFloat(getComputedStyle(end).minWidth) || 0);
            nextButtonMode = shouldUseTopbarSearchButton({ innerWidth: width,
                titleWidth: title?.scrollWidth ?? 0, startWidth, endWidth, columnGap });
            const offsets = { '--topbar-search-start': startWidth,
                '--topbar-search-end': end.getBoundingClientRect().width + columnGap };
            for (const [property, value] of Object.entries(offsets)) {
                if (inner.style.getPropertyValue(property) !== `${value}px`) inner.style.setProperty(property, `${value}px`);
            }
        }
        if (buttonMode !== nextButtonMode) {
            buttonMode = nextButtonMode;
            open = false;
        }
        render();
        siteSearch?.panel.place();
    }

    function refreshCopy() {
        const language = getLanguageWithBrowserFallback();
        const copy = COPY[language === 'ch' ? 'zh-CN' : language === 'yue' ? 'zh-HK' : language] || COPY.en;
        const key = open ? 'filterbar_hide_search' : 'filterbar_show_search';
        setAttributeIfChanged(button, 'data-aria-label-lang-key', key);
        setAttributeIfChanged(button, 'data-title-lang-key', key);
        const label = getTranslationForKey(key, { fallback: copy[Number(open)], countUsage: false });
        setPropertyIfChanged(button, 'title', label);
        setAttributeIfChanged(button, 'aria-label', label);
    }

    function render() {
        const toggled = phone || buttonMode;
        const mode = phone ? 'phone' : buttonMode ? 'button' : 'field';
        if (bar.dataset.topbarSearchMode !== mode) bar.dataset.topbarSearchMode = mode;
        // On phones the open state also hides the filter-bar toggle (dataset_corner_controls.css).
        if (bar.dataset.topbarSearchOpen !== String(open)) bar.dataset.topbarSearchOpen = String(open);
        setPropertyIfChanged(button, 'hidden', hero || !toggled);
        setPropertyIfChanged(button, 'tabIndex', !hero && toggled && active ? 0 : -1);
        setAttributeIfChanged(button, 'aria-hidden', String(hero || !toggled || !active));
        setAttributeIfChanged(button, 'aria-pressed', String(open));
        setAttributeIfChanged(button, 'aria-expanded', String(open));
        const visible = !hero && (!toggled || open);
        // Crossing a mode boundary or hiding the field disposes its results, as on Home.
        // Focus inside them moves to the control that now owns the search.
        const results = siteSearch?.panel;
        let focusInResults = false;
        if (results?.isOpen() && (!visible || !active || mode !== renderedMode)) {
            focusInResults = results.element.contains(document.activeElement);
            rendering = true;
            try { results.close(false, 'hidden'); } finally { rendering = false; }
        }
        renderedMode = mode;
        setPropertyIfChanged(search, 'hidden', !visible);
        setPropertyIfChanged(search, 'inert', !visible);
        setAttributeIfChanged(search, 'aria-hidden', String(!visible));
        if (!visible && search.contains(document.activeElement)) document.activeElement.blur();
        setPropertyIfChanged(identity, 'hidden', !phone || open);
        setAttributeIfChanged(identity, 'aria-hidden', String(!phone || open));
        setPropertyIfChanged(title, 'hidden', hero);
        setAttributeIfChanged(title, 'aria-hidden', String(hero || phone || open));
        const icon = phone && open ? '/frontend/icons/general/dataset-search-off-icon.svg' : searchIcon;
        if (renderedIcon !== icon) {
            renderedIcon = icon;
            button.replaceChildren(createMaskIconSpan(icon, ['filterbar-section-heading-icon']));
        }
        syncMobileSiteIdentity(identity, phone && article ? title?.textContent || '' : null);
        const input = search.querySelector('.dataset-search-input');
        if (input && (phone || originalInputs.has(input))) {
            if (!originalInputs.has(input)) originalInputs.set(input, {
                key: input.dataset.langKey, placeholder: input.placeholder,
            });
            const original = originalInputs.get(input);
            const key = phone ? 'search' : original.key;
            if (key) setAttributeIfChanged(input, 'data-lang-key', key);
            else if (input.hasAttribute('data-lang-key')) input.removeAttribute('data-lang-key');
            const placeholder = key ? getTranslationForKey(key, {
                fallback: phone ? 'Search…' : original.placeholder, countUsage: false,
            }) : original.placeholder;
            setPropertyIfChanged(input, 'placeholder', placeholder);
            if (!phone) originalInputs.delete(input);
        }
        refreshCopy();
        // After the bar is updated: its field, its toggle, or the hero's field.
        if (focusInResults) siteSearch.focusLanding([field, button]);
    }

    function close() {
        open = false;
        render();
        button.focus({ preventScroll: true });
    }

    button.addEventListener('click', event => {
        event.stopPropagation();
        if ((!phone && !buttonMode) || !active) return;
        if (open) close();
        else {
            open = true;
            render();
            search.querySelector('input:not([type="checkbox"]):not([disabled])')?.focus({ preventScroll: true });
        }
    }, { signal: lifetime.signal });
    bar.addEventListener('keydown', event => {
        if (event.key !== 'Escape' || !open) return;
        event.preventDefault();
        event.stopPropagation();
        close();
    }, { signal: lifetime.signal });
    // Existing committed-search notification from text_search/dataset_search_clearer.js.
    // The binding closes the results; the toggled field closes as before.
    window.addEventListener('dataset-committed-search-changed', event => {
        if (open && event.detail?.dataset === bar.dataset.filterbarSharedTopbarFor && event.detail.committed) close();
    }, { signal: lifetime.signal });
    const languageObserver = new MutationObserver(measure);
    languageObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['lang'] });
    const titleObserver = new MutationObserver(measure);
    // A host without a heading has no title width or title mutations to measure.
    if (title) titleObserver.observe(title, { childList: true, characterData: true, subtree: true,
        attributes: true, attributeFilter: ['class', 'style'] });
    const resizeObserver = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(measure);
    // In button mode the start track can stay fixed while its menu animates.
    for (const element of [bar, inner, start, title, end, ...start.children].filter(Boolean)) resizeObserver?.observe(element);
    document.fonts?.addEventListener('loadingdone', measure, { signal: lifetime.signal });
    document.fonts?.ready.then(measure);
    return {
        sync(state) {
            hero = Boolean(state.hero);
            if (hero || phone !== state.phone || !state.active) open = false;
            phone = state.phone;
            article = Boolean(state.article);
            active = state.active;
            measure();
        },
        destroy() {
            destroyed = true;
            siteSearch?.destroy();
            lifetime.abort(); languageObserver.disconnect(); titleObserver.disconnect();
            resizeObserver?.disconnect(); button.remove();
        },
    };
}
