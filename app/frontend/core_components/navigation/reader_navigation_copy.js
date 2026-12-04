// reader_navigation_copy.js
// Supplies the names that page-wide reader controls announce before reviewed translations exist.
// Registered by the shared fallback catalogue; the controls still request language keys.
// Exists so a screen reader hears the page's own language, not English, on every site.

export const READER_NAVIGATION_TRANSLATION_FALLBACKS = Object.freeze({
    navigation_menu: { fi: 'Valikko', en: 'Menu', ch: '菜单', yue: '選單' },
    navigation_forward: { fi: 'Eteenpäin', en: 'Forward', ch: '前进', yue: '前進' },
    skip_to_content: { fi: 'Siirry sisältöön', en: 'Skip to content', ch: '跳到内容', yue: '跳到內容' },
    row_article_not_found: {
        fi: 'Juttua ei löytynyt. Se on ehkä poistettu tai vanhentunut.',
        en: 'The article was not found. It may have been removed or expired.',
        ch: '未找到该文章。它可能已被删除或已过期。',
        yue: '搵唔到呢篇文章。佢可能已經刪除咗或者過咗期。',
    },
});
