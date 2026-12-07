// cookie_consent_copy.js
// Bootstrap copy for the cookie banner, its choices, the settings links and the map placeholder.
// Bridges the page translator with installations whose reviewed translations have not arrived yet.
// Keeps every visible banner word behind a language key; a site's own reviewed copy wins.

// Wording approved by the owner on the comparison page (EV3: 2, EV7: 2, 3 December 2026).
const COPY = {
    cookie_consent_title: {
        fi: "Evästeet",
        en: "Cookies",
        ch: "Cookie",
        yue: "Cookie",
    },
    cookie_consent_body: {
        fi: "Käytämme välttämättömiä evästeitä, jotta sivusto ja kirjautuminen toimivat. Ulkoisia sisältöjä, kuten Google-karttoja, näytämme vain luvallasi. Voit muuttaa valintaasi milloin tahansa.",
        en: "We use essential cookies so the site and signing in work. We show external content, such as Google Maps, only with your permission. You can change your choice at any time.",
        ch: "我们使用必要的 Cookie，以便网站和登录正常运行。只有在您允许后，我们才会显示外部内容，例如 Google 地图。您可以随时更改您的选择。",
        yue: "我哋使用必要嘅 Cookie，令網站同登入正常運作。只有喺你允許之後，我哋先會顯示外部內容，例如 Google 地圖。你可以隨時更改你嘅選擇。",
    },
    cookie_consent_privacy_link: {
        fi: "Lue lisää tietosuojaselosteesta",
        en: "Read more in the privacy notice",
        ch: "在隐私声明中了解更多",
        yue: "喺私隱聲明了解更多",
    },
    cookie_consent_accept_all: {
        fi: "Hyväksy kaikki",
        en: "Accept all",
        ch: "全部接受",
        yue: "全部接受",
    },
    cookie_consent_essential_only: {
        fi: "Vain välttämättömät",
        en: "Essential only",
        ch: "仅限必要",
        yue: "只限必要",
    },
    cookie_consent_choose: {
        fi: "Valitse itse",
        en: "Choose",
        ch: "自行选择",
        yue: "自行選擇",
    },
    cookie_consent_settings_title: {
        fi: "Evästeasetukset",
        en: "Cookie settings",
        ch: "Cookie 设置",
        yue: "Cookie 設定",
    },
    cookie_consent_category_essential: {
        fi: "Välttämättömät",
        en: "Essential",
        ch: "必要",
        yue: "必要",
    },
    cookie_consent_category_essential_description: {
        fi: "Istunto, kirjautumisen suojaus ja sivuston asetukset, kuten kieli ja teema.",
        en: "Session, sign-in security and your site settings, such as language and theme.",
        ch: "会话、登录安全以及您的网站设置，例如语言和主题。",
        yue: "工作階段、登入安全同你嘅網站設定，例如語言同主題。",
    },
    cookie_consent_always_on: {
        fi: "Aina käytössä",
        en: "Always on",
        ch: "始终启用",
        yue: "一直啟用",
    },
    cookie_consent_category_external: {
        fi: "Ulkoiset sisällöt",
        en: "External content",
        ch: "外部内容",
        yue: "外部內容",
    },
    cookie_consent_category_external_description: {
        fi: "Google-kartat ja muut upotukset. Palvelun tarjoaja voi asettaa omia evästeitään ja nähdä IP-osoitteesi.",
        en: "Google Maps and other embeds. The provider may set its own cookies and see your IP address.",
        ch: "Google 地图和其他嵌入内容。服务提供商可能会设置自己的 Cookie 并看到您的 IP 地址。",
        yue: "Google 地圖同其他嵌入內容。服務供應商可能會設定自己嘅 Cookie，並睇到你嘅 IP 地址。",
    },
    cookie_consent_save: {
        fi: "Tallenna valinnat",
        en: "Save choices",
        ch: "保存选择",
        yue: "儲存選擇",
    },
    cookie_consent_saved: {
        fi: "Evästevalinnat tallennettu.",
        en: "Cookie choices saved.",
        ch: "Cookie 选择已保存。",
        yue: "Cookie 選擇已儲存。",
    },
    cookie_consent_map_title: {
        fi: "Kartta näytetään Googlen palvelusta",
        en: "The map is shown from Google's service",
        ch: "地图由 Google 服务提供",
        yue: "地圖由 Google 服務提供",
    },
    cookie_consent_map_body: {
        fi: "Google voi asettaa omia evästeitään ja nähdä IP-osoitteesi. Valintasi muistetaan, ja voit muuttaa sen evästeasetuksista.",
        en: "Google may set its own cookies and see your IP address. Your choice is remembered, and you can change it in the cookie settings.",
        ch: "Google 可能会设置自己的 Cookie 并看到您的 IP 地址。您的选择会被记住，您可以在 Cookie 设置中更改。",
        yue: "Google 可能會設定自己嘅 Cookie，並睇到你嘅 IP 地址。你嘅選擇會被記住，你可以喺 Cookie 設定入面更改。",
    },
    cookie_consent_map_show: {
        fi: "Näytä kartta",
        en: "Show map",
        ch: "显示地图",
        yue: "顯示地圖",
    },
    cookie_consent_map_frame_title: {
        fi: "Kartta",
        en: "Map",
        ch: "地图",
        yue: "地圖",
    },
};

/** The copy in the shape the page translator's local fallbacks use. */
export const COOKIE_CONSENT_TRANSLATION_FALLBACKS = Object.freeze(COPY);

/**
 * Reads the bootstrap sentence for a key in the page language, so a banner that
 * appears before the translator has run still reads as words, not key names.
 * Chooses languages the same way as the translator's local fallback.
 *
 * @param {string} langKey - One of the keys above
 * @param {string} [languageCode] - The page language, for example "fi" or "en-GB"
 * @returns {string} The copy, or an empty string for an unknown key
 */
export function cookieConsentFallbackCopy(langKey, languageCode = "en") {
    const copy = COPY[langKey];
    if (!copy) return "";
    const language = String(languageCode || "").trim().toLowerCase();
    if (language.startsWith("fi")) return copy.fi;
    if (language.startsWith("yue") || language.startsWith("zh-hk")) return copy.yue || copy.ch || copy.en;
    if (language.startsWith("ch") || language.startsWith("zh")) return copy.ch || copy.en;
    return copy.en;
}
