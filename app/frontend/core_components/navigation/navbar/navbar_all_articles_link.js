// navbar_all_articles_link.js
// Renders the menu's "All articles" link to the plain article index (/articles, WL175, owner decision D4).
// Bridges the accepted main dataset tabs, the browse-without-sign-in setting, the language catalogue and the translation dictionary.
// An ordinary link that the application opens in place (K66); a modified click, or an address a dataset owns, loads as a page.
import { bindDatasetLanguageRenderer } from '../../table_views/dataset_value_localizer.js';
import { getTranslationForKey } from '../../lang/translation_handler.js';
import { getUiLanguageOptions } from '../../lang/ui_language_catalog.js';
import { resolveDataset } from '../nav_engine/dataset_access_registry.js';
import { closeOverlayNavbarOnNavigation } from '../menu_button/navbar_visibility_handler.js';

/** True when visitors may browse without signing in, as the auth-mode handler stored it. */
function siteIsBrowsableWithoutSignIn() {
    try {
        return localStorage.getItem('login_required_for_browse') !== 'true';
    } catch {
        return false;
    }
}

/**
 * The plain index in the application's active language. The server knows only the
 * address and the browser's own language, so the link names the active one whenever
 * it has an address of its own: the site publishes at least two languages and it is
 * one of them. Its twin is pageLinkLanguage in
 * app/backend/core_components/router/public_articles_page.go; both answer
 * app/testing/shared_contracts/page_link_language_examples.json.
 * @param {string} language - the active interface language
 * @returns {string}
 */
export function articleIndexAddress(language) {
    const published = getUiLanguageOptions('application').map(option => option.value);
    return published.length > 1 && published.includes(language)
        ? `/articles?lang=${encodeURIComponent(language)}`
        : '/articles';
}

/**
 * Show the link when the menu lists at least one dataset whose rows the plain
 * index can publish (a project dataset or About) and the site can be browsed
 * without signing in; the index shows only what a signed-out visitor may read.
 * @param {{ tabs?: Array<{ dataset?: string, isProjectTable?: boolean }> }} options
 */
export function renderNavbarAllArticlesLink({ tabs = [] } = {}) {
    const container = document.getElementById('navbarAllArticles');
    if (!container) return;
    container.replaceChildren();
    const hasArticleDatasets = tabs.some(tab => tab?.isProjectTable === true || tab?.dataset === 'system_about');
    container.hidden = !(hasArticleDatasets && siteIsBrowsableWithoutSignIn());
    if (container.hidden) return;

    const link = document.createElement('a');
    link.className = 'navbar-all-articles-link';
    link.dataset.testid = 'navbar-all-articles';
    bindDatasetLanguageRenderer(link, language => {
        const address = articleIndexAddress(language);
        if (link.getAttribute('href') !== address) link.setAttribute('href', address);
        const text = getTranslationForKey('public_articles_all', { countUsage: false, language });
        if (link.textContent !== text) link.textContent = text;
        if (container.getAttribute('aria-label') !== text) container.setAttribute('aria-label', text);
    });
    link.addEventListener('click', event => {
        if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
        // A dataset or alias named "articles" keeps the address, and an unknown owner loads as a page.
        const owner = resolveDataset({ name: 'articles' }).status;
        if (owner === 'found' || owner === 'not_ready') return;
        event.preventDefault();
        closeOverlayNavbarOnNavigation(event);
        const target = new URL(link.href, window.location.href);
        // Loaded on first use, so the menu does not pull in the navigation engine.
        void import('../../public_articles/public_articles_navigation.js')
            .then(({ openPublicArticles }) => openPublicArticles(target.pathname + target.search))
            .catch(() => window.location.assign(target.href));
    });
    container.append(link);
}
