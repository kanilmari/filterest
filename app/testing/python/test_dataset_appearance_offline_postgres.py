"""Proves three-place upgrades and bootstrap in disposable single-user PostgreSQL.
No sockets, credentials or installation database are used. Go owns live races.
The shared migration fixture is also checked by Go's legacy normalizer.
"""
from pathlib import Path
from functools import lru_cache
import hashlib
import json
import os
import subprocess
import sys

import pytest

APP = Path(__file__).resolve().parents[2]
ROOT = APP.parent
BOOTSTRAP = APP / "server_tools/public_bootstrap"
MIGRATIONS = APP / "server_tools/migrations"
SCHEMA = MIGRATIONS / "20261009000060_extend_dataset_appearance_three_places.sql"
BACKFILL = MIGRATIONS / "20261009000061_backfill_dataset_appearance_three_places.sql"
HEADING_ORDER = MIGRATIONS / "20261015000020_add_row_group_heading_order_appearance_field.sql"
# Published 9.6.8/DB9.13.6 is the last package before disclosure defaults.
# Its stored maps match the historical standalone DDL replayed by these proofs.
REPLAY_RELEASE = "46dc0e60152183848821f16fe5bc985957fdb5ae"
REPLAY_PACKAGE_HASHES = {
    "schema.sql": "4ba24c3a7b662908915e262c818580994f830695cb4afcafa81d8d4e04112fb3",
    "seed_data.sql": "1790c44811f9b0c4beb8978001979b753932a5a63517107696d0882bc1daa23e",
    "manifest.json": "c86682288ff0060ec5d51f7a933ce4ba1c2659078925f90ba53f5ae960f92233",
}


@lru_cache(maxsize=1)
def published_replay_package():
    sys.path.insert(0, str(APP))
    from server_tools.versioning.release_contract_v1 import validate_ledger_bytes

    entries = validate_ledger_bytes((APP / "server_tools/versioning/release_ledger.v1.jsonl").read_bytes())
    assert any(entry.record["app_version"] == "9.6.8" and entry.record["maturity"] == "published"
               and entry.record["artifact_type"] == "runtime" and entry.record["channel"] == "stable"
               and entry.record["source"]["commit"] == REPLAY_RELEASE
               and entry.record["database"] == {"min_version": "9.13.6", "target_version": "9.13.6"}
               for entry in entries), "Replay package must be the exact published release"
    package = {}
    for name, digest in REPLAY_PACKAGE_HASHES.items():
        data = subprocess.run(["git", "show", f"{REPLAY_RELEASE}:app/server_tools/public_bootstrap/{name}"],
                              cwd=ROOT, capture_output=True, check=True).stdout
        assert hashlib.sha256(data).hexdigest() == digest, name
        package[name] = data.decode("utf-8")
    manifest = json.loads(package["manifest.json"])
    assert (manifest["app_version"], manifest["db_version"]) == ("9.6.8", "9.13.6")
    return package


@pytest.fixture
def offline_postgres(tmp_path):
    if os.environ.get("FILTEREST_TEST_DISPOSABLE_POSTGRES") != "1":
        pytest.skip("set FILTEREST_TEST_DISPOSABLE_POSTGRES=1 for isolated PostgreSQL checks")
    binary = Path(os.environ.get("PG_TEST_BIN", "/usr/lib/postgresql/16/bin"))
    if not (binary / "initdb").is_file():
        pytest.skip("PostgreSQL test binaries unavailable")
    data = tmp_path / "postgres"
    initialized = subprocess.run([str(binary / "initdb"), "-D", str(data), "-A", "trust", "-U", "fixture_owner",
                                  "--no-locale", "--encoding=UTF8"], capture_output=True, text=True)
    assert initialized.returncode == 0, initialized.stderr

    def run(sql, expected_error=None):
        source = sql.replace(";\n\n", ";\n \n")
        result = subprocess.run([str(binary / "postgres"), "--single", "-j", "-D", str(data),
                                 "-c", "exit_on_error=true", "postgres"],
                                input=source, text=True, capture_output=True)
        diagnostic = result.stderr.split("STATEMENT:", 1)[0]
        if expected_error:
            assert result.returncode != 0 and expected_error in diagnostic, diagnostic
        else:
            assert result.returncode == 0, diagnostic
        return result

    return run


