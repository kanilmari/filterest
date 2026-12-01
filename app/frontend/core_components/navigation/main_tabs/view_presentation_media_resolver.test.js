// view_presentation_media_resolver.test.js
// Proves the one picture predicate and the Home-view check.
// Covers the owner's decision table for backgrounds and covers, and the shell-boot overlay rule.
// The side menu's tab shape applies the same predicate per dataset (side_menu_tab_shape.test.js).
// @vitest-environment jsdom
import { beforeEach, expect, test } from 'vitest';
import { isHomeNavigationView, showsPicture } from './view_presentation_media_resolver.js';

function home() {
    const element = document.createElement('div');
    element.id = 'front_page_container';
    element.innerHTML = '<div class="front-page-background"></div>';
    document.body.append(element);
    return element;
}
beforeEach(() => {
    document.documentElement.removeAttribute('data-shell-boot-pending');
    document.body.innerHTML = '';
});

// Owner rule (2026-11-21): a set but hidden picture is a uniform background; only a drawn picture counts.
test.each([
    ['no background image', [{ set: false }], false],
    ['a background image hidden by its media switch', [{ set: true, hidden: true, opacity: '0.2' }], false],
    ['a shown background image', [{ set: true, opacity: '0.2' }], true],
    ['no cover image', [{ set: false }, { set: false }], false],
    ['a cover image hidden by its media switch', [{ set: false }, { set: true, hidden: true, opacity: '1' }], false],
    ['a cover image hidden by the current theme', [{ set: false }, { set: true, opacity: '0', wash: '0' }], false],
    ['a cover image fully covered by its wash', [{ set: false }, { set: true, opacity: '1', wash: '1' }], false],
    ['a cover image its oval mask cuts away', [{ set: false }, { set: true, opacity: '1', mask: 0, wash: '0' }], false],
    ['a cover image its oval mask keeps partly', [{ set: false }, { set: true, opacity: '1', mask: 0.4 }], true],
    ['a shown cover image', [{ set: false }, { set: true, opacity: '0.3', wash: '0' }], true],
    ['a shown cover over a hidden background', [{ set: true, hidden: true }, { set: true, opacity: '1' }], true],
    ['an unresolved strength', [{ set: true, opacity: '', wash: '' }], true],
])('decision table: %s shows a picture = %s', (_label, layers, expected) => {
    expect(showsPicture(layers)).toBe(expected);
});

test('the shell-boot overlay does not hide a shown Home (cut 9.6.0)', () => {
    const element = home();
    // While pending, the shell-boot guard hides the whole page with visibility: hidden; Home is drawn inside that phase.
    element.style.visibility = 'hidden';
    document.documentElement.setAttribute('data-shell-boot-pending', '');
    expect(isHomeNavigationView('', '')).toBe(true);
    document.documentElement.removeAttribute('data-shell-boot-pending');
    expect(isHomeNavigationView('', '')).toBe(false);
});
test('an explicit Home navigation and a shown Home both count as the Home view', () => {
    expect(isHomeNavigationView('', 'front_page')).toBe(true);
    expect(isHomeNavigationView('', '')).toBe(false);
    home();
    expect(isHomeNavigationView('', '')).toBe(true);
    expect(isHomeNavigationView('media', '')).toBe(false);
});
