// browsing_document_admission_test.go
// Exercises reader admission with the actual dataset naming/alias resolver.
// Route specificity and failures must never widen the public document surface.
package router

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	backend "easelect/backend/core_components"
)

type browsingDocumentDriver struct{ fail bool }
type browsingDocumentConn struct {
	rootHandlerMockConn
	fail bool
}

func (d browsingDocumentDriver) Open(string) (driver.Conn, error) {
	return &browsingDocumentConn{fail: d.fail}, nil
}
func (c *browsingDocumentConn) BeginTx(_ context.Context, o driver.TxOptions) (driver.Tx, error) {
	if !o.ReadOnly {
		return nil, errors.New("non-readonly lookup")
	}
	return &rootHandlerMockTx{}, nil
}
func (c *browsingDocumentConn) QueryContext(_ context.Context, q string, _ []driver.NamedValue) (driver.Rows, error) {
	if c.fail {
		return nil, errors.New("fixture metadata unavailable")
	}
	if strings.Contains(q, "FROM system_db_tables") {
		return &sitemapMockRows{cols: []string{"uid", "name", "schema"}, vals: [][]driver.Value{{int64(11), "app_travel_info", "public"}, {int64(12), "secret", "restricted"}}}, nil
	}
	if strings.Contains(q, "FROM system_db_table_aliases") {
		return &sitemapMockRows{cols: []string{"uid", "alias", "primary"}, vals: [][]driver.Value{{int64(11), "travel_info", true}}}, nil
	}
	return nil, errors.New("unexpected lookup")
}

func TestBrowsingDocumentAdmissionUsesInstalledRoutes(t *testing.T) {
	previousDB, previousMux := backend.Db, http.DefaultServeMux
	t.Cleanup(func() { backend.Db = previousDB; http.DefaultServeMux = previousMux })
	http.DefaultServeMux = http.NewServeMux()
	for _, path := range []string{"/", "/login", "/first-run", "/api/", "/admin/"} {
		http.DefaultServeMux.HandleFunc(path, func(http.ResponseWriter, *http.Request) {})
	}
	for _, fail := range []bool{false, true} {
		name := fmt.Sprintf("browsing_doc_%d", atomic.AddInt64(&rootHandlerDriverCounter, 1))
		sql.Register(name, browsingDocumentDriver{fail: fail})
		db, err := sql.Open(name, "")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		backend.Db = db
		for _, tc := range []struct {
			method, path string
			want         bool
		}{
			{"GET", "/travel_info", true}, {"HEAD", "/travel_info/391-example", true}, {"GET", "/app_travel_info/391", true},
			{"POST", "/travel_info", false}, {"GET", "/unknown", false}, {"GET", "/secret", false},
			{"GET", "/login", false}, {"GET", "/first-run", false}, {"GET", "/api/travel_info", false}, {"GET", "/admin/travel_info", false},
			{"GET", "/travel_info/not-a-row", false}, {"GET", "/travel_info/391/example", false},
		} {
			want := tc.want && !fail
			if got := BrowsingDocumentAllowed(httptest.NewRequest(tc.method, tc.path, nil)); got != want {
				t.Errorf("fail=%t %s %s got=%t want=%t", fail, tc.method, tc.path, got, want)
			}
		}
	}
}
