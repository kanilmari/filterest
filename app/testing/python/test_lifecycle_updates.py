"""test_lifecycle_updates.py
Verify native/Docker update ordering, failures, readiness and exclusive locks.
Connect the updater to isolated release checkouts and shared recorder fixtures.
Preserve lifecycle guarantees without external databases, services or network.
The native grace-period tests use one owned stdlib HTTP process on loopback;
Go/PostgreSQL application shutdown has its separate full-backend tests.
"""

from __future__ import annotations

import fcntl
import json
import os
from pathlib import Path
import re
import shutil
import socket
import stat
import subprocess
import sys
import time

import pytest

from native_lifecycle_fixture import (
    NativeGracefulHTTP,
    SOURCE_ROOT,
    assert_calls_in_order,
    build_native_graceful_http_binary,
    build_update_fixture,
    git_output,
    logged_calls,
    run_update,
    update_backups,
)


@pytest.fixture(scope="module")
def native_graceful_http_binary(tmp_path_factory: pytest.TempPathFactory) -> Path:
    if sys.platform != "linux" or shutil.which("go") is None:
        pytest.skip("the native launcher fixture requires Linux and a local Go compiler")
    try:
        with socket.socket() as probe:
            probe.bind(("127.0.0.1", 0))
    except PermissionError:
        pytest.skip("local HTTP sockets are unavailable in this sandbox; run the native fixture on the host")
    return build_native_graceful_http_binary(tmp_path_factory.mktemp("native-graceful-http"))


def test_native_admin_update_waits_for_admitted_work_beyond_ten_seconds(
    tmp_path: Path, native_graceful_http_binary: Path,
) -> None:
    fixture = build_update_fixture(tmp_path, "admin", real_native_launcher=True)
    server = NativeGracefulHTTP(fixture, native_graceful_http_binary)
    try:
        server.admit_request()
        completed = run_update(fixture, "--yes", timeout=75)
        assert completed.returncode == 0, completed.stderr
        assert "Filterest update completed: 8.51.0" in completed.stdout
        server.assert_completed_after_long_stop()
        server.assert_restarted()
        assert_calls_in_order(logged_calls(fixture), [
            "native-http stop-requested", "native-http work-completed", "native-http stopped",
            "pg_dump ", "install_filterest.sh --profile admin", "filterest status",
        ])
        assert git_output(server.root, "rev-parse", "HEAD") == fixture["target_commit"]
        assert len(update_backups(fixture)) == 1
    finally:
        server.close()


@pytest.mark.parametrize("owned_native", [False, True], ids=["standalone", "embedded-optin"])
def test_development_stop_waits_for_its_verified_backend_beyond_ten_seconds(
    tmp_path: Path, native_graceful_http_binary: Path, owned_native: bool,
) -> None:
    fixture = build_update_fixture(tmp_path, "development")
    server = NativeGracefulHTTP(fixture, native_graceful_http_binary, development=True)
    if owned_native:
        (server.root / "VERSION_EASELECT").write_text("owned synthetic fixture\n")
    settings = server.root / "keys/filterest_runtime/runtime_environment.env"
    # This fixture has no Vite process; never probe a workstation's default port.
    with settings.open("a") as out:
        out.write(f"VITE_DEV_PORT={server.port}\nVITE_HMR_PORT={server.port}\n")
    # These are the actual ctl functions and identity checks, not a recorder of
    # the grace argument. Only the shell dispatch above them is outside scope.
    for relative in ("server_tools/ctl/lib/common.sh", "server_tools/ctl/lib/local.sh", "server_tools/lib/toolchain_version.sh"):
        destination = server.root / "app" / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(SOURCE_ROOT / relative, destination)
    environment = dict(server.environment, PROJECT_ROOT=str(server.root),
        FILTEREST_SOURCE_ROOT=str(server.root / "app"), FILTEREST_RUNTIME_ROOT=str(server.runtime),
        FILTEREST_BUILD_ROOT=str(server.root / "app"),
        FILTEREST_STANDALONE_ROOT_CTL="0" if owned_native else "1",
        FILTEREST_OWNED_NATIVE_CTL="1" if owned_native else "0",
        EASELECT_RUNTIME_ENV_FILE=str(server.root / "keys/filterest_runtime/runtime_environment.env"),
        EASELECT_DEV_ENV_FILE=str(server.root / "keys/filterest_runtime/development_environment.env"))
    try:
        server.admit_request()
        stopped = subprocess.run([
            "bash", "-c", '''set -euo pipefail
source "$1"; source "$2"
# A routing regression must fail without reaching any real host cleanup tool.
_stop_local_runtime_components() { echo forbidden-legacy-components >&2; return 99; }
_stop_local_dev_docker_stack() { echo forbidden-docker >&2; return 99; }
_free_local_dev_ports() { echo forbidden-broad-ports >&2; return 99; }
_shared_dev_storage_deactivate_if_enabled() { echo forbidden-storage >&2; return 99; }
stop_local_runtime
''',
            "native-stop-test", str(server.root / "app/server_tools/ctl/lib/common.sh"),
            str(server.root / "app/server_tools/ctl/lib/local.sh"),
        ], cwd=server.root, env=environment, capture_output=True, text=True, timeout=60)
        assert stopped.returncode == 0, stopped.stderr
        assert "Standalone Filterest backend stopped" in stopped.stdout
        server.assert_completed_after_long_stop()
        assert "escalating" not in stopped.stdout.lower()
    finally:
        server.close()


