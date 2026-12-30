// @vitest-environment node
// filterbar_layout_css.test.js
// Verifies stylesheet-only contracts owned by the main filterbar layout.
// Exists to catch visual regressions that do not require jsdom behavior.

import { describe, expect, test } from 'vitest';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { readFileSync } from 'node:fs';

const CURRENT_DIR = dirname(fileURLToPath(import.meta.url));

function readSiblingCss(filename) {
    return readFileSync(resolve(CURRENT_DIR, filename), 'utf8');
}

function extractRule(css, selector) {
    const escapedSelector = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const match = new RegExp(`(^|\\n)${escapedSelector}\\s*\\{`).exec(css);
    const startIndex = match?.index ?? -1;
    expect(startIndex, `Missing CSS rule for ${selector}`).toBeGreaterThanOrEqual(0);
    const bodyStart = startIndex + (match?.[0].length ?? 0);
    const bodyEnd = css.indexOf('}', bodyStart);
    expect(bodyEnd, `Missing CSS rule end for ${selector}`).toBeGreaterThan(bodyStart);
    return css.slice(bodyStart, bodyEnd);
}

describe('filterbar layout CSS', () => {
    test('truncates column titles and keeps header sort beside the disclosure', () => {
        const css = readSiblingCss('filter_list/favefox_style_filters_container/favefox_style_filter_bar.css');
        const title = extractRule(css, '.favefox-filterbar .filter-header h3');
        expect(title).toContain('text-overflow: ellipsis');
        expect(title).toContain('white-space: nowrap');
        expect(css).not.toMatch(/hyphens:\s*auto|filter-section-hover-actions/);
        expect(css).toMatch(/\.filter-section-actions,[^{]+\{[^}]*display: flex/);
        expect(extractRule(css, '.favefox-filterbar .filter-header > .sort_button[data-sort-state="asc"],\n.favefox-filterbar .filter-header > .sort_button[data-sort-state="desc"]')).toContain('var(--fw-color-primary)');
        expect(css).toContain('user-select: none');
    });

    test('keeps the sidebar search field and Sort by row inset like column filters', () => {
        const morphing = readSiblingCss('morphing_filterbar_content.css');
        const searchRow = extractRule(morphing, '.filterbar-panel-body .filterbar-text-search-row');
        expect(searchRow).toContain('padding: 0 15px 12px');
        expect(searchRow).toContain('box-sizing: border-box');
        const favefox = readSiblingCss('filter_list/favefox_style_filters_container/favefox_style_filter_bar.css');
        expect(extractRule(favefox, '.favefox-filterbar .filter-content')).toContain('padding: 0 15px');
    });

    test('places Clear on the Filter results heading row and keeps column dividers visible', () => {
        const morphing = readSiblingCss('morphing_filterbar_content.css');
        expect(extractRule(morphing, '.filterbar-disclosure-section.filterbar-filters-section')).toContain('display: grid');
        expect(extractRule(morphing, '.filterbar-filters-section > .filterbar-section-heading')).toContain('grid-column: 1 / -1');
        const clear = extractRule(morphing, '.filterbar-filters-section > .filterbar-filters-clear-button.reset-search-button');
        expect(clear).toContain('grid-column: 2');
        expect(clear).toContain('background: transparent');
        expect(clear).toContain('border: none');
        expect(extractRule(morphing, '.filterbar-panel-body .favefox-filterbar .filter-section')).toContain('border-bottom-color: var(--border_color, var(--fw-color-border))');
        const favefox = readSiblingCss('filter_list/favefox_style_filters_container/favefox_style_filter_bar.css');
        expect(extractRule(favefox, '.favefox-filterbar .filter-section')).toContain('border-bottom: 1px solid var(--border_color, var(--fw-color-border))');
        expect(favefox).not.toContain('nth-child(even)');
    });

    test('centres the shared sort label at every width and lets Reset wrap', () => {
        const css = readSiblingCss('filterbar.css');
        const sort = extractRule(css, '.sort-dropdown-wrapper');
        expect(sort).toContain('align-items: center');
        expect(sort).toContain('minmax(0, 1fr)');
        expect(sort).toContain('flex: 1 1 16rem');
        expect(css.match(/\.sort-dropdown-wrapper\s*\{/g)).toHaveLength(1);
        expect(css).not.toContain('[data-lang-key="sort_by"]');
        expect(extractRule(css, '.dataset-filter-primary-actions')).toContain('flex-wrap: wrap');
        expect(extractRule(css, '.dataset-filter-primary-actions.dataset-filter-row-spread')).toContain('display: flex');
    });

    test('keeps hidden Display settings and the field selector out of the panel layout', () => {
        expect(extractRule(readSiblingCss('filterbar_layout.css'), '.filterbar-style-section[hidden],\n.column-preset-row[hidden]')).toContain('display: none');
    });

    test('gives the style disclosure full width and bounds its preferences fieldset', () => {
        const css = readSiblingCss('filterbar_layout.css');
        const marginSelector = css.match(/\.filterbar-panel-body > :not\(([^)]+)\)/)[1];
        expect(marginSelector.split(', ')).toContain('.filterbar-style-section');
        const fullWidth = extractRule(css, '.filterbar-panel-body > .filterbar-style-section,\n.filterbar-panel-body > .column-preset-row,\n.filterbar-panel-body > .favefox-filterbar-wrapper');
        expect(fullWidth).toContain('width: 100%');
        expect(fullWidth).toContain('box-sizing: border-box');
        const preferences = extractRule(css, '.filterbar-preference-controls');
        for (const declaration of ['box-sizing: border-box', 'min-width: 0', 'width: 100%', 'margin: 0']) {
            expect(preferences).toContain(declaration);
        }
    });
    test('uses the shared SVG info control with a click disclosure panel', () => {
        const css = readSiblingCss('../admin_tools/admin_version_info_indicator.css');
        const shellRule = extractRule(css, '.filterbar-clock-bar__version-info-shell');
        const indicatorRule = extractRule(css, '.filterbar-clock-bar__version-info');
        const iconRule = extractRule(css, '.filterbar-clock-bar__version-info-icon');
        const panelRule = extractRule(css, '.filterbar-clock-bar__version-info-panel');
        const keyRule = extractRule(css, '.filterbar-clock-bar__version-info-key');

        expect(shellRule).toContain('right: 8px');
        expect(shellRule).toContain('transform: translateY(-50%)');
        expect(indicatorRule).toContain('width: 18px');
        expect(indicatorRule).toContain('height: 18px');
        expect(indicatorRule).toContain('border: 0');
        expect(iconRule).toContain('pointer-events: none');
        expect(panelRule).toContain('position: fixed');
        expect(panelRule).toContain('z-index: calc(var(--z-modal, 101000) + 10)');
        expect(panelRule).not.toContain('bottom:');
        expect(panelRule).not.toContain('right:');
        expect(panelRule).toContain('border-collapse: separate');
        expect(panelRule).toContain('border-spacing: 0 2px');
        expect(keyRule).toContain('padding: 0 19px 0 0');
    });
});
