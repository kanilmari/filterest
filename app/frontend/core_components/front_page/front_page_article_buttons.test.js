// front_page_article_buttons.test.js
// Proves payload-only links, both mounts and language/session request freshness.
// Connects the real Home renderer to bounded server responses and lifecycle events.
// Keeps private configuration and obsolete labels out of the visible page.
// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { renderFrontPage } from './front_page_printer.js';
import { createFrontPageArticleButtons } from './front_page_article_buttons.js';
import { refreshLocalizedDatasetValues } from '../table_views/dataset_value_localizer.js';
import { invalidateSessionGeneration } from '../auth/session_generation_store.js';
import { resetRowPresentationChoice, setRowPresentationChoice } from '../table_views/row_presentation/row_presentation_choice.js';
import { DEFAULT_HOME_PRESENTATION as defaults } from '../../shared/front_page_presentation/validator.js';

const mocks = vi.hoisted(() => ({ defaults: vi.fn(), request: vi.fn(), openPage: vi.fn(async () => null), preview: null }));
vi.mock('../table_views/dataset_appearance_state.js', async importOriginal => {
    const actual = await importOriginal();
    return { ...actual, datasetAppearanceState: { ...actual.datasetAppearanceState, savedRowDefaults: mocks.defaults } };
});
vi.mock('../table_views/card_view/image_first_view_opener.js', () => ({ openImageFirstView: mocks.openPage }));
vi.mock('../navigation/nav_engine/dataset_aliases.js', () => ({ getInternalDatasetName: name => name === 'contact' ? 'system_about' : name }));
vi.mock('../endpoints/endpoint_router.js', () => ({ endpoint_router: mocks.request }));
vi.mock('../lang/translation_handler.js', () => ({ getTranslationForKey: key => key }));
vi.mock('./front_page_top_row_builder.js', () => ({ createFrontPageTopRow: (_siteName, _onSaved, options) => {
    mocks.preview = options.render;
    const element = document.createElement('div'); element.className = 'front-page-top-row';
    element.innerHTML = '<div class="front-page-top-row__identity"><div class="dataset-shared-topbar__menu-slot"></div></div>';
    const tabs = document.createElement('div'); tabs.className = 'hero-dataset-tabs';
    const actions = document.createElement('div'); actions.className = 'filterbar-inline-hero__actions';
    element.append(tabs, actions); return { element, mount() {}, destroy() {} };
} }));
const buttons = [{ href: '/news/3?view=article_view', label: '<Contact>' },
    { href: '/about/1?view=article_view', label: 'Second' }];
function response(placement = 'below_text', article_buttons = buttons) {
    return { viewer_id: 42, article_buttons_placement: placement, article_buttons, show_blocks: false,
        hero: { description: { fi: 'Home text', en: 'Home text' } } };
}
async function mounted() {
    const page = renderFrontPage();
    await vi.waitFor(() => expect(page.getAttribute('aria-busy')).toBe('false'));
    return page;
}
beforeEach(() => {
    invalidateSessionGeneration({ revalidate: false });
    document.body.innerHTML = '<div id="tabs_container"></div>';
    localStorage.clear(); localStorage.setItem('chosen_language', 'fi');
    mocks.request.mockReset().mockResolvedValue(response());
    sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/article_view', '/ui/view/image_first_page_view']));
    mocks.defaults.mockReset().mockReturnValue({site:'article_view'});
});
afterEach(() => {
    document.getElementById('front_page_container')?.__cleanupListeners?.();
    sessionStorage.removeItem('user_permissions');
});

