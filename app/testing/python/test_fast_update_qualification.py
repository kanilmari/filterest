"""test_fast_update_qualification.py
Prove --fast refuses missing platform blocks and mismatched release identity.
Connect qualification inputs to the updater's fail-closed --fast gate.
Keep a missing PostgreSQL or Docker block from comparing equal as None.
"""
from __future__ import annotations

from pathlib import Path
import json
import subprocess
import sys

import pytest

from server_tools.lib.fast_update_qualification import QualificationError, qualify


def manifest(*, version="8.51.0", commit="a" * 40, docker=True, postgresql=True):
    data = {
        "schema_version": 1,
        "manifest_type": "filterest_release",
        "version": version,
        "release_tag": "v" + version,
        "published_commit": commit,
        "recovery": {"mode": "local_rollback_before_reopening"},
        "platform": {},
        "database": {"migrations": [{
            "data_effect": "schema_only",
            "transaction_policy": "runner",
        }]},
    }
    if postgresql:
        data["platform"]["postgresql"] = {"min_major": 16, "max_major": 16, "extensions": []}
    if docker:
        data["platform"]["docker"] = {"min_engine_version": "24.0.0", "min_compose_version": "2.20.0"}
    return data


def test_qualification_accepts_bound_matching_manifests(tmp_path):
    installed = manifest(version="8.50.0", commit="b" * 40)
    target = manifest()
    qualify(installed, target, tmp_path, "b" * 40, "a" * 40,
            installed_version="8.50.0", target_version="8.51.0", profile="docker")


@pytest.mark.parametrize("missing", ["postgresql", "docker"])
def test_qualification_refuses_missing_platform_blocks(tmp_path, missing):
    installed = manifest(version="8.50.0", commit="b" * 40, docker=missing != "docker", postgresql=missing != "postgresql")
    target = manifest(docker=missing != "docker", postgresql=missing != "postgresql")
    with pytest.raises(QualificationError, match="platform"):
        qualify(installed, target, tmp_path, "b" * 40, "a" * 40,
                installed_version="8.50.0", target_version="8.51.0", profile="docker")


@pytest.mark.parametrize("field,value", [("version", "8.52.0"), ("published_commit", "c" * 40)])
def test_qualification_refuses_mismatched_manifest_identity(tmp_path, field, value):
    installed = manifest(version="8.50.0", commit="b" * 40)
    target = manifest()
    target[field] = value
    if field == "version":
        target["release_tag"] = "v" + value
    with pytest.raises(QualificationError, match="version|commit"):
        qualify(installed, target, tmp_path, "b" * 40, "a" * 40,
                installed_version="8.50.0", target_version="8.51.0", profile="docker")


def test_qualification_cli_fails_closed_on_missing_postgresql(tmp_path):
    installed = tmp_path / "installed.json"
    target = tmp_path / "target.json"
    installed.write_text(json.dumps(manifest(version="8.50.0", commit="b" * 40, postgresql=False)))
    target.write_text(json.dumps(manifest(postgresql=False)))
    result = subprocess.run(
        [sys.executable, "-B", str(Path(__file__).resolve().parents[2] / "server_tools/lib/fast_update_qualification.py"),
         "--installed-manifest", str(installed), "--target-manifest", str(target),
         "--root", str(tmp_path), "--installed-commit", "b" * 40, "--target-commit", "a" * 40,
         "--installed-version", "8.50.0", "--target-version", "8.51.0", "--profile", "admin"],
        capture_output=True, text=True,
    )
    assert result.returncode != 0
    assert "platform.postgresql" in result.stderr