def test_docker_updater_dry_run_calls_no_docker_command(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)

    completed = run_update(fixture, "--dry-run")

    assert completed.returncode == 0, completed.stderr
    assert "Profile: docker" in completed.stdout
    assert "image rebuild" in completed.stdout
    assert "Dry run complete" in completed.stdout
    assert not [call for call in logged_calls(fixture) if call.startswith("docker")]
    assert update_backups(fixture) == []
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


def test_docker_updater_backs_up_fast_forwards_and_waits_for_ready(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    settings = fixture["settings"]
    assert isinstance(checkout, Path) and isinstance(settings, dict)

    completed = run_update(fixture, "--yes")

    assert completed.returncode == 0, completed.stderr
    assert "Filterest update completed: 8.51.0" in completed.stdout
    # Each downtime step reports its whole-second duration and nothing else.
    for step in ("stop", "database backup", "archives", "manifest", "seal capture", "seal checks",
                 "seal durability and record", "seal confirmation", "verification and seal", "backup",
                 "version switch", "start"):
        assert re.search(rf"^Step timing: {step} took \d+ s$", completed.stdout, re.M), step
    assert re.search(r"^Packet sizes: .*storage\.tar\.gz \d+ bytes", completed.stdout, re.M)
    calls = logged_calls(fixture)
    # The dump's catalogue is read twice: once by the database backup and once on the
    # seal's capture. No separate whole-packet verification runs in between any more.
    assert len([call for call in calls if call.startswith("docker exec -T db pg_restore --list")]) == 2
    assert_calls_in_order(
        calls,
        [
            "docker images --quiet app",
            "docker stop app",
            "docker exec -T db sh -c",
            "docker exec -T db pg_restore --list",
            "docker up --build --detach",
            "docker-up ENABLE_SQL_MIGRATIONS=true EASELECT_MIGRATION_FILE_ALLOWLIST= fd9=closed",
            "curl https://localhost:8100/system/ready",
            "docker ps",
        ],
    )
    assert not [call for call in calls if call.startswith(("pg_dump", "install", "filterest"))]
    assert not [call for call in calls if "--wait" in call]
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["target_commit"]
    assert "FILTEREST_APP_VERSION=8.51.0" in (checkout / "keys/docker.env").read_text(
        encoding="utf-8"
    )
    assert not (checkout / "data/runtime/filterest-setup-complete").exists()

    [backup] = update_backups(fixture)
    assert stat.S_IMODE(backup.stat().st_mode) == 0o700
    assert (backup / "database.dump").read_text(encoding="utf-8") == "PGDMP docker dump"
    for name in (
        "database.dump",
        "database.roles.sql",
        "database.sha256",
        "database.backup.json",
        "database.settings.tar.gz",
        "storage.tar.gz",
        "bootstrap.tar.gz",
        "installation_settings.tar.gz",
        "manifest.txt",
    ):
        assert stat.S_IMODE((backup / name).stat().st_mode) == 0o600, name
    archived = subprocess.run(
        ["tar", "-tzf", str(backup / "installation_settings.tar.gz")],
        check=True,
        capture_output=True,
        text=True,
    ).stdout.splitlines()
    assert "keys/docker.env" in archived
    assert {"config/", "projects/"} <= set(archived)
    manifest = (backup / "manifest.txt").read_text(encoding="utf-8")
    assert "profile=docker\n" in manifest
    assert f"source_commit={fixture['old_commit']}\n" in manifest
    assert "app_image_id=sha256:previous-app-image\n" in manifest
    for key in ("DB_ADMIN_PASSWORD", "SESSION_SECRET_KEY"):
        secret = settings[key]
        assert secret not in completed.stdout + completed.stderr
        assert not [call for call in calls if secret in call]


def test_docker_updater_stops_the_new_app_when_it_does_not_become_ready(
    tmp_path: Path,
) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)

    completed = run_update(
        fixture,
        "--yes",
        "--ready-timeout",
        "1",
        extra_environment={"FILTEREST_TEST_READY_VERSION": "8.50.0"},
    )

    assert completed.returncode != 0
    [backup] = update_backups(fixture)
    assert "rolled back" in completed.stderr
    assert str(backup) in completed.stderr
    calls = logged_calls(fixture)
    up_index = next(index for index, call in enumerate(calls) if call.startswith("docker up"))
    assert "docker stop app" in calls[up_index:]
    assert (backup / "manifest.txt").is_file()
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


