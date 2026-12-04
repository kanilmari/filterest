// get_results_cache.go
// In-memory TTL cache for GetResults metadata queries (schema, permissions, settings, config).
// Bridges the metadata database and the get-results handler to cut round-trips from ~12 to 1.
// Exists to avoid repeated metadata queries on infinite-scroll batches using RWMutex + TTL tiers.
// The catalogue shows each database role only what it may see, so schema metadata is kept per pool it was read on.
// TTL tiers: schema/config/existence use 5 min, permissions 30 s, user settings 2 min.
// Schema and dataset-existence caches are explicitly invalidated on DDL-sensitive changes.
package dtt_1_row_read

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	"easelect/backend/core_components/dataset_kinds"
	"easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/row_mutation_policy"
	dtt_models "easelect/backend/core_components/dynamic_table_tools/dtt_models"
	"easelect/backend/core_components/system_config_cache"
)

// =============================================================
// Cache entry types
// =============================================================

type schemaCacheEntry struct {
	columnDataTypes map[string]interface{}
	columnsMap      map[int]dtt_models.ColumnInfo
	tableMeta       dtt_models.TableReadMeta
	geomCols        []string
	geomSrcs        []string
	readPolicy      ReadRowPolicy
	actorColumns    row_mutation_policy.RowActorColumns
	cachedAt        time.Time
}

type permCacheEntry struct {
	columns  []string
	cachedAt time.Time
}

type ucsCacheEntry struct {
	settings []UserColumnSetting
	cachedAt time.Time
}

type configCacheEntry struct {
	resultsPerLoad int
	cachedAt       time.Time
}

type existsCacheEntry struct {
	exists   bool
	cachedAt time.Time
}

// =============================================================
// Cache stores + mutexes
// =============================================================

// Generations outlive TTL entries: recycling one while a read is in flight
// would allow that old read to repopulate an explicitly invalidated cache.
var (
	schemaCache       = make(map[string]map[*sql.DB]*schemaCacheEntry)
	schemaCacheMu     sync.RWMutex
	schemaGenerations = make(map[string]uint64)
	schemaTTL         = dataset_kinds.SchemaMetadataTTL

	permCache   = make(map[string]*permCacheEntry)
	permCacheMu sync.RWMutex
	permTTL     = 30 * time.Second

	ucsCache       = make(map[string]*ucsCacheEntry)
	ucsCacheMu     sync.RWMutex
	ucsGenerations = make(map[string]uint64)
	ucsEpoch       uint64
	ucsTTL         = 2 * time.Minute

	existsCache   = make(map[string]*existsCacheEntry)
	existsCacheMu sync.RWMutex
	existsTTL     = 5 * time.Minute
)

// =============================================================
// Schema cache
// =============================================================

// getCachedSchemaMetadata returns what a read on this metadata pool found. Another pool's
// entry never answers: information_schema hides foreign keys and columns from a role that
// may not see them, and the response gives this metadata as it is, so a shared entry would
// hand an administrator's view to a visitor and a visitor's view to an administrator.
func getCachedSchemaMetadata(pool *sql.DB, tableName string) *schemaCacheEntry {
	schemaCacheMu.RLock()
	entry, ok := schemaCache[tableName][pool]
	schemaCacheMu.RUnlock()
	if !ok || time.Since(entry.cachedAt) >= schemaTTL {
		return nil
	}
	return entry
}

// One generation per dataset covers every pool: a change of the dataset makes the reads of
// all of them stale.
func schemaCacheGeneration(tableName string) uint64 {
	schemaCacheMu.RLock()
	defer schemaCacheMu.RUnlock()
	return schemaGenerations[tableName]
}

func setCachedSchemaMetadataAtGeneration(pool *sql.DB, tableName string, entry *schemaCacheEntry, generation uint64) {
	schemaCacheMu.Lock()
	// Compare and publish under the invalidator's lock; no stale late fill wins.
	if schemaGenerations[tableName] == generation {
		if schemaCache[tableName] == nil {
			schemaCache[tableName] = make(map[*sql.DB]*schemaCacheEntry)
		}
		schemaCache[tableName][pool] = entry
	}
	schemaCacheMu.Unlock()
}

// InvalidateSchemaCache removes a table's column metadata of every pool, all scoped kind
// evidence and join metadata, including other datasets' cached title-target facts.
// Mutation callers invoke this after successful commit, never during rollback.
func InvalidateSchemaCache(tableName string) {
	invalidateJoinMetadataCache()
	dataset_kinds.InvalidateAll()
	schemaCacheMu.Lock()
	schemaGenerations[tableName]++
	delete(schemaCache, tableName)
	schemaCacheMu.Unlock()
}

// =============================================================
// Permissions cache
// =============================================================

func getCachedPermissions(userRole, tableName string) *permCacheEntry {
	key := fmt.Sprintf("perm|%s|%s", userRole, tableName)
	permCacheMu.RLock()
	entry, ok := permCache[key]
	permCacheMu.RUnlock()
	if !ok || time.Since(entry.cachedAt) >= permTTL {
		return nil
	}
	return entry
}