// top_row_all_pages also shows the buttons on every other page; Home uses its own top row for it.
test.each(['below_text', 'top_row', 'top_row_all_pages'])('mounts accessible ordered payload links at %s', async placement => {
    mocks.request.mockResolvedValue(response(placement));
    const page = await mounted();
    const links = [...page.querySelectorAll('.front-page-article-button')];
    expect(links.map(link => link.textContent)).toEqual(['<Contact>', 'Second']);
    expect(links.map(link => link.getAttribute('href'))).toEqual(buttons.map(item => item.href));
    const label = links[0].querySelector('.front-page-article-button__label');
    expect(label.childNodes).toHaveLength(1);
    expect(label.firstChild.nodeType).toBe(Node.TEXT_NODE);
    const list = page.querySelector('.front-page-article-buttons');
    if (placement === 'below_text') {
        expect(list.previousElementSibling.className).toBe('front-page-description');
        expect(list.parentElement.classList.contains('front-page-hero')).toBe(true);
    } else {
        expect(list.previousElementSibling.className).toBe('hero-dataset-tabs');
        expect(list.nextElementSibling.className).toBe('filterbar-inline-hero__actions');
    }
    expect(mocks.request.mock.calls.map(([route]) => route)).toEqual(['frontPage']);
});
test.each(['below_text', 'top_row'])('empty %s has no link wrapper or leaked configuration', async placement => {
    mocks.request.mockResolvedValue({ ...response(placement, []), items: [{ label: 'Private target', table_uid: 777 }] });
    const page = await mounted();
    expect(page.querySelector('.front-page-article-buttons')).toBeNull();
    expect(page.textContent).not.toContain('Private target');
});
test.each(['below_text', 'top_row'])('%s carries the hero alignment through every phone choice, preview and reset', async placement => {
    mocks.request.mockResolvedValue({ ...response(placement), presentation: { ...defaults, alignment: 'end' } });
    const page = await mounted();
    const list = page.querySelector('.front-page-article-buttons');
    expect(list.dataset.alignment).toBe('end');
    expect(list.dataset.phoneAlignment).toBe('inherit');
    for (const alignment of ['start', 'center', 'end', 'justify']) for (const phone_alignment of ['inherit', 'start', 'center']) {
        mocks.preview({ ...defaults, alignment, phone_alignment });
        expect(list.dataset.alignment).toBe(alignment);
        expect(list.dataset.phoneAlignment).toBe(phone_alignment);
        expect(list.dataset.alignment).toBe(page.querySelector('.front-page-hero').dataset.alignment);
        expect(list.dataset.phoneAlignment).toBe(page.querySelector('.front-page-hero').dataset.phoneAlignment);
    }
    mocks.preview(null);
    expect(list.dataset.alignment).toBe('start');
    expect(list.dataset.phoneAlignment).toBe('inherit');
});
test('rejects malformed entries without deriving a label from private fields', () => {
    expect(createFrontPageArticleButtons([{ href: 'javascript:alert(1)', label: 'Bad' },
        { href: '//outside.test', label: 'Bad' }, { href: '/news/1', title: 'Private' },
        { href: '/\\outside.test', label: 'Bad' }, { href: '/news/1', label: '' }])).toBeNull();
});
test('a language switch refreshes labels through the one Home read', async () => {
    const page = await mounted();
    mocks.request.mockResolvedValue(response('below_text', [{ ...buttons[0], label: 'English contact' }]));
    localStorage.setItem('chosen_language', 'en');
    await refreshLocalizedDatasetValues('en');
    expect(page.querySelector('.front-page-article-button').textContent).toBe('English contact');
    expect(mocks.request).toHaveBeenLastCalledWith('frontPage', expect.objectContaining({ url_params: 'lang=en' }));
    expect(mocks.request).toHaveBeenCalledTimes(2);
});
test('a changed language cancels an old in-flight payload', async () => {
    let finish;
    mocks.request.mockReturnValueOnce(new Promise(resolve => { finish = resolve; }));
    const page = renderFrontPage();
    const oldSignal = mocks.request.mock.calls[0][1].signal;
    mocks.request.mockResolvedValue(response('top_row', [{ ...buttons[0], label: 'New language' }]));
    localStorage.setItem('chosen_language', 'en'); await refreshLocalizedDatasetValues('en');
    finish(response()); await Promise.resolve();
    expect(oldSignal.aborted).toBe(true);
    expect(page.querySelector('.front-page-article-button').textContent).toBe('New language');
});
test('a session change removes rendered buttons before the next account read', async () => {
    const page = await mounted();
    invalidateSessionGeneration({ revalidate: false });
    expect(page.querySelector('.front-page-article-button')).toBeNull();
    mocks.request.mockResolvedValue(response('top_row', []));
    await mounted();
    expect(page.querySelector('.front-page-article-buttons')).toBeNull();
});
test('the independent stylesheet owns 44px links, focus and 700px phone placements', () => {
    const css = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), 'front_page_article_buttons.css'), 'utf8');
    expect(css).toContain('min-height: 44px'); expect(css).toContain(':focus-visible');
    expect(css).toContain('@media (width <= 700px)');
    expect(css).toContain('.front-page-hero > .front-page-article-buttons > a');
    expect(css).not.toContain('prefers-color-scheme');
});
test('top-row links align at the right edge, with no empty administrator column', () => {
    const css = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), 'front_page_article_buttons.css'), 'utf8');
    const row = css.match(/\.front-page > \.front-page-top-row:has\(> \.front-page-article-buttons\) \{([^}]+)\}/)[1];
    expect(row).toContain('grid-template-columns: minmax(0, 1fr) minmax(0, 2fr) minmax(0, 1fr);');
    expect(css).toContain(':where(:has(> .filterbar-inline-hero__actions:not(:empty)))');
    const list = css.match(/\.front-page-top-row > \.front-page-article-buttons \{([^}]+)\}/)[1];
    expect(list).toContain('grid-column: 3;'); expect(list).toContain('grid-row: 1;');
    expect(list).toContain('justify-self: end;'); expect(list).toContain('justify-content: flex-end;');
    expect(list).toContain('margin-inline-start: auto;');
    const phone = css.slice(css.indexOf('@media (width <= 700px)'));
    expect(phone).toMatch(/header > \.front-page-article-buttons\[data-phone-alignment\] \{[^}]*width: fit-content;[^}]*margin-inline: 0 auto;/);
    expect(phone).toMatch(/\.front-page-hero > \.front-page-article-buttons > a \{[^}]*min-height: 54px;[^}]*padding-block: 0;[^}]*padding-inline: 27px;/);
});
test('only top-row buttons become transparent outlined pills with theme contrast halos', () => {
    const css = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), 'front_page_article_buttons.css'), 'utf8');
    // The dataset top bar's every-page buttons share the same pill rule (site_article_buttons_top_row.js).
    const pill = css.match(/\.front-page-top-row > \.front-page-article-buttons > \.front-page-article-button,\n\.site-article-buttons > \.front-page-article-buttons > \.front-page-article-button \{([^}]+)\}/)[1];
    expect(pill).toContain('background: transparent;'); expect(pill).toContain('border: 2px solid var(--text_color);');
    expect(pill).toContain('color: var(--text_color);'); expect(pill).toContain('border-radius: 999px;');
    expect(pill).toContain('font-weight: 700;'); expect(pill).toContain('padding: 10px 28px;');
    expect(pill).toMatch(/text-shadow:[\s\S]*var\(--bg_color\)/);
    expect(pill).toContain('box-shadow: 0 0 0 1px var(--bg_color), inset 0 0 0 1px var(--bg_color);');
    const belowText = css.match(/\n\.front-page-article-button \{([^}]+)\}/)[1];
    expect(belowText).toContain('padding: 10px 16px;');
    expect(belowText).not.toMatch(/border:|border-radius:|background:|color:|font-weight:|text-shadow:|box-shadow:/);
});