def test_docker_updater_changes_nothing_when_the_dump_fails(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)

    completed = run_update(
        fixture, "--yes", extra_environment={"FILTEREST_TEST_DUMP_STATUS": "1"}
    )

    assert completed.returncode != 0
    assert "rolled back" in completed.stderr
    [backup] = update_backups(fixture)
    assert not (backup / "manifest.txt").exists()
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


@pytest.mark.parametrize(
    ("change", "expected_error"),
    (
        ("native-marker", "records both a Docker installation"),
        ("empty-native-marker", "records both a Docker installation"),
        ("native-settings", "records both a Docker installation"),
        ("inherited-setting", "COMPOSE_PROJECT_NAME"),
        # Matching today, but the update rewrites it before the restart.
        ("inherited-matching-version", "FILTEREST_APP_VERSION"),
    ),
)
def test_docker_updater_refuses_ambiguous_installations_before_any_change(
    tmp_path: Path, change: str, expected_error: str
) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    extra_environment: dict[str, str] = {}
    if change == "native-marker":
        (checkout / "data/runtime/filterest-setup-complete").write_text(
            "profile=admin\napp_version=8.50.0\ndb_version=9.0.0\n", encoding="utf-8"
        )
    elif change == "empty-native-marker":
        (checkout / "data/runtime/filterest-setup-complete").write_text("", encoding="utf-8")
    elif change == "native-settings":
        # A native setup that stopped before its completion marker.
        native_settings = checkout / "keys/filterest_runtime/development_environment.env"
        native_settings.write_text("FILTEREST_INSTALL_PROFILE=development\n", encoding="utf-8")
    elif change == "inherited-matching-version":
        extra_environment["FILTEREST_APP_VERSION"] = "8.50.0"
    else:
        extra_environment["COMPOSE_PROJECT_NAME"] = "another-stack"

    completed = run_update(fixture, "--yes", extra_environment=extra_environment)

    assert completed.returncode != 0
    assert expected_error in completed.stderr
    assert "another-stack" not in completed.stderr
    assert not [call for call in logged_calls(fixture) if call.startswith("docker")]
    assert update_backups(fixture) == []
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


