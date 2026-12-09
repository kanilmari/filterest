"""Exercise the real replacement path when extension-owned composite relations differ.

Share the disposable native/Docker-transport fixture with the public recovery
tests; no installed cluster, production packet or personal data is used.
"""
import json

import pytest

from server_tools.lib import database_recovery as recovery
from test_database_recovery_postgres import cluster, site, restore


@pytest.mark.parametrize('site', ['native', 'docker'], indirect=True)
def test_extension_owned_composite_drift_refuses_swap_and_keeps_original(site):
    sql = site['cluster']
    available = sql("SELECT default_version FROM pg_available_extensions WHERE name='pg_trgm'", 'site').stdout.strip()
    if not available:
        pytest.skip('pg_trgm is required for the extension-owned composite regression')
    sql("CREATE EXTENSION pg_trgm; "
        "CREATE TYPE public.extension_composite_probe AS (value integer); "
        "ALTER EXTENSION pg_trgm ADD TYPE public.extension_composite_probe;", 'site')
    before = json.loads(sql(recovery.COUNTS_SQL, 'site').stdout)
    # pg_dump stores CREATE EXTENSION, not this extension member. A default
    # extension with different composite members can therefore change pg_class
    # without any application table going missing. The signed count still wins.
    site['backup']()
    properties = json.loads((site['folder'] / recovery.PROPERTIES).read_text())
    assert properties['counts'] == before
    sql("UPDATE payload SET value='original-must-survive'", 'site')
    result = restore(site)
    assert result.returncode != 0
    assert 'Replacement object counts differ from the authenticated backup' in result.stderr
    assert sql('SELECT value FROM payload', 'site').stdout.strip() == 'original-must-survive'
    assert sql("SELECT count(*) FROM pg_database WHERE datname LIKE 'site_before_restore_%'").stdout.strip() == '0'
    # No swap happened; the original's extension member and connection limit remain.
    assert sql("SELECT count(*) FROM pg_type WHERE typname='extension_composite_probe'", 'site').stdout.strip() == '1'
    assert sql("SELECT datconnlimit FROM pg_database WHERE datname='site'").stdout.strip() == '35'


@pytest.mark.parametrize('site', ['native', 'docker'], indirect=True)
def test_matching_extension_environment_runs_the_real_replacement_and_swap(site):
    sql = site['cluster']
    if not sql("SELECT count(*) FROM pg_available_extensions WHERE name='pg_trgm'", 'site').stdout.strip() == '1':
        pytest.skip('pg_trgm is required for the matching-extension recovery proof')
    sql('CREATE EXTENSION pg_trgm', 'site')
    versions = sql('SELECT jsonb_object_agg(extname,extversion) FROM pg_extension', 'site').stdout.strip()
    before = json.loads(sql(recovery.COUNTS_SQL, 'site').stdout)
    site['backup']()
    sql("UPDATE payload SET value='newer-original'", 'site')
    result = restore(site)
    assert result.returncode == 0, result.stdout + result.stderr
    assert sql('SELECT value FROM payload', 'site').stdout.strip() == 'backup'
    assert sql('SELECT jsonb_object_agg(extname,extversion) FROM pg_extension', 'site').stdout.strip() == versions
    assert json.loads(sql(recovery.COUNTS_SQL, 'site').stdout) == before
    assert sql("SELECT count(*) FROM pg_database WHERE datname LIKE 'site_before_restore_%'").stdout.strip() == '1'
