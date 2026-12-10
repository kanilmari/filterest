"""Prove the group ID repair joins fresh bootstrap after its explicit seeds.

Connect the maintained migration, release owner, generated seed and DB snapshot.
Keep actual upgrade/allocator races in the Go runner's disposable-PG regression.
"""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

from test_row_actor_support import cluster

APP = Path(__file__).resolve().parents[2]
BOOTSTRAP = APP / "server_tools/public_bootstrap"
MIGRATION = APP / "server_tools/migrations/20261210000001_complete_user_group_id_generation.sql"
OWNER = MIGRATION.with_name("20261210000009_record_database_release_user_group_ids.sql")


def test_group_allocator_uses_one_post_seed_source_and_release_owner():
    version = (APP / "VERSION_DB").read_text().strip()
    assert tuple(map(int, version.split("."))) >= (9, 13, 19)
    assert "-- VERSION_DB: 9.13.19\n" in MIGRATION.read_text()
    assert f"-- VERSION_DB_OWNER: {OWNER.name}\n" in MIGRATION.read_text()
    assert "INSERT INTO public.system_db_version" not in MIGRATION.read_text()
    assert "SELECT '9.13.19'" in OWNER.read_text()
    seed = (BOOTSTRAP / "seed_data.sql").read_text()
    assert seed.count(MIGRATION.read_text()) == 1
    assert seed.index("INSERT INTO public.system_user_groups") < seed.index(MIGRATION.read_text())
    assert seed.index(MIGRATION.read_text()) < seed.index("DO $filterest_acceptance$")
    assert OWNER.read_text() not in seed
    assert (BOOTSTRAP / "schema.sql").read_bytes() == (
        APP / f"server_tools/versioning/schema_snapshots/db-{version}.sql").read_bytes()
    manifest = json.loads((BOOTSTRAP / "manifest.json").read_text())
    for source in (MIGRATION, OWNER):
        assert source.name in manifest["migration_ledger_baseline"]
        assert manifest["source_files"]["filterest/" + str(source.relative_to(APP.parent))]["sha256"] == \
            hashlib.sha256(source.read_bytes()).hexdigest()


def test_group_allocator_generated_artifacts_are_reproducible():
    result = subprocess.run([sys.executable, str(BOOTSTRAP / "generate_bootstrap.py"),
                             "--snapshot", "--check"], capture_output=True, text=True)
    assert result.returncode == 0, result.stderr


def test_public_bootstrap_allocates_after_all_seeded_group_ids(cluster):
    cluster("CREATE DATABASE group_bootstrap")
    for name in ("schema.sql", "seed_data.sql"):
        cluster((BOOTSTRAP / name).read_text(), "group_bootstrap")
    run = lambda sql: cluster(sql, "group_bootstrap").stdout.strip()
    before = run("SELECT jsonb_agg(to_jsonb(g) ORDER BY id) FROM system_user_groups g")
    maximum = int(run("SELECT max(id) FROM system_user_groups"))
    new_id = int(run("INSERT INTO system_user_groups(name) VALUES('e2e_generated_group') RETURNING id"))
    assert new_id > maximum
    assert run(f"SELECT jsonb_agg(to_jsonb(g) ORDER BY id) FROM system_user_groups g WHERE id <> {new_id}") == before
    assert run("SELECT count(*) FROM system_data_repair_records WHERE migration='user_group_id_generation' AND action='completed'") == "1"
    # This proves schema/default installation, not an authenticated API grant.
    # The unchanged C17 normal-admin HTTP201 proof is a separate release gate.
