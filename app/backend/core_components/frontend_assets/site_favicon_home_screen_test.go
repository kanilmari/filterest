// site_favicon_home_screen_test.go
// Proves the optional tab and home-screen icons come only from safe regular siblings.
// Connects the committed PNG bytes and the three page heads to the shared resolver.
// Prevents blurry enlargements, links to missing files and a manifest without icons.
package frontendassets

import (
	"bytes"
	"fmt"
	"html/template"
	"image"
	"image/color"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

const homeScreenIconPrefix = "/frontend/icons/site_favicons/"

func TestSiteHomeScreenIconsUseOnlySafeRegularSiblings(t *testing.T) {
	frontendDir := t.TempDir()
	directory := filepath.Join(frontendDir, "icons", "site_favicons")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"site-test-v1-16.png", "site-test-v1-32.png", "site-test-v1-180.png", "site-test-v1-512.png", "site-test-v1-192-maskable.png", "site-plain-v1-16.png", "custom.png"} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte("png"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A folder and a link carry an accepted name but are not regular files.
	if err := os.Mkdir(filepath.Join(directory, "site-test-v1-48.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("site-test-v1-512.png", filepath.Join(directory, "site-test-v1-192.png")); err != nil {
		t.Fatal(err)
	}

	data := NewSiteFaviconData(frontendDir, "Test", "site-test-v1-16.png")
	want := SiteFaviconData{
		FaviconPath:        homeScreenIconPrefix + "site-test-v1-16.png",
		Favicon128Path:     homeScreenIconPrefix + "site-test-v1-16.png",
		Favicon128DarkPath: homeScreenIconPrefix + "site-test-v1-16.png",
		Favicon32Path:      homeScreenIconPrefix + "site-test-v1-32.png",
		AppleTouchIconPath: homeScreenIconPrefix + "site-test-v1-180.png",
		ManifestPath:       SiteManifestPath,
	}
	if data != want {
		t.Fatalf("NewSiteFaviconData() = %+v, want %+v", data, want)
	}
	icons := SiteManifestIcons(frontendDir, data.FaviconPath)
	wantIcons := []SiteManifestIcon{
		{Src: homeScreenIconPrefix + "site-test-v1-512.png", Sizes: "512x512", Type: "image/png"},
		{Src: homeScreenIconPrefix + "site-test-v1-192-maskable.png", Sizes: "192x192", Type: "image/png", Purpose: "maskable"},
	}
	if !reflect.DeepEqual(icons, wantIcons) {
		t.Fatalf("SiteManifestIcons() = %+v, want %+v", icons, wantIcons)
	}

	// An icon without hand-drawn sizes keeps today's head: no optional link, no manifest.
	plain := NewSiteFaviconData(frontendDir, "Plain", "site-plain-v1-16.png")
	if plain.Favicon32Path != "" || plain.Favicon48Path != "" || plain.AppleTouchIconPath != "" || plain.ManifestPath != "" {
		t.Fatalf("icon without siblings gained optional links: %+v", plain)
	}
	if plain.Favicon128Path != plain.FaviconPath || plain.Favicon128DarkPath != plain.FaviconPath {
		t.Fatalf("display variants changed for an icon without siblings: %+v", plain)
	}
	// Paths outside the maintained 16 px family never gain siblings.
	for _, path := range []string{homeScreenIconPrefix + "../site-test-v1-16.png", "/outside/site-test-v1-16.png", homeScreenIconPrefix + "custom.png", homeScreenIconPrefix + "site-test-v1-16.png?x"} {
		if icons := SiteManifestIcons(frontendDir, path); len(icons) != 0 {
			t.Fatalf("SiteManifestIcons(%q) = %+v, want none", path, icons)
		}
		if sibling := siteFaviconSibling(frontendDir, path, "-180.png"); sibling != "" {
			t.Fatalf("siteFaviconSibling(%q) = %q, want none", path, sibling)
		}
	}
	custom := NewSiteFaviconData(frontendDir, "Test", "custom.png")
	if custom.FaviconPath != homeScreenIconPrefix+"custom.png" || custom.AppleTouchIconPath != "" || custom.ManifestPath != "" {
		t.Fatalf("administrator-supplied file gained home-screen links: %+v", custom)
	}
}

var optionalHeadLinkBlock = regexp.MustCompile(`{{if \.(Favicon32Path|Favicon48Path|AppleTouchIconPath|ManifestPath)}}.*?{{end}}`)

func TestSiteHomeScreenHeadLinksRenderOnlyExistingIcons(t *testing.T) {
	frontendDir := filepath.Join("..", "..", "..", "frontend")
	kotirobotti := NewSiteFaviconData(frontendDir, "Kotirobotti", "site-kotirobotti-k-v1-16.png")
	fintravel := NewSiteFaviconData(frontendDir, "Fintravel", "site-fintravel-ft-v1-16.png")
	wantLinks := []string{
		`<link rel="icon" type="image/png" sizes="32x32" href="/frontend/icons/site_favicons/site-kotirobotti-k-v1-32.png">`,
		`<link rel="icon" type="image/png" sizes="48x48" href="/frontend/icons/site_favicons/site-kotirobotti-k-v1-48.png">`,
		`<link rel="apple-touch-icon" sizes="180x180" href="/frontend/icons/site_favicons/site-kotirobotti-k-v1-180.png">`,
		`<link rel="manifest" href="/manifest.webmanifest">`,
	}
	for _, file := range []string{"index.html", "templates/login.html", "templates/first_run_admin.html"} {
		t.Run(file, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(frontendDir, file))
			if err != nil {
				t.Fatal(err)
			}
			blocks := optionalHeadLinkBlock.FindAllString(string(content), -1)
			if len(blocks) != 4 {
				t.Fatalf("optional icon blocks = %d, want 4: %q", len(blocks), blocks)
			}
			tpl := template.Must(template.New("head").Parse(strings.Join(blocks, "\n")))
			var rendered bytes.Buffer
			if err := tpl.Execute(&rendered, kotirobotti); err != nil {
				t.Fatal(err)
			}
			if got := strings.Split(rendered.String(), "\n"); !reflect.DeepEqual(got, wantLinks) {
				t.Fatalf("rendered links = %q, want %q", got, wantLinks)
			}
			rendered.Reset()
			if err := tpl.Execute(&rendered, fintravel); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(rendered.String(), "<link") {
				t.Fatalf("icon without siblings rendered optional links: %q", rendered.String())
			}
		})
	}
}

