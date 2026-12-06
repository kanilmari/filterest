// fk_cache_triggers_view.test.js
// Covers the trigger table's qualified-name cell builder.
// Between the foreign-key cache diagnostics view and the names it prints.
// Exists because the cells used to be filled with interpolated markup, so a
// database object name containing markup became part of the page.
import { describe, expect, it } from 'vitest';

import { buildQualifiedNameCode } from './fk_cache_triggers_view.js';

describe('buildQualifiedNameCode', () => {
    it('renders the qualified name inside a code element', () => {
        const element = buildQualifiedNameCode('app_news', 'category_id');

        expect(element.tagName).toBe('CODE');
        expect(element.textContent).toBe('app_news.category_id');
        expect(element.children).toHaveLength(0);
    });

    it('keeps markup in a name as text instead of building elements from it', () => {
        const element = buildQualifiedNameCode('<img src=x onerror=alert(1)>', 'id');

        expect(element.children).toHaveLength(0);
        expect(element.querySelector('img')).toBeNull();
        expect(element.textContent).toBe('<img src=x onerror=alert(1)>.id');
    });
});
