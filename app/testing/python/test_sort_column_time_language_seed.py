"""test_sort_column_time_language_seed.py
Check the approved time labels and migration ownership without a database.
Connect the upgrade SQL with the public bootstrap and its migration ledger.
Protect existing site copy and the previously shipped default action seed.
"""
import hashlib
import re
from pathlib import Path

from bootstrap_contract_assertions import assert_bootstrap_baseline

APP = Path(__file__).resolve().parents[2]
MIGRATIONS = APP / "server_tools/migrations"
SEED = MIGRATIONS / "20261227000102_seed_sort_column_time_language_keys.sql"
OWNER = "20261227000109_record_database_release_sort_default_unset.sql"
PREVIOUS = MIGRATIONS / "20261227000101_seed_sort_default_unset_language_keys.sql"
SQL = SEED.read_text()


def test_time_seed_release_and_bootstrap():
    assert "-- VERSION_DB: 9.13.26" in SQL
    assert f"-- VERSION_DB_OWNER: {OWNER}" in SQL
    assert PREVIOUS.name < SEED.name < OWNER and (MIGRATIONS / OWNER).is_file()
    assert "system_db_version" not in SQL
    original = PREVIOUS.read_bytes()
    blob = f"blob {len(original)}\0".encode() + original
    assert hashlib.sha1(blob).hexdigest() == "ee09b7c398da48272ba84a6defe1903fef59f66d"
    bootstrap = APP / "server_tools/public_bootstrap"
    generator = (bootstrap / "generate_bootstrap.py").read_text()
    seeds = generator.split("language_seed_migrations", 1)[1].split("setting_seed_migrations", 1)[0]
    assert seeds.index(PREVIOUS.name) < seeds.index(SEED.name)
    snapshot = (bootstrap / "seed_data.sql").read_text()
    assert SQL in snapshot
    assert_bootstrap_baseline(snapshot, SEED)


def test_two_templates_and_locale_mapping():
    values = SQL.split("AS (VALUES", 1)[1].split("), written", 1)[0]
    assert re.findall(r"'([^']+)'", values) == [
        "sort_column_newest_first", "{column}, uusimmat ensin", "{column}, newest first",
        "{column}，最新优先", "{column}，最新優先", "{column}，最新先",
        "sort_column_oldest_first", "{column}, vanhimmat ensin", "{column}, oldest first",
        "{column}，最旧优先", "{column}，最舊優先", "{column}，最舊先",
    ]
    assert re.findall(r"\('([\w-]+)', ([\w.]+)\)", SQL) == [
        ("fi", "s.fi"), ("en", "s.en"), ("ch", "s.ch"), ("yue", "s.yue"),
        ("zh-CN", "s.ch"), ("zh-TW", "copy.tw"), ("zh-HK", "s.yue"),
    ]


def test_only_blank_or_canonical_english_values_are_repaired():
    assert "creation_spec" in SQL and "WHERE NOT EXISTS" in SQL
    normalized = re.sub(" +", " ", " ".join(SQL.splitlines()))
    for language in ("fi", "en", "ch", "yue"):
        blank = rf"NULLIF(btrim(existing.{language}, E' \t\n\r\f' || chr(11)), '') IS NULL"
        condition = blank
        if language != "en":
            condition += f' OR existing.{language} COLLATE "C" = copy.en COLLATE "C"'
        assert f"CASE WHEN {condition} THEN copy.{language} ELSE existing.{language} END" in normalized
    update = SQL.split("DO UPDATE", 1)[1]
    assert r"WHERE NULLIF(btrim(existing.translation, E' \t\n\r\f' || chr(11)), '') IS NULL" in update
    assert """OR (existing.language_code <> 'en' AND existing.translation COLLATE "C" = (""" in update
    assert "SELECT copy.en FROM copy JOIN served USING (lang_key)" in update
    assert "existing.translation IS DISTINCT FROM EXCLUDED.translation" in update