def test_updater_refuses_a_second_update_while_one_holds_the_lock(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    lock_path = checkout / "data/runtime/filterest-update.lock"

    with lock_path.open("a", encoding="utf-8") as lock_file:
        fcntl.flock(lock_file, fcntl.LOCK_EX | fcntl.LOCK_NB)
        completed = run_update(fixture, "--yes")

    assert completed.returncode != 0
    assert "another Filterest update is already running" in completed.stderr
    assert "docker stop app" not in logged_calls(fixture)
    assert update_backups(fixture) == []
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


def test_updater_lets_only_one_of_two_concurrent_updates_proceed(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    # Hold the first stop until the second updater has actually tried its lock.
    barrier = tmp_path / "first-update-stop.lock"
    with barrier.open("w") as gate:
        fcntl.flock(gate, fcntl.LOCK_EX)
        first = subprocess.Popen(
            ["bash", str(checkout / "app/server_tools/update_filterest.sh"), "--yes"],
            cwd=checkout.parent,
            env=dict(fixture["environment"], FILTEREST_TEST_STOP_BARRIER=str(barrier)),
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
        )
        try:
            deadline = time.monotonic() + 30
            while "docker stop app" not in logged_calls(fixture):
                assert first.poll() is None, first.communicate()
                assert time.monotonic() < deadline, "the first update never reached its stop"
                time.sleep(0.05)
            second = run_update(fixture, "--yes")
            assert first.poll() is None, "the first updater left its stop before the second finished"
        finally:
            fcntl.flock(gate, fcntl.LOCK_UN)
            try:
                _, first_stderr = first.communicate(timeout=60)
            except subprocess.TimeoutExpired:
                first.kill()
                first.communicate()
                raise

    assert second.returncode != 0
    assert "another Filterest update is already running" in second.stderr
    assert first.returncode == 0, first_stderr
    assert logged_calls(fixture).count("docker stop app") == 1
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["target_commit"]


def test_docker_updater_changes_nothing_when_the_app_does_not_stop(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)

    completed = run_update(fixture, "--yes", extra_environment={"FILTEREST_TEST_STOP_STATUS": "1"})

    assert completed.returncode != 0
    assert "rolled back" in completed.stderr or "did not stop" in completed.stderr
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]
    assert not [call for call in logged_calls(fixture) if "pg_dump " in call or "pg_restore " in call]


def test_docker_updater_changes_nothing_when_a_file_archive_fails(tmp_path: Path) -> None:
    if os.geteuid() == 0:
        pytest.skip("root can read a file without read permission")
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    unreadable = checkout / "data/storage/unreadable.bin"
    unreadable.write_text("operator file\n", encoding="utf-8")
    unreadable.chmod(0)

    try:
        completed = run_update(fixture, "--yes")
    finally:
        unreadable.chmod(0o600)

    assert completed.returncode != 0
    assert "before shutdown" in completed.stderr
    assert update_backups(fixture) == []
    assert not any('stop app' in call for call in logged_calls(fixture))
    assert not [call for call in logged_calls(fixture) if call.startswith("docker up")]
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


def test_docker_updater_keeps_the_checkout_when_the_fast_forward_fails(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    # Untracked, so the checkout still counts as clean, but in the release's way.
    (checkout / "app/RELEASE_NOTES.txt").write_text("operator copy\n", encoding="utf-8")

    completed = run_update(fixture, "--yes")

    assert completed.returncode != 0
    assert "Recovery checkout preflight refused" in completed.stderr
    assert update_backups(fixture) == []
    assert not [call for call in logged_calls(fixture) if call.startswith(("docker up", "docker stop"))]
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]
    assert (checkout / "app/RELEASE_NOTES.txt").read_text(encoding="utf-8") == "operator copy\n"


@pytest.mark.parametrize(
    ("failure", "expected_outcome"),
    (
        ({"FILTEREST_TEST_UP_STATUS": "1"}, "so its application container was stopped"),
        (
            {"FILTEREST_TEST_READY_VERSION": "8.50.0", "FILTEREST_TEST_STOP_FAILS_AFTER_UP": "1"},
            "stopping its application container failed, so it may still be running",
        ),
    ),
)
def test_docker_updater_reports_a_new_version_that_does_not_start(
    tmp_path: Path, failure: dict[str, str], expected_outcome: str
) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)

    completed = run_update(fixture, "--yes", "--ready-timeout", "1", extra_environment=failure)

    assert completed.returncode != 0
    assert "rolled back" in completed.stderr or "rollback" in completed.stderr
    calls = logged_calls(fixture)
    up_index = next(index for index, call in enumerate(calls) if call.startswith("docker up"))
    assert "docker stop app" in calls[up_index:]
    if "STOP_FAILS_AFTER_UP" not in failure:
        assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


@pytest.mark.parametrize(
    "marker",
    (
        "",
        "app_version=8.50.0\n",
        "profile=admin\nprofile=development\n",
        "profile=admin\nprofile=\n",
        "profile=docker\n",
    ),
)
def test_native_updater_refuses_a_marker_without_exactly_one_known_profile(
    tmp_path: Path, marker: str
) -> None:
    fixture = build_update_fixture(tmp_path, "development")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    (checkout / "data/runtime/filterest-setup-complete").write_text(marker, encoding="utf-8")

    completed = run_update(fixture, "--yes")

    assert completed.returncode != 0
    assert "must record exactly one profile" in completed.stderr
    assert logged_calls(fixture) == []
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


