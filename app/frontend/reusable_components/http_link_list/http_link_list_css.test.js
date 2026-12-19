// @vitest-environment node
// Guard the inline preview, theme tokens, keyboard indication and printable destination.
import { readFileSync } from 'node:fs';
import { test, expect } from 'vitest';
test('uses the parent clamp, a silent separator and a print-only address', () => {
    const css = readFileSync(new URL('./http_link_list.css', import.meta.url), 'utf8');
    for (const token of ['disc outside', 'var(--text-muted', 'display: inline', 'content: " · " / ""',
        ':focus-visible', '@media print', 'attr(href)']) expect(css).toContain(token);
    expect(css).not.toContain('line-clamp');
});
