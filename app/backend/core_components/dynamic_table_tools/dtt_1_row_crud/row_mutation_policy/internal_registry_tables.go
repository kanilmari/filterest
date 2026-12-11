// internal_registry_tables.go
// Names internal registries that are never datasets.
// Shared by automatic registration, consistency checks and dataset deletion.
// Keeps these three boundaries from disagreeing about internal tables.
package row_mutation_policy

import "strings"

var InternalRegistryTables = []string{
	"system_media_assets",
	"system_media_asset_usages",
	"system_row_actor_columns",
	"system_front_page_revisions",
	"system_dataset_namespace_lock",
	"system_dataset_appearance",
	"system_row_submission_receipts",
	"system_row_ai_chat_anchors",
	"system_row_ai_conversations",
}

// IsInternalRegistryTable checks the same list supplied to registry queries.
func IsInternalRegistryTable(tableName string) bool {
	for _, internal := range InternalRegistryTables {
		if strings.EqualFold(tableName, internal) {
			return true
		}
	}
	return false
}
