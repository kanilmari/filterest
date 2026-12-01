// schema_cache_viewer_postgres_test.go
// Proves a viewer's column metadata never depends on who read the dataset before them.
// Connects the complete results handler to one disposable PostgreSQL with an owner and a reader role.
// Exists because the catalogue shows each database role only what it may see, and the cache kept the first answer for all.
package dtt_1_row_read

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	backend "easelect/backend/core_components"
	dtt_utils "easelect/backend/core_components/dynamic_table_tools/dtt_utils"

	"github.com/lib/pq"
)

// schemaCacheViewerTypes reads the dataset as one viewer and returns the response's column metadata.
func schemaCacheViewerTypes(t *testing.T, role string) map[string]map[string]interface{} {
	t.Helper()
	answer := queryColumnsHTTP(t, http.HandlerFunc(GetResults), role, url.Values{})
	if answer.Code != http.StatusOK {
		t.Fatal(role, answer.Code, answer.Body)
	}
	var body struct {
		Types map[string]map[string]interface{} `json:"types"`
	}
	if err := json.NewDecoder(answer.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body.Types
}

func TestColumnMetadataFollowsTheViewerNotThePreviousOnePostgres(t *testing.T) {
	owner, _, _ := queryColumnsPostgres(t)
	// owner_id refers to the accounts; the reader role may select it but not x.
	if _, err := owner.Exec(`
ALTER TABLE system_column_details ADD IF NOT EXISTS card_detail_icon_svg text;
ALTER TABLE b308_query_columns ADD owner_id integer REFERENCES system_users(id);
INSERT INTO system_column_details(table_uid,column_uid,column_name,co_number,hide_everywhere,client_delivery_mode) VALUES(308,3087,'owner_id',7,false,'include');
GRANT SELECT(owner_id) ON b308_query_columns TO wl58_reader`); err != nil {
		t.Fatal(err)
	}
	// The join metadata is read on the owner connection for every viewer alike.
	joins := func() {
		setCachedJoinMetadata(queryColumnsFixtureTable, joinMetadataCacheEntry{tableUID: "308",
			foreignKeys: map[string]dtt_utils.ForeignKey{"owner_id": {ReferencedTable: "system_users", ReferencedColumn: "id", NameColumn: "username"}}})
	}
	cold := func() {
		InvalidateSchemaCache(queryColumnsFixtureTable)
		InvalidatePermissionsCache(queryColumnsFixtureTable)
		joins()
	}
	baseline := map[string]map[string]map[string]interface{}{}
	for _, role := range []string{"admin", "guest", "basic"} {
		cold()
		baseline[role] = schemaCacheViewerTypes(t, role)
	}
	// The premise, from PostgreSQL itself: the roles see different things.
	if baseline["admin"]["owner_id"]["foreign_table"] != "system_users" || baseline["admin"]["x"] == nil {
		t.Fatal("the administrator's own read lost its metadata", baseline["admin"])
	}
	for _, role := range []string{"guest", "basic"} {
		if baseline[role]["owner_id"]["foreign_table"] != nil || baseline[role]["x"] != nil || baseline[role]["owner_id"] == nil {
			t.Fatal("the fixture's reader sees more than its role", role, baseline[role])
		}
		// Every viewer already gets this mark of a link column; the article uses it to leave
		// an empty link out without knowing what it links to.
		if _, marked := baseline[role]["owner_id"]["foreign_display_column"]; !marked {
			t.Fatal("a link column is not marked for this viewer", role, baseline[role]["owner_id"])
		}
	}
	for _, order := range [][]string{{"admin", "guest"}, {"admin", "basic"}, {"guest", "admin"}, {"basic", "admin"}, {"admin", "guest", "admin", "basic", "guest"}} {
		t.Run(strings.Join(order, " then "), func(t *testing.T) {
			cold()
			for position, role := range order {
				if got := schemaCacheViewerTypes(t, role); !reflect.DeepEqual(got, baseline[role]) {
					t.Errorf("read %d: %s got another viewer's column metadata\n got: %v\nwant: %v", position+1, role, got, baseline[role])
				}
			}
		})
	}
	t.Run("a committed change reaches every viewer", func(t *testing.T) {
		cold()
		for _, role := range []string{"admin", "guest"} {
			schemaCacheViewerTypes(t, role)
		}
		if _, err := owner.Exec(`UPDATE system_column_details SET hide_everywhere = true WHERE table_uid = 308 AND column_name = 'label'`); err != nil {
			t.Fatal(err)
		}
		InvalidateSchemaCache(queryColumnsFixtureTable)
		joins()
		for _, role := range []string{"admin", "guest"} {
			if schemaCacheViewerTypes(t, role)["label"] != nil {
				t.Errorf("%s still gets a hidden column's metadata", role)
			}
		}
	})
}

// evictingConnector empties the join cache as soon as PostgreSQL has answered the row query,
// as a change of any dataset by another request would.
type evictingConnector struct {
	driver.Connector
	evictions *atomic.Int32
}

type evictingConn struct {
	driver.Conn
	evictions *atomic.Int32
}

func (c evictingConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return evictingConn{conn, c.evictions}, nil
}

func (c evictingConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err == nil && strings.Contains(query, `FROM "b308_query_columns"`) && strings.Contains(query, "LIMIT") {
		c.evictions.Add(1)
		invalidateJoinMetadataCache()
	}
	return rows, err
}

func TestLinkMarkSurvivesAnEvictionDuringTheRequestPostgres(t *testing.T) {
	owner, _, _ := queryColumnsPostgres(t)
	if _, err := owner.Exec(`
ALTER TABLE system_db_tables ADD IF NOT EXISTS fk_display_column text;
CREATE TABLE IF NOT EXISTS system_row_actor_columns(table_uid bigint, column_name text, actor_role text);
CREATE TABLE system_foreign_key_relations_1_m(id integer PRIMARY KEY, source_table_uid bigint, target_table_uid bigint, source_column_name text,
 target_column_name text, cached_name_col_in_src text, name_col_in_tgt text, target_insert_specs jsonb);
ALTER TABLE b308_query_columns ADD owner_id integer REFERENCES system_users(id);
INSERT INTO system_column_details(table_uid,column_uid,column_name,co_number,hide_everywhere,client_delivery_mode) VALUES(308,3087,'owner_id',7,false,'include');
GRANT SELECT(owner_id) ON b308_query_columns TO wl58_reader;
GRANT SELECT ON system_foreign_key_relations_1_m, system_row_actor_columns TO wl58_reader`); err != nil {
		t.Fatal(err)
	}
	loadRelatedPoolFunction(t, owner, "20261005000002_key_row_actor_marks_by_table_uid.sql", "app_row_actor_column", "$$")
	var socket, port string
	if err := owner.QueryRow(`SELECT current_setting('unix_socket_directories'),current_setting('port')`).Scan(&socket, &port); err != nil {
		t.Fatal(err)
	}
	connector, err := pq.NewConnector(fmt.Sprintf("host=%s port=%s user=wl58_reader dbname=postgres sslmode=disable", socket, port))
	if err != nil {
		t.Fatal(err)
	}
	var evictions atomic.Int32
	reader := sql.OpenDB(evictingConnector{connector, &evictions})
	t.Cleanup(func() { _ = reader.Close() })
	backend.DbBasic, backend.DbGuest = reader, reader // queryColumnsPostgres restores the pools.
	InvalidateSchemaCache(queryColumnsFixtureTable)
	InvalidatePermissionsCache(queryColumnsFixtureTable)
	types := schemaCacheViewerTypes(t, "guest")
	if evictions.Load() == 0 {
		t.Fatal("the eviction did not happen inside the request")
	}
	if _, marked := types["owner_id"]["foreign_display_column"]; !marked || types["owner_id"]["foreign_table"] != nil {
		t.Errorf("the link's mark was lost with the cache: %v", types["owner_id"])
	}
}
