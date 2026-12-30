// @vitest-environment node
// phone_navigation_css.test.js
// Pins phone Home exclusion, toolbar and hero spacing against the shipped CSS cascade.
// Connects the responsive overrides to unchanged tablet/desktop source rules.
// Native browser geometry remains covered by G11/G13 and E15/E19.
import { readFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { expect, test } from 'vitest';
import { requireNodeDependency } from '../../../server_tools/lib/node_dependency_loader.mjs';

const postcss = requireNodeDependency('postcss');
const baseline = {
    'front_page.css': 'df5fc9abbd72abda304e6da657f86885046e91d1790bf49766fb444db4f4fc47',
    'top_nav_home_button.css': 'e07ba5d39833e1ab7bb586f9b6b5ae152c5416cee0c0674a24ae009bff26d2a1',
    '../filterbar/shared_topbar.css': '4b5a5b25fe96baab109abd1119935a992516e5b7d027ec0ffd9a076bd1231700',
    '../filterbar/morphing_filterbar_content.css': '9940edef794dbafbf52425f2b431243d3182772c5527d6c358d9cf84a694d1fb',
};
const sheets = Object.fromEntries(Object.keys(baseline).map(file =>
    [file, postcss.parse(readFileSync(new URL(file, import.meta.url), 'utf8'))]));

function phoneRule(file, selector) {
    const declarations = {};
    sheets[file].walkAtRules('media', media => {
        if (media.params !== '(width <= 700px)') return;
        media.walkRules(rule => {
            if (rule.selector !== selector) return;
            rule.walkDecls(declaration => { declarations[declaration.prop] = declaration.value; });
        });
    });
    return declarations;
}

function rulesAtWidth(file, selector, width) {
    const declarations = {};
    sheets[file].walkRules(rule => {
        if (rule.selector !== selector) return;
        if (rule.parent.type === 'atrule') {
            const breakpoint = /^\(width <= (\d+)px\)$/.exec(rule.parent.params);
            if (!breakpoint || width > Number(breakpoint[1])) return;
        }
        rule.walkDecls(({ prop, value }) => { declarations[prop] = value; });
    });
    return declarations;
}

// Batch 512 (63b9b250) retains the non-phone baseline from d373e6c6; K465 updates only the hero's shared radius;
// WO95 re-pins Home for its desktop-only inset edge; every phone rule stays unchanged.
// Batch 569 re-pins only the topbar/hero colour mixes to use their solid companion.
// WO96 removes only Home's shared-bar order:10; original hosts, sizing and phone tracks stay pinned.
// WO98 re-pins Home only: shared box/hero/bottom spacing changes outside the phone breakpoint.
// WO107/K528 re-pins only Home's approved side margins and auto width; centre and phone layout stay unchanged.
// WO111/K533 re-pins only the top bar's name-first columns and the measured button mode's search over the name.
// #999 keeps the shared toolbar modes and drawer sizing ahead of its single phone override.
// #1017 aligns the Home and menu control rows and removes the shared menu button shadow.
// #1026 removes the topbar-height offsets so open sidebars cover its two corners.
// #1031 uses the unmodified theme surface for the dataset filter/sort area at every width.
// WO129 changes only phone bar geometry; drawer lock, focus clearance and hero anchoring retain their contracts.
// #1019 gives Home block and search headings the configured bottom margin and removes the first item's top margin.
// #1020 changes only Home result links and the spacing between adjacent rows at both widths.
// WL175 re-pins only the menu's Home link, which stops 2px short of the menu's right edge (G24).
// Home's Filter results link joins Show all's row, touch height and link ink in dataset boxes (G15).
// WL182 re-pins only the top bar's background and blur: they read the bar-surface variables, today's values as fallbacks.
// Home's row gap falls back to the 23px default instead of 0.6rem, which stays its floor (G15).
// The filter bar toggle loses only its raised shadow: buttons are flat at rest (owner, 2026-11-28).
// #189 re-pins only the menu's Home link selector: it is a child of the menu's scrolling region (#navbarScroll).
// #189 B re-pins only the desktop row's shared strip surface and the background's reach beneath a docked frosted menu.
// #176 re-pins only the top bar's every-page article buttons: hidden outside the bar, a column after the tabs inside it.
// G16 narrows the always-icon-only rules to Home in the toolbar's end slot.
// PR #16 review removes the unused always-open header-actions rule and its empty grid column.
// Filterbar visual redesign re-pins only the compact panel search padding, sibling Clear control and one-icon search field.
// Owner review re-pins the Clear control so its heading row stays one surface without a button fill.
// Sidebar search and Sort by regain the 15px inset that column filter bodies already use.
test.each(Object.keys(baseline))('%s keeps every rule outside the phone breakpoint byte-identical to its approved baseline', file => {
    const root = sheets[file].clone();
    root.walkAtRules('media', media => { if (media.params === '(width <= 700px)') media.remove(); });
    expect(createHash('sha256').update(root.toString()).digest('hex')).toBe(baseline[file]);
});

test('Home follows DOM order without changing its original hero sizing or corner reservation', () => {
    sheets['top_nav_home_button.css'].walkDecls('order', declaration => expect(declaration.value).toBe('0'));
    const corner = postcss.parse(readFileSync(new URL('../filterbar/dataset_corner_controls.css', import.meta.url), 'utf8'));
    corner.walkDecls('--hero-action-space', declaration => expect(declaration.value).toBe('52px'));
    const hero = sheets['top_nav_home_button.css'].nodes.find(rule => rule.selector === '.hero-dataset-tabs > .top-nav-home-button');
    expect(hero.nodes.map(({ prop, value }) => [prop, value])).toContainEqual(['min-height', 'var(--top-nav-home-size)']);
});

test('Home has no phone-only button or label rules after its top-bar exclusion', () => {
    const media = sheets['top_nav_home_button.css'].nodes.filter(node => node.type === 'atrule' && node.name === 'media');
    expect(media).toEqual([]);
});

// WO129 removes the obsolete <=480px phone inset block; rules above 700px retain their hash.
test('phone toolbar reserves edge-to-edge menu, identity and search/panel tracks', () => {
    expect(phoneRule('top_nav_home_button.css', '.dataset-shared-topbar__inner:has(.top-nav-home-button)'))
        .toEqual({});
    const file = '../filterbar/shared_topbar.css';
    expect(phoneRule(file, '.dataset-shared-topbar__inner')['grid-template-columns'])
        .toBe('52px minmax(0, 1fr) 96px');
    expect(phoneRule(file, '.dataset-shared-topbar__slot--start')).toEqual({ gap: '0' });
    expect(phoneRule(file, '.dataset-shared-topbar .dataset-shared-topbar__menu-slot')).toEqual({
        flex: '0 0 52px', width: '52px', 'max-width': '52px', height: '47px',
        'margin-inline-start': '0', 'clip-path': 'none', transition: 'none',
    });
    expect(phoneRule(file, '.dataset-shared-topbar .dataset-shared-topbar__menu-slot > .dataset-shared-topbar__menu-button'))
        .toEqual({ left: '0', 'flex-basis': '52px', width: '52px', height: '47px', border: '0',
            'border-radius': '0', 'box-shadow': 'none', background: 'transparent' });
});

test.each([320, 390, 479, 480, 481, 699, 700])('at %ipx the bar is 48px tall and the menu fills its 52px cell', width => {
    const file = '../filterbar/shared_topbar.css';
    const bar = rulesAtWidth(file, '.dataset-shared-topbar', width);
    const inner = rulesAtWidth(file, '.dataset-shared-topbar__inner', width);
    expect(inner['grid-template-columns']).toBe('52px minmax(0, 1fr) 96px');
    expect(bar.height).toBe('48px');
    expect(bar.padding).toBe('0');
    expect(bar['--dataset-shared-topbar-padding-inline']).toBe('0px');
    expect(inner['grid-template-rows']).toBe('47px');
    expect(inner.gap).toBe('0');
});

test('phone hero has small title/search-area gaps and stretches its tools box to the screen edges', () => {
    const file = '../filterbar/morphing_filterbar_content.css';
    expect(phoneRule(file, '.filterbar-inline-hero > .filter-content-inner')).toEqual({ width: '100%', 'max-width': 'none', margin: '0', gap: '8px' });
    expect(phoneRule(file, '.filterbar-inline-hero .morphing-header')).toEqual({ margin: '0' });
    // A block icon: as .metadata-symbol-icon's inline-block its line box added ~7px under the margin (d515, 15px gap).
    expect(phoneRule(file, '.filterbar-inline-hero .filterbar-hero-dataset-icon')).toEqual({ display: 'block', 'margin-bottom': '8px' });
    expect(phoneRule(file, '.filterbar-inline-hero .morphing-title')).toEqual({ margin: '0 0 4px' });
    expect(phoneRule(file, '.filterbar-inline-hero .morphing-subtitle')).toEqual({ margin: '0' });
    expect(phoneRule(file, '.filterbar-inline-hero .filter-content-inner > .dataset-filter-section')).toEqual({
        'align-self': 'stretch', width: 'auto', margin: '0',
        'margin-inline': 'calc(-1 * var(--filterbar-hero-inline-space))', 'max-width': 'none',
        'border-inline-width': '0', 'border-radius': '0', 'padding-inline': '16px',
    });
});

test('phone hero and chips share 16px edges while tabs retain their additional 4px margin', () => {
    const file = '../filterbar/morphing_filterbar_content.css';
    const selector = '.filterbar-inline-hero,\n  .filterbar-inline-hero ~ .dataset-results-surface > .card_top_controls';
    expect(phoneRule(file, selector)).toEqual({ '--filterbar-hero-inline-space': '16px' });
    expect(phoneRule(file, '.filterbar-inline-hero__top-row')['margin-inline']).toBe('4px');
    for (const [query, inset] of [['(width <= 768px)', '12px'], ['(width <= 480px)', '8px']]) {
        const values = [];
        sheets[file].walkAtRules('media', media => {
            if (media.params !== query) return;
            media.walkRules(rule => {
                if (rule.selector === selector) rule.walkDecls('--filterbar-hero-inline-space', declaration => values.push(declaration.value));
            });
        });
        expect(values).toEqual([inset]);
    }
});

test('phone hero search retains its full width and 44px controls while the toolbar fills its 47px row', () => {
    const file = '../filterbar/shared_topbar.css';
    const panel = '.filterbar-inline-hero > .filter-content-inner > .dataset-search-panel';
    expect(phoneRule(file, panel)).toEqual({
        '--dataset-search-control-height': '44px', display: 'flex', width: '100%',
        'min-width': '0', 'max-width': 'none', margin: '0',
    });
    expect(phoneRule(file, `${panel} .dataset-search-fields`)).toEqual({ 'min-width': '0' });
    // shared_topbar.css loads before morphing_filterbar_content.css, whose equal-specificity wide-state rule caps
    // `> :not(.morphing-header)` at 550px; its phone block lifts the cap (d515: the field sat centred at x=75 on 700px).
    expect(phoneRule('../filterbar/morphing_filterbar_content.css', '.filterbar-inline-hero .filter-content-inner > .dataset-search-panel'))
        .toEqual({ 'max-width': 'none' });
    expect(phoneRule(file, '.dataset-shared-topbar__center .dataset-search-panel'))
        .toEqual({ '--dataset-search-control-height': '47px' });
    // WO111/K533: the second surface opens in the bar's own row over the identity, so no overlay offset or frame remains.
    expect(phoneRule(file, '.dataset-shared-topbar__center > .dataset-search-panel'))
        .toEqual({ width: '100%', 'max-width': 'none' });
});
