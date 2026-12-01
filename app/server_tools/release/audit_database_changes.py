#!/usr/bin/env python3
"""Refuse a release whose database changes were not reviewed and executed.

Release checks used to read files only, so a red test could not stop a release:
a migration changed a reviewed privileged function and shipped for two weeks.
This check runs, on every release:

1. the review tests that compare the reviewed functions and tables with the
   newest migrations; they need no database;
2. every migration the release contains, on a private copy of the previous
   published release's database, with the real migration runner. It needs no
   test that names the migration. The functions it leaves behind, and those in
   the release's own installation package, must pass the same review the
   running application applies.

It deliberately leaves out the slow tests that name single migrations: they take
minutes, and a release gate that slow gets bypassed. Both parts together take
about 10 seconds with warm caches, or 30 on a busy machine.

"The release contains" is measured from the last published release in the
release ledger, never from the last commit, so merges and commit order cannot
hide a migration. A migration that was already published must not change or
disappear, because installations that ran it would never run it again.

Needs Git history back to that release, Go, and the PostgreSQL server programs
the disposable test clusters use. A test that is missing, skipped or unable to
start counts as a failure: "could not check" is never "checked and fine".
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile

APP_ROOT = Path(__file__).resolve().parents[2]
if str(APP_ROOT) not in sys.path:
    sys.path.insert(0, str(APP_ROOT))
from server_tools.public_slice_export.generate_third_party_notices import standalone_go_environment
from server_tools.versioning.release_contract_v1 import read_and_validate_ledger

DEFAULT_TARGET = APP_ROOT.parent
MIGRATIONS = "app/server_tools/migrations"
BOOTSTRAP = "app/server_tools/public_bootstrap"
LEDGER = "app/server_tools/versioning/release_ledger.v1.jsonl"
POSTGRES = "FILTEREST_TEST_DISPOSABLE_POSTGRES"
REVIEW_PACKAGE = "./backend/core_components/runtime_grants"
UPGRADE_TEST = "TestReleaseMigrationsUpgradePublishedDatabasePostgres"
PACKAGE_TEST = "TestReleasePackageFunctionsPassTheirReviewPostgres"
# The whole package runs. These names must be among the passed tests, so renaming
# or removing one stops the release instead of quietly running fewer checks.
REVIEW_TESTS = (
    "TestArticleFunctionReviewMatchesMigrations",
    "TestBootstrapAndMigrationTablesAreClassified",
    "TestNamespaceFunctionReviewMatchesMigration",
    "TestProductTriggerBodiesHaveReviewedFingerprints",
    "TestReviewedAccountHelperMatchesMigration",
    "TestReviewedDefinerBodiesMatchNewestMigrations",
    "TestReviewedDefinerSearchPathIsPinned",
)


class DatabaseChangeError(ValueError):
    """The release's database changes are not proved, or could not be checked."""


@dataclass(frozen=True)
class Baseline:
    """The published release that installations upgrade from."""

    version: str
    database: str
    commit: str


def git(root: Path, *arguments: str) -> bytes:
    result = subprocess.run(["git", "-C", str(root), *arguments], capture_output=True, check=False)
    if result.returncode != 0:
        raise DatabaseChangeError(f"git {arguments[0]} failed: {result.stderr.decode(errors='replace').strip()}")
    return result.stdout


def published_baseline(root: Path) -> Baseline:
    """Find the release before the one this checkout would ship.

    A published ledger row names the candidate commit C it was promoted from; the
    final commit P follows C directly. On C or P the checkout is that release
    itself, so the baseline is the release before it. Anywhere later, it is the
    baseline. Tags are not needed, and the tree of C already has every migration.
    """
    published = [entry.record for entry in read_and_validate_ledger(root / LEDGER)
                 if entry.record["maturity"] == "published"]
    current = (root / "app/VERSION_APP").read_text().strip()
    if published and published[-1]["app_version"] == current:
        lineage = git(root, "rev-list", "--parents", "--max-count=1", "HEAD").decode().split()
        if published[-1]["source"]["commit"] in lineage[:2]:
            published = [record for record in published if record["app_version"] != current]
    if not published:
        raise DatabaseChangeError("the release ledger has no earlier published release to compare with")
    record = published[-1]
    commit = record["source"]["commit"]
    if subprocess.run(["git", "-C", str(root), "merge-base", "--is-ancestor", commit, "HEAD"],
                      capture_output=True, check=False).returncode != 0:
        raise DatabaseChangeError(
            f"published release {record['app_version']} ({commit}) is not in this checkout's history; "
            "fetch the full history before checking a release")
    database = git(root, "show", f"{commit}:app/VERSION_DB").decode().strip()
    if database != record["database"]["target_version"]:
        raise DatabaseChangeError(
            f"release {record['app_version']} records database {record['database']['target_version']}, "
            f"but its source has {database}")
    return Baseline(record["app_version"], database, commit)


