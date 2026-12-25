// @vitest-environment jsdom
// experimental_free_layout_card_link.test.js
// Covers which field values the free-layout card turns into a clickable link.
// Between a details-link field's stored value and the anchor built from it.
// Exists because the value used to become the link address unchecked, so a
// value spelled as a script URL would have run when the reader clicked it.
import { expect, test } from 'vitest';

import { resolveCardLinkHref } from './experimental_free_layout_card_helpers.js';

test('a web address is accepted as the link target', () => {
    expect(resolveCardLinkHref('https://filterest.com/a')).toBe('https://filterest.com/a');
    expect(resolveCardLinkHref('  http://example.test/b  ')).toBe('http://example.test/b');
});

test('a script url is not a link', () => {
    for (const value of [
        'javascript:alert(1)',
        'JavaScript:alert(1)',
        ' java\tscript:alert(1)',
        'data:text/html;base64,PHNjcmlwdD4=',
        'vbscript:msgbox(1)',
        'file:///etc/passwd',
    ]) {
        expect(resolveCardLinkHref(value), value).toBeNull();
    }
});

test('an empty or missing value is not a link', () => {
    for (const value of ['', '   ', null, undefined]) {
        expect(resolveCardLinkHref(value)).toBeNull();
    }
});

test('a path is resolved against the page it is shown on', () => {
    const resolved = resolveCardLinkHref('/datasets/events');
    expect(resolved).toBe(new URL('/datasets/events', window.location.href).href);
    expect(resolved.startsWith('http')).toBe(true);
});
