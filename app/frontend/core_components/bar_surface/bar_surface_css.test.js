// Guards the bar-surface contract: consumers keep today's value as the fallback, the frosted file
// only sets variables that have consumers, and every one of them returns to solid on request.
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, test } from 'vitest';
import { requireNodeDependency } from '../../../server_tools/lib/node_dependency_loader.mjs';

const postcss = requireNodeDependency('postcss');

const FRONTEND = 'frontend';
const FROSTED = 'frontend/core_components/bar_surface/bar_surface_frosted.css';
const frosted = postcss.parse(readFileSync(FROSTED, 'utf8'));
const GATE = ':root[data-bar-surface="frosted"]:not(:has(.image_first_view_overlay, '
    + '.content_div:not(.hidden) .dataset-shared-topbar[data-topbar-mode="article"]))';

/** The declarations of the rules matching `selector`, optionally only inside the at-rule with `params`. */
function declarationsOf(root, selector, params) {
    const found = {};
    root.walkRules((rule) => {
        if (rule.selector !== selector) return;
        if (params !== undefined && (rule.parent.type !== 'atrule' || rule.parent.params !== params)) return;
        rule.walkDecls((decl) => { found[decl.prop] = decl.important ? `${decl.value} !important` : decl.value; });
    });
    return found;
}

function sources(dir, out = []) {
    for (const name of readdirSync(dir)) {
        const path = join(dir, name);
        if (name === 'dist' || name === 'node_modules') continue;
        if (statSync(path).isDirectory()) sources(path, out);
        else if (/\.(css|js)$/.test(name) && !/\.test\.js$/.test(name) && path !== FROSTED) out.push(path);
    }
    return out;
}
const consumerText = sources(FRONTEND).map((path) => [path, readFileSync(path, 'utf8')]);

// Variables the frosted file sets on bar elements, outside the reset block.
const setVariables = new Set();
const resetVariables = new Set();
frosted.walkDecls(/^--bar-/, (decl) => {
    const media = decl.parent.parent?.type === 'atrule' ? decl.parent.parent.params : '';
    if (/prefers-reduced-transparency/.test(media)) resetVariables.add(decl.prop);
    else if (decl.parent.selector?.includes('#navbar') || /\.(filterbar|dataset-shared|front-page)/.test(decl.parent.selector)) {
        setVariables.add(decl.prop);
    }
});

describe('bar-surface variables', () => {
    test('the frosted file sets the expected panes and nothing outside the root attribute', () => {
        expect(setVariables.size).toBeGreaterThan(10);
        frosted.walkRules((rule) => {
            if (rule.parent.type === 'atrule' && /supports|width/.test(rule.parent.params)) return;
            if (rule.selector.startsWith('.bar-surface-switch-row')) return;
            // The opaque fallbacks for less transparency, more contrast and forced colours apply in both looks.
            if (rule.parent.type === 'atrule' && /prefers-reduced-transparency/.test(rule.parent.params)) {
                expect(rule.selector.startsWith(':root'), rule.selector).toBe(true);
                return;
            }
            expect(rule.selector.startsWith(':root[data-bar-surface="frosted"]'), rule.selector).toBe(true);
        });
    });

    test.each([...setVariables])('%s has a consumer whose fallback is today\'s value', (variable) => {
        const uses = consumerText.flatMap(([path, text]) => [...text.matchAll(new RegExp(`var\\(${variable}([,)])`, 'g'))]
            .map((match) => [path, match[1]]));
        expect(uses.length, `${variable} has no consumer`).toBeGreaterThan(0);
        for (const [path, next] of uses) expect(next, `${path} reads ${variable} without a fallback`).toBe(',');
    });

    test('less transparency, more contrast and forced colours reset every variable the frosted file sets', () => {
        expect([...resetVariables].sort()).toEqual([...setVariables].sort());
        let resetMedia = '';
        frosted.walkAtRules('media', (rule) => { if (/prefers-reduced-transparency/.test(rule.params)) resetMedia = rule.params; });
        expect(resetMedia).toBe('(prefers-reduced-transparency: reduce), (prefers-contrast: more), (forced-colors: active)');
    });

    test('every pane rule shares one article/image-first gate (owner decision D4)', () => {
        const gate = ':root[data-bar-surface="frosted"]:not(:has(.image_first_view_overlay, '
            + '.content_div:not(.hidden) .dataset-shared-topbar[data-topbar-mode="article"]))';
        frosted.walkRules((rule) => {
            const setsPane = rule.nodes.some((node) => node.type === 'decl' && setVariables.has(node.prop));
            if (setsPane && !rule.parent.params) expect(rule.selector.startsWith(gate), rule.selector).toBe(true);
        });
    });

    test('the phone section is the file\'s last rule (K444)', () => {
        expect(frosted.last.type).toBe('atrule');
        expect(frosted.last.params).toBe('(width <= 700px)');
    });

    test('the filter panel keeps a backdrop filter in both states: it is the containing block of its fixed children', () => {
        const css = readFileSync('frontend/core_components/filterbar/filterbar_layout.css', 'utf8');
        expect(css).toContain('backdrop-filter: var(--bar-panel-backdrop, blur(20px));');
    });
});

