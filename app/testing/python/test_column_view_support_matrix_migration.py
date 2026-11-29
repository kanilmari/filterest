"""Static contracts for the read-only column-to-supported-view matrix."""

from pathlib import Path


PROJECT_ROOT = Path(__file__).resolve().parents[2]
MIGRATION = (
    PROJECT_ROOT
    / "server_tools"
    / "migrations"
    / "20260906000002_add_column_view_support_matrix.sql"
)
VANILLA_TREE = (
    PROJECT_ROOT
    / "backend"
    / "reusable_components"
    / "vanilla_tree"
    / "vanilla_tree.go"
)


def test_migration_owns_database_release_and_builds_complete_matrix() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    assert "-- VERSION_DB: 9.7.3" in sql
    assert sql.count("INSERT INTO public.system_db_version") == 1
    assert "CREATE OR REPLACE VIEW public.system_column_supported_views" in sql
    assert "FROM public.system_column_details AS details" in sql
    assert "JOIN public.system_db_tables AS tables" in sql
    assert "CROSS JOIN public.system_table_views AS views" in sql
    assert "details.column_uid::BIGINT * 2147483648::BIGINT" in sql


def test_matrix_uses_one_deterministic_server_only_support_contract() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")
    lowered_sql = sql.lower()

    assert "vanish" not in lowered_sql
    assert "client_delivery_mode, 'include') = 'server_only'" in sql
    assert "views.view_key IN ('card', 'product_card')" in sql
    assert "COALESCE(details.hide_everywhere, FALSE)" in sql
    assert "COALESCE(details.hide_on_small_card, FALSE)" in sql
    for support_state in (
        "server_only",
        "hidden_everywhere",
        "hidden_on_card",
        "supported",
    ):
        assert f"'{support_state}'" in sql


def test_matrix_exposes_filterable_admin_inventory_without_write_metadata() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    for field_name in (
        "table_uid",
        "table_name",
        "column_uid",
        "column_name",
        "view_id",
        "view_key",
        "view_name",
        "view_status",
        "is_supported",
        "support_state",
        "data_type",
        "editable_in_ui",
        "is_multilingual",
        "is_filterable",
        "client_delivery_mode",
    ):
        assert field_name in sql
    assert "filterbar_visible_by_default = TRUE" in sql
    assert "sql_dump_policy = 'none'" in sql
    assert "SET editable_in_ui = FALSE" in sql
    assert "WHERE groups.name = 'admins'" in sql
    assert "personal, group, and site field assignments remain separate" in sql


def test_matrix_seeds_supported_locales_and_language_source_tracking() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    for language_code in ("fi", "en", "zh-CN", "zh-TW", "zh-HK"):
        assert f"'{language_code}'" in sql
    for lang_key in (
        "system_column_supported_views",
        "view_key",
        "view_status",
        "is_supported",
        "support_state",
        "is_filterable",
        "server_only",
    ):
        assert f"'{lang_key}'" in sql
    assert "INSERT INTO public.system_lang_key_sources" in sql


def test_registered_matrix_view_is_not_duplicated_in_raw_views_branch() -> None:
    source = VANILLA_TREE.read_text(encoding="utf-8")

    assert "const unregisteredPublicViewsQuery" in source
    assert "AND sdt.table_uid IS NULL" in source
    assert "backend.Db.Query(unregisteredPublicViewsQuery)" in source