// #189: 10px + 2px border made a one-line pill 45px, so Home's desktop row was 71px against the
// menu's 70px controls row. 8px keeps the pill at its 44px minimum; G27 measures both rows.
test("only the desktop Home row's pill uses 8px block padding, before any phone rule", () => {
    const css = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), 'front_page_article_buttons.css'), 'utf8');
    const desktop = css.match(/\n\.front-page > \.front-page-top-row > \.front-page-article-buttons > \.front-page-article-button \{([^}]+)\}/);
    expect(desktop?.[1].trim()).toBe('padding-block: 8px;');
    expect(desktop.index).toBeLessThan(css.indexOf('@media (width <= 700px)'));
    expect(css.match(/\.front-page-article-button \{[^}]*min-height: 44px;/)).not.toBeNull();
});


test.each(['/contact/5', '/contact/5?view=article_view'])('%s stays a native link to the generic row navigation', async href => {
    mocks.openPage.mockClear();
    const list = createFrontPageArticleButtons([{ href, label: 'Contact' }]);
    document.body.append(list);
    await vi.waitFor(() => expect(list.querySelector('a')).not.toBeNull());
    const link = list.querySelector('a');
    const click = new MouseEvent('click', { button: 0, bubbles: true, cancelable: true });
    // jsdom does not navigate; stop the default at the document so only the link's own handling is observed.
    let ownPrevented = null;
    document.addEventListener('click', event => { ownPrevented = event.defaultPrevented; event.preventDefault(); }, { once: true });
    link.dispatchEvent(click);
    expect(ownPrevented).toBe(false);
    await Promise.resolve();
    expect(mocks.openPage).not.toHaveBeenCalled();
    expect(link.getAttribute('href')).toBe(href);
    list.remove();
});
test('only an unmodified Home Page click borrows the shared opener and preserves its native href', async () => {
    mocks.openPage.mockClear();
    const list = createFrontPageArticleButtons([{ href: '/contact/5?view=image_first_page_view', label: 'Contact' }]);
    document.body.append(list);
    const link = list.querySelector('a');
    const modified = new MouseEvent('click', { button: 0, ctrlKey: true, bubbles: true, cancelable: true });
    link.dispatchEvent(modified); expect(modified.defaultPrevented).toBe(false);
    expect(mocks.openPage).not.toHaveBeenCalled();
    const click = new MouseEvent('click', { button: 0, bubbles: true, cancelable: true });
    link.dispatchEvent(click); expect(click.defaultPrevented).toBe(true);
    await vi.waitFor(() => expect(mocks.openPage).toHaveBeenCalledOnce());
    expect(mocks.openPage).toHaveBeenCalledWith(expect.objectContaining({ tableName: 'system_about', rowItem: { id: '5' }, viewKey: 'image_first_page_view' }));
    expect(link.getAttribute('href')).toBe('/contact/5?view=image_first_page_view');
});

