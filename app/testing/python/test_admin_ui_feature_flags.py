"""Guard the administrator-only UI feature-flag allowlist and seed contract."""

from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
MIGRATION = ROOT / "server_tools/migrations/20260820000002_add_admin_ui_feature_flags.sql"
HANDLER = (
    ROOT
    / "backend/core_components/system_table_tools/admin_ui_feature_flags.go"
)
ROUTE_PROFILES = ROOT / "backend/pipeline/route_profiles.go"
PUBLIC_AUTH_MODES = ROOT / "backend/core_components/auth/get_auth_modes.go"


def test_migration_enables_boolean_palette_and_registers_admin_capability() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    assert "-- VERSION_DB: 9.2.3" in sql
    assert "'view_admin_cover_image_test_palette'" in sql
    assert "'{\"value\":true}'::jsonb" in sql
    assert "boolean_value = EXCLUDED.boolean_value" in sql
    assert "text_value = EXCLUDED.text_value" in sql
    assert "value_type = EXCLUDED.value_type" in sql
    assert "'true',\n    2," in sql
    assert "'system_table_tools.GetAdminUIFeatureFlagsHandler'" in sql
    assert "'/api/admin/ui-feature-flags'" in sql
    assert "groups.name = 'admins'" in sql
    assert "DELETE FROM public.system_group_table_func_rights" in sql
    assert "tables.table_name = 'system_config'" in sql


def test_handler_queries_only_the_allowlisted_key_and_defaults_false() -> None:
    source = HANDLER.read_text(encoding="utf-8")

    assert '"view_admin_cover_image_test_palette"' in source
    assert "WHERE key = $1" in source
    assert "), FALSE)" in source
    assert 'json:"view_admin_cover_image_test_palette"' in source
    assert "SELECT key" not in source
    assert "SELECT *" not in source


def test_runtime_route_is_admin_profiled_and_migration_is_present() -> None:
    profiles = ROUTE_PROFILES.read_text(encoding="utf-8")

    assert '"system_table_tools.GetAdminUIFeatureFlagsHandler":' in profiles
    assert '"system_table_tools.GetAdminUIFeatureFlagsHandler":         AdminProfile' in profiles
    assert MIGRATION.is_file()


def test_public_auth_bootstrap_does_not_expose_admin_ui_flags() -> None:
    source = PUBLIC_AUTH_MODES.read_text(encoding="utf-8")

    assert "view_admin_cover_image_test_palette" not in source
    assert "AdminUIFeatureFlagsResponse" not in source
