"""Guard removal of the superseded dataset article-activation contract.

Bridges immutable migration history, the cleanup follower, and the public
bootstrap. Exists because image-first is globally available, not dataset-scoped.
"""

from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
MIGRATION = ROOT / "server_tools/migrations/20260819000004_add_dataset_view_settings.sql"
CLEANUP_MIGRATION = ROOT / "server_tools/migrations/20260819000005_remove_dataset_view_settings.sql"
RUNTIME_SCHEMA = ROOT / "server_tools/public_bootstrap/source/runtime.schema.sql"
APP_SEED = ROOT / "server_tools/public_bootstrap/source/app_tables.seed.sql"
LANGUAGE_SEED = ROOT / "server_tools/public_bootstrap/source/app_tables.lang_keys.sql"


def test_applied_migration_remains_immutable_and_version_owned() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    assert "VERSION_DB: 9.2.0" in sql
    assert (
        "VERSION_DB_OWNER: 20260819000003_record_dataset_media_db_release.sql"
        in sql
    )
    assert "CREATE TABLE IF NOT EXISTS public.system_dataset_view_settings" in sql
    assert "REFERENCES public.system_db_tables(table_uid) ON DELETE CASCADE" in sql
    assert "UNIQUE (table_uid, presentation)" in sql
    assert "presentation IN ('article')" in sql
    assert "article_variant IN ('standard', 'image_first')" in sql
    assert "'between_title_and_description'" in sql
    assert "'after_description'" in sql
    assert "INSERT INTO public.system_db_version" not in sql


def test_applied_migration_keeps_its_original_accessibility_copy() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    for key in (
        "system_dataset_view_settings",
        "article_variant",
        "details_position",
        "previous_image",
        "next_image",
        "previous_row",
        "next_row",
        "open_article",
        "article_records",
    ):
        assert f"'{key}'" in sql
        for locale in ("en", "fi", "zh-CN", "zh-TW", "zh-HK"):
            assert f"('{key}', '{locale}'" in sql


def test_cleanup_follower_removes_table_without_claiming_a_new_db_release() -> None:
    sql = CLEANUP_MIGRATION.read_text(encoding="utf-8")

    assert "VERSION_DB: 9.2.0" in sql
    assert (
        "VERSION_DB_OWNER: 20260819000003_record_dataset_media_db_release.sql"
        in sql
    )
    assert "DROP TABLE IF EXISTS public.system_dataset_view_settings" in sql
    assert "DELETE FROM public.system_column_details" in sql
    assert "DELETE FROM public.system_db_tables" in sql
    assert "DROP FUNCTION IF EXISTS public.set_system_dataset_view_settings_updated_timestamp()" in sql
    assert "INSERT INTO public.system_db_version" not in sql


def test_public_bootstrap_omits_superseded_settings_but_keeps_navigation_copy() -> None:
    schema = RUNTIME_SCHEMA.read_text(encoding="utf-8")
    seed = APP_SEED.read_text(encoding="utf-8")
    language_seed = LANGUAGE_SEED.read_text(encoding="utf-8")

    assert "system_dataset_view_settings" not in schema
    assert "system_dataset_view_settings" not in seed
    assert "'article_variant'" not in language_seed
    assert "'details_position'" not in language_seed
    for key in (
        "previous_image",
        "next_image",
        "previous_row",
        "next_row",
        "open_article",
        "article_records",
    ):
        assert f"'{key}'" in language_seed
    assert MIGRATION.is_file()
    assert CLEANUP_MIGRATION.is_file()
