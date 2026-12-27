// table_classifier.go
// Enumerates product tables before considering registered content datasets.
// Reuses generic mutation guards and the internal-registry boundary.
// Unknown product names fail closed instead of acquiring dataset writes.
package runtime_grants

import (
	"fmt"
	"strings"

	"easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/row_mutation_policy"
)

type TableClass string

const (
	Content    TableClass = "content"
	Product    TableClass = "product"
	Protected  TableClass = "protected"
	Dedicated  TableClass = "dedicated"
	Embedding  TableClass = "embedding"
	Restricted TableClass = "restricted"
	Extension  TableClass = "extension"
)

var productTables = map[string]bool{
	"agent_messages":                    true,
	"ai_chat_conversations":             true,
	"ai_usage_logs":                     true,
	"deletion_log":                      true,
	"dev_agent_handover_report_items":   true,
	"dev_agent_handover_reports":        true,
	"dev_agent_release_goal_contracts":  true,
	"dev_agent_release_goals":           true,
	"dev_agent_task_group_relations":    true,
	"dev_agent_task_groups":             true,
	"dev_agent_task_queues":             true,
	"dev_agent_task_runs":               true,
	"dev_agent_task_statuses":           true,
	"dev_agent_task_todo_statuses":      true,
	"dev_agent_task_todos":              true,
	"dev_agent_tasks":                   true,
	"dev_agent_tasks_assets":            true,
	"dev_agent_workline_reports":        true,
	"dev_agent_workline_tasks":          true,
	"dev_agent_worklines":               true,
	"mcp_query_log":                     true,
	"payments":                          true,
	"system_about":                      true,
	"system_app_db_compatibility":       true, // Private 20260330 migration; startup mirrors the manifest.
	"system_audit_log":                  true,
	"system_child_tab_config":           true,
	"system_column_control":             true,
	"system_column_details":             true,
	"system_column_field_set_members":   true,
	"system_column_field_sets":          true,
	"system_column_supported_views":     true,
	"system_column_view_presets":        true,
	"system_comments":                   true,
	"system_config":                     true,
	"system_config_value_data_types":    true, // Legacy config FK labels; private bootstrap lookup.
	"system_database_identity":          true, // Public 20261009000079 migration; native setup/dev_status.
	"system_data_repair_records":        true,
	"system_dataset_namespace_lock":     true,
	"system_dataset_appearance":         true,
	"system_dataset_media":              true,
	"system_dataset_sort_defaults":      true,
	"system_dataset_view_settings":      true,
	"system_db_table_aliases":           true,
	"system_db_tables":                  true,
	"system_db_version":                 true,
	"system_embedding_refresh_jobs":     true,
	"system_foreign_key_relations_1_m":  true,
	"system_foreign_key_relations_m_m":  true,
	"system_fk_cache_triggers":          true, // Private 20260301 migration; administrator cache tools.
	"system_front_page_blocks":          true,
	"system_front_page_revisions":       true,
	"system_favorites":                  true,
	"system_functions":                  true,
	"system_group_table_func_rights":    true,
	"system_lang_key_sources":           true,
	"system_lang_key_translations":      true,
	"system_lang_keys":                  true,
	"system_lang_keys_archive":          true,
	"system_lang_key_types":             true, // Legacy system_lang_keys FK lookup.
	"system_languages":                  true,
	"system_log":                        true, // Legacy log; administrator retention still reads/deletes it.
	"system_log_types":                  true, // Legacy system_log FK labels use this lookup.
	"system_media_asset_usages":         true,
	"system_media_assets":               true,
	"system_permission_actions":         true,
	"system_permission_categories":      true,
	"system_revoked_sign_ins":           true,
	"system_row_access_rule_events":     true,
	"system_row_access_rules":           true,
	"system_row_actor_columns":          true,
	"system_row_group_memberships":      true,
	"system_row_group_classifications":  true,
	"system_row_groups":                 true,
	"system_row_submission_receipts":    true,
	"system_schema_migrations":          true,
	"system_table_folders":              true,
	"system_table_row_view_counts":      true,
	"system_table_views":                true,
	"system_transaction_log":            true,
	"system_triggers":                   true,
	"system_user_group_memberships":     true,
	"system_user_groups":                true,
	"system_user_visual_preferences":    true,
	"system_users":                      true,
	"system_view_field_set_assignments": true,
}

var accountTables = map[string]bool{
	"system_users": true, "system_user_groups": true, "system_user_group_memberships": true,
	"system_group_table_func_rights": true, "system_functions": true,
}

// These development-era tables survive in Easelect's db-7.0.21 snapshot, but
// have no current application consumer. Protected denies every runtime write;
// the policy also omits basic/guest grants even if obsolete rights remain.
// V1's readonly public SELECT contract and V2's preservation of old reads stay.
var retiredProductTables = map[string]bool{
	"system_ai_chatbot_instructions": true, // Former SQL assistant; removed in Easelect cb2503ef.
	"system_column_types_for_mgmt":   true,
	"system_file_structure":          true, // Former source inventory; bootstrap only excludes it.
	"system_log_classes":             true,
	"system_row_views":               true,
	"system_styles":                  true,
}

