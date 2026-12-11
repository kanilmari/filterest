// navbar_site_article_links.js
// Lists the site's every-page article buttons in the side menu, below the datasets.
// Connects the shared button store to Home's link builder; the menu is their route on every page.
// Phones show no top-row buttons, and a narrow desktop bar may fit only some of them.
import { createFrontPageArticleButtons } from '../../front_page/front_page_article_buttons.js';
import { getSiteArticleButtons, subscribeSiteArticleButtons } from '../site_article_buttons/site_article_buttons_store.js';

let mounted = false;

/** Render the current list into #navbarSiteArticles; hidden while it has no usable link. */
function render(buttons) {
    const container = document.getElementById('navbarSiteArticles');
    if (!container) return;
    const list = createFrontPageArticleButtons(buttons);
    container.replaceChildren(...(list ? [list] : []));
    container.hidden = !container.querySelector('a');
}

/**
 * Subscribe the menu section once. Its visibility follows mounted links, because
 * inherited links appear later and a list without any usable link removes itself.
 */
export function mountNavbarSiteArticleLinks() {
    const container = document.getElementById('navbarSiteArticles');
    if (mounted || !container) return;
    mounted = true;
    new MutationObserver(() => { container.hidden = !container.querySelector('a'); })
        .observe(container, { childList: true, subtree: true });
    subscribeSiteArticleButtons(render);
    render(getSiteArticleButtons());
}
