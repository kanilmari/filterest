// site_share_image_storage_test.go
// Verifies the site's link-preview image is public exactly as its cropped variant (K68).
// Preview services fetch it without a session, also from a site that requires signing in.
// The original, other names and lookalike paths stay unreachable.
package router

import (
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	backend "easelect/backend/core_components"
)

func TestSiteShareImageStorageServesOnlyTheConfiguredCropToAnyone(t *testing.T) {
	setupStorageHandlerTest(t)
	previous := storageSiteShareImageReader
	t.Cleanup(func() { storageSiteShareImageReader = previous })
	var readErr error
	storageSiteShareImageReader = func(context.Context, *sql.DB) (*backend.SiteShareImage, error) {
		if readErr != nil {
			return nil, readErr
		}
		return &backend.SiteShareImage{StorageKey: "site_media/share/original/frame.jpg", MIMEType: "image/jpeg"}, nil
	}
	for _, variant := range []string{"original", "1200x630"} {
		dir := filepath.Join(localStorageDir, "site_media", "share", variant)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "frame.jpg"), []byte("0123456789"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A site that requires signing in still lets preview services read it.
	storageCheckLoginToBrowse = func() (bool, error) { return true, nil }
	response := httptest.NewRecorder()
	ServeStorage(response, httptest.NewRequest("GET", "/storage/site_media/share/1200x630/frame.jpg", nil))
	if response.Code != 200 || response.Body.String() != "0123456789" ||
		response.Header().Get("Cache-Control") != "public, no-cache" || response.Header().Get("Set-Cookie") != "" {
		t.Fatal(response.Code, response.Header(), response.Body.String())
	}
	for _, key := range []string{
		"site_media/share/original/frame.jpg",
		"site_media/share/1200x630/other.jpg",
		"site_media/share/1000/frame.jpg",
		"site_media/share/1200x630/../original/frame.jpg",
		`site_media/share/1200x630/bad\frame.jpg`,
	} {
		if decision := authorizeStorageRequest(httptest.NewRecorder(), httptest.NewRequest("GET", "/storage/"+key, nil), key); decision != storageAuthorizationNotFound {
			t.Fatal(key, decision)
		}
	}
	notFound := httptest.NewRecorder()
	ServeStorage(notFound, httptest.NewRequest("GET", "/storage/site_media/share/original/frame.jpg", nil))
	if notFound.Code != 404 || notFound.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal("original must stay private", notFound.Code, notFound.Header())
	}
	readErr = errors.New("unreadable")
	if decision := authorizeStorageRequest(httptest.NewRecorder(), httptest.NewRequest("GET", "/storage/site_media/share/1200x630/frame.jpg", nil), "site_media/share/1200x630/frame.jpg"); decision != storageAuthorizationNotFound {
		t.Fatal("unreadable setting", decision)
	}
}
