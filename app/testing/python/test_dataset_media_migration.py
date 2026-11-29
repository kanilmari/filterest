"""Guard the additive dataset-level presentation-media contract.

Bridges the canonical migration, Filterest bootstrap schema, and metadata seed.
Exists so cover and background images survive upgrades and fresh installations.
"""

from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
MIGRATION = ROOT / "server_tools/migrations/20260819000002_add_dataset_media.sql"
RUNTIME_SCHEMA = ROOT / "server_tools/public_bootstrap/source/runtime.schema.sql"
APP_SEED = ROOT / "server_tools/public_bootstrap/source/app_tables.seed.sql"
LANGUAGE_SEED = ROOT / "server_tools/public_bootstrap/source/app_tables.lang_keys.sql"


def test_migration_adds_one_media_row_per_dataset_and_role() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    assert "CREATE TABLE IF NOT EXISTS public.system_dataset_media" in sql
    assert "REFERENCES public.system_db_tables(table_uid) ON DELETE CASCADE" in sql
    assert "CHECK (media_role IN ('cover', 'background'))" in sql
    assert "UNIQUE (table_uid, media_role)" in sql
    assert "CHECK (focal_x BETWEEN 0 AND 1)" in sql
    assert "CHECK (focal_y BETWEEN 0 AND 1)" in sql
    assert "storage_key !~ '(^|/)\\.\\.(/|$)'" in sql


def test_migration_registers_metadata_and_five_locales() -> None:
    sql = MIGRATION.read_text(encoding="utf-8")

    assert "'system_dataset_media'" in sql
    assert "'Dataset-level cover and content-background image registry'" in sql
    assert "'Dataset Media'" in sql
    for locale in ("en", "fi", "zh-CN", "zh-TW", "zh-HK"):
        assert f"('system_dataset_media', '{locale}'" in sql


def test_public_bootstrap_contains_the_same_media_contract() -> None:
    schema = RUNTIME_SCHEMA.read_text(encoding="utf-8")
    seed = APP_SEED.read_text(encoding="utf-8")
    language_seed = LANGUAGE_SEED.read_text(encoding="utf-8")

    assert "CREATE TABLE IF NOT EXISTS public.system_dataset_media" in schema
    assert "idx_system_dataset_media_table_uid" in schema
    assert "update_system_dataset_media_timestamp" in schema
    assert "'system_dataset_media'" in seed
    assert "'system_dataset_media'" in language_seed