func setCachedPermissions(userRole, tableName string, entry *permCacheEntry) {
	key := fmt.Sprintf("perm|%s|%s", userRole, tableName)
	permCacheMu.Lock()
	permCache[key] = entry
	permCacheMu.Unlock()
}

// InvalidatePermissionsCache discards derived SELECT column lists after DDL.
// Actual permissions are unchanged and will be read again for each affected role.
func InvalidatePermissionsCache(tableName string) {
	if tableName == "" {
		return
	}
	suffix := "|" + tableName
	permCacheMu.Lock()
	defer permCacheMu.Unlock()
	for key := range permCache {
		if strings.HasSuffix(key, suffix) {
			delete(permCache, key)
		}
	}
}

// =============================================================
// User column settings cache
// =============================================================

func getCachedUserColumnSettings(userID int, tableName, viewKey string) *ucsCacheEntry {
	key := fmt.Sprintf("ucs|%d|%s|%s", userID, tableName, viewKey)
	ucsCacheMu.RLock()
	entry, ok := ucsCache[key]
	ucsCacheMu.RUnlock()
	if !ok || time.Since(entry.cachedAt) >= ucsTTL {
		return nil
	}
	return entry
}

type userColumnSettingsGeneration struct {
	dataset, all uint64
}

func columnSettingsCacheGeneration(tableName string) userColumnSettingsGeneration {
	ucsCacheMu.RLock()
	defer ucsCacheMu.RUnlock()
	return userColumnSettingsGeneration{ucsGenerations[tableName], ucsEpoch}
}

func setCachedUserColumnSettingsAtGeneration(userID int, tableName, viewKey string, entry *ucsCacheEntry, generation userColumnSettingsGeneration) {
	key := fmt.Sprintf("ucs|%d|%s|%s", userID, tableName, viewKey)
	ucsCacheMu.Lock()
	// Both dataset eviction and a global field-set eviction reject old reads.
	if generation == (userColumnSettingsGeneration{ucsGenerations[tableName], ucsEpoch}) {
		ucsCache[key] = entry
	}
	ucsCacheMu.Unlock()
}

// InvalidateUserColumnSettingsCache clears field-visibility cache entries for a
// dataset/view pair. Empty values clear all entries after collection deletion.
func InvalidateUserColumnSettingsCache(tableName, viewKey string) {
	ucsCacheMu.Lock()
	defer ucsCacheMu.Unlock()
	if tableName == "" || viewKey == "" {
		ucsEpoch++
		ucsCache = make(map[string]*ucsCacheEntry)
		return
	}
	ucsGenerations[tableName]++
	suffix := "|" + tableName + "|" + viewKey
	for key := range ucsCache {
		if strings.HasSuffix(key, suffix) {
			delete(ucsCache, key)
		}
	}
}

// =============================================================
// Config cache
// =============================================================

func getCachedConfig(configKey string) *configCacheEntry {
	value, _ := system_config_cache.Get(configKey).(*configCacheEntry)
	return value
}

func setCachedConfig(configKey string, entry *configCacheEntry) {
	system_config_cache.SetAt(configKey, entry, entry.cachedAt)
}

// =============================================================
// Dataset existence cache
// =============================================================

func getCachedDatasetExists(tableName string) *existsCacheEntry {
	key := "exists|" + tableName
	existsCacheMu.RLock()
	entry, ok := existsCache[key]
	existsCacheMu.RUnlock()
	if !ok || time.Since(entry.cachedAt) >= existsTTL {
		return nil
	}
	return entry
}

func setCachedDatasetExists(tableName string, entry *existsCacheEntry) {
	key := "exists|" + tableName
	existsCacheMu.Lock()
	existsCache[key] = entry
	existsCacheMu.Unlock()
}

// InvalidateDatasetExistsCache removes the existence cache for a table.
// Called from DropTableHandler, ModifyColumnsHandler, etc.
func InvalidateDatasetExistsCache(tableName string) {
	key := "exists|" + tableName
	existsCacheMu.Lock()
	delete(existsCache, key)
	existsCacheMu.Unlock()
}

// =============================================================
// Periodic cleanup goroutine
// =============================================================

func init() {
	go cleanupResultsCaches()
}

func cleanupResultsCaches() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()

		schemaCacheMu.Lock()
		for table, pools := range schemaCache {
			for pool, v := range pools {
				if now.Sub(v.cachedAt) >= schemaTTL {
					delete(pools, pool)
				}
			}
			if len(pools) == 0 {
				delete(schemaCache, table)
			}
		}
		schemaCacheMu.Unlock()

		permCacheMu.Lock()
		for k, v := range permCache {
			if now.Sub(v.cachedAt) >= permTTL {
				delete(permCache, k)
			}
		}
		permCacheMu.Unlock()

		ucsCacheMu.Lock()
		for k, v := range ucsCache {
			if now.Sub(v.cachedAt) >= ucsTTL {
				delete(ucsCache, k)
			}
		}
		ucsCacheMu.Unlock()

		system_config_cache.PurgeExpired(now)

		existsCacheMu.Lock()
		for k, v := range existsCache {
			if now.Sub(v.cachedAt) >= existsTTL {
				delete(existsCache, k)
			}
		}
		existsCacheMu.Unlock()
	}
}
