// Protect sparse site storage and legacy browser snapshots for card headings.
package dataset_appearance_store

import (
	"encoding/json"
	"testing"
)

func TestCardHeadingLayoutCompatibility(t *testing.T) {
	for _, mode := range []string{"full_width_single_line", "beside_image_multi_line"} {
		site := DefaultSiteAppearanceValues()
		site.Defaults[HeadingLayoutPath] = mode
		data, err := json.Marshal(site)
		if err != nil {
			t.Fatal(err)
		}
		var stored SiteAppearanceValues
		if err = json.Unmarshal(data, &stored); err != nil {
			t.Fatal(err)
		}
		if _, ok := stored.Defaults[HeadingLayoutPath]; ok != (mode != "full_width_single_line") {
			t.Fatal("unexpected stored heading")
		}
		config, err := DecodeSiteAppearance(data, false)
		if err != nil || config.Shared.CardHeadingLayout != mode {
			t.Fatalf("round trip: %v %v", config.Shared.CardHeadingLayout, err)
		}
		original := AppearanceResponse{Defaults: site.Defaults, Effective: config}
		old := original.ForClient(DisclosureAppearance)
		if old.Defaults[HeadingLayoutPath] != nil || old.Effective.Shared.CardHeadingLayout != "" || old.Defaults["shared.article_view_details_initial_open"] != false {
			t.Fatal("incorrect old client projection")
		}
		if original.ForClient(HeadingLayoutAppearance).Defaults[HeadingLayoutPath] != mode {
			t.Fatal("missing heading")
		}
	}
}
