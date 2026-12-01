"""Keep the release check that proves a release's database changes fail closed.

Bridges small Git fixtures and a stand-in Go command with the real check. Exists
so a wrong comparison point, or a test that never ran, cannot approve a release.
"""

from __future__ import annotations

import json
import os
from pathlib import Path
import re
import subprocess
from types import SimpleNamespace

import pytest

from server_tools.release import audit_database_changes as audit


APP = Path(__file__).resolve().parents[2]
PACKAGE = "easelect/backend/core_components/runtime_grants"
OLD, NEW = "20990101000001_old.sql", "20990102000001_new.sql"


def git(root: Path, *arguments: str) -> str:
    identity = ("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid")
    return subprocess.run(["git", "-C", str(root), *identity, *arguments],
                          check=True, capture_output=True, text=True).stdout.strip()


def write(root: Path, relative: str, content: str) -> None:
    (root / relative).parent.mkdir(parents=True, exist_ok=True)
    (root / relative).write_text(content)


def commit(root: Path, message: str) -> str:
    git(root, "add", "-A")
    git(root, "commit", "-qm", message, "--allow-empty")
    return git(root, "rev-parse", "HEAD")


@pytest.fixture
def release(tmp_path, monkeypatch):
    """One published release 1.0.0 (S, C, P) with ledger rows the test can extend."""
    root = tmp_path / "checkout"
    root.mkdir()
    git(root, "init", "-q", "-b", "main")
    write(root, "app/VERSION_APP", "0.9.0\n")
    write(root, "app/VERSION_DB", "9.0.0\n")
    write(root, f"{audit.MIGRATIONS}/{OLD}", "SELECT 1;\n")
    for name in ("schema.sql", "seed_data.sql"):
        write(root, f"{audit.BOOTSTRAP}/{name}", f"-- published {name}\n")
    records: list[dict] = []
    monkeypatch.setattr(audit, "read_and_validate_ledger",
                        lambda path: [SimpleNamespace(record=record) for record in records])

    def publish(version: str, commit_id: str, database: str, maturity: str = "published") -> None:
        records.append({"maturity": maturity, "app_version": version, "source": {"commit": commit_id},
                        "database": {"target_version": database}})

    def ship(version: str) -> tuple[str, str, str]:
        source = commit(root, f"source {version}")
        write(root, "app/VERSION_APP", version + "\n")
        candidate = commit(root, f"candidate {version}")
        database = (root / "app/VERSION_DB").read_text().strip()
        publish(version, source, database, "candidate")
        publish(version, candidate, database)
        return source, candidate, commit(root, f"final {version}")

    first = ship("1.0.0")
    return SimpleNamespace(root=root, records=records, publish=publish, ship=ship, first=first)


def baseline(release) -> tuple[str, str]:
    found = audit.published_baseline(release.root)
    return found.version, found.commit


def test_baseline_is_the_last_published_release_in_every_release_phase(release):
    commit(release.root, "work")
    assert baseline(release) == ("1.0.0", release.first[1])
    source, candidate, final = release.ship("1.1.0")
    # The release being built compares with the one installations have now.
    git(release.root, "checkout", "-q", candidate)
    assert baseline(release) == ("1.0.0", release.first[1])
    git(release.root, "checkout", "-q", final)
    assert baseline(release) == ("1.0.0", release.first[1])
    # Ordinary work after it compares with it, however many commits later.
    git(release.root, "checkout", "-q", "main")
    for _ in range(3):
        commit(release.root, "work")
    assert baseline(release) == ("1.1.0", candidate)
    # A prepared but unpublished candidate does not move the comparison point.
    release.publish("1.2.0", commit(release.root, "source 1.2.0"), "9.0.0", "candidate")
    write(release.root, "app/VERSION_APP", "1.2.0\n")
    commit(release.root, "candidate 1.2.0")
    assert baseline(release) == ("1.1.0", candidate)


@pytest.mark.parametrize("break_history, message", [
    (lambda release: release.records.clear(), "no earlier published release"),
    (lambda release: release.publish("1.1.0", "f" * 40, "9.0.0"), "fetch the full history"),
    (lambda release: release.publish("1.1.0", release.first[1], "9.9.9"), "records database 9.9.9"),
])
def test_unusable_comparison_point_stops_the_release(release, break_history, message):
    commit(release.root, "work")
    break_history(release)
    with pytest.raises(audit.DatabaseChangeError, match=message):
        audit.published_baseline(release.root)