@pytest.mark.parametrize("profile", ("admin", "development"))
def test_native_updater_applies_the_release_for_each_profile(
    tmp_path: Path, profile: str
) -> None:
    fixture = build_update_fixture(tmp_path, profile)
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)

    completed = run_update(fixture, "--yes")
    if profile == "development":
        assert completed.returncode != 0
        assert "Recovery native source build refused" in completed.stderr
        assert update_backups(fixture) == []
        assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]
        assert "go build" not in logged_calls(fixture)
        return

    assert completed.returncode == 0, completed.stderr
    calls = logged_calls(fixture)
    stop_call = "run_filterest_admin.sh stop"
    start_call = "run_filterest_admin.sh start"
    assert_calls_in_order(
        calls,
        [
            stop_call,
            "pg_dump",
            f"install_filterest.sh --profile {profile} --yes --no-start",
            f"{start_call} ENABLE_SQL_MIGRATIONS=true "
            "EASELECT_MIGRATION_FILE_ALLOWLIST= fd9=closed",
            "filterest status",
        ],
    )
    assert not [call for call in calls if call.startswith("docker")]
    # The backup keeps the restricted roles' grants: a restore needs them.
    [dump_call] = [call.split() for call in calls if call.startswith("pg_dump ")]
    assert "--format=custom" in dump_call
    assert "--no-owner" not in dump_call
    assert "--no-privileges" not in dump_call
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["target_commit"]
    assert (checkout / "data/runtime/filterest-setup-complete").read_text(
        encoding="utf-8"
    ) == f"profile={profile}\napp_version=8.51.0\ndb_version=9.0.0\n"
    [backup] = update_backups(fixture)
    assert (backup / "database.dump").read_text(encoding="utf-8") == "native dump"
    assert {path.name for path in backup.iterdir() if not path.name.startswith("database-tool-")} == {
        "database.dump", "database.roles.sql", "database.sha256", "database.backup.json", "database.properties.json",
        "database.settings.tar.gz", "installation_settings.tar.gz", "manifest.txt", "storage.tar.gz", "update.backup.json",
    }
    assert all(stat.S_IMODE(path.stat().st_mode) == 0o600 for path in backup.iterdir())
    manifest = (backup / "manifest.txt").read_text(encoding="utf-8")
    assert f"profile={profile}\n" in manifest
    assert f"source_commit={fixture['old_commit']}\n" in manifest
    assert "native-test-secret" not in completed.stdout + completed.stderr


@pytest.mark.parametrize(
    "failure",
    (
        {"FILTEREST_TEST_STOP_STATUS": "1"},
        {"FILTEREST_TEST_DUMP_STATUS": "1"},
        {"FILTEREST_TEST_INSTALL_STATUS": "1"},
        {"FILTEREST_TEST_START_STATUS": "1"},
        {"FILTEREST_TEST_LEDGER_CHANGED": "1", "FILTEREST_TEST_START_STATUS": "1"},
        {"FILTEREST_TEST_READY_VERSION": "8.50.0"},
    ),
)
def test_failed_update_automatically_rolls_back_to_the_old_commit(tmp_path: Path, failure: dict[str, str]) -> None:
    profile = "admin" if "FILTEREST_TEST_INSTALL_STATUS" in failure or "FILTEREST_TEST_START_STATUS" in failure else "docker"
    fixture = build_update_fixture(tmp_path, profile)
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    completed = run_update(fixture, "--yes", "--ready-timeout", "1", extra_environment=failure)
    assert completed.returncode != 0
    assert "rolled back" in completed.stderr
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]
    assert (checkout / "app/VERSION_APP").read_text(encoding="utf-8").strip() == "8.50.0"