// ClassifyTable gives protected and dedicated boundaries precedence over registry
// membership. Adding a product table requires an explicit catalogue entry.
func ClassifyTable(object Object) (TableClass, error) {
	name := strings.ToLower(object.Name)
	if object.Protected || (object.Schema == "public" && (accountTables[name] || retiredProductTables[name])) {
		return Protected, nil
	}
	if object.Extension {
		return Extension, nil
	}
	if strings.HasPrefix(name, "systemview_") {
		return Protected, nil
	}
	if strings.HasSuffix(name, "_lang_embeddings") {
		return Embedding, nil
	}
	if object.Schema == "restricted" {
		switch name {
		case "users_restricted", "verification_codes", "otp_send_events", "password_reset_dummy_work":
			return Restricted, nil
		// Private admission state and authentication evidence use the existing
		// confidential restricted-schema contract, never generic dataset grants.
		case "system_application_update_control", "system_application_update_jobs",
			"system_application_update_proofs", "system_application_update_decisions",
			"system_application_update_admissions", "system_application_update_events",
			"system_application_update_auth_attempts":
			return Restricted, nil
		}
		return "", fmt.Errorf("unclassified restricted object %s", object.Identifier())
	}
	if row_mutation_policy.RequiresDedicatedMutationAPI(name) || row_mutation_policy.IsInternalRegistryTable(name) {
		return Dedicated, nil
	}
	if productTables[name] {
		return Product, nil
	}
	// Private 20260415000001 creates this child; EnsureSharedAssetRelation can
	// also create it. Like registered starter asset children, its independent
	// dataset rights supply grants. Never generalize this to any system_* suffix.
	if object.Schema == "public" && name == "system_about_assets" && object.DatasetUID > 0 {
		return Content, nil
	}
	if strings.HasPrefix(name, "system_") || strings.HasPrefix(name, "dev_agent_") {
		return "", fmt.Errorf("unclassified product object %s", object.Identifier())
	}
	if object.DatasetUID > 0 {
		return Content, nil
	}
	return "", fmt.Errorf("unclassified object %s", object.Identifier())
}

var operationalPrivileges = map[string][]string{
	// The namespace witness has no business data; callers may advance it, but
	// cannot delete it. Generic mutation and dataset registration stay denied.
	"system_dataset_namespace_lock":     {"SELECT", "UPDATE"},
	"system_column_field_sets":          {"SELECT", "INSERT", "UPDATE", "DELETE"},
	"system_column_field_set_members":   {"SELECT", "INSERT", "DELETE"},
	"system_view_field_set_assignments": {"SELECT", "INSERT", "UPDATE", "DELETE"},
	"system_dataset_sort_defaults":      {"SELECT", "INSERT", "UPDATE", "DELETE"},
	"system_front_page_blocks":          {"SELECT"},
	"system_favorites":                  {"SELECT", "INSERT", "DELETE"},
	"system_user_visual_preferences":    {"SELECT", "INSERT", "UPDATE", "DELETE"},
	"system_media_assets":               {"SELECT", "INSERT"},
	"system_media_asset_usages":         {"SELECT", "INSERT", "DELETE"},
	"deletion_log":                      {"SELECT", "INSERT"},
	"system_embedding_refresh_jobs":     {"SELECT", "INSERT", "UPDATE"},
	// A person's own new-row save receipts (#194); row security limits every
	// statement to the session's own user_id. Receipts are never deleted here.
	"system_row_submission_receipts": {"SELECT", "INSERT", "UPDATE"},
}

// Operational metadata reads do not depend on a dataset route right. WL58's
// runtime-role acceptance reads both actor-support tables in all four pools;
// repair-history rows remain owner-only through their existing RLS policy.
var operationalReadRoles = map[string][]string{
	"system_db_table_aliases": {"basic"}, // Namespace guards read active ownership, never grant alias writes.
	// Dataset results/card/article/filter/search read these through the caller's
	// pool. Home/tree and saved-view resolution share the same metadata.
	"system_db_tables":                  {"basic", "guest"},
	"system_config":                     {"basic", "guest"},
	"system_config_value_data_types":    {"basic", "guest"},
	"system_column_details":             {"basic", "guest"},
	"system_column_control":             {"basic", "guest"},
	"system_column_supported_views":     {"basic", "guest"},
	"system_column_view_presets":        {"basic", "guest"},
	"system_table_views":                {"basic", "guest"},
	"system_table_folders":              {"basic", "guest"},
	"system_child_tab_config":           {"basic", "guest"},
	"system_dataset_view_settings":      {"basic", "guest"},
	"system_dataset_media":              {"basic", "guest"},
	"system_dataset_sort_defaults":      {"basic", "guest"},
	"system_column_field_sets":          {"basic", "guest"},
	"system_column_field_set_members":   {"basic", "guest"},
	"system_view_field_set_assignments": {"basic", "guest"},
	"system_foreign_key_relations_1_m":  {"basic", "guest"},
	"system_foreign_key_relations_m_m":  {"basic", "guest"},
	// View variants and favourites join these permission identities. Writes
	// still use dedicated handlers; these contracts never authorize a write.
	"system_functions":               {"basic", "guest"},
	"system_group_table_func_rights": {"basic", "guest"},
	"system_user_group_memberships":  {"basic", "guest"},
	"system_user_groups":             {"basic", "guest"},
	"system_favorites":               {"basic"},
	"system_front_page_blocks":       {"basic", "guest"},
	"system_user_visual_preferences": {"basic"},
	"system_languages":               {"basic", "guest"},
	"system_lang_keys":               {"basic", "guest"},
	"system_lang_key_translations":   {"basic", "guest"},

	"system_row_group_classifications": {"basic", "guest"},
	"system_row_groups":                {"basic", "guest"},
	"system_row_group_memberships":     {"basic", "guest"},
	"system_row_actor_columns":         {"basic", "guest", "readonly", "confidential"},
	"system_data_repair_records":       {"basic", "guest", "readonly", "confidential"},
}

func hasOperationalReadContract(object Object, label string) bool {
	if object.Schema != "public" || object.Kind != "table" {
		return false
	}
	for _, role := range operationalReadRoles[object.Name] {
		if role == label {
			return true
		}
	}
	return false
}
