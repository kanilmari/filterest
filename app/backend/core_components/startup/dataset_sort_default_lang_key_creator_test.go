// Proves exact reviewed copy and the independent-store fill-only decisions.
// Connects startup's closed catalogue to immutable migration copy without replay.
package startup

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestDatasetSortDefaultCatalogueMatchesReviewedHistory(t *testing.T) {
	raw, err := os.ReadFile("../../../server_tools/migrations/20260818000005_add_dataset_sort_defaults.sql")
	if err != nil {
		t.Fatal(err)
	}
	history := string(raw)
	want := []string{"sort_default_for_everyone", "sort_default_for_me", "sort_default_saved_for_everyone", "sort_default_saved_for_me", "sort_default_scope_message", "sort_default_scope_title", "sort_set_default"}
	var got []string
	for _, seed := range datasetSortDefaultCopy {
		got = append(got, seed.key)
		for _, value := range []string{seed.fi, seed.en, seed.ch, seed.yue, seed.traditional} {
			if strings.TrimSpace(value) == "" {
				t.Fatalf("empty reviewed copy for %s", seed.key)
			}
		}
		legacy := fmt.Sprintf("('%s', '%s', '%s', '%s', '%s',", seed.key, seed.fi, seed.en, seed.ch, seed.yue)
		if !strings.Contains(history, legacy) {
			t.Fatalf("legacy copy differs for %s", seed.key)
		}
		_, locales := resolveDatasetSortDefaultCopy(seed, [4]sql.NullString{}, nil)
		var codes []string
		for _, locale := range locales {
			codes = append(codes, locale.code)
			row := fmt.Sprintf("('%s', '%s', '%s', '%s')", seed.key, locale.code, locale.value, locale.review)
			if !strings.Contains(history, row) {
				t.Fatalf("reviewed locale differs: %s/%s", seed.key, locale.code)
			}
		}
		if !sort.StringsAreSorted(codes) {
			t.Fatalf("locale lock/write ordering: %v", codes)
		}
	}
	if !reflect.DeepEqual(got, want) || !sort.StringsAreSorted(datasetSortDefaultReadLocales) {
		t.Fatalf("unbounded or unordered catalogue: %v", got)
	}
}

func TestDatasetSortDefaultPreservesAndFillsIndependentStores(t *testing.T) {
	seed := datasetSortDefaultCopy[1] // TW differs from HK and legacy yue.
	text := func(s string) sql.NullString { return sql.NullString{String: s, Valid: true} }
	cases := []struct {
		name      string
		legacy    [4]sql.NullString
		canonical map[string]string
		want      [4]string
	}{
		{"new", [4]sql.NullString{}, nil, [4]string{seed.fi, seed.en, seed.ch, seed.yue}},
		{"canonical-only", [4]sql.NullString{}, map[string]string{"fi": "Oma FI", "en": "Own EN", "zh-CN": "简体自定", "yue": "粵語自定"}, [4]string{"Oma FI", "Own EN", "简体自定", "粵語自定"}},
		{"divergent", [4]sql.NullString{text("Legacy FI"), text("Sort set default"), text("Legacy CH"), text("Legacy YUE")}, map[string]string{"fi": "Other FI", "en": "Other EN", "zh-CN": "Other CH", "yue": "Other YUE"}, [4]string{"Legacy FI", "Sort set default", "Legacy CH", "Legacy YUE"}},
		{"blank", [4]sql.NullString{text(" \t\r\n\v\f"), text(""), {}, text(" ")}, map[string]string{"fi": " \t", "en": "Authored EN"}, [4]string{seed.fi, "Authored EN", seed.ch, seed.yue}},
		{"variant-not-yue", [4]sql.NullString{}, map[string]string{"zh-HK": "HK authored", "zh-TW": "TW authored"}, [4]string{seed.fi, seed.en, seed.ch, seed.yue}},
		{"unknown-nonempty", [4]sql.NullString{text("\u00a0"), text("  Authored  "), text("Sort set default"), text("Unclassified")}, nil, [4]string{"\u00a0", "  Authored  ", "Sort set default", "Unclassified"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			original := map[string]string{}
			for k, v := range c.canonical {
				original[k] = v
			}
			got, locales := resolveDatasetSortDefaultCopy(seed, c.legacy, c.canonical)
			if got != c.want {
				t.Fatalf("legacy result %#v, want %#v", got, c.want)
			}
			for _, locale := range locales {
				if locale.code == "zh-TW" && locale.value != seed.traditional {
					t.Fatal("TW inherited another variant")
				}
				if locale.code == "zh-HK" && locale.value != seed.yue {
					t.Fatal("HK inherited another variant")
				}
			}
			for k, v := range original {
				if c.canonical[k] != v {
					t.Fatal("resolver mutated existing copy")
				}
			}
		})
	}
}

