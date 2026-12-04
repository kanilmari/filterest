// contract_reader.go
// Embeds the article presentation vocabulary shared with the browser.
// Connects future independent routes with explicit current compatibility routes.
// Reserves the page presentation without registering or enabling it.
package article_presentations

import (
	_ "embed"
	"encoding/json"
)

//go:embed contract.json
var source []byte

// Presentation distinguishes the approved route from today's compatibility gate
// and describes what the presentation is and does, field for field as the browser reads it.
type Presentation struct {
	Reserved               bool     `json:"reserved"`
	PermissionRoute        string   `json:"permission_route"`
	CurrentPermissionRoute *string  `json:"current_permission_route"`
	LegacySectionKey       *string  `json:"legacy_section_key"`
	Blocks                 []string `json:"blocks"`
	Host                   string   `json:"host"`
	ProjectionViewKey      string   `json:"projection_view_key"`
	MediaKind              string   `json:"media_kind"`
	RecordNavigation       bool     `json:"record_navigation"`
	Editable               bool     `json:"editable"`
	LanguageRedraw         bool     `json:"language_redraw"`
	PhotoRequired          bool     `json:"photo_required"`
	InstantOpen            bool     `json:"instant_open"`
	BackgroundMediaHold    bool     `json:"background_media_hold"`
	HomeButtonView         bool     `json:"home_button_view"`
	PickerLangKey          string   `json:"picker_lang_key"`
}

// Contract is immutable source policy, not dataset settings or a view registration.
type Contract struct {
	Version                int                     `json:"version"`
	Presentations          map[string]Presentation `json:"presentations"`
	Aliases                map[string]string       `json:"aliases"`
	Blocks                 []string                `json:"blocks"`
	AbsentBlockInitialOpen bool                    `json:"absent_block_initial_open"`
	OpenerDefaults         map[string]string       `json:"opener_defaults"`
}

// Read returns a separate value so callers cannot mutate another reader's policy.
func Read() Contract {
	var result Contract
	if err := json.Unmarshal(source, &result); err != nil {
		panic(err)
	}
	return result
}

// parsed serves the per-request lookups below, which hand out strings and booleans only.
var parsed = Read()

// CanonicalKey resolves a compatibility alias; every other key is returned unchanged.
func CanonicalKey(viewKey string) string {
	if key, ok := parsed.Aliases[viewKey]; ok {
		return key
	}
	return viewKey
}

// IsRowProjection tells whether some presentation reads its rows with this view key.
func IsRowProjection(viewKey string) bool {
	for _, presentation := range parsed.Presentations {
		if presentation.ProjectionViewKey == viewKey {
			return true
		}
	}
	return false
}