test('the wide-screen picture layer is drawn only on docked widths, behind the gate, and leaves with the solid bars', () => {
    const gate = ':root[data-bar-surface="frosted"]:not(:has(.image_first_view_overlay, '
        + '.content_div:not(.hidden) .dataset-shared-topbar[data-topbar-mode="article"]))';
    const layers = [];
    frosted.walkRules(/\.body_content\[data-bar-backdrop\]/, (rule) => layers.push(rule));
    expect(layers.length).toBeGreaterThan(0);
    for (const rule of layers) {
        expect(rule.parent.params, rule.selector).toBe('(width >= 1100px)');
        expect(rule.selector.startsWith(gate), rule.selector).toBe(true);
    }
    let removed = false;
    frosted.walkAtRules('media', (media) => {
        if (!/prefers-reduced-transparency/.test(media.params)) return;
        media.walkRules(':root[data-bar-surface="frosted"] .body_content::before', (rule) => {
            removed = rule.nodes.some((node) => node.prop === 'content' && node.value === 'none' && node.important);
        });
    });
    expect(removed, 'less transparency, more contrast and forced colours remove the layer').toBe(true);
});

test('the no-blur fallback outranks the dark-theme alpha, so dark panes do not stay 20% clear without blur', () => {
    let fallback = null;
    frosted.walkAtRules('supports', (rule) => { if (rule.params === 'not (backdrop-filter: blur(1px))') fallback = rule; });
    const selectors = [];
    fallback.walkRules((rule) => { if (rule.nodes.some((node) => node.prop === '--bar-alpha')) selectors.push(...rule.selectors); });
    expect(selectors).toContain(':root[data-bar-surface="frosted"] body.dark-mode');
});

describe('the shared top strip (#189): the menu row and Home\'s desktop row are one material', () => {
    test('the strip alpha is the menu cap over the menu pane, composed: light 0.912, dark 0.92, opaque without blur', () => {
        const material = declarationsOf(frosted, ':root[data-bar-surface="frosted"] body');
        expect(material['--bar-strip-alpha']).toBe('calc(1 - (1 - var(--bar-alpha)) * (1 - var(--bar-cap-alpha)))');
        const strip = (pane, cap) => 1 - (1 - pane) * (1 - cap);
        expect(strip(Number(material['--bar-alpha']), Number(material['--bar-cap-alpha']))).toBeCloseTo(0.912, 6);
        const dark = declarationsOf(frosted, ':root[data-bar-surface="frosted"] body.dark-mode');
        expect(strip(Number(dark['--bar-alpha']), Number(material['--bar-cap-alpha']))).toBeCloseTo(0.92, 6);
        let noBlur = null;
        frosted.walkAtRules('supports', (rule) => { if (rule.params === 'not (backdrop-filter: blur(1px))') noBlur = rule; });
        const fallback = {};
        noBlur.walkDecls((decl) => { fallback[decl.prop] = Number(decl.value); });
        expect(strip(fallback['--bar-alpha'], fallback['--bar-cap-alpha'])).toBe(1);
    });

    test('Home\'s desktop row paints the strip alpha with the panes\' one blur, behind the article gate', () => {
        const row = declarationsOf(frosted, `${GATE} .front-page > .front-page-top-row`);
        expect(row['--bar-strip-background']).toBe('color-mix(in srgb, var(--bg_color) calc(var(--bar-strip-alpha) * 100%), transparent)');
        expect(row['--bar-strip-backdrop']).toBe('blur(var(--bar-blur)) saturate(var(--bar-saturate))');
        const pane = declarationsOf(frosted, `${GATE} #navbar`);
        expect(pane['--bar-menu-backdrop']).toBe(row['--bar-strip-backdrop']);
        const home = postcss.parse(readFileSync('frontend/core_components/front_page/front_page.css', 'utf8'));
        const solid = declarationsOf(home, '.front-page > .front-page-top-row');
        expect(solid['background-color']).toBe('var(--bar-strip-background, var(--bg_color))');
        expect(solid['backdrop-filter']).toBe('var(--bar-strip-backdrop, none)');
    });

    test('the menu row adds no blur of its own: its cap tint sits on the pane\'s blur', () => {
        expect(declarationsOf(frosted, `${GATE} #navbar`)['--bar-menu-cap-backdrop']).toBeUndefined();
        const menu = postcss.parse(readFileSync('frontend/core_components/navigation/navbar/navbar_layout.css', 'utf8'));
        const row = declarationsOf(menu, '.top-button-bar');
        expect(row['background-color']).toBe('var(--bar-menu-cap-background, var(--bg_color))');
        expect(row['backdrop-filter']).toBeUndefined();
    });
});

