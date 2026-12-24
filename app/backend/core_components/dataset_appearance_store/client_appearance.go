// Project already-authorized snapshots for the appearance contract understood by the browser.
package dataset_appearance_store

import (
	"encoding/json"
	"maps"
	"net/http"
	"strings"

	appearance "easelect/frontend/shared/dataset_appearance"
)

const AppearanceHeader = "X-Filterest-Appearance"
const HeadingIconPath = "shared.card_show_heading_icon"
const HeadingLayoutPath = "shared.card_heading_layout"
const RowPresentationPath = "shared.row_article_default_presentation"

// Clients validate the exact set of leaves in the three version-two maps.
type AppearanceClient int

const (
	LegacyAppearance AppearanceClient = iota
	RowPresentationAppearance
	DisclosureAppearance
	HeadingLayoutAppearance
	HeadingIconAppearance
)

func RequestedAppearance(w http.ResponseWriter, r *http.Request) AppearanceClient {
	w.Header().Add("Vary", AppearanceHeader)
	switch r.Header.Get(AppearanceHeader) {
	case "card-heading-icon":
		return HeadingIconAppearance
	case "card-heading-layout":
		return HeadingLayoutAppearance
	case "disclosure-defaults":
		return DisclosureAppearance
	case "row-presentation":
		return RowPresentationAppearance
	default:
		return LegacyAppearance
	}
}

func ValuesForClient[V any](values map[string]V, client AppearanceClient) map[string]V {
	if client == HeadingIconAppearance {
		return values
	}
	result := values
	copied := false
	for key := range values {
		if key == HeadingIconPath ||
			(client < HeadingLayoutAppearance && key == HeadingLayoutPath) ||
			(client == LegacyAppearance && key == RowPresentationPath) ||
			(client < DisclosureAppearance && strings.HasPrefix(key, "shared.") && strings.HasSuffix(key, "_initial_open")) {
			if !copied {
				result = maps.Clone(values)
				copied = true
			}
			delete(result, key)
		}
	}
	return result
}

func (response AppearanceResponse) ForClient(client AppearanceClient) AppearanceResponse {
	response.Defaults = ValuesForClient(response.Defaults, client)
	response.Overrides = ValuesForClient(response.Overrides, client)
	response.Sources = ValuesForClient(response.Sources, client)
	if client < HeadingIconAppearance {
		response.Effective.Shared.CardShowHeadingIcon = false
	}
	if client < HeadingLayoutAppearance {
		response.Effective.Shared.CardHeadingLayout = ""
	}
	if client == LegacyAppearance {
		response.Effective.Shared.RowArticleDefaultPresentation = ""
	}
	return response
}

// MarshalJSON omits the nested boolean for older browsers too. A plain
// omitempty tag would also drop explicit false from current configurations.
func (response AppearanceResponse) MarshalJSON() ([]byte, error) {
	type wire AppearanceResponse
	if _, current := response.Defaults[HeadingIconPath]; current {
		return json.Marshal(wire(response))
	}
	type legacyShared struct {
		appearance.DatasetCoverSharedValues
		Icon *bool `json:"card_show_heading_icon,omitempty"`
	}
	type legacyConfig struct {
		appearance.DatasetCoverThemeConfig
		Shared legacyShared `json:"shared"`
	}
	return json.Marshal(struct {
		wire
		Effective legacyConfig `json:"effective"`
	}{wire(response), legacyConfig{response.Effective, legacyShared{DatasetCoverSharedValues: response.Effective.Shared}}})
}