def source_before_cutover(name):
    return subprocess.run(["git", "show", f"3b7c160:app/server_tools/public_bootstrap/{name}"],
                          cwd=ROOT, capture_output=True, text=True, check=True).stdout


def install(run, upgrade=False, replay_release=False):
    assert not (upgrade and replay_release)
    for name in ("schema.sql", "seed_data.sql"):
        run(published_replay_package()[name] if replay_release else
            source_before_cutover(name) if upgrade else (BOOTSTRAP / name).read_text())


def literal(value):
    return "'" + json.dumps(value).replace("'", "''") + "'::jsonb"


def assert_sql(run, condition, message="assertion failed"):
    run(f"DO $p$ BEGIN IF NOT ({condition}) THEN RAISE EXCEPTION '{message}'; END IF; END $p$;")


def test_three_places_fresh_bootstrap_and_lifecycle(offline_postgres):
    run = offline_postgres
    install(run, replay_release=True)
    assert_sql(run, "NOT EXISTS (SELECT 1 FROM app_check_dataset_appearance_storage()) AND "
               "NOT EXISTS (SELECT 1 FROM app_check_dataset_appearance_three_places())")
    assert_sql(run, "(SELECT count(*) FROM system_dataset_appearance)=(SELECT count(*) FROM system_db_tables)")
    # Temp tables do not survive single-user sessions: durable synthetic proof copy.
    run("CREATE TABLE fixture_before AS SELECT * FROM system_dataset_appearance;")
    for _ in range(2):
        run(SCHEMA.read_text())
        run(HEADING_ORDER.read_text())
        run(BACKFILL.read_text())
        assert_sql(run, "NOT EXISTS ((SELECT * FROM fixture_before EXCEPT SELECT * FROM system_dataset_appearance) "
                   "UNION ALL (SELECT * FROM system_dataset_appearance EXCEPT SELECT * FROM fixture_before))", "replay changed revisions")
    run("UPDATE system_db_tables SET table_name='renamed_fixture' WHERE table_name='tiketit';")
    assert_sql(run, "EXISTS(SELECT 1 FROM system_dataset_appearance a JOIN system_db_tables d USING(table_uid) WHERE d.table_name='renamed_fixture')")
    run("DELETE FROM system_db_tables WHERE table_name='renamed_fixture';")
    assert_sql(run, "NOT EXISTS(SELECT 1 FROM system_dataset_appearance a LEFT JOIN system_db_tables d USING(table_uid) WHERE d.table_uid IS NULL)")


def test_current_bootstrap_three_places_canonical_storage_and_lifecycle(offline_postgres):
    """Keep present-day fresh coverage separate from historical standalone DDL."""
    run = offline_postgres
    install(run)
    canonical = (
        "NOT EXISTS(SELECT 1 FROM app_check_dataset_appearance_storage()) AND "
        "NOT EXISTS(SELECT 1 FROM app_check_dataset_appearance_three_places()) AND "
        "NOT EXISTS(SELECT 1 FROM app_check_disclosure_appearance_defaults()) AND "
        "EXISTS(SELECT 1 FROM system_config WHERE key='dataset_cover_theme_config' "
        "AND app_valid_dataset_appearance_v2(json_value->'site_values','site_only',true) "
        "AND app_valid_dataset_appearance_v2(json_value->'defaults','site_default',true) "
        "AND NOT (json_value->'site_values' ? 'shared.row_group_heading_order') "
        "AND NOT (json_value->'defaults' ? 'shared.row_article_default_presentation'))"
    )
    assert_sql(run, canonical)
    assert_sql(run, "(SELECT count(*) FROM system_dataset_appearance)=(SELECT count(*) FROM system_db_tables) "
               "AND NOT EXISTS(SELECT 1 FROM system_db_tables d LEFT JOIN system_dataset_appearance a USING(table_uid) "
               "WHERE a.table_uid IS NULL)")
    assert_sql(run, "(SELECT count(*)=1 FROM system_db_tables WHERE table_name='tiketit')")
    run("CREATE TABLE current_lifecycle_uid AS SELECT table_uid FROM system_db_tables WHERE table_name='tiketit';")
    run("UPDATE system_db_tables SET table_name='renamed_current_fixture' WHERE table_name='tiketit';")
    assert_sql(run, "EXISTS(SELECT 1 FROM system_dataset_appearance a JOIN system_db_tables d USING(table_uid) "
               "JOIN current_lifecycle_uid expected USING(table_uid) WHERE d.table_name='renamed_current_fixture')")
    assert_sql(run, canonical)
    run("DELETE FROM system_db_tables WHERE table_name='renamed_current_fixture';")
    assert_sql(run, "NOT EXISTS(SELECT 1 FROM system_dataset_appearance a JOIN current_lifecycle_uid expected USING(table_uid)) "
               "AND NOT EXISTS(SELECT 1 FROM system_dataset_appearance a LEFT JOIN system_db_tables d USING(table_uid) "
               "WHERE d.table_uid IS NULL)")
    assert_sql(run, canonical)