describe('Option 2 (#189): Home\'s picture beneath the docked frosted menu', () => {
    test('only beside the docked menu and by the offset the shell moves the content; an article does not change it', () => {
        // No article gate: the solid menu hides the reach while an article is open, and closing one sweeps nothing in.
        expect(declarationsOf(frosted, ':root[data-bar-surface="frosted"] .front-page', '(width > 1850px)')).toEqual({ overflow: 'visible' });
        expect(declarationsOf(frosted, ':root[data-bar-surface="frosted"] #tabs_container:not(.navbar_hidden) > .front-page', '(width > 1850px)'))
            .toEqual({ '--bar-home-background-reach': 'var(--navbar_width)' });
        const base = postcss.parse(readFileSync('frontend/styles/base.css', 'utf8'));
        expect(declarationsOf(base, '#tabs_container').transform).toBe('translateX(var(--navbar_width))');
        expect(declarationsOf(base, '#tabs_container.navbar_hidden').transform).toBe('translateX(0)');
        const reaches = [];
        frosted.walkDecls('--bar-home-background-reach', (decl) => reaches.push(decl.parent.parent.params));
        expect(reaches).toEqual(['(width > 1850px)', '(prefers-reduced-transparency: reduce), (prefers-contrast: more), (forced-colors: active)']);
    });

    test('the background reaches left by that offset on the content\'s own transition, so the picture holds still', () => {
        const home = postcss.parse(readFileSync('frontend/core_components/front_page/front_page.css', 'utf8'));
        const layer = declarationsOf(home, '.front-page-background');
        expect(layer['--home-background-overscan']).toBe('calc(0px - var(--dataset-background-image-blur, 0px))');
        expect(layer.inset.replace(/\s+/g, ' ')).toBe('var(--home-background-overscan) var(--home-background-overscan) '
            + 'var(--home-background-overscan) calc(var(--home-background-overscan) - var(--bar-home-background-reach, 0px))');
        expect(layer['clip-path']).toBe('inset(var(--dataset-background-image-blur, 0))');
        const sliding = declarationsOf(home, '.body_content.navbar-transitions-ready .front-page-background');
        expect(sliding.transition).toBe('left var(--filterbar-sidebar-transition-duration, 0.7s) cubic-bezier(0.4, 0, 0.2, 1)');
        const base = postcss.parse(readFileSync('frontend/styles/base.css', 'utf8'));
        const content = declarationsOf(base, '.body_content.navbar-transitions-ready #tabs_container').transition;
        expect(content.replace(/\s+/g, ' ')).toContain('transform var(--filterbar-sidebar-transition-duration, 0.7s) cubic-bezier(0.4, 0, 0.2, 1)');
    });
});

test('less transparency, more contrast and forced colours: opaque bars in both looks and no picture beneath the menu', () => {
    const media = '(prefers-reduced-transparency: reduce), (prefers-contrast: more), (forced-colors: active)';
    const reset = declarationsOf(frosted, ':root *', media);
    for (const variable of ['--bar-strip-background', '--bar-strip-backdrop', '--bar-home-background-reach', '--bar-menu-background']) {
        expect(reset[variable], variable).toBe('initial !important');
    }
    expect(declarationsOf(frosted, ':root[data-bar-surface="frosted"] .front-page', media)).toEqual({ overflow: 'hidden !important' });
    // The solid look keeps these two translucent; here they are the surface colour their solid look mixes.
    expect(declarationsOf(frosted, ':root .dataset-shared-topbar', media))
        .toEqual({ '--bar-topbar-background': 'var(--filter_panel_bg_color) !important' });
    expect(declarationsOf(frosted, ':root .front-page-phone-topbar', media))
        .toEqual({ '--bar-home-topbar-background': 'var(--bg_color) !important' });
    const topbar = readFileSync('frontend/core_components/filterbar/shared_topbar.css', 'utf8');
    expect(topbar).toContain('var(--bar-topbar-background, color-mix(in srgb, var(--filter_panel_bg_color) 94%, transparent))');
    const home = readFileSync('frontend/core_components/front_page/front_page.css', 'utf8');
    expect(home).toContain('var(--bar-home-topbar-background, color-mix(in srgb, var(--bg_color) 92%, transparent))');
});
