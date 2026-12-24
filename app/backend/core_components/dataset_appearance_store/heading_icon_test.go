// Verify sparse site storage and both generations of the heading contract.
package dataset_appearance_store

import (
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestCardHeadingIconCompatibility(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		site := DefaultSiteAppearanceValues()
		if site.Defaults[HeadingIconPath] != false {
			t.Fatal("symbol must default to off")
		}
		site.Defaults[HeadingIconPath] = enabled
		data, err := json.Marshal(site)
		if err != nil || strings.Contains(string(data), HeadingIconPath) != enabled {
			t.Fatalf("unexpected stored symbol: %s %v", data, err)
		}
		config, err := DecodeSiteAppearance(data, false)
		if err != nil || config.Shared.CardShowHeadingIcon != enabled {
			t.Fatal("symbol round trip", err)
		}
		original := AppearanceResponse{
			Defaults: site.Defaults, Effective: config,
			Overrides: map[string]any{HeadingIconPath: enabled},
			Sources:   map[string]string{HeadingIconPath: "override"},
		}
		for _, header := range []string{"card-heading-layout", "card-heading-icon"} {
			request := httptest.NewRequest("GET", "/", nil)
			request.Header.Set(AppearanceHeader, header)
			projected := original.ForClient(RequestedAppearance(httptest.NewRecorder(), request))
			raw, err := json.Marshal(projected)
			if err != nil || projected.Defaults[HeadingLayoutPath] != "full_width_single_line" {
				t.Fatal("lost heading layout", err)
			}
			if header == "card-heading-layout" {
				if strings.Contains(string(raw), "card_show_heading_icon") {
					t.Fatal("legacy symbol leak", string(raw))
				}
			} else if projected.Defaults[HeadingIconPath] != enabled ||
				projected.Overrides[HeadingIconPath] != enabled ||
				projected.Sources[HeadingIconPath] != "override" ||
				!strings.Contains(string(raw), `"card_show_heading_icon":`+strconv.FormatBool(enabled)) {
				t.Fatal("missing symbol", string(raw))
			}
		}
	}
}
