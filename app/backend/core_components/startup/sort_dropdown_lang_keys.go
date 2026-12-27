// sort_dropdown_lang_keys.go
// Fills missing descriptive sort-direction and default-star interface copy.
// Connects startup maintenance with the Järjestä dropdown's generated labels.
// Exists so existing installations receive the new keys without overwriting site wording.
package startup

import "database/sql"

var sortDropdownLangKeySeeds = []startupLangKeySeed{
	{langKey: "sort_ascending", fi: "Nouseva", en: "Ascending", ch: "升序"},
	{langKey: "sort_descending", fi: "Laskeva", en: "Descending", ch: "降序"},
	{langKey: "sort_text_ascending", fi: "a → z", en: "a → z", ch: "升序"},
	{langKey: "sort_text_descending", fi: "z → a", en: "z → a", ch: "降序"},
	{langKey: "sort_default_star", fi: "Oletuslajittelu", en: "Default sorting", ch: "默认排序"},
	{langKey: "sort_unset_default", fi: "Poista oletus", en: "Unset default", ch: "取消默认"},
	{langKey: "sort_default_unset_for_me", fi: "Lajitteluoletus poistettiin.", en: "Sorting default was removed.", ch: "排序默认值已移除。"},
	{langKey: "sort_default_unset_for_everyone", fi: "Lajitteluoletus poistettiin kaikilta.", en: "Sorting default was removed for everyone.", ch: "已移除所有人的排序默认值。"},
	{langKey: "sort_set_my_default", fi: "Aseta omaksi oletukseksi", en: "Set as my default", ch: "设为我的默认"},
	{langKey: "sort_unset_my_default", fi: "Poista oma oletus", en: "Unset my default", ch: "取消我的默认"},
	{langKey: "sort_set_default_for_everyone", fi: "Aseta kaikkien perusoletukseksi", en: "Set default for everyone", ch: "设为所有人的默认"},
	{langKey: "sort_unset_default_for_everyone", fi: "Poista kaikkien perusoletus", en: "Unset default for everyone", ch: "取消所有人的默认"},
	{langKey: "sort_default_for_everyone_indicator", fi: "Kaikkien perusoletus", en: "Default for everyone", ch: "所有人的默认"},
}

// EnsureSortDropdownLangKeys fills blank sort-dropdown copy and leaves site edits untouched.
func EnsureSortDropdownLangKeys(db *sql.DB) {
	ensureStartupLangKeySeeds(db, sortDropdownLangKeySeeds, "sort dropdown")
}