def test_a_release_contains_migrations_from_every_commit_and_merge(release):
    git(release.root, "checkout", "-qb", "side")
    write(release.root, f"{audit.MIGRATIONS}/{NEW}", "SELECT 2;\n")
    commit(release.root, "side migration")
    git(release.root, "checkout", "-q", "main")
    commit(release.root, "work")
    git(release.root, "merge", "-q", "--no-ff", "-m", "merge", "side")
    commit(release.root, "unrelated last commit")
    found = audit.published_baseline(release.root)
    assert audit.release_migrations(release.root, found) == [NEW]


@pytest.mark.parametrize("change", ["edited", "removed"])
def test_a_published_migration_cannot_change(release, change):
    path = release.root / audit.MIGRATIONS / OLD
    path.unlink() if change == "removed" else path.write_text("SELECT 3;\n")
    commit(release.root, change)
    with pytest.raises(audit.DatabaseChangeError, match=f"changed or removed.*{OLD}"):
        audit.release_migrations(release.root, audit.published_baseline(release.root))


@pytest.fixture
def stand_in_go(tmp_path, monkeypatch):
    """Put a Go command on PATH that records its call and reports chosen outcomes."""
    directory = tmp_path / "bin"
    directory.mkdir()
    calls = tmp_path / "calls.jsonl"

    def report(outcomes: dict[str, str], *, status: int = 0, package: str = PACKAGE, extra: str = "") -> Path:
        events = [{"Action": action, "Package": package, "Test": name} for name, action in outcomes.items()]
        body = "\n".join([*(json.dumps(event) for event in events), extra])
        (directory / "go").write_text(
            "#!/usr/bin/env python3\nimport json, os, pathlib, sys\n"
            "keep = ('PG', 'DB_', 'FILTEREST_', 'GO')\n"
            "baseline = os.environ.get('FILTEREST_RELEASE_BASELINE')\n"
            "files = {p.name: p.read_text() for p in pathlib.Path(baseline).iterdir()} if baseline else {}\n"
            f"open({str(calls)!r}, 'a').write(json.dumps([sys.argv[1:], files,"
            " {k: v for k, v in os.environ.items() if k.startswith(keep)}]) + '\\n')\n"
            f"print({body!r})\nraise SystemExit({status})\n")
        (directory / "go").chmod(0o755)
        return calls

    monkeypatch.setenv("PATH", f"{directory}{os.pathsep}{os.environ['PATH']}")
    return report


def call(calls: Path) -> list:
    return [json.loads(line) for line in calls.read_text().splitlines()][-1]


def test_review_tests_run_without_a_database_and_must_all_pass(release, stand_in_go, monkeypatch):
    for name in ("PGHOST", "PGSERVICE", "DB_HOST", "FILTEREST_RELEASE_BASELINE", audit.POSTGRES):
        monkeypatch.setenv(name, "configured")
    passed = {name: "pass" for name in audit.REVIEW_TESTS}
    calls = stand_in_go({**passed, "TestOtherPostgres": "skip"})
    assert audit.run_review_tests(release.root) == len(passed)
    arguments, _, environment = call(calls)
    assert arguments[-1] == audit.REVIEW_PACKAGE and "-run" not in arguments
    assert environment["GOWORK"] == "off" and environment["GOFLAGS"] == "-mod=readonly"
    assert not {"PGHOST", "PGSERVICE", "DB_HOST", "FILTEREST_RELEASE_BASELINE", audit.POSTGRES} & set(environment)
    for name in audit.REVIEW_TESTS:
        for outcome in ({}, {name: "skip"}):
            stand_in_go({**{key: value for key, value in passed.items() if key != name}, **outcome})
            with pytest.raises(audit.DatabaseChangeError, match=f"did not run: {name}"):
                audit.run_review_tests(release.root)


