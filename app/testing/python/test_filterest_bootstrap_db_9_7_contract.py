"""test_filterest_bootstrap_db_9_7_contract.py
Verifies the canonical fresh-install contract for accepted DB 9.7.0 workflows.
Bridges companion SQL sources, deterministic generation, audit gates, and localized UI copy.
Exists so release generation cannot publish version 9.7.0 without its actual schema and seed behavior.
"""

import ast
from pathlib import Path
import sys

APP_ROOT = Path(__file__).resolve().parents[2]
# The auditor imports its sibling allowlist module by bare name, as its own tests do.
sys.path.insert(0, str(APP_ROOT / "server_tools/public_slice_export"))

from audit_public_bootstrap import (  # noqa: E402
    ALLOWED_SCHEMA_TABLES,
    ALLOWED_SEED_TABLES,
    REQUIRED_RUNTIME_SCHEMA_FRAGMENTS,
    REQUIRED_RUNTIME_SEED_FRAGMENTS,
)


BOOTSTRAP_SOURCE = APP_ROOT / "server_tools/public_bootstrap/source"
DB_970_SCHEMA = BOOTSTRAP_SOURCE / "db_9_7_0.schema.sql"
DB_970_SEED = BOOTSTRAP_SOURCE / "db_9_7_0.seed.sql"
DB_970_LANG_KEYS = BOOTSTRAP_SOURCE / "db_9_7_0.lang_keys.sql"
GENERATOR = (
    APP_ROOT
    / "server_tools/public_bootstrap/generate_bootstrap.py"
)