test('Page-only Home omits an inherited classic link, but an own Page choice on this dataset makes it usable', async () => {
    sessionStorage.setItem('user_permissions', JSON.stringify(['/ui/view/image_first_page_view']));
    mocks.defaults.mockReturnValue({site:'article_view'});
    const items = [{href:'/contact/5', label:'Contact'}];
    const denied = createFrontPageArticleButtons(items);
    document.body.append(denied);
    expect(denied.querySelector('a')).toBeNull();
    expect(denied.textContent).not.toContain('Contact');
    await vi.waitFor(() => expect(denied.isConnected).toBe(false));
    setRowPresentationChoice('system_about', 'image_first_page_view');
    try {
        const allowed = createFrontPageArticleButtons(items);
        document.body.append(allowed);
        await vi.waitFor(() => expect(allowed.querySelector('a')?.getAttribute('href')).toBe('/contact/5?view=image_first_page_view'));
        expect(allowed.textContent).toBe('Contact');
        expect(items[0].href).toBe('/contact/5');
    } finally { resetRowPresentationChoice('system_about'); }
});


test.each([
    ['administrator', 74, ['/ui/view/article_view', '/ui/view/image_first_page_view'], '/news/5'],
    ['guest', 1, ['/ui/view/article_view'], '/news/5?view=article_view'],
    ['reader', 42, ['/ui/view/article_view'], '/news/5?view=article_view'],
    ['reader without a view grant', 42, [], null],
])('legacy Home button follows the session grants of a %s', async (_role, viewer, grants, href) => {
    sessionStorage.setItem('user_permissions', JSON.stringify(grants));
    mocks.request.mockResolvedValue({
        ...response('below_text', [{ href: '/news/5', label: 'Readable row' }]), viewer_id: viewer,
    });
    const home = await mounted();
    await vi.waitFor(() => {
        const link = home.querySelector('.front-page-article-button');
        if (href) expect(link?.getAttribute('href')).toBe(href);
        else expect(home.querySelector('.front-page-article-buttons')).toBeNull();
    });
    expect(mocks.request.mock.calls.map(([route]) => route)).toEqual(['frontPage']);
});
