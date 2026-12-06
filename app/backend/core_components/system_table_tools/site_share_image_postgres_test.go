// site_share_image_postgres_test.go
// Runs the site share image upload, replacement and removal on a one-connection PostgreSQL pool (K68).
// A writer that asked the pool for a second connection while holding the first would wait until its deadline.
// Also proves the generic row deletion guard refuses the setting.
package system_table_tools

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/runtimepaths"
	config "easelect/backend/core_components/system_config_checks"
)

// The disposable database already has the settings table; the deletion guard needs its row ids.
const siteShareImageConfigFixture = `ALTER TABLE public.system_config ADD COLUMN id serial;`

func siteShareImageOneConnectionRequest(t *testing.T, db *sql.DB, request *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(request.Context(), 10*time.Second)
	defer cancel()
	lazy := dbutils.NewLazyTx(db)
	request = request.WithContext(dbutils.SetLazyTx(ctx, lazy))
	response := httptest.NewRecorder()
	SiteShareImageHandler(response, request)
	if response.Code != http.StatusOK {
		_ = lazy.Rollback()
		t.Fatalf("status %d: %s", response.Code, response.Body)
	}
	if err := lazy.Commit(); err != nil {
		t.Fatal(err)
	}
	return response
}

func TestSiteShareImageWorksOnAOneConnectionPoolPostgres(t *testing.T) {
	db := sitePresentationDisposableDB(t)
	if _, err := db.Exec(siteShareImageConfigFixture); err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	previousDB := backend.Db
	backend.Db = db
	t.Cleanup(func() { backend.Db = previousDB })
	pathsBefore := runtimepaths.Current()
	paths, err := runtimepaths.Resolve(filepath.Join(t.TempDir(), "app"), t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtimepaths.Configure(paths); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtimepaths.Configure(pathsBefore) })
	lazy := dbutils.NewLazyTx(db)
	upload := func(name string) *http.Request {
		return shareImageUploadRequest(t, lazy, name, shareImageTestPNG(t, 1200, 630))
	}

	siteShareImageOneConnectionRequest(t, db, upload("first.png"))
	first, err := backend.ReadSiteShareImage(context.Background(), db)
	if err != nil || first == nil {
		t.Fatalf("first image %+v %v", first, err)
	}
	// The replacement reads the first image inside its own transaction and removes it after commit.
	siteShareImageOneConnectionRequest(t, db, upload("second.png"))
	second, err := backend.ReadSiteShareImage(context.Background(), db)
	if err != nil || second == nil || second.StorageKey == first.StorageKey {
		t.Fatalf("second image %+v %v", second, err)
	}
	if _, err := os.Stat(filepath.Join(paths.StorageRoot, filepath.FromSlash(backend.SiteShareImageVariantKey(first)))); !os.IsNotExist(err) {
		t.Fatalf("the replaced crop is still stored: %v", err)
	}

	var id int
	if err := db.QueryRow(`SELECT id FROM public.system_config WHERE key = $1`, config.SiteShareImageKey).Scan(&id); err != nil {
		t.Fatal(err)
	}
	var refusal *httpresponse.Refusal
	if err := config.RefuseSiteShareImageDeletion(db, "system_config", []int{id}); !errors.As(err, &refusal) {
		t.Fatalf("generic deletion of the setting was not refused: %v", err)
	}

	siteShareImageOneConnectionRequest(t, db, httptest.NewRequest(http.MethodDelete, "/api/admin/front-page/share-image", nil))
	if removed, err := backend.ReadSiteShareImage(context.Background(), db); err != nil || removed != nil {
		t.Fatalf("after removal %+v %v", removed, err)
	}
	for _, variant := range []string{"original", backend.ShareImageVariant} {
		if names := shareImageFolderNames(t, paths.StorageRoot, variant); len(names) != 0 {
			t.Fatalf("removal left %s files %v", variant, names)
		}
	}
}
