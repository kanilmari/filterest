// dataset_search_notice_copy.js
// Supplies the dataset search's stage messages and clear label before database translations arrive.
// Registered by the shared fallback catalogue, so the page translator keeps the
// reader's language when a site has no translation row for the key.

export const DATASET_SEARCH_NOTICE_FALLBACKS = Object.freeze({
    // Same copy as migration 20260902000001; the public bootstrap has no row for it.
    clear_text_search: {
        fi: "Tyhjennä tekstihaku",
        en: "Clear text search",
        ch: "清除文本搜索",
        yue: "清除文字搜尋",
    },
    text_search_no_results: {
        fi: "Tekstihaku ei löytänyt tuloksia",
        en: "Text search returned no results",
        ch: "文本搜索没有找到结果",
        yue: "文字搜尋搵唔到結果",
    },
    see_also: {
        fi: "Katso myös",
        en: "See also",
        ch: "另请参阅",
        yue: "另請參閱",
    },
});
