"""Guard the additive dataset sorting-default schema and public bootstrap.

Bridges the shared sort UI with its site-wide and user-specific rows.
Exists so default sorting remains scoped, upgrade-safe, and available on first run.
"""

from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
MIGRATION = ROOT / "server_tools/migrations/20260818000005_add_dataset_sort_defaults.sql"
RUNTIME_SCHEMA = ROOT / "server_tools/public_bootstrap/source/runtime.schema.sql"
APP_SEED = ROOT / "server_tools/public_bootstrap/source/app_tables.seed.sql"
GENERATOR = ROOT / "server_tools/public_bootstrap/source/base.seed.sql"


def test_migration_adds_scoped_dataset_sort_defaults() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    assert "-- VERSION_DB: 9.1.0" in sql
    assert "-- VERSION_DB_OWNER:" not in sql
    assert "CREATE TABLE IF NOT EXISTS public.system_dataset_sort_defaults" in sql
    assert "UNIQUE NULLS NOT DISTINCT (table_uid, user_id)" in sql
    assert "REFERENCES public.system_db_tables(table_uid) ON DELETE CASCADE" in sql
    assert "REFERENCES public.system_users(id) ON DELETE CASCADE" in sql
    assert "sort_direction IN ('ASC', 'DESC')" in sql
    assert "INSERT INTO public.system_db_version" in sql
    assert "'9.1.0'" in sql


def test_migration_registers_routes_and_only_admin_save_permission() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    assert "system_table_tools.GetDatasetSortDefaultHandler" in sql
    assert "'/api/dataset-sort-default'" in sql
    assert "system_table_tools.SaveDatasetSortDefaultHandler" in sql
    assert "'/api/admin/dataset-sort-default'" in sql
    assert "groups.name = 'admins'" in sql
    assert "functions.name = 'system_table_tools.SaveDatasetSortDefaultHandler'" in sql


def test_migration_authors_all_sorting_copy_for_five_locales() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    for key in (
        "sort_set_default",
        "sort_default_scope_title",
        "sort_default_scope_message",
        "sort_default_for_me",
        "sort_default_for_everyone",
        "sort_default_saved_for_me",
        "sort_default_saved_for_everyone",
    ):
        assert f"('{key}'" in sql
        for locale in ("en", "fi", "zh-CN", "zh-TW", "zh-HK"):
            assert f"('{key}', '{locale}'" in sql


def test_public_bootstrap_contains_the_same_table_and_admin_capability() -> None:
    schema = RUNTIME_SCHEMA.read_text(encoding="utf-8")
    seed = APP_SEED.read_text(encoding="utf-8")
    generator = GENERATOR.read_text(encoding="utf-8")

    assert "CREATE TABLE IF NOT EXISTS public.system_dataset_sort_defaults" in schema
    assert "UNIQUE NULLS NOT DISTINCT (table_uid, user_id)" in schema
    assert "'system_dataset_sort_defaults'" in seed
    assert "system_table_tools.GetDatasetSortDefaultHandler" in generator
    assert "system_table_tools.SaveDatasetSortDefaultHandler" in generator
    assert "'/api/admin/dataset-sort-default'" in generator
