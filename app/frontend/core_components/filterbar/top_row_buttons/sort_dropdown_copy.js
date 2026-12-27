// sort_dropdown_copy.js
// Local fallback copy for descriptive sort-direction labels and the default-star action.
// Bridges missing site translations with the shared page translator until startup fills the keys.
// Exists so the Järjestä dropdown stays multilingual before a site has stored the new keys.

export const SORT_DROPDOWN_TRANSLATION_FALLBACKS = {
    sort_ascending: {
        fi: "Nouseva",
        en: "Ascending",
        ch: "升序",
        yue: "升序",
        ja: "昇順",
    },
    sort_descending: {
        fi: "Laskeva",
        en: "Descending",
        ch: "降序",
        yue: "降序",
        ja: "降順",
    },
    sort_text_ascending: {
        fi: "a → z",
        en: "a → z",
        ch: "升序",
        yue: "升序",
        ja: "昇順",
    },
    sort_text_descending: {
        fi: "z → a",
        en: "z → a",
        ch: "降序",
        yue: "降序",
        ja: "降順",
    },
    sort_default_star: {
        fi: "Oletuslajittelu",
        en: "Default sorting",
        ch: "默认排序",
        yue: "預設排序",
        ja: "既定の並べ替え",
    },
    sort_set_default: {
        fi: "Aseta oletukseksi",
        en: "Set default",
        ch: "设为默认",
        yue: "設為預設",
        ja: "既定にする",
    },
    sort_unset_default: {
        fi: "Poista oletus",
        en: "Unset default",
        ch: "取消默认",
        yue: "取消預設",
        ja: "既定を解除",
    },
    sort_default_unset_for_me: {
        fi: "Lajitteluoletus poistettiin.",
        en: "Sorting default was removed.",
        ch: "排序默认值已移除。",
        yue: "排序預設值已移除。",
        ja: "既定の並べ替えを解除しました。",
    },
    sort_default_unset_for_everyone: {
        fi: "Lajitteluoletus poistettiin kaikilta.",
        en: "Sorting default was removed for everyone.",
        ch: "已移除所有人的排序默认值。",
        yue: "已移除所有人嘅排序預設值。",
        ja: "全員の既定の並べ替えを解除しました。",
    },
};