CASES = json.loads((APP / "testing/shared_contracts/dataset_appearance_migration_v2.json").read_text())["cases"]


@pytest.mark.parametrize("case", CASES, ids=lambda case: case["name"])
def test_three_places_upgrade_normalization_preservation_revisions_and_replay(offline_postgres, case):
    run = offline_postgres
    install(run, upgrade=True)
    if case["raw"] is not None:
        run("INSERT INTO system_config(key,json_value,updated) VALUES('dataset_cover_theme_config'," + literal(case["raw"]) + ",'2020-01-01');")
    run("INSERT INTO system_dataset_appearance(table_uid,overrides,revision) SELECT table_uid,"
        "'{\"shared.card_style_variant\":\"modern\",\"shared.card_detail_columns\":2}',7 FROM system_db_tables WHERE table_name='tiketit';")
    run(SCHEMA.read_text())
    run(BACKFILL.read_text())
    run(HEADING_ORDER.read_text())
    defaults = "(SELECT jsonb_object_agg(key,value->'default') FROM jsonb_each(app_dataset_appearance_v2_rules()))"
    expected = f"({defaults} || {literal(case['normalized'])})"
    assert_sql(run, "NOT EXISTS(SELECT 1 FROM system_dataset_appearance a JOIN system_config c ON c.key='dataset_cover_theme_config' "
               f"WHERE a.tab_values||jsonb_build_object('shared.row_group_heading_order','manual')||(c.json_value->'site_values')||(c.json_value->'defaults')||a.overrides IS DISTINCT FROM {expected}||a.overrides)", "visual value changed")
    assert_sql(run, "EXISTS(SELECT 1 FROM system_dataset_appearance a JOIN system_db_tables d USING(table_uid) "
               "WHERE d.table_name='tiketit' AND revision=8 AND overrides='{\"shared.card_style_variant\":\"modern\",\"shared.card_detail_columns\":2}')")
    assert_sql(run, "NOT EXISTS(SELECT 1 FROM system_dataset_appearance a JOIN system_db_tables d USING(table_uid) WHERE d.table_name<>'tiketit' AND revision<>1)")
    assert_sql(run, "(SELECT updated>'2020-01-01' FROM system_config WHERE key='dataset_cover_theme_config') AND "
               "NOT EXISTS(SELECT 1 FROM app_check_dataset_appearance_three_places())")
    run("CREATE TABLE fixture_before AS SELECT * FROM system_dataset_appearance; CREATE TABLE site_before AS SELECT * FROM system_config WHERE key='dataset_cover_theme_config';")
    for _ in range(2):
        run(SCHEMA.read_text())
        run(HEADING_ORDER.read_text())
        run(BACKFILL.read_text())
    assert_sql(run, "NOT EXISTS(SELECT * FROM fixture_before EXCEPT SELECT * FROM system_dataset_appearance) AND "
               "NOT EXISTS(SELECT * FROM site_before EXCEPT SELECT * FROM system_config WHERE key='dataset_cover_theme_config')", "replay changed values or revisions")


def test_three_places_upgrade_preflight_rollback(offline_postgres):
    run = offline_postgres
    install(run, upgrade=True)
    run("INSERT INTO system_dataset_appearance(table_uid,overrides,revision) SELECT table_uid,'{\"light.image_blur\":0}',7 FROM system_db_tables WHERE table_name='tiketit';")
    run(SCHEMA.read_text())
    run(HEADING_ORDER.read_text())
    run(BACKFILL.read_text(), "preflight refused")
    assert_sql(run, "EXISTS(SELECT 1 FROM system_dataset_appearance WHERE schema_version=1 AND revision=7 AND overrides='{\"light.image_blur\":0}') AND "
               "NOT EXISTS(SELECT 1 FROM system_data_repair_records WHERE migration='dataset_appearance_three_place_backfill')", "failed migration changed data")
    assert_sql(run, "NOT EXISTS(SELECT 1 FROM system_config WHERE key='dataset_cover_theme_config')")