// A changing ID/locale inventory with the same row count must never be treated
// as stable. This driver supplies no locale text mutation or unconditional guard
// stub: the real creator must exhaust its bound and roll back its identity insert.
type sortCopyChurnConn struct {
	appDBCompatibilityConn
	scans, inventories, identityWrites int
	committed, rolledBack              bool
	isolation                          driver.IsolationLevel
}
type sortCopyChurnConnector struct{ conn *sortCopyChurnConn }

func (c sortCopyChurnConnector) Connect(context.Context) (driver.Conn, error) { return c.conn, nil }
func (sortCopyChurnConnector) Driver() driver.Driver                          { return &appDBCompatibilityDriver{} }
func (c *sortCopyChurnConn) BeginTx(_ context.Context, options driver.TxOptions) (driver.Tx, error) {
	c.isolation = options.Isolation
	return sortCopyChurnTx{c}, nil
}

type sortCopyChurnTx struct{ conn *sortCopyChurnConn }

func (tx sortCopyChurnTx) Commit() error   { tx.conn.committed = true; return nil }
func (tx sortCopyChurnTx) Rollback() error { tx.conn.rolledBack = true; return nil }
func (c *sortCopyChurnConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	if !strings.Contains(query, "INSERT INTO system_lang_keys") {
		return nil, fmt.Errorf("unexpected write before stable snapshot")
	}
	c.identityWrites++
	return driver.RowsAffected(1), nil
}
func (c *sortCopyChurnConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, "SELECT id, fi, en, ch, yue"):
		return &sortCopyChurnRows{columns: []string{"id", "fi", "en", "ch", "yue"}, rows: [][]driver.Value{{int64(1), nil, nil, nil, nil}}}, nil
	case strings.Contains(query, "SELECT id, language_code, translation"):
		c.scans++
		return &sortCopyChurnRows{columns: []string{"id", "language_code", "translation"}, rows: [][]driver.Value{{int64(10), "en", "Locked value"}}}, nil
	case strings.Contains(query, "SELECT id, language_code FROM"):
		c.inventories++
		return &sortCopyChurnRows{columns: []string{"id", "language_code"}, rows: [][]driver.Value{{int64(11), "fi"}}}, nil
	default:
		return nil, fmt.Errorf("unexpected read in changing-inventory proof")
	}
}
func TestDatasetSortDefaultChangingInventoryRollsBack(t *testing.T) {
	conn := &sortCopyChurnConn{}
	db := sql.OpenDB(sortCopyChurnConnector{conn})
	defer db.Close()
	err := EnsureDatasetSortDefaultLangKeys(db)
	if err == nil || !strings.Contains(err.Error(), "did not stabilize") {
		t.Fatalf("changing snapshot was not refused: %v", err)
	}
	if conn.committed || !conn.rolledBack || conn.identityWrites != 1 {
		t.Fatal("unstable creator was not rolled back atomically")
	}
	if conn.scans != len(datasetSortDefaultReadLocales)+2 || conn.inventories != conn.scans {
		t.Fatal("refresh work was not bounded")
	}
	if conn.isolation != driver.IsolationLevel(sql.LevelReadCommitted) {
		t.Fatal("fresh statement proof inherited operator isolation")
	}
}

// Correct driver EOF is important: an iteration failure must remain a failure,
// whereas clean exhaustion permits the following fresh inventory statement.
type sortCopyChurnRows struct {
	columns []string
	rows    [][]driver.Value
	index   int
}

func (r *sortCopyChurnRows) Columns() []string { return r.columns }
func (r *sortCopyChurnRows) Close() error      { return nil }
func (r *sortCopyChurnRows) Next(dest []driver.Value) error {
	if r.index >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.index])
	r.index++
	return nil
}