// Committed siblings are pixel art: exact enlargements of their 16 px source,
// a 180 px grid of 11-12 px cells, or a maskable plate with the letter in the
// safe zone. A smoothed or recoloured enlargement fails here.
func TestCommittedHomeScreenIconsMatchTheirSource(t *testing.T) {
	sources, err := filepath.Glob(filepath.Join("..", "..", "..", "frontend", "icons", "site_favicons", "*-16.png"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("sources = %v, %v", sources, err)
	}
	checked := 0
	for _, source := range sources {
		stem := strings.TrimSuffix(source, "-16.png")
		original := homeScreenPNG(t, source)
		palette := map[color.NRGBA]bool{}
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				if pixel := homeScreenPixel(original, x, y); pixel.A != 0 {
					palette[pixel] = true
				}
			}
		}
		for _, scale := range []int{2, 3, 12, 32} {
			path := fmt.Sprintf("%s-%d.png", stem, 16*scale)
			if _, err := os.Lstat(path); err != nil {
				continue
			}
			enlarged := homeScreenPNG(t, path)
			homeScreenSize(t, path, enlarged, 16*scale)
			for y := 0; y < 16*scale; y++ {
				for x := 0; x < 16*scale; x++ {
					if !homeScreenSameColour(homeScreenPixel(enlarged, x, y), homeScreenPixel(original, x/scale, y/scale)) {
						t.Fatalf("%s pixel %d,%d is not an exact %dx enlargement", path, x, y, scale)
					}
				}
			}
			checked++
		}
		if path := stem + "-180.png"; homeScreenExists(path) {
			touch := homeScreenPNG(t, path)
			homeScreenSize(t, path, touch, 180)
			for y := 0; y < 180; y++ {
				for x := 0; x < 180; x++ {
					if pixel := homeScreenPixel(touch, x, y); pixel.A != 0 && !palette[pixel] {
						t.Fatalf("%s pixel %d,%d has a colour outside its source: %v", path, x, y, pixel)
					}
				}
			}
			for row := 0; row < 16; row++ {
				for column := 0; column < 16; column++ {
					x, y := int(11.25*float64(column)+5.625), int(11.25*float64(row)+5.625)
					if !homeScreenSameColour(homeScreenPixel(touch, x, y), homeScreenPixel(original, column, row)) {
						t.Fatalf("%s cell %d,%d differs from its source pixel", path, column, row)
					}
				}
			}
			checked++
		}
		for _, size := range []int{192, 512} {
			path := fmt.Sprintf("%s-%d-maskable.png", stem, size)
			if !homeScreenExists(path) {
				continue
			}
			maskable := homeScreenPNG(t, path)
			homeScreenSize(t, path, maskable, size)
			background := homeScreenPixel(maskable, 0, 0)
			safeRadius := 0.4 * float64(size)
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					pixel := homeScreenPixel(maskable, x, y)
					if pixel.A != 255 || !palette[pixel] {
						t.Fatalf("%s pixel %d,%d is not an opaque source colour: %v", path, x, y, pixel)
					}
					if pixel != background && math.Hypot(float64(x)+0.5-float64(size)/2, float64(y)+0.5-float64(size)/2) > safeRadius {
						t.Fatalf("%s draws outside the launcher safe zone at %d,%d", path, x, y)
					}
				}
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no committed home-screen icon was checked")
	}
}

func homeScreenPNG(t *testing.T, path string) image.Image {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoded, _, err := image.Decode(file)
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return decoded
}

func homeScreenSize(t *testing.T, path string, decoded image.Image, size int) {
	t.Helper()
	if got := decoded.Bounds().Size(); got.X != size || got.Y != size {
		t.Fatalf("%s dimensions = %dx%d, want %dx%d", path, got.X, got.Y, size, size)
	}
}

func homeScreenExists(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

func homeScreenPixel(decoded image.Image, x, y int) color.NRGBA {
	bounds := decoded.Bounds()
	return color.NRGBAModel.Convert(decoded.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
}

// Fully transparent pixels match whatever colour channels they carry.
func homeScreenSameColour(a, b color.NRGBA) bool {
	return a == b || (a.A == 0 && b.A == 0)
}
