"""fast_update_qualification.py: decide whether a release may use --fast.

Connects the updater's --fast refusal with signed release manifests and the
installed/target checkout layout. Refuses unless local rollback is declared and
PostgreSQL, extensions, Docker, Compose and folder layout stay unchanged.
"""
from __future__ import annotations

import argparse
import json
from pathlib import Path
import subprocess
import sys


LAYOUT_PATHS = (
    "compose.yml",
    "app/docker/docker-compose.yml",
    "app/filterest.paths.example",
)
ALLOWED_FAST_EFFECTS = {"schema_only", "reversible_data"}


class QualificationError(Exception):
    """A --fast refusal that names the unmet condition."""


def load_manifest(path: Path) -> dict:
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        raise QualificationError("release manifest could not be read") from error
    if not isinstance(data, dict):
        raise QualificationError("release manifest must be an object")
    return data


def git_show(root: Path, commit: str, relative: str) -> bytes | None:
    result = subprocess.run(
        ["git", "-C", str(root), "show", f"{commit}:{relative}"],
        capture_output=True, check=False,
    )
    if result.returncode != 0:
        return None
    return result.stdout


def qualify(installed: dict, target: dict, root: Path, installed_commit: str, target_commit: str) -> None:
    recovery = target.get("recovery") or {}
    if recovery.get("mode") != "local_rollback_before_reopening":
        raise QualificationError("fast update requires recovery mode local_rollback_before_reopening")
    installed_pg = (installed.get("platform") or {}).get("postgresql")
    target_pg = (target.get("platform") or {}).get("postgresql")
    if installed_pg != target_pg:
        raise QualificationError("fast update refuses a PostgreSQL or extension range change")
    installed_docker = (installed.get("platform") or {}).get("docker")
    target_docker = (target.get("platform") or {}).get("docker")
    if installed_docker != target_docker:
        raise QualificationError("fast update refuses a Docker or Compose requirement change")
    for migration in (target.get("database") or {}).get("migrations") or []:
        if migration.get("data_effect") not in ALLOWED_FAST_EFFECTS:
            raise QualificationError("fast update requires every migration data_effect to be schema_only or reversible_data")
        if migration.get("transaction_policy") != "runner":
            raise QualificationError("fast update requires every migration to use transaction_policy runner")
    for relative in LAYOUT_PATHS:
        before = git_show(root, installed_commit, relative)
        after = git_show(root, target_commit, relative)
        if before != after:
            raise QualificationError("fast update refuses a storage or folder-layout change")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--installed-manifest", required=True)
    parser.add_argument("--target-manifest", required=True)
    parser.add_argument("--root", required=True)
    parser.add_argument("--installed-commit", required=True)
    parser.add_argument("--target-commit", required=True)
    arguments = parser.parse_args()
    try:
        qualify(
            load_manifest(Path(arguments.installed_manifest)),
            load_manifest(Path(arguments.target_manifest)),
            Path(arguments.root),
            arguments.installed_commit,
            arguments.target_commit,
        )
    except QualificationError as error:
        print(f"error: {error}", file=sys.stderr)
        return 1
    print("fast update qualified")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
