// filterbar_panel_copy.js
// Supplies compact filter-panel labels when the installation has no translations.
// Connects hide, clear, and date-range copy to the shared translation catalogue.
// Site-authored wording keeps precedence over these fallbacks.
export const FILTERBAR_PANEL_COPY = Object.freeze({
    filterbar_hide_panel: {
        fi: 'Piilota suodatuspalkki',
        en: 'Hide filter bar',
        ch: '隐藏筛选栏',
        yue: '隱藏篩選列',
        ja: 'フィルターバーを隠す',
    },
    filter_range_from: {
        fi: 'Alkaen',
        en: 'From',
        ch: '开始',
        yue: '開始',
        ja: '開始',
    },
    filter_range_to: {
        fi: 'Päättyen',
        en: 'To',
        ch: '结束',
        yue: '結束',
        ja: '終了',
    },
    filter_mode_condition_expression: {
        fi: 'Kaava',
        en: 'Query',
        ch: '查询',
        yue: '查詢',
        ja: 'クエリ',
    },
});
