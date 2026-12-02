// translation-dictionary.test.ts
// Pins both /api/translations shapes, including the flat map's own `translations` key.
import { describe, expect, test } from 'vitest';
import { translationDictionary } from './translation-dictionary';

describe('translationDictionary', () => {
  test('reads the development envelope', () => {
    const map = { sort_newest: 'Uusin ensin' };
    expect(translationDictionary({ translations: map, orphans: [] })).toBe(map);
  });

  test('keeps a flat map whose own language key is called translations', () => {
    const flat = { translations: 'Käännökset', sort_newest: 'Uusin ensin' };
    const dictionary = translationDictionary(flat);
    expect(dictionary).toBe(flat);
    expect(dictionary.sort_newest).toBe('Uusin ensin');
  });

  test('refuses responses that are not objects', () => {
    for (const payload of [null, 'text', [], 3]) {
      expect(() => translationDictionary(payload)).toThrow('Malformed translations response.');
    }
  });
});