def release_migrations(root: Path, baseline: Baseline) -> list[str]:
    """List the new migrations and refuse any change to an already published one."""
    published = {}
    for entry in git(root, "ls-tree", "-z", baseline.commit, MIGRATIONS + "/").split(b"\0"):
        if entry:
            metadata, path = entry.decode().split("\t", 1)
            if path.endswith(".sql"):
                published[Path(path).name] = metadata.split()[2]
    current = {path.name: path.read_bytes() for path in (root / MIGRATIONS).glob("*.sql")}
    rewritten = sorted(
        name for name, object_id in published.items()
        if name not in current
        or hashlib.sha1(b"blob %d\0" % len(current[name]) + current[name]).hexdigest() != object_id)
    if rewritten:
        raise DatabaseChangeError(
            f"migrations already published in {baseline.version} were changed or removed; installations that ran "
            "them will never run the new text, so add a new migration instead: " + ", ".join(rewritten))
    return sorted(set(current) - set(published))


def isolated_environment(root: Path, *, postgres: bool) -> dict[str, str]:
    """Isolate the tests from any database the calling shell is configured for."""
    environment = {name: value for name, value in standalone_go_environment().items()
                   if name == "PG_TEST_BIN" or not name.startswith(("PG", "DB_", "FILTEREST_RELEASE_"))}
    environment["GOFLAGS"] = "-mod=readonly"
    environment.setdefault("GOMODCACHE", str(root / "data/runtime/go/module-cache"))
    environment.setdefault("GOCACHE", str(root / "data/runtime/go/build-cache"))
    environment.pop(POSTGRES, None)
    if postgres:
        environment[POSTGRES] = "1"
    return environment


def run_go(root: Path, label: str, arguments: list[str], environment: dict[str, str],
           required: set[tuple[str, str]], *, skips_allowed: bool = False) -> int:
    """Run Go tests and require the named (package, test) pairs to have passed."""
    try:
        result = subprocess.run(["go", "test", "-json", "-count=1", "-timeout=30m", *arguments],
                                cwd=root / "app", env=environment, capture_output=True, text=True, check=False)
    except OSError as error:
        raise DatabaseChangeError(f"{label}: Go could not be started: {error}") from error
    outcomes: dict[tuple[str, str], str] = {}
    output: dict[tuple[str, str], list[str]] = {}
    build: list[str] = []
    for line in result.stdout.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            continue
        key = (event.get("Package", ""), event.get("Test", "").split("/")[0])
        if event.get("Action") == "build-output":
            build.append(event.get("Output", ""))
        elif event.get("Action") == "output":
            output.setdefault(key, []).append(event.get("Output", ""))
        elif event.get("Action") in {"pass", "fail", "skip"} and "/" not in event.get("Test", ""):
            outcomes[key] = event["Action"]
    failed = sorted(key for key, outcome in outcomes.items() if outcome == "fail")
    if result.returncode != 0 or failed:
        detail = "".join(build + [text for key in failed for text in output.get(key, [])])
        detail = detail or result.stderr or result.stdout
        raise DatabaseChangeError(f"{label} failed:\n{detail.strip()[-6000:]}")
    passed = {key for key, outcome in outcomes.items() if key[1] and outcome == "pass"}
    skipped = {key for key, outcome in outcomes.items() if key[1] and outcome == "skip"}
    missing = {name for package, name in required
               if not any(name == ran and reported.endswith(package.removeprefix("./")) for reported, ran in passed)}
    if not skips_allowed:
        missing |= {name for _, name in skipped}
    if missing:
        raise DatabaseChangeError(f"{label} did not run: " + ", ".join(sorted(missing)))
    return len(passed)


def run_review_tests(root: Path) -> int:
    """PostgreSQL tests of the package skip here; the named review tests may not."""
    return run_go(root, "reviewed database functions", [REVIEW_PACKAGE], isolated_environment(root, postgres=False),
                  {(REVIEW_PACKAGE, name) for name in REVIEW_TESTS}, skips_allowed=True)


def run_release_upgrade(root: Path, baseline: Baseline, migrations: list[str]) -> None:
    """Upgrade the previous published package, and load the new one, in private clusters."""
    with tempfile.TemporaryDirectory(prefix="filterest-release-baseline-") as directory:
        for name in ("schema.sql", "seed_data.sql"):
            (Path(directory) / name).write_bytes(git(root, "show", f"{baseline.commit}:{BOOTSTRAP}/{name}"))
        (Path(directory) / "release.json").write_text(json.dumps({
            "base_database": baseline.database, "migrations": migrations,
            "database": (root / "app/VERSION_DB").read_text().strip()}))
        environment = isolated_environment(root, postgres=True)
        environment["FILTEREST_RELEASE_BASELINE"] = directory
        run_go(root, f"upgrade from published {baseline.version}",
               ["-run", f"^({UPGRADE_TEST}|{PACKAGE_TEST})$", REVIEW_PACKAGE], environment,
               {(REVIEW_PACKAGE, UPGRADE_TEST), (REVIEW_PACKAGE, PACKAGE_TEST)})


def audit(root: Path) -> str:
    baseline = published_baseline(root)
    migrations = release_migrations(root, baseline)
    reviewed = run_review_tests(root)
    run_release_upgrade(root, baseline, migrations)
    database = (root / "app/VERSION_DB").read_text().strip()
    return (f"Database changes OK: {len(migrations)} migrations since published {baseline.version} upgraded database "
            f"{baseline.database} to {database}; {reviewed} review tests passed.")


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--target", type=Path, default=DEFAULT_TARGET,
                        help="Filterest checkout to check (default: the one this tool belongs to)")
    args = parser.parse_args(argv)
    try:
        print(audit(args.target.resolve()))
    except (OSError, ValueError) as error:
        print(f"Database changes are not proved: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
