// site_share_image_test.go
// Proves the share image upload crops to the shared frame, refuses unusable pictures and
// cleans replaced files only at commit or rollback (K68).
// Reuses the Home background's in-memory driver, which accepts only this kind of settings write.
package system_table_tools

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/runtimepaths"
)

func shareImageTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var content bytes.Buffer
	if err := png.Encode(&content, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return content.Bytes()
}

// setupShareImageHandlerTest gives the handler its own storage root, a stored old
// image with its variants, and a request transaction on the in-memory driver.
func setupShareImageHandlerTest(t *testing.T) (string, *dbutils.LazyTx) {
	t.Helper()
	oldPaths := runtimepaths.Current()
	if !filepath.IsAbs(oldPaths.InstallationRoot) {
		cwd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if oldPaths, err = runtimepaths.Resolve(cwd, cwd, false); err != nil {
			t.Fatal(err)
		}
	}
	paths, err := runtimepaths.Resolve(t.TempDir(), t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtimepaths.Configure(paths); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := runtimepaths.Configure(oldPaths); err != nil {
			t.Error(err)
		}
	})
	oldReader := siteShareImageTxReader
	siteShareImageTxReader = func(_ context.Context, tx *sql.Tx) (*backend.SiteShareImage, error) {
		if tx == nil {
			t.Error("the upload must read the old setting inside its own transaction")
		}
		return &backend.SiteShareImage{StorageKey: "site_media/share/original/old.png", MIMEType: "image/png"}, nil
	}
	t.Cleanup(func() { siteShareImageTxReader = oldReader })
	for _, variant := range []string{"original", backend.ShareImageVariant} {
		dir := filepath.Join(paths.StorageRoot, siteShareImageRoot, variant)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "old.png"), shareImageTestPNG(t, 8, 8), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	name := fmt.Sprintf("site_share_image_%d", frontPageBackgroundDriverID.Add(1))
	sql.Register(name, frontPageBackgroundDriver{})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	lazy := dbutils.NewLazyTx(db)
	t.Cleanup(func() { lazy.Rollback() })
	return paths.StorageRoot, lazy
}

func shareImageUploadRequest(t *testing.T, lazy *dbutils.LazyTx, filename string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("share_image", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/admin/front-page/share-image", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request.WithContext(dbutils.SetLazyTx(request.Context(), lazy))
}

func shareImageFolderNames(t *testing.T, storageRoot, variant string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(storageRoot, siteShareImageRoot, variant))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestSiteShareImageReplacementCropsAndCleansAtCommitOrRollback(t *testing.T) {
	for _, commit := range []bool{false, true} {
		t.Run(fmt.Sprintf("commit=%t", commit), func(t *testing.T) {
			storageRoot, lazy := setupShareImageHandlerTest(t)
			response := httptest.NewRecorder()
			SiteShareImageHandler(response, shareImageUploadRequest(t, lazy, "frame.png", shareImageTestPNG(t, 1920, 1080)))
			if response.Code != http.StatusOK {
				t.Fatal(response.Code, response.Body.String())
			}
			var result struct {
				ShareImage *backend.SiteShareImage `json:"share_image"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.ShareImage == nil ||
				backend.ValidateSiteShareImage(*result.ShareImage) != nil || result.ShareImage.OriginalName != "frame.png" {
				t.Fatalf("response %s: %v", response.Body.String(), err)
			}
			cropped := filepath.Join(storageRoot, filepath.FromSlash(backend.SiteShareImageVariantKey(result.ShareImage)))
			file, err := os.Open(cropped)
			if err != nil {
				t.Fatal(err)
			}
			config, err := png.DecodeConfig(file)
			file.Close()
			if err != nil || config.Width != 1200 || config.Height != 630 {
				t.Fatalf("crop is %dx%d: %v", config.Width, config.Height, err)
			}
			if names := shareImageFolderNames(t, storageRoot, "original"); len(names) != 2 {
				t.Fatal("old image removed before commit", names)
			}
			if commit {
				err = lazy.Commit()
			} else {
				err = lazy.Rollback()
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, variant := range []string{"original", backend.ShareImageVariant} {
				names := shareImageFolderNames(t, storageRoot, variant)
				if len(names) != 1 || (names[0] == "old.png") == commit {
					t.Fatal("wrong image kept", variant, names, commit)
				}
			}
		})
	}
}

func TestSiteShareImageRefusesUnusablePicturesWithoutLeavingFiles(t *testing.T) {
	for _, tc := range []struct {
		name, filename string
		content        func(*testing.T) []byte
	}{
		{"too small", "tiny.png", func(t *testing.T) []byte { return shareImageTestPNG(t, 599, 315) }},
		{"WebP name", "frame.webp", func(t *testing.T) []byte { return shareImageTestPNG(t, 1200, 630) }},
		{"not a picture", "frame.png", func(*testing.T) []byte { return []byte("not a png") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storageRoot, lazy := setupShareImageHandlerTest(t)
			response := httptest.NewRecorder()
			SiteShareImageHandler(response, shareImageUploadRequest(t, lazy, tc.filename, tc.content(t)))
			if response.Code != http.StatusBadRequest || !bytes.Contains(response.Body.Bytes(), []byte(siteShareImageInvalidLangKey)) {
				t.Fatal(response.Code, response.Body.String())
			}
			for _, variant := range []string{"original", backend.ShareImageVariant} {
				if names := shareImageFolderNames(t, storageRoot, variant); len(names) != 1 || names[0] != "old.png" {
					t.Fatal("a refused upload changed the stored files", variant, names)
				}
			}
		})
	}
}

func TestSiteShareImageRemovalClearsTheSettingAndFilesAfterCommit(t *testing.T) {
	storageRoot, lazy := setupShareImageHandlerTest(t)
	request := httptest.NewRequest(http.MethodDelete, "/api/admin/front-page/share-image", nil)
	request = request.WithContext(dbutils.SetLazyTx(request.Context(), lazy))
	response := httptest.NewRecorder()
	SiteShareImageHandler(response, request)
	var result map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &result); response.Code != http.StatusOK || err != nil ||
		len(result) != 1 || result["share_image"] != nil {
		t.Fatal(response.Code, response.Body.String(), err)
	}
	if names := shareImageFolderNames(t, storageRoot, "original"); len(names) != 1 {
		t.Fatal("removed before commit", names)
	}
	if err := lazy.Commit(); err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{"original", backend.ShareImageVariant} {
		if names := shareImageFolderNames(t, storageRoot, variant); len(names) != 0 {
			t.Fatal("removal left files", variant, names)
		}
	}
}
