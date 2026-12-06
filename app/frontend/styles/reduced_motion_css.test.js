// @vitest-environment node
// reduced_motion_css.test.js
// Verifies that everything the side menu's slide moves stops sliding together when the person
// has asked their system for less motion (prefers-reduced-motion: reduce).
// Connects the menu-slide rules (selectors under .body_content.navbar-transitions-ready that move
// with --filterbar-sidebar-transition-duration) with the one reduced-motion rule in
// theme_transition.css that already stopped the menu itself.
// Exists because the menu jumped into place while the page content beside it still slid for
// 0.7s (owner decision K32, 7.12.2026): that rule listed #navbar but not #tabs_container or
// Home's background layer, which follows the container so the picture holds still.
// A source guard for the current convention (that selector prefix, the transition shorthand), not
// a cascade check: the browser tests G25 and G29 verify what people actually see.

import { readFileSync, readdirSync } from 'node:fs';
import { dirname, relative, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, test } from 'vitest';
import { requireNodeDependency } from '../../server_tools/lib/node_dependency_loader.mjs';

const postcss = requireNodeDependency('postcss');
const FRONTEND_ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const MENU_SLIDE_PREFIX = '.body_content.navbar-transitions-ready ';
const THEME_READY_PREFIX = 'body.theme-transitions-ready ';
// Properties that move or resize a box. A fade (opacity) or a colour change is not motion here.
const MOVING_PROPERTIES = /^(?:transform|translate|left|right|top|bottom|inset|width|height|margin(?:-\w+)?|padding(?:-\w+)?|flex-basis|all)$/;

/** Every authored stylesheet under app/frontend; the minified build output is generated from them. */
function authoredStylesheets(directory = FRONTEND_ROOT) {
    return readdirSync(directory, { withFileTypes: true }).flatMap(entry => {
        const path = resolve(directory, entry.name);
        if (entry.isDirectory()) return ['dist', 'node_modules'].includes(entry.name) ? [] : authoredStylesheets(path);
        return entry.name.endsWith('.css') ? [path] : [];
    });
}

/** The properties a `transition` shorthand value animates, one per comma-separated layer. */
function transitionedProperties(value) {
    return postcss.list.comma(value).map(layer => postcss.list.space(layer)[0]);
}

/** Elements the menu slide moves: the target of each slide rule whose transition moves a box with the menu's duration. */
function elementsMovedByTheMenuSlide() {
    const moved = [];
    for (const path of authoredStylesheets()) {
        postcss.parse(readFileSync(path, 'utf8')).walkRules(rule => {
            const transition = rule.nodes.find(node => node.type === 'decl' && node.prop === 'transition');
            if (!transition || !transition.value.includes('--filterbar-sidebar-transition-duration')) return;
            const moves = transitionedProperties(transition.value).some(property => MOVING_PROPERTIES.test(property));
            if (!moves) return;
            for (const selector of rule.selectors.filter(selector => selector.startsWith(MENU_SLIDE_PREFIX))) {
                moved.push({ element: selector.slice(MENU_SLIDE_PREFIX.length), file: relative(FRONTEND_ROOT, path) });
            }
        });
    }
    return moved;
}

/** Selectors of the reduced-motion rule in theme_transition.css that zeroes transition durations. */
function reducedMotionSelectors() {
    const css = readFileSync(resolve(FRONTEND_ROOT, 'styles/theme_transition.css'), 'utf8');
    const selectors = [];
    postcss.parse(css).walkAtRules('media', media => {
        if (media.params.replace(/\s+/g, ' ').trim() !== '(prefers-reduced-motion: reduce)') return;
        media.walkRules(rule => {
            const stops = rule.nodes.some(node => node.type === 'decl' && node.prop === 'transition-duration'
                && node.value === '0ms' && node.important);
            if (stops) selectors.push(...rule.selectors);
        });
    });
    return selectors;
}

describe('reduced motion CSS', () => {
    test('finds the menu, the content beside it and Home\'s background among the elements the menu slide moves', () => {
        // Guards the scan itself: if the slide rules were renamed, the coverage test below would pass vacuously.
        expect(elementsMovedByTheMenuSlide().map(({ element }) => element)).toEqual(
            expect.arrayContaining(['#navbar', '#tabs_container', '.front-page-background']));
    });

    test('every element the menu slide moves jumps into place together when less motion is requested', () => {
        const stopped = new Set(reducedMotionSelectors());
        const stillSliding = elementsMovedByTheMenuSlide()
            .filter(({ element }) => !stopped.has(`${THEME_READY_PREFIX}${element}`))
            .map(({ element, file }) => `${element} (${file})`);
        expect(stillSliding).toEqual([]);
    });
});
