// contract_reader_test.go
// Validates shared keys, role defaults and defensive copies of the contract.
// Connects browser-owned JSON with Go readers without generating another authority.
// Checks the Article grant shared by classic/IFAV and the independent Page grant.
// Keeps the server from restating the list of presentations in further files.
package article_presentations

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestContractVocabulary(t *testing.T) {
	c := Read()
	if c.Version != 1 || len(c.Presentations) != 3 || len(c.Aliases) != 3 || len(c.OpenerDefaults) != 15 {
		t.Fatal("unexpected contract vocabulary")
	}
	for _, alias := range []string{"article", "big_card", "row_article"} {
		if c.Aliases[alias] != "article_view" {
			t.Fatalf("alias drift: %s", alias)
		}
	}
	for role, key := range c.OpenerDefaults {
		expected := "article_view"
		if role == "card-image" || role == "article-image" || role == "gallery-thumbnail" {
			expected = "image_first_view"
		}
		if key != expected {
			t.Fatalf("role default drift: %s", role)
		}
	}
	for key, p := range c.Presentations {
		if p.PermissionRoute != "/ui/view/"+key {
			t.Fatalf("route drift: %s", key)
		}
		expectedRoute := "/ui/view/article_view"
		if key == "image_first_page_view" {
			expectedRoute = p.PermissionRoute
		}
		if p.Reserved || p.CurrentPermissionRoute == nil || *p.CurrentPermissionRoute != expectedRoute {
			t.Fatal("compatibility gate drift")
		}
		for _, block := range p.Blocks {
			found := false
			for _, registered := range c.Blocks {
				found = found || block == registered
			}
			if !found {
				t.Fatalf("unregistered block: %s", block)
			}
		}
	}
	c.Blocks[0] = "mutated"
	delete(c.Presentations, "article_view")
	if Read().Blocks[0] != "details" || len(Read().Presentations) != 3 {
		t.Fatal("shared mutable state")
	}
}

func TestPresentationDescriptors(t *testing.T) {
	articleRoute, pageRoute := "/ui/view/article_view", "/ui/view/image_first_page_view"
	classic, imageFirst := "classic", "image_first"
	expected := map[string]Presentation{
		"article_view": {PermissionRoute: articleRoute, CurrentPermissionRoute: &articleRoute, LegacySectionKey: &classic,
			Blocks: Read().Blocks, Host: "dataset_article", ProjectionViewKey: "article_view", MediaKind: "inline_carousel",
			RecordNavigation: true, Editable: true, LanguageRedraw: true, HomeButtonView: true, PickerLangKey: "view_article"},
		"image_first_view": {PermissionRoute: "/ui/view/image_first_view", CurrentPermissionRoute: &articleRoute, LegacySectionKey: &imageFirst,
			Blocks: []string{"details"}, Host: "image_modal", ProjectionViewKey: "article_view", MediaKind: "viewport_stage",
			RecordNavigation: true, PhotoRequired: true, InstantOpen: true, PickerLangKey: "view_image_first"},
		"image_first_page_view": {PermissionRoute: pageRoute, CurrentPermissionRoute: &pageRoute,
			Blocks: []string{"details"}, Host: "image_modal", ProjectionViewKey: "image_first_page_view", MediaKind: "contained_figure",
			LanguageRedraw: true, BackgroundMediaHold: true, HomeButtonView: true, PickerLangKey: "article_presentations_page"},
	}
	if got := Read().Presentations; !reflect.DeepEqual(got, expected) {
		t.Fatalf("descriptors = %+v, want %+v", got, expected)
	}
	for raw, key := range map[string]string{"article": "article_view", "big_card": "article_view", "row_article": "article_view",
		"article_view": "article_view", "image_first_view": "image_first_view", "image_first": "image_first", "card": "card", "": ""} {
		if got := CanonicalKey(raw); got != key {
			t.Fatalf("CanonicalKey(%q) = %q, want %q", raw, got, key)
		}
	}
	for _, key := range []string{"article_view", "image_first_page_view", "image_first_view", "article", "card", ""} {
		if want := key == "article_view" || key == "image_first_page_view"; IsRowProjection(key) != want {
			t.Fatalf("IsRowProjection(%q) = %v", key, !want)
		}
	}
}

// Server files that still name two or more presentations. The set only shrinks:
// a file that stops doing so leaves it, and a new one must read the contract instead.
var filesNamingPresentations = []string{
	"core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_read/article_baseline_reader.go",
	"core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_read/article_baseline_resolution.go",
	"core_components/router/ui_permission_route_saver.go",
	"core_components/system_config_checks/front_page_article_buttons.go",
	"core_components/system_table_tools/article_bundle_mutations.go",
	"core_components/system_table_tools/article_presentations_state.go",
	"core_components/system_table_tools/article_section_defaults.go",
	"core_components/system_table_tools/front_page_article_buttons_admin.go",
	"core_components/system_table_tools/front_page_article_buttons_read.go",
	"core_components/system_table_tools/public_article_reader.go",
	"core_components/system_table_tools/view_field_set_mutations.go",
	"core_components/system_table_tools/view_field_set_resolution.go",
	"reusable_components/article_presentation_report/report.go",
	"tools/internal/articlecomparison/approval.go",
	"tools/internal/articlecomparison/compare.go",
	"tools/internal/articlecomparison/owner.go",
}

func TestServerDoesNotRestateThePresentationList(t *testing.T) {
	backend := filepath.Join("..", "..", "..", "backend")
	found := []string{}
	err := filepath.WalkDir(backend, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		named := map[string]bool{}
		ast.Inspect(file, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			text, _ := strconv.Unquote(literal.Value)
			for _, word := range strings.FieldsFunc(text, func(r rune) bool {
				return r != '_' && (r < 'a' || r > 'z') && (r < '0' || r > '9')
			}) {
				if _, ok := parsed.Presentations[word]; ok {
					named[word] = true
				}
			}
			return true
		})
		if len(named) > 1 {
			relative, _ := filepath.Rel(backend, path)
			found = append(found, filepath.ToSlash(relative))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(found, filesNamingPresentations) {
		t.Fatalf("files naming several presentations:\n%s\nwant:\n%s", strings.Join(found, "\n"), strings.Join(filesNamingPresentations, "\n"))
	}
}
