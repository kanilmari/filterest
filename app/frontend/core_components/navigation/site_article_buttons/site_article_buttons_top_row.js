// site_article_buttons_top_row.js
// Shows the site's every-page article buttons in the dataset top bar, right of the dataset tabs.
// Connects the shared button store to Home's link builder and the shared fitting rule.
// Dataset tabs keep priority: these buttons take only the room the tabs leave, and fit whole.
import { createFrontPageArticleButtons } from '../../front_page/front_page_article_buttons.js';
import { createNavigationFitController } from '../main_tabs/navigation_fit_controller.js';
import { getSiteArticleButtons, loadSiteArticleButtons, subscribeSiteArticleButtons } from './site_article_buttons_store.js';

/**
 * Build the top-row slot. It stays hidden until at least one usable link is mounted,
 * so a row without buttons keeps its original layout (shared_topbar.css).
 * @returns {{ element: HTMLDivElement, destroy: () => void }}
 */
export function createSiteArticleButtonsSlot() {
    const element = document.createElement('div');
    element.className = 'site-article-buttons';
    element.dataset.testid = 'site-article-buttons';
    element.hidden = true;
    const view = element.ownerDocument.defaultView;
    let list = null;
    let fit = null;
    let destroyed = false;

    // Inherited links mount later and a list without any usable link removes itself.
    function syncHidden() {
        element.hidden = !element.querySelector('a');
    }
    function render(buttons) {
        if (destroyed) return;
        fit?.destroy();
        fit = null;
        list?.remove();
        list = createFrontPageArticleButtons(buttons);
        if (list) {
            element.append(list);
            // The links are the list's direct children, which the fitting rule measures.
            fit = createNavigationFitController(list);
        }
        syncHidden();
    }
    const children = new view.MutationObserver(syncHidden);
    children.observe(element, { childList: true, subtree: true });
    // The fitting rule skips a zero-wide list. Hide every link then, so none stays
    // focusable while the tabs use the whole row; a wider share fits them again.
    // The slot keeps its 8px leading space, so the list's own width decides.
    const share = typeof view.ResizeObserver === 'function' ? new view.ResizeObserver(() => {
        if (!list || element.hidden || list.clientWidth > 0) return;
        list.querySelectorAll(':scope > a').forEach(link => { link.hidden = true; });
    }) : null;
    share?.observe(element);
    const unsubscribe = subscribeSiteArticleButtons(render);
    render(getSiteArticleButtons());
    void loadSiteArticleButtons();

    return {
        element,
        destroy() {
            if (destroyed) return;
            destroyed = true;
            unsubscribe();
            children.disconnect();
            share?.disconnect();
            fit?.destroy();
            fit = null;
        },
    };
}
