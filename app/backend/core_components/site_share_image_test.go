// site_share_image_test.go
// Verifies the share image setting stays confined to its own folder and formats (K68).
// Covers the rules delivery, page heads and cleanup all rely on.
// A rejected value always means "no share image", never another file.
package backend

import "testing"

func TestValidateSiteShareImageConfinesKeysAndTypes(t *testing.T) {
	valid := []SiteShareImage{
		{StorageKey: "site_media/share/original/20261207T101500.000000000Z.png", MIMEType: "image/png"},
		{StorageKey: "site_media/share/original/a.jpg", MIMEType: "image/jpeg"},
		{StorageKey: "site_media/share/original/a.JPEG", MIMEType: "image/jpeg"},
	}
	for _, image := range valid {
		if err := ValidateSiteShareImage(image); err != nil {
			t.Errorf("%s refused: %v", image.StorageKey, err)
		}
		if got, want := SiteShareImageVariantKey(&image), "site_media/share/1200x630/"+image.StorageKey[len("site_media/share/original/"):]; got != want {
			t.Errorf("variant key = %q, want %q", got, want)
		}
	}
	invalid := []SiteShareImage{
		{StorageKey: "site_media/share/original/a.webp", MIMEType: "image/webp"},
		{StorageKey: "site_media/share/original/a.png", MIMEType: "image/jpeg"},
		{StorageKey: "site_media/front_page/original/a.png", MIMEType: "image/png"},
		{StorageKey: "site_media/share/1200x630/a.png", MIMEType: "image/png"},
		{StorageKey: "site_media/share/original/../a.png", MIMEType: "image/png"},
		{StorageKey: "site_media/share/original/sub/a.png", MIMEType: "image/png"},
		{StorageKey: `site_media/share/original/a\b.png`, MIMEType: "image/png"},
		{StorageKey: "site_media/share/original/ a.png", MIMEType: "image/png"},
		{StorageKey: "site_media/share/original/.png", MIMEType: "image/png"},
		{StorageKey: "7/125/original/a.png", MIMEType: "image/png"},
	}
	for _, image := range invalid {
		if ValidateSiteShareImage(image) == nil {
			t.Errorf("%q accepted", image.StorageKey)
		}
		if key := SiteShareImageVariantKey(&image); key != "" {
			t.Errorf("%q gave a variant key %q", image.StorageKey, key)
		}
	}
	if SiteShareImageVariantKey(nil) != "" || SiteShareImageMatches(nil, "site_media/share/1200x630/a.png") {
		t.Error("no setting must mean no share image")
	}
	stored := &SiteShareImage{StorageKey: "site_media/share/original/a.png", MIMEType: "image/png"}
	for key, want := range map[string]bool{
		"site_media/share/1200x630/a.png": true,
		"site_media/share/original/a.png": false,
		"site_media/share/1200x630/b.png": false,
		"site_media/share/1000/a.png":     false,
	} {
		if SiteShareImageMatches(stored, key) != want {
			t.Errorf("match %q = %t, want %t", key, !want, want)
		}
	}
}

func TestDatasetShareImageVariantKeyStaysInsideItsDatasetFolder(t *testing.T) {
	for key, want := range map[string]string{
		"104/dataset_media/share/original/frame.jpg":  "104/dataset_media/share/1200x630/frame.jpg",
		"104/dataset_media/share/original/frame.PNG":  "104/dataset_media/share/1200x630/frame.PNG",
		"105/dataset_media/share/original/frame.jpg":  "",
		"104/dataset_media/cover/original/frame.jpg":  "",
		"104/dataset_media/share/original/frame.webp": "",
		"104/dataset_media/share/original/../x.jpg":   "",
		"104/dataset_media/share/original/sub/x.jpg":  "",
		"104/dataset_media/share/original/.jpg":       "",
		"104/dataset_media/share/1200x630/frame.jpg":  "",
		"104/7/original/frame.jpg":                    "",
	} {
		if got := DatasetShareImageVariantKey(104, key); got != want {
			t.Errorf("DatasetShareImageVariantKey(104, %q) = %q, want %q", key, got, want)
		}
	}
	if DatasetShareImageVariantKey(0, "0/dataset_media/share/original/frame.jpg") != "" {
		t.Error("a non-positive dataset must have no share image")
	}
}
