// interface_copy_language.js
// Chooses the language of interface copy a component keeps itself, such as the clock's weekday or a sign-in error.
// Between the visitor's language (lang_preference_reader.js) and the site's public language catalogue.
// Exists so copy that came with a language (Japanese) shows only where the site publishes that language (#185).

import { getUiLanguageOptions } from '../lang/ui_language_catalog.js';
import { getLanguageWithBrowserFallback } from './lang_preference_reader.js';

// Languages whose component copy came with the language itself. That copy is
// shown only while the site publishes the language in its selector, so a visitor
// whose browser names it on a site without it sees the copy they saw before the
// language existed. Japanese is in every registry but switched on only where a
// site chose it.
const PUBLISHED_ONLY_LANGUAGES = new Set(['ja']);

/**
 * Returns getLanguageWithBrowserFallback, except that a language the site has not
 * published (PUBLISHED_ONLY_LANGUAGES) answers 'en'. Dataset content keeps
 * getLanguageWithBrowserFallback, so a stored value in that language shows as before.
 * @returns {string}
 */
export function getInterfaceCopyLanguage() {
    const language = getLanguageWithBrowserFallback();
    if (!PUBLISHED_ONLY_LANGUAGES.has(language)) return language;
    const published = getUiLanguageOptions('application').some((option) => option.value === language);
    return published ? language : 'en';
}
