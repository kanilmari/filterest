// Verifies the descriptive sort-dropdown seed list stays complete and non-empty.
// Bridges the startup filler with the reviewed Finnish, English and Chinese copy.
// Exists so a missing key cannot ship as hardcoded English in the Järjestä menu.
package startup

import "testing"

func TestSortDropdownLangKeySeedsStayComplete(t *testing.T) {
	want := []string{"sort_ascending", "sort_descending", "sort_text_ascending", "sort_text_descending", "sort_default_star", "sort_unset_default", "sort_default_unset_for_me", "sort_default_unset_for_everyone", "sort_set_my_default", "sort_unset_my_default", "sort_set_default_for_everyone", "sort_unset_default_for_everyone", "sort_default_for_everyone_indicator"}
	if len(sortDropdownLangKeySeeds) != len(want) {
		t.Fatalf("expected %d sort-dropdown seeds, got %d", len(want), len(sortDropdownLangKeySeeds))
	}
	for index, seed := range sortDropdownLangKeySeeds {
		if seed.langKey != want[index] {
			t.Fatalf("seed %d: got %s want %s", index, seed.langKey, want[index])
		}
		if seed.fi == "" || seed.en == "" || seed.ch == "" {
			t.Fatalf("empty reviewed copy for %s", seed.langKey)
		}
	}
}
