// sort_dropdown_copy.js
// Local fallback copy for descriptive sort-direction labels and the default-star action.
// Bridges missing site translations with the shared page translator until the seed migration or startup fills the keys.
// Exists so the Järjestä dropdown stays multilingual before a site has stored the new keys.

export const SORT_DROPDOWN_TRANSLATION_FALLBACKS = {
    sort_column_newest_first: {
        fi: "{column}, uusimmat ensin",
        en: "{column}, newest first",
        ch: "{column}，最新优先",
        tw: "{column}，最新優先",
        yue: "{column}，最新先",
        ja: "{column}：新しい順",
    },
    sort_column_oldest_first: {
        fi: "{column}, vanhimmat ensin",
        en: "{column}, oldest first",
        ch: "{column}，最旧优先",
        tw: "{column}，最舊優先",
        yue: "{column}，最舊先",
        ja: "{column}：古い順",
    },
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
    sort_set_my_default: {
        fi: "Aseta omaksi oletukseksi",
        en: "Set as my default",
        ch: "设为我的默认",
        yue: "設為我嘅預設",
        ja: "自分の既定にする",
    },
    sort_unset_my_default: {
        fi: "Poista oma oletus",
        en: "Unset my default",
        ch: "取消我的默认",
        yue: "取消我嘅預設",
        ja: "自分の既定を解除",
    },
    sort_set_default_for_everyone: {
        fi: "Aseta kaikkien perusoletukseksi",
        en: "Set default for everyone",
        ch: "设为所有人的默认",
        yue: "設為所有人嘅預設",
        ja: "全員の既定にする",
    },
    sort_unset_default_for_everyone: {
        fi: "Poista kaikkien perusoletus",
        en: "Unset default for everyone",
        ch: "取消所有人的默认",
        yue: "取消所有人嘅預設",
        ja: "全員の既定を解除",
    },
    sort_default_for_everyone_indicator: {
        fi: "Kaikkien perusoletus",
        en: "Default for everyone",
        ch: "所有人的默认",
        yue: "所有人嘅預設",
        ja: "全員の既定",
    },
    sort_default_unset_for_everyone: {
        fi: "Lajitteluoletus poistettiin kaikilta.",
        en: "Sorting default was removed for everyone.",
        ch: "已移除所有人的排序默认值。",
        yue: "已移除所有人嘅排序預設值。",
        ja: "全員の既定の並べ替えを解除しました。",
    },
};

/** Keep Traditional Chinese distinct from the shared catalogue's generic Chinese fallback. */
export function readSortCopyFallback(key, language) {
    const locale = String(language || "").toLowerCase();
    const copy = SORT_DROPDOWN_TRANSLATION_FALLBACKS[key];
    let code = "en";
    if (locale.startsWith("fi")) code = "fi";
    else if (locale === "zh-tw" || locale.startsWith("zh-hant")) code = "tw";
    else if (locale.startsWith("yue") || locale === "zh-hk") code = "yue";
    else if (locale === "ch" || locale.startsWith("zh")) code = "ch";
    else if (locale.startsWith("ja")) code = "ja";
    return copy?.[code] || copy?.en;
}
