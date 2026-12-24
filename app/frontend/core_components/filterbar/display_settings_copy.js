// display_settings_copy.js
// Supplies the site audience control when the installation has no translations.
// The shared translation catalogue gives site-authored wording precedence.
// Both the filter bar and the settings view use these keys.
export const DISPLAY_SETTINGS_COPY = Object.freeze({
    filterbar_display_settings_audience: {
        fi: 'Näyttöasetukset näkyvät', en: 'Display settings visible to',
        ch: '显示设置的可见范围', yue: '邊個可以睇到顯示設定',
    },
    filterbar_display_settings_audience_admins: {
        fi: 'Vain ylläpitäjille', en: 'Administrators only', ch: '仅管理员', yue: '只限管理員',
    },
    filterbar_display_settings_audience_everyone: {
        fi: 'Kaikille', en: 'Everyone', ch: '所有人', yue: '所有人',
    },
    filterbar_display_settings_audience_help: {
        fi: 'Oletuksena vain ylläpitäjät näkevät tämän osion. Vierailijat ja tavalliset käyttäjät voivat vaihtaa teemaa ja kieltä päävalikosta.',
        en: 'By default, only administrators see this section. Guests and regular users can change the theme and language in the main menu.',
        ch: '默认仅管理员可见。访客和普通用户可以在主菜单中更改主题和语言。',
        yue: '預設只有管理員睇到呢部分。訪客同一般用戶可以喺主選單更改主題同語言。',
    },
});
