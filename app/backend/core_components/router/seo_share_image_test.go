// seo_share_image_test.go
// Verifies which picture a shared link previews: an article's own, the site's share image, then the icon (K68).
// Renders real pages through the application's own index.html with the share image setting answered in memory.
// Guards every language against losing the icon preview when no share image is set.
package router

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	backend "easelect/backend/core_components"
)

const shareImageTestFile = "20261207T101500.000000000Z.jpg"

var shareImageTestSetting = &backend.SiteShareImage{
	StorageKey:   "site_media/share/original/" + shareImageTestFile,
	OriginalName: "video frame.jpg",
	MIMEType:     "image/jpeg",
}

// storeShareImageCrop puts a crop where storage keeps it, in a storage folder of the test's own.
func storeShareImageCrop(t *testing.T, variantKey string) {
	t.Helper()
	if variantKey == "" {
		return
	}
	if localStorageDir == "" {
		localStorageDir = t.TempDir()
		t.Cleanup(func() { localStorageDir = "" })
	}
	path := filepath.Join(localStorageDir, filepath.FromSlash(variantKey))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("crop"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func withSiteShareImage(t *testing.T, image *backend.SiteShareImage, err error) {
	t.Helper()
	storeShareImageCrop(t, backend.SiteShareImageVariantKey(image))
	previous := siteShareImageReader
	siteShareImageReader = func(context.Context, *sql.DB) (*backend.SiteShareImage, error) { return image, err }
	t.Cleanup(func() { siteShareImageReader = previous })
}

// shareImagePreviewPages are a generic page, a section and an article without a picture
// of its own, in every language the fixture publishes and two it does not.
var shareImagePreviewPages = []string{"/", "/service_catalog", "/service_catalog/126"}
var shareImagePreviewLanguages = []string{"", "?lang=fi", "?lang=en", "?lang=ch", "?lang=yue"}

func TestShareImageReplacesTheIconOnHomeSectionsAndPicturelessArticles(t *testing.T) {
	wantImage := sitemapTestBaseURL + "/storage/site_media/share/1200x630/" + shareImageTestFile
	for _, page := range shareImagePreviewPages {
		for _, language := range shareImagePreviewLanguages {
			t.Run(page+language, func(t *testing.T) {
				setupArticleSite(t, false)
				useRealIndexTemplate(t)
				withSiteShareImage(t, shareImageTestSetting, nil)
				response := openAsVisitor(t, page+language)
				body := response.Body.String()
				if response.Code != http.StatusOK {
					t.Fatalf("status = %d", response.Code)
				}
				for _, want := range []string{
					`<meta property="og:image" content="` + wantImage + `">`,
					`<meta property="og:image:width" content="1200">`,
					`<meta property="og:image:height" content="630">`,
					`<meta name="twitter:card" content="summary_large_image">`,
					`<meta name="twitter:image" content="` + wantImage + `">`,
				} {
					if !strings.Contains(body, want) {
						t.Errorf("page lacks %q", want)
					}
				}
				if strings.Contains(body, `<meta property="og:image" content="`+sitemapTestBaseURL+"/frontend/icons/") ||
					strings.Contains(body, "/storage/site_media/share/original/") {
					t.Error("the preview names the icon or the private original instead of the crop")
				}
			})
		}
	}
}

func TestPreviewsKeepTheSiteIconWithoutAShareImageInEveryLanguage(t *testing.T) {
	for name, setting := range map[string]struct {
		image *backend.SiteShareImage
		err   error
	}{
		"not set":    {nil, nil},
		"unreadable": {nil, errors.New("the setting cannot be read")},
	} {
		for _, page := range shareImagePreviewPages {
			for _, language := range shareImagePreviewLanguages {
				t.Run(name+page+language, func(t *testing.T) {
					setupArticleSite(t, false)
					useRealIndexTemplate(t)
					withSiteShareImage(t, setting.image, setting.err)
					response := openAsVisitor(t, page+language)
					body := response.Body.String()
					if response.Code != http.StatusOK {
						t.Fatalf("status = %d", response.Code)
					}
					// The fixture ships only the 16 px icon, so no dimensions are invented.
					icon := sitemapTestBaseURL + "/frontend/icons/site_favicons/site-initial-f-v1-16.png"
					for _, want := range []string{
						`<meta property="og:image" content="` + icon + `">`,
						`<meta name="twitter:card" content="summary">`,
						`<meta name="twitter:image" content="` + icon + `">`,
					} {
						if !strings.Contains(body, want) {
							t.Errorf("page lacks %q", want)
						}
					}
					if strings.Contains(body, "og:image:width") || strings.Contains(body, "site_media/share") {
						t.Error("a page without a share image claims one")
					}
				})
			}
		}
	}
}

func TestArticlePictureStillWinsOverTheShareImage(t *testing.T) {
	setupArticleSite(t, false)
	useRealIndexTemplate(t)
	withSiteShareImage(t, shareImageTestSetting, nil)
	body := openAsVisitor(t, "/service_catalog/125-the-newest-service").Body.String()
	picture := sitemapTestBaseURL + "/storage/7/125/original/7_125_3.jpg"
	for _, want := range []string{
		`<meta property="og:image" content="` + picture + `">`,
		`<meta name="twitter:card" content="summary">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("article page lacks %q", want)
		}
	}
	if strings.Contains(body, "og:image:width") || strings.Contains(body, "site_media/share") {
		t.Error("the article's own picture carries the share image's frame or address")
	}
}

func TestShareImageReachesTheSignInShellOfAClosedSite(t *testing.T) {
	setupSitePreviewIdentity(t, "Travel site", "site-fintravel-ft-v1-16.png")
	withSiteShareImage(t, shareImageTestSetting, nil)
	r := httptest.NewRequest(http.MethodGet, "https://travel.example/?login-entry=1", nil)
	meta := resolvePageMetaForDataset(r, nil)
	if meta.OGImage != "https://travel.example/storage/site_media/share/1200x630/"+shareImageTestFile ||
		meta.OGImageWidth != 1200 || meta.OGImageHeight != 630 || meta.TwitterCard != "summary_large_image" {
		t.Fatalf("sign-in shell preview: %+v", meta)
	}
}

func TestMalformedShareImageSettingFallsBackToTheIcon(t *testing.T) {
	setupSitePreviewIdentity(t, "Travel site", "site-fintravel-ft-v1-16.png")
	// A generic settings writer could store any key; the head never points outside the share folder.
	withSiteShareImage(t, &backend.SiteShareImage{StorageKey: "7/125/original/private.jpg", MIMEType: "image/jpeg"}, nil)
	r := httptest.NewRequest(http.MethodGet, "https://travel.example/", nil)
	meta := resolvePageMetaForDataset(r, nil)
	if meta.OGImage != "https://travel.example/frontend/icons/site_favicons/site-fintravel-ft-v1-128.png" ||
		meta.OGImageWidth != 128 || meta.TwitterCard != "summary" {
		t.Fatalf("malformed setting must keep the icon: %+v", meta)
	}
}

func withDatasetShareImage(t *testing.T, keys map[int]string, err error) {
	t.Helper()
	for _, key := range keys {
		storeShareImageCrop(t, key)
	}
	previous := datasetShareImageReader
	datasetShareImageReader = func(_ context.Context, _ *sql.DB, tableUID int) (string, error) { return keys[tableUID], err }
	t.Cleanup(func() { datasetShareImageReader = previous })
}

func TestDatasetShareImageComesBeforeTheSitesOnItsPages(t *testing.T) {
	datasetImage := sitemapTestBaseURL + "/storage/7/dataset_media/share/1200x630/section.jpg"
	siteImage := sitemapTestBaseURL + "/storage/site_media/share/1200x630/" + shareImageTestFile
	for _, tc := range []struct {
		name, page, want, card string
		readErr                error
	}{
		{"section", "/service_catalog?lang=fi", datasetImage, "summary_large_image", nil},
		{"article without a picture", "/service_catalog/126?lang=en", datasetImage, "summary_large_image", nil},
		{"article with a picture", "/service_catalog/125-the-newest-service", sitemapTestBaseURL + "/storage/7/125/original/7_125_3.jpg", "summary", nil},
		{"Home ignores datasets", "/?lang=fi", siteImage, "summary_large_image", nil},
		{"unreadable dataset image", "/service_catalog", siteImage, "summary_large_image", errors.New("unreadable")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupArticleSite(t, false)
			useRealIndexTemplate(t)
			withSiteShareImage(t, shareImageTestSetting, nil)
			withDatasetShareImage(t, map[int]string{7: "7/dataset_media/share/1200x630/section.jpg"}, tc.readErr)
			response := openAsVisitor(t, tc.page)
			body := response.Body.String()
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d", response.Code)
			}
			for _, want := range []string{
				`<meta property="og:image" content="` + tc.want + `">`,
				`<meta name="twitter:card" content="` + tc.card + `">`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("page lacks %q", want)
				}
			}
		})
	}
}

func TestDatasetShareImageWithoutSiteImageStillReplacesTheIcon(t *testing.T) {
	setupArticleSite(t, false)
	useRealIndexTemplate(t)
	withSiteShareImage(t, nil, nil)
	withDatasetShareImage(t, map[int]string{7: "7/dataset_media/share/1200x630/section.jpg"}, nil)
	section := openAsVisitor(t, "/service_catalog").Body.String()
	if !strings.Contains(section, `<meta property="og:image:width" content="1200">`) ||
		!strings.Contains(section, "/storage/7/dataset_media/share/1200x630/section.jpg") {
		t.Errorf("section without a site image does not share its own:\n%s", section)
	}
	home := openAsVisitor(t, "/").Body.String()
	if strings.Contains(home, "dataset_media/share") || !strings.Contains(home, `<meta name="twitter:card" content="summary">`) {
		t.Error("Home borrowed a dataset's share image")
	}
}

func TestAMissingSiteCropKeepsTheIcon(t *testing.T) {
	setupArticleSite(t, false)
	useRealIndexTemplate(t)
	withSiteShareImage(t, shareImageTestSetting, nil)
	crop := filepath.Join(localStorageDir, "site_media", "share", "1200x630", shareImageTestFile)
	// A crop storage cannot open is treated like a missing one.
	if err := os.Chmod(crop, 0); err != nil {
		t.Fatal(err)
	}
	if file, err := os.Open(crop); err == nil {
		file.Close()
		t.Log("running with permission to read unreadable files; the unreadable case is not exercised")
	} else if home := openAsVisitor(t, "/").Body.String(); strings.Contains(home, "site_media/share") {
		t.Errorf("an unreadable site crop must leave the icon:\n%s", home)
	}
	if err := os.Remove(crop); err != nil {
		t.Fatal(err)
	}
	home := openAsVisitor(t, "/").Body.String()
	if strings.Contains(home, "site_media/share") || !strings.Contains(home, `<meta name="twitter:card" content="summary">`) {
		t.Errorf("a missing site crop must leave the icon:\n%s", home)
	}
}

func TestAMissingDatasetCropKeepsTheSitesImage(t *testing.T) {
	setupArticleSite(t, false)
	useRealIndexTemplate(t)
	withSiteShareImage(t, shareImageTestSetting, nil)
	// The dataset's entry exists but its crop never reached storage.
	previous := datasetShareImageReader
	datasetShareImageReader = func(context.Context, *sql.DB, int) (string, error) {
		return "7/dataset_media/share/1200x630/lost.jpg", nil
	}
	t.Cleanup(func() { datasetShareImageReader = previous })
	section := openAsVisitor(t, "/service_catalog").Body.String()
	if strings.Contains(section, "lost.jpg") || !strings.Contains(section, "/storage/site_media/share/1200x630/"+shareImageTestFile) {
		t.Errorf("a missing dataset crop must leave the site's image:\n%s", section)
	}
}
