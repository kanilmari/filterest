// @vitest-environment jsdom
// Verify recognition boundaries and accessible DOM for both link presentations.
import { expect, test } from 'vitest';
import { parseHttpLinkList, describeHttpLinkList } from './http_link_list_parser.js';
import { appendHttpLinkList } from './http_link_list_renderer.js';

const url = 'https://www.Example.org/source?q=private';
test.each([undefined, null, 123, '', '  \n', url, 'Website: ' + url, 'Site - ' + url,
    'Read this ' + url, 'Title · ' + url + ' now', 'Title · ' + url + '\nPlain paragraph',
    '<b>Title</b> · ' + url, 'x'.repeat(8001) + ' · ' + url, '[Bad](javascript:alert(1))',
    'Link · file:///tmp', url + '\nftp://example.com', url + '\n//example.org',
    '[Invalid](https://)', 'Name · https://user:pass@example.org', 'Title · https://bad host',
    'Title · https://example.com ' + url, 'Site · http://', url + '\n[Bad](data:text/html,test)'])('leaves unrecognized text intact %#', value => {
    const field = document.createElement('div');
    expect(parseHttpLinkList(value)).toBeNull();
    expect(appendHttpLinkList(field, value, 'compact')).toBe(false);
    expect(field.childNodes).toHaveLength(0);
});

test.each(['·', '•', '|', '–', '—'])('strong single separator %s', separator => {
    expect(parseHttpLinkList('1. Report: 2026 ' + separator + ' ' + url + '.')).toEqual([
        { host: 'example.org', label: 'Report: 2026', href: url },
    ]);
});
test('markdown, bullets, weak delimiters and query-free short labels', () => {
    const items = parseHttpLinkList('  \n- [A](https://example.net/a(b))\r\n* B - http://b.example\n• C: ' + url + '\n' + url);
    expect(items.map(i => i.label)).toEqual(['A', 'B', 'C', 'example.org/source']);
    expect(items[0].href).toBe('https://example.net/a(b)');
    expect(describeHttpLinkList(items)).toContain('A — example.net · B — b.example');
    const long = parseHttpLinkList(url + '\nhttps://www.example.org/' + 'a'.repeat(90) + '/end?abc=1')[1];
    expect(long.label.length).toBeLessThanOrEqual(60);
    expect(long.label).toMatch(/^example\.org\/…\/.*end$/);
});
test.each(['block', 'compact'])('renders safe %s links without interpreting author markup', mode => {
    const field = document.createElement('div');
    expect(appendHttpLinkList(field, '[<img src=x onerror=alert(1)>](' + url + ')', mode, true)).toBe(true);
    expect(field.querySelector('img')).toBeNull();
    const link = field.querySelector('ul > li > a');
    expect(link.textContent).toBe('<img src=x onerror=alert(1)>');
    expect(link.getAttribute('href')).toBe(url);
    expect(link.target).toBe('_blank');
    expect(link.rel).toBe('noopener noreferrer');
    expect(field.querySelector('.http-link-list__host')?.textContent).toBe(mode === 'block' ? 'example.org' : undefined);
    expect(link.title).toBe(mode === 'block' ? url : link.textContent + ' — example.org');
});