def _read(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def test_db_970_schema_source_contains_field_delivery_and_group_precedence() -> None:
    schema = _read(DB_970_SCHEMA)

    for fragment in (
        "ADD COLUMN IF NOT EXISTS client_delivery_mode VARCHAR(32) NOT NULL DEFAULT 'include'",
        "ck_system_column_details_client_delivery_mode",
        "CHECK (client_delivery_mode IN ('include', 'server_only'))",
        "ck_system_column_details_id_client_delivery",
        "CHECK (column_name <> 'id' OR client_delivery_mode <> 'server_only')",
        "ADD COLUMN IF NOT EXISTS group_id BIGINT",
        "ADD COLUMN IF NOT EXISTS group_priority INTEGER NOT NULL DEFAULT 0",
        "CHECK (NOT (user_id IS NOT NULL AND group_id IS NOT NULL))",
        "CHECK (group_priority BETWEEN -1000000 AND 1000000)",
        "UNIQUE NULLS NOT DISTINCT (user_id, group_id, table_uid, view_id)",
        "idx_system_view_field_set_assignments_group_lookup",
        "(table_uid, view_id, group_id, group_priority DESC)",
    ):
        assert fragment in schema


def test_db_970_schema_source_contains_auditable_deny_wins_row_access() -> None:
    schema = _read(DB_970_SCHEMA)

    for table_name in (
        "system_permission_categories",
        "system_permission_actions",
        "system_row_access_rules",
        "system_row_access_rule_events",
    ):
        assert f"CREATE TABLE IF NOT EXISTS public.{table_name}" in schema
    for fragment in (
        "CHECK ((user_id IS NOT NULL)::integer + (group_id IS NOT NULL)::integer = 1)",
        "CHECK (effect IN ('allow', 'deny'))",
        "UNIQUE NULLS NOT DISTINCT (table_uid, row_id, user_id, group_id, action_id)",
        "CHECK (cardinality(row_ids) BETWEEN 1 AND 200)",
        "idx_system_row_access_rules_evaluation",
        "idx_system_row_access_rule_events_target",
        "CREATE OR REPLACE FUNCTION public.resolve_effective_row_access",
        "SECURITY DEFINER",
        "SET search_path = pg_catalog, public",
        "COALESCE(broader_policy_allows, FALSE)",
    ):
        assert fragment in schema

    resolver = schema.split(
        "CREATE OR REPLACE FUNCTION public.resolve_effective_row_access", 1
    )[1]
    assert resolver.index("WHEN actor_is_admin THEN TRUE") < resolver.index(
        "WHEN bool_or(rules.effect = 'deny') THEN FALSE"
    )
    assert resolver.index("WHEN bool_or(rules.effect = 'deny') THEN FALSE") < (
        resolver.index("WHEN bool_or(rules.effect = 'allow') THEN TRUE")
    )


def test_db_970_runtime_seed_contains_projection_registry_routes_and_grants() -> None:
    seed = _read(DB_970_SEED)

    for fragment in (
        "'postgresql_rls_backend_enabled'",
        "'create', 'dataset', 'permission_action_create'",
        "'read', 'row', 'permission_action_read'",
        "'update', 'row', 'permission_action_update'",
        "'delete', 'row', 'permission_action_delete'",
        "'system_permission_categories', 'Permission Categories'",
        "'system_permission_actions', 'Permission Actions'",
        "'system_row_access_rules', 'Row Access Rules'",
        "'system_row_access_rule_events', 'Row Access Rule Events'",
        "SET client_delivery_mode = 'server_only'",
        "columns.udt_name IN ('vector', 'tsvector')",
        "details.column_name <> 'id'",
        "'system_table_tools.AdminRowAccessRulesHandler'",
        "'/api/admin/row-access-rules'",
        "'system_table_tools.ResetSharedViewFieldSetHandler'",
        "'/api/admin/view-field-sets/shared/reset'",
        "'ui.admin.view_field_assignments'",
        "'/ui/admin/view_field_assignments'",
        "groups.name = 'admins'",
        "GRANT SELECT ON TABLE public.system_permission_categories",
        "GRANT INSERT, UPDATE, DELETE ON TABLE public.system_row_access_rules",
        "GRANT INSERT ON TABLE public.system_row_access_rule_events",
    ):
        assert fragment in seed


def test_db_970_language_seed_covers_accepted_admin_surfaces() -> None:
    language_seed = _read(DB_970_LANG_KEYS)
    expected_keys = {
        "client_delivery_mode",
        "client_delivery_include",
        "client_delivery_server_only",
        "edit_row_permissions",
        "row_access_principal",
        "row_access_search_principals",
        "row_access_no_change",
        "row_access_allow",
        "row_access_deny",
        "row_access_remove_direct",
        "row_access_read",
        "row_access_update",
        "row_access_delete",
        "row_access_invalid_response",
        "permission_category_content",
        "permission_action_create",
        "permission_action_read",
        "permission_action_update",
        "permission_action_delete",
        "field_set_source_group",
        "view_field_assignments",
        "view_field_assignments_priority_help",
        "view_field_assignments_mixed_warning",
        "view_field_assignments_mixed_confirm",
        "view_field_assignments_mixed_value",
        "system_permission_actions",
        "system_permission_categories",
        "system_row_access_rules",
        "system_row_access_rule_events",
    }

    for key in expected_keys:
        assert f"('{key}'," in language_seed
    for normalized_locale in ("fi", "en", "zh-CN", "zh-TW", "zh-HK"):
        assert f"('{normalized_locale}', selected." in language_seed
    assert "'manual', review_status" in language_seed
    assert "INSERT INTO public.system_lang_key_sources" in language_seed
    assert "usage_explanation" in language_seed


def test_generator_composes_and_hashes_db_970_sources_deterministically() -> None:
    generator = _read(GENERATOR)
    assignments = {
        node.targets[0].id: ast.literal_eval(node.value)
        for node in ast.parse(generator).body
        if isinstance(node, ast.Assign) and isinstance(node.targets[0], ast.Name)
        and node.targets[0].id in {"schema_sources", "seed_sources"}
    }
    schema_sources = assignments["schema_sources"]
    assert schema_sources.index("runtime.schema.sql") < schema_sources.index("db_9_7_0.schema.sql")
    assert schema_sources.index("db_9_7_0.schema.sql") < schema_sources.index("app_tables.schema.sql")
    seed_sources = assignments["seed_sources"]
    assert seed_sources.index("app_tables.seed.sql") < seed_sources.index("app_tables.lang_keys.sql")
    assert seed_sources.index("app_tables.lang_keys.sql") < seed_sources.index("db_9_7_0.seed.sql")
    assert seed_sources.index("db_9_7_0.seed.sql") < seed_sources.index("db_9_7_0.lang_keys.sql")
    for name in ("db_9_7_0.schema.sql", "db_9_7_0.seed.sql", "db_9_7_0.lang_keys.sql"):
        assert f'public_bootstrap_sources / "{name}"' in generator


def test_public_bootstrap_audit_requires_the_db_970_generated_contract() -> None:
    for table_name in (
        "public.system_permission_categories",
        "public.system_permission_actions",
        "public.system_row_access_rules",
        "public.system_row_access_rule_events",
    ):
        assert table_name in ALLOWED_SCHEMA_TABLES
    for table_name in (
        "public.system_permission_categories",
        "public.system_permission_actions",
    ):
        assert table_name in ALLOWED_SEED_TABLES

    for required_label in (
        "client delivery mode",
        "protected ID delivery constraint",
        "group view assignment uniqueness",
        "permission category registry",
        "permission action registry",
        "row access rules",
        "row access audit events",
        "deny-wins row access resolver",
    ):
        assert required_label in REQUIRED_RUNTIME_SCHEMA_FRAGMENTS
    for required_label in (
        "PostgreSQL RLS readiness gate",
        "row-access administrator route",
        "view-field reset route",
        "view-field administrator UI permission",
        "embedding client-delivery exclusion",
        "row-access translated copy",
        "view-field translated copy",
    ):
        assert required_label in REQUIRED_RUNTIME_SEED_FRAGMENTS