@pytest.mark.parametrize("outcomes, status, extra, message", [
    ({audit.REVIEW_TESTS[0]: "fail"}, 1, json.dumps(
        {"Action": "output", "Package": PACKAGE, "Test": audit.REVIEW_TESTS[0], "Output": "without review\n"}), "without review"),
    ({}, 1, json.dumps({"Action": "build-output", "ImportPath": PACKAGE, "Output": "undefined: gone\n"}), "undefined: gone"),
    ({name: "pass" for name in audit.REVIEW_TESTS}, 2, "", "failed"),
    ({}, 0, "", "did not run"),
])
def test_failed_unbuildable_or_silent_go_tests_stop_the_release(release, stand_in_go, outcomes, status, extra, message):
    stand_in_go(outcomes, status=status, extra=extra)
    with pytest.raises(audit.DatabaseChangeError, match=message):
        audit.run_review_tests(release.root)


def test_missing_go_stops_the_release(release, monkeypatch, tmp_path):
    monkeypatch.setenv("PATH", str(tmp_path))
    with pytest.raises(audit.DatabaseChangeError, match="could not be started"):
        audit.run_review_tests(release.root)


def test_upgrade_receives_the_published_package_and_the_whole_release(release, stand_in_go):
    write(release.root, f"{audit.BOOTSTRAP}/schema.sql", "-- newer package\n")
    write(release.root, "app/VERSION_DB", "9.0.1\n")
    write(release.root, f"{audit.MIGRATIONS}/{NEW}", "SELECT 2;\n")
    commit(release.root, "database change")
    found = audit.published_baseline(release.root)
    calls = stand_in_go({audit.UPGRADE_TEST: "pass", audit.PACKAGE_TEST: "pass"})
    audit.run_release_upgrade(release.root, found, audit.release_migrations(release.root, found))
    arguments, files, environment = call(calls)
    assert files["schema.sql"] == "-- published schema.sql\n" and files["seed_data.sql"] == "-- published seed_data.sql\n"
    assert json.loads(files["release.json"]) == {"base_database": "9.0.0", "database": "9.0.1", "migrations": [NEW]}
    assert environment[audit.POSTGRES] == "1"
    assert arguments[arguments.index("-run") + 1] == f"^({audit.UPGRADE_TEST}|{audit.PACKAGE_TEST})$"
    for name, other in ((audit.UPGRADE_TEST, audit.PACKAGE_TEST), (audit.PACKAGE_TEST, audit.UPGRADE_TEST)):
        for outcomes in ({other: "pass"}, {other: "pass", name: "skip"}):
            stand_in_go(outcomes)
            with pytest.raises(audit.DatabaseChangeError, match=f"did not run: {name}"):
                audit.run_release_upgrade(release.root, found, [NEW])


@pytest.mark.parametrize("migrations", [[], [NEW]])
def test_every_layer_runs_and_reports_what_it_proved(release, monkeypatch, capsys, migrations):
    order = []
    commit(release.root, "work")
    monkeypatch.setattr(audit, "release_migrations", lambda root, found: migrations)
    monkeypatch.setattr(audit, "run_review_tests", lambda root: order.append("review") or 7)
    monkeypatch.setattr(audit, "run_release_upgrade", lambda root, found, names: order.append(("upgrade", names)))
    assert audit.main(["--target", str(release.root)]) == 0
    # An application-only release still proves the reviews and the published database.
    assert order == ["review", ("upgrade", migrations)]
    assert f"{len(migrations)} migrations since published 1.0.0 " in capsys.readouterr().out


def test_an_unproved_change_is_an_error_status_with_its_reason(release, monkeypatch, capsys):
    commit(release.root, "work")

    def refuse(root):
        raise audit.DatabaseChangeError("article helper changed without review")
    monkeypatch.setattr(audit, "run_review_tests", refuse)
    assert audit.main(["--target", str(release.root)]) == 1
    captured = capsys.readouterr()
    assert captured.out == "" and "not proved: article helper changed without review" in captured.err


def test_required_go_tests_exist_in_this_source():
    declared = set()
    for path in (APP / "backend/core_components/runtime_grants").glob("*_test.go"):
        declared |= set(re.findall(r"^func (Test\w+)\(t \*testing\.T\)", path.read_text(), re.MULTILINE))
    assert {*audit.REVIEW_TESTS, audit.UPGRADE_TEST, audit.PACKAGE_TEST} <= declared