@pytest.mark.parametrize("fault", ["marker", "tab", "constraint", "site"])
def test_three_places_bootstrap_final_checks_refuse_corruption(offline_postgres, fault):
    run = offline_postgres
    run((BOOTSTRAP / "schema.sql").read_text())
    if fault == "marker":
        run("DELETE FROM system_data_repair_records WHERE migration='dataset_appearance_three_place_schema';")
    elif fault == "tab":
        run("ALTER TABLE system_dataset_appearance DROP CONSTRAINT ck_system_dataset_appearance_tab_values; ALTER TABLE system_dataset_appearance DROP COLUMN tab_values;")
    elif fault == "constraint":
        run("ALTER TABLE system_dataset_appearance DROP CONSTRAINT ck_system_dataset_appearance_no_null;")
    else:
        # Invalid site JSON is converted using the same legacy normalization on fresh bootstrap.
        # Corrupt after the backfill and before its acceptance block instead.
        sql = (BOOTSTRAP / "seed_data.sql").read_text()
        sql = sql.replace("DO $filterest_acceptance$", "UPDATE system_config SET json_value=json_value||'{\"cover\":true}' WHERE key='dataset_cover_theme_config';\nDO $filterest_acceptance$")
        run(sql, "bootstrap import failed its final checks")
        return
    run((BOOTSTRAP / "seed_data.sql").read_text(), "missing completion markers" if fault == "marker" else "appearance")
    assert_sql(run, "NOT EXISTS(SELECT 1 FROM system_schema_migrations) AND NOT EXISTS(SELECT 1 FROM system_db_version)")


def test_heading_order_rules_upgrade_without_backfill_and_replay(offline_postgres):
    """Native proof: additive rules preserve stored bytes/revisions and validate both choices."""
    run = offline_postgres
    install(run, replay_release=True)
    # Model a pre-field site without touching the installation database.
    run("UPDATE system_config SET json_value=jsonb_set(json_value,'{site_values}',"
        "(json_value->'site_values')-'shared.row_group_heading_order') WHERE key='dataset_cover_theme_config';")
    run(SCHEMA.read_text())
    run("DELETE FROM system_data_repair_records WHERE migration='row_group_heading_order_appearance_field';")
    run("CREATE TABLE heading_order_site_before AS SELECT * FROM system_config WHERE key='dataset_cover_theme_config';")
    run("CREATE TABLE heading_order_tabs_before AS SELECT * FROM system_dataset_appearance;")
    for _ in range(2):
        run(HEADING_ORDER.read_text())
        assert_sql(run, "NOT EXISTS(SELECT * FROM heading_order_site_before EXCEPT SELECT * FROM system_config "
                   "WHERE key='dataset_cover_theme_config') AND NOT EXISTS(SELECT * FROM heading_order_tabs_before "
                   "EXCEPT SELECT * FROM system_dataset_appearance)", "heading order backfilled data or changed revisions")
        assert_sql(run, "NOT EXISTS(SELECT 1 FROM app_check_dataset_appearance_three_places())")
    rule = json.loads((APP / "frontend/shared/dataset_appearance/definition.json").read_text())["shared_fields"]["row_group_heading_order"]
    assert_sql(run, "app_dataset_appearance_v2_rules()->'shared.row_group_heading_order'=" + literal(rule))
    site = "(SELECT json_value->'site_values' FROM system_config WHERE key='dataset_cover_theme_config')"
    assert_sql(run, f"app_valid_dataset_appearance_v2({site},'site_only',true)")
    assert_sql(run, f"app_valid_dataset_appearance_v2({site}||" + literal({"shared.row_group_heading_order": "result_count"}) + ",'site_only',true)")
    for value in ("manual", "result_count", None, True, 7, "count", ""):
        condition = "app_valid_dataset_appearance_v2(" + literal({"shared.row_group_heading_order": value}) + ",'site_only',false)"
        assert_sql(run, condition if value in ("manual", "result_count") else "NOT " + condition)
    assert_sql(run, "(SELECT count(*)=1 FROM system_data_repair_records "
               "WHERE migration='row_group_heading_order_appearance_field' AND action='completed')")


