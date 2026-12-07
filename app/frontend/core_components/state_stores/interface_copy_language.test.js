// @vitest-environment jsdom
// interface_copy_language.test.js
// Verifies that component copy in Japanese is shown only on a site that publishes Japanese.
// Bridges the browser and stored language with the site's public language catalogue.
// Exists because Japanese is in every language registry but switched on only where a site chose it (#185).

import { beforeEach, describe, expect, test, vi } from 'vitest';

const EN_FI = [
  { language_code: 'en', english_name: 'English', native_name: 'English', is_enabled: true, is_default: true, public_selector_ready: true, sort_order: 10 },
  { language_code: 'fi', english_name: 'Finnish', native_name: 'Suomi', is_enabled: true, is_default: false, public_selector_ready: true, sort_order: 20 },
];
const EN_FI_JA = [
  ...EN_FI,
  { language_code: 'ja', english_name: 'Japanese', native_name: '日本語', is_enabled: true, is_default: false, public_selector_ready: true, sort_order: 60 },
];

async function loadStore(publishedLanguages) {
  vi.resetModules();
  const reader = await import('./lang_preference_reader.js');
  const copy = await import('./interface_copy_language.js');
  const store = { ...reader, ...copy };
  const catalogue = await import('../lang/ui_language_catalog.js');
  if (publishedLanguages) {
    await catalogue.loadPublicUiLanguageCatalog({
      fetchImpl: vi.fn().mockResolvedValue({ ok: true, json: async () => ({ languages: publishedLanguages }) }),
    });
  }
  return store;
}

function useBrowserLanguages(languages) {
  Object.defineProperty(window.navigator, 'languages', { value: languages, configurable: true });
  Object.defineProperty(window.navigator, 'language', { value: languages[0], configurable: true });
}

describe('component copy in a language the site must publish first', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  test.each(['ja', 'ja-JP', 'ja_JP'])('a %s browser on a site without Japanese gets English component copy, as before', async (browserLanguage) => {
    useBrowserLanguages([browserLanguage, 'fi-FI']);
    const store = await loadStore(EN_FI);
    expect(store.getInterfaceCopyLanguage()).toBe('en');
    // Dataset content keeps choosing the visitor's language, so a stored Japanese value shows as before.
    expect(store.getLanguageWithBrowserFallback()).toBe('ja');
  });

  test('a stored Japanese choice on a site without Japanese gets English component copy', async () => {
    useBrowserLanguages(['fi-FI']);
    localStorage.setItem('chosen_language', 'ja');
    const store = await loadStore(EN_FI);
    expect(store.getInterfaceCopyLanguage()).toBe('en');
  });

  test('before the catalogue loads, Japanese component copy waits', async () => {
    useBrowserLanguages(['ja-JP']);
    const store = await loadStore(null);
    expect(store.getInterfaceCopyLanguage()).toBe('en');
  });

  test('on a site that publishes Japanese, a Japanese browser gets Japanese component copy', async () => {
    useBrowserLanguages(['ja-JP', 'en-US']);
    const store = await loadStore(EN_FI_JA);
    expect(store.getInterfaceCopyLanguage()).toBe('ja');
    expect(store.getPreferredAvailableLanguage(['en', 'fi', 'ja'])).toBe('ja');
  });

  test('other languages keep their old answer', async () => {
    const store = await loadStore(EN_FI);
    for (const [browser, expected] of [[['sv-SE'], 'sv'], [['zh-HK'], 'zh-HK'], [['fi-FI'], 'fi']]) {
      useBrowserLanguages(browser);
      expect(store.getInterfaceCopyLanguage()).toBe(expected);
      expect(store.getLanguageWithBrowserFallback()).toBe(expected);
    }
  });
});