def test_native_admin_update_succeeds_when_the_process_umask_is_002(tmp_path: Path) -> None:
    previous = os.umask(0o002)
    try:
        fixture = build_update_fixture(tmp_path, "admin")
        checkout = fixture["checkout"]
        assert isinstance(checkout, Path)
        runtime = checkout / "data/runtime"
        assert stat.S_IMODE(runtime.stat().st_mode) == 0o700
        completed = run_update(fixture, "--yes")
        assert completed.returncode == 0, completed.stderr
        assert "Recovery content refused" not in completed.stderr
        assert git_output(checkout, "rev-parse", "HEAD") == fixture["target_commit"]
    finally:
        os.umask(previous)


def test_fast_update_refuses_an_unqualified_release(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    completed = run_update(fixture, "--yes", "--fast")
    assert completed.returncode != 0
    assert "fast update refused" in completed.stderr
    assert git_output(fixture["checkout"], "rev-parse", "HEAD") == fixture["old_commit"]
    assert update_backups(fixture) == []


def write_fast_manifests(fixture: dict[str, object], directory: Path) -> None:
    directory.mkdir()
    postgresql = {"min_major": 16, "max_major": 16, "extensions": []}
    docker = {"min_engine_version": "24.0.0", "min_compose_version": "2.20.0"}
    for version, commit in (("8.50.0", fixture["old_commit"]), ("8.51.0", fixture["target_commit"])):
        (directory / f"v{version}.json").write_text(json.dumps({
            "schema_version": 1,
            "manifest_type": "filterest_release",
            "version": version,
            "release_tag": f"v{version}",
            "published_commit": commit,
            "recovery": {"mode": "local_rollback_before_reopening"},
            "platform": {"postgresql": postgresql, "docker": docker},
            "database": {"migrations": [{"data_effect": "schema_only", "transaction_policy": "runner"}]},
        }), encoding="utf-8")


def test_fast_update_succeeds_for_a_qualifying_release(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    manifest_dir = tmp_path / "manifests"
    write_fast_manifests(fixture, manifest_dir)
    completed = run_update(fixture, "--yes", "--fast", extra_environment={"FILTEREST_TEST_MANIFEST_DIR": str(manifest_dir)})
    assert completed.returncode == 0, completed.stderr
    assert "Filterest update completed: 8.51.0" in completed.stdout
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["target_commit"]
    [backup] = update_backups(fixture)
    assert (backup / "installation_settings.tar.gz").is_file()
    assert not (backup / "storage.tar.gz").exists()
    record = json.loads((backup / "update.backup.json").read_text(encoding="utf-8"))
    assert record["scope"] == "settings"


def test_operator_rollback_update_refuses_a_missing_completion_record(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    backup = checkout / "backups" / "update_incomplete"
    backup.mkdir(parents=True)
    completed = subprocess.run(
        ["bash", str(checkout / "app/server_tools/update_filterest.sh"), "rollback-update", "--backup", str(backup)],
        cwd=checkout.parent,
        env=fixture["environment"],
        capture_output=True,
        text=True,
        timeout=90,
    )
    assert completed.returncode != 0
    assert "completed update backup" in completed.stderr
    assert "docker stop app" not in logged_calls(fixture)
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]


def test_operator_rollback_update_returns_success_after_restoring_the_previous_release(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    assert isinstance(checkout, Path)
    updated = run_update(fixture, "--yes")
    assert updated.returncode == 0, updated.stderr
    [backup] = update_backups(fixture)
    completed = subprocess.run(
        ["bash", str(checkout / "app/server_tools/update_filterest.sh"), "rollback-update", "--backup", str(backup)],
        cwd=checkout.parent,
        env=fixture["environment"],
        capture_output=True,
        text=True,
        timeout=90,
    )
    assert completed.returncode == 0, completed.stdout + completed.stderr
    assert "rolled back" in completed.stdout + completed.stderr
    assert git_output(checkout, "rev-parse", "HEAD") == fixture["old_commit"]
    assert (checkout / "app/VERSION_APP").read_text(encoding="utf-8").strip() == "8.50.0"


def test_operator_rollback_update_requires_a_backup_folder(tmp_path: Path) -> None:
    fixture = build_update_fixture(tmp_path, "docker")
    checkout = fixture["checkout"]
    completed = subprocess.run(
        ["bash", str(checkout / "app/server_tools/update_filterest.sh"), "rollback-update"],
        cwd=checkout.parent,
        env=fixture["environment"],
        capture_output=True,
        text=True,
    )
    assert completed.returncode != 0
    assert "rollback-update requires --backup" in completed.stderr