def test_heading_order_storage_canonicalizes_fresh_bootstrap_and_replay(offline_postgres):
    """Fresh bootstrap/replay omit manual; Go proves all revision-protected saves."""
    run = offline_postgres
    install(run, replay_release=True)
    site = "(SELECT json_value->'site_values' FROM system_config WHERE key='dataset_cover_theme_config')"
    assert_sql(run, f"NOT ({site} ? 'shared.row_group_heading_order')", "fresh bootstrap stored manual")
    for value in ("result_count", "manual"):
        run("UPDATE system_config SET json_value=jsonb_set(json_value,'{site_values,shared.row_group_heading_order}',"
            + literal(value) + ") WHERE key='dataset_cover_theme_config';")
        run(HEADING_ORDER.read_text())
        if value == "manual":
            assert_sql(run, f"NOT ({site} ? 'shared.row_group_heading_order')", "manual stored a key")
        else:
            assert_sql(run, f"{site}->>'shared.row_group_heading_order'='result_count'")
        assert_sql(run, "NOT EXISTS(SELECT 1 FROM app_check_dataset_appearance_three_places())")

def test_row_presentation_upgrade_and_replay_keep_explicit_table_choices(offline_postgres):
    run = offline_postgres
    install(run, replay_release=True)
    key = 'shared.row_article_default_presentation'
    defaults = "(SELECT json_value->'defaults' FROM system_config WHERE key='dataset_cover_theme_config')"
    assert_sql(run, f"NOT ({defaults} ? '{key}')", "classic must be absent in fresh site storage")
    migration = (MIGRATIONS / '20261105000985_add_row_article_default_presentation.sql').read_text()
    # Restore the previous version's authoritative SQL rules, then apply the new
    # migration to existing settings before creating any row-presentation choice.
    run(HEADING_ORDER.read_text())
    assert_sql(run, f"NOT (app_dataset_appearance_v2_rules() ? '{key}')")
    run("CREATE TABLE site_before_upgrade AS SELECT * FROM system_config WHERE key='dataset_cover_theme_config';")
    run("CREATE TABLE tabs_before_upgrade AS SELECT * FROM system_dataset_appearance;")
    run(migration)
    assert_sql(run, "NOT EXISTS(SELECT * FROM site_before_upgrade EXCEPT SELECT * FROM system_config) AND "
               "NOT EXISTS(SELECT * FROM tabs_before_upgrade EXCEPT SELECT * FROM system_dataset_appearance)")
    assert_sql(run, f"app_dataset_appearance_v2_rules()->'{key}'->>'default'='article_view'")
    assert_sql(run, "(SELECT count(*)=2 FROM system_lang_keys WHERE lang_key IN "
               "('row_article_default_presentation','row_presentation_use_default') "
               "AND fi<>'' AND en<>'' AND ch<>'' AND yue<>'')")
    run("UPDATE system_dataset_appearance SET overrides=" + literal({key: 'article_view'}) +
        " WHERE table_uid=(SELECT table_uid FROM system_db_tables WHERE table_name='tiketit');")
    before = "SELECT table_uid,revision,overrides FROM system_dataset_appearance"
    run("CREATE TABLE row_open_before AS " + before + ";")
    run("UPDATE system_config SET json_value=jsonb_set(json_value,'{defaults," + key +
        "}'," + literal("image_first_page_view") + ") WHERE key='dataset_cover_theme_config';")
    for _ in range(2):
        run(migration)
        assert_sql(run, "NOT EXISTS(SELECT * FROM row_open_before EXCEPT " + before + ") AND NOT EXISTS(" +
                   before + " EXCEPT SELECT * FROM row_open_before)")
        assert_sql(run, f"{defaults}->>'{key}'='image_first_page_view'")
        assert_sql(run, f"app_valid_dataset_appearance_v2({defaults}-'{key}','site_default',true)")
        assert_sql(run, f"NOT app_valid_dataset_appearance_v2(({defaults}-'{key}')-'shared.card_image_width','site_default',true)")
        assert_sql(run, f"NOT app_valid_dataset_appearance_v2({defaults} || " + literal({key: None}) +
                   ",'site_default',true)")
        assert_sql(run, "NOT EXISTS(SELECT 1 FROM app_check_dataset_appearance_three_places())")
