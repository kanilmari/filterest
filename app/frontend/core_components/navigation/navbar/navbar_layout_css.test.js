// @vitest-environment node
// navbar_layout_css.test.js
// Verifies stylesheet-only contracts for the fixed navbar shell.

import { describe, expect, test } from 'vitest';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { readFileSync } from 'node:fs';
import { requireNodeDependency } from '../../../../server_tools/lib/node_dependency_loader.mjs';

const CURRENT_DIR = dirname(fileURLToPath(import.meta.url));
const postcss = requireNodeDependency('postcss');

/** Declarations of the top-level rule with exactly this selector, in source order. */
function declarationsOf(css, selector) {
    const rule = postcss.parse(css).nodes.find(node => node.type === 'rule' && node.selector === selector);
    return rule ? rule.nodes.filter(node => node.type === 'decl').map(({ prop, value }) => [prop, value]) : null;
}

describe('navbar layout CSS', () => {
    test('reserves the shared front-page track before tabs, the article index link and favorites', () => {
        const css = readFileSync(resolve(CURRENT_DIR, 'navbar_layout.css'), 'utf8');
        expect(declarationsOf(css, '#navbar > #navbarScroll')).toContainEqual(
            ['grid-template-areas', '"auth" "front-page" "tabs" "articles" "favorites" "admin" "cookie-settings"']);
        // #176: the every-page article links add their row only while shown (no extra 2px gap otherwise).
        expect(declarationsOf(css, '#navbar > #navbarScroll:has(> #navbarSiteArticles:not([hidden]))')).toEqual(
            [['grid-template-areas', '"auth" "front-page" "tabs" "site-articles" "articles" "favorites" "admin" "cookie-settings"']]);
        expect(css).toMatch(/#navbarScroll > #navbarSiteArticles \{\s*grid-area: site-articles;/);
        expect(css).toMatch(/#navbarScroll > #navbarAllArticles \{\s*grid-area: articles;/);
        // "Cookie settings" (EV4) closes the menu instead of filling the first free track.
        const cookieCss = readFileSync(resolve(CURRENT_DIR, '../../cookie_consent/cookie_consent.css'), 'utf8');
        expect(cookieCss).toMatch(/#navbarScroll > \.navbar-cookie-settings \{\s*grid-area: cookie-settings;/);
        expect(declarationsOf(css, '#navbar > #navbarScroll')).toContainEqual(['align-content', 'start']);
        expect(css).not.toMatch(/grid-row:\s*\d/);
    });

    test("keeps the article index link clear of the menu's 2px right edge", () => {
        // The edge is #navbar's own inset shadow; a hovered link's background painted over it.
        const css = readFileSync(resolve(CURRENT_DIR, 'navbar_layout.css'), 'utf8');
        expect(css).toContain('box-shadow: inset -2px 0 0 0 var(--border_color);');
        const rule = css.match(/#navbarScroll > #navbarAllArticles \{([^}]*)\}/)?.[1] || '';
        expect(rule).toMatch(/margin:\s*12px 2px 0 0;/);
    });

    // Owner 26.11.2026: the controls row and the rest of the menu truly share its height, so
    // nothing scrolls beneath the row (a frosted row showed menu text through it).
    test('splits the menu into a fixed controls row and a scrolling region below it', () => {
        const css = readFileSync(resolve(CURRENT_DIR, 'navbar_layout.css'), 'utf8');
        const navbar = declarationsOf(css, '#navbar');
        expect(navbar).toEqual(expect.arrayContaining([
            ['display', 'grid'],
            ['height', '100vh'], ['height', '100dvh'],
            ['overflow', 'hidden'],
        ]));
        // Row one is the controls row at its fixed height; row two takes the rest and may shrink to zero.
        const template = navbar.find(([prop]) => prop === 'grid-template')?.[1].replace(/\s+/g, ' ');
        expect(template).toBe('"controls" var(--navbar-controls-height) "sections" minmax(0, 1fr) / minmax(0, 1fr)');
        // The outer menu neither scrolls nor flips its own direction any more; only the region does.
        expect(navbar.filter(([prop]) => ['overflow', 'direction', 'gap', 'row-gap'].includes(prop)))
            .toEqual([['overflow', 'hidden']]);
        const region = declarationsOf(css, '#navbar > #navbarScroll');
        expect(region).toEqual(expect.arrayContaining([
            ['grid-area', 'sections'], ['min-height', '0'], ['min-width', '0'],
            ['overflow', 'hidden auto'], ['direction', 'rtl'],
            // The gap the one-grid menu left between the controls row and the first section.
            ['padding-top', '2px'], ['gap', '2px'],
        ]));
        // The region paints nothing, so the menu's inset edge shows through it (G24).
        expect(region.filter(([prop]) => prop.startsWith('background'))).toEqual([]);
        expect(declarationsOf(css, '#navbar *')).toEqual([['direction', 'ltr']]);
        // The narrow dataset drawer keeps the right-to-left region from growing out of its left edge.
        expect(declarationsOf(css, '.body_content:has(.content_div:not(.hidden) .dataset-shared-topbar) #navbar:not(.collapsed) > #navbarScroll'))
            .toEqual([['grid-template-columns', 'minmax(0, 1fr)']]);
        expect(css).not.toMatch(/#navbar > \*:not\(/);
        expect(css).not.toContain('.vertical-nav');
    });

    test('keeps the opening top row neutral except for its menu button', () => {
        const css = readFileSync(resolve(CURRENT_DIR, 'navbar_layout.css'), 'utf8');

        expect(css).toContain('#navbar.navbar-opening .top-button-bar,');
        expect(css).toContain('#navbar.navbar-opening .top-button-bar * {');
        expect(css).toContain('cursor: default !important;');
        expect(css).toContain('#navbar.navbar-opening #hideMenuButton,');
        expect(css).toContain('#navbar.navbar-opening #hideMenuButton * {');
        expect(css).toContain('cursor: pointer !important;');
        expect(css).not.toContain('#navbar:not(.collapsed) .top-button-bar *');
    });

    test('keeps disabled history buttons on a neutral cursor once the navbar has opened', () => {
        const css = readFileSync(resolve(CURRENT_DIR, 'navbar_layout.css'), 'utf8');
        const historyRule = css.match(/#navbar \.nav-history-btn:disabled\s*\{([^}]*)\}/)?.[1] || '';

        // Same ID weight as `#navbar button:disabled` (not-allowed) plus one class, so this rule wins.
        expect(historyRule).toContain('cursor: default;');
        expect(css).not.toMatch(/^\.nav-history-btn:disabled\s*\{/m);
    });

    test('keeps the controls row in its own first track with its own right edge', () => {
        const css = readFileSync(resolve(CURRENT_DIR, 'navbar_layout.css'), 'utf8');
        const topBar = declarationsOf(css, '.top-button-bar');

        expect(topBar).toEqual(expect.arrayContaining([
            ['grid-area', 'controls'],
            ['height', 'var(--navbar-controls-height)'],
            ['box-sizing', 'border-box'],
            ['border-right', '2px solid var(--border_color)'],
            ['margin-right', '0'],
        ]));
        // No longer sticky: nothing scrolls beneath it.
        expect(topBar.filter(([prop]) => ['position', 'top', 'left'].includes(prop))).toEqual([]);
    });

    test('keeps the navbar inset edge painted throughout the collapsed state', () => {
        const css = readFileSync(resolve(CURRENT_DIR, 'navbar_layout.css'), 'utf8');
        const collapsedRule = css.match(/#navbar\.collapsed\s*\{([^}]*)\}/)?.[1] || '';
        const completedRule = css.match(
            /#navbar\.collapsed\.navbar-collapse-complete\s*\{([^}]*)\}/
        )?.[1] || '';

        expect(collapsedRule).toContain('box-shadow: inset -2px 0 0 0 var(--border_color);');
        expect(completedRule).toContain('box-shadow: inset -2px 0 0 0 var(--border_color);');
    });

    test('overlay keeps the same inset edge and fades only the outer shadow with the slide', () => {
        const mobile = readFileSync(resolve(CURRENT_DIR, '../../../styles/mobile_friendliness.css'), 'utf8');
        const open = mobile.match(/#navbar\s*\{([^}]+)\}/)?.[1] || '';
        const closed = mobile.match(/#navbar\.collapsed\s*\{([^}]+)\}/)?.[1] || '';
        const layout = readFileSync(resolve(CURRENT_DIR, 'navbar_layout.css'), 'utf8');
        const slide = layout.match(/\.body_content\.navbar-transitions-ready #navbar\s*\{([^}]+)\}/)?.[1] || '';
        expect(open).toContain('inset -2px 0 0 0 var(--border_color)');
        expect(open).toContain('15px 0 15px var(--navbar-overlay-shadow-color)');
        expect(closed).toContain('--navbar-overlay-shadow-color: transparent;');
        expect(closed).not.toContain('box-shadow:');
        expect(slide.match(/(?:transform|box-shadow) var\(--filterbar-sidebar-transition-duration, 0.7s\) cubic-bezier\(0.4, 0, 0.2, 1\)/g)).toHaveLength(2);
    });

    test('aligns rectangular tab-button borders with the navbar edge', () => {
        const css = readFileSync(resolve(CURRENT_DIR, '../main_tabs/tabs.css'), 'utf8');
        const buttonRule = css.match(
            /#navbar #navmenu \.navtablinks\[data-tab-presentation\^="button"\]\s*\{([^}]*)\}/
        )?.[1] || '';

        expect(buttonRule).toContain('box-sizing: border-box;');
        expect(buttonRule).toContain('width: 100%;');
        expect(buttonRule).toContain('border-right: 2px solid var(--border_color);');
    });
});
