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
}

// EnsureSortDropdownLangKeys fills blank sort-dropdown copy and leaves site edits untouched.
func EnsureSortDropdownLangKeys(db *sql.DB) {
	ensureStartupLangKeySeeds(db, sortDropdownLangKeySeeds, "sort dropdown")
}
