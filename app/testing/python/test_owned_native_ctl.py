"""Verify opt-in embedded native stop routing without controlling host processes.

Exercise the public shell entrypoints with owned fixture configuration and
recorders; the existing native HTTP fixture separately proves real stop waiting.
"""
from __future__ import annotations

import os
from pathlib import Path
import subprocess

import pytest


APP = Path(__file__).resolve().parents[2]


def run_policy(tmp_path: Path, action: str, *, flag="1", refuse=False):
    root = tmp_path / "embedded"
    root.mkdir()
    (root / "VERSION_EASELECT").write_text("fixture\n")
    settings = root / "runtime.env"
    settings.write_text("APP_PORT=58321\nVITE_DEV_PORT=58322\nVITE_HMR_PORT=58323\n")
    calls = root / "calls"
    environment = dict(os.environ, PROJECT_ROOT=str(root), FILTEREST_SOURCE_ROOT=str(APP),
        FILTEREST_BUILD_ROOT=str(root), FILTEREST_RUNTIME_ROOT=str(root / "runtime"),
        FILTEREST_STANDALONE_ROOT_CTL="0", FILTEREST_OWNED_NATIVE_CTL=flag,
        EASELECT_PORT="58321", EASELECT_RUNTIME_ENV_FILE=str(settings),
        EASELECT_DEV_ENV_FILE=str(settings), CALLS=str(calls), REFUSE=str(int(refuse)))
    script = r'''
set -euo pipefail
source "$1"
source "$2"
record() { printf '%s\n' "$*" >> "$CALLS"; }
_stop_standalone_listener_on_port() {
    record "owned $2 $1"
    [[ "$REFUSE" != 1 ]]
}
_stop_local_runtime_components() { record legacy-components; }
_stop_local_dev_docker_stack() { record legacy-docker; }
_free_local_dev_ports() { record legacy-ports; }
_shared_dev_storage_deactivate_if_enabled() { record legacy-deactivate; }
_shared_dev_storage_release() { record release; }
lsof() { return 0; }
# The stop policy must not change this embedded installation's layout/ports.
! filterest_uses_standalone_root_ctl
[[ "$(filterest_default_vite_port)" == 5173 ]]
[[ "$(project_default_db_name)" == easelect ]]
if eval "$3"; then exit 0; else exit 23; fi
'''
    result = subprocess.run(["bash", "-c", script, "native-policy",
        str(APP / "server_tools/ctl/lib/common.sh"),
        str(APP / "server_tools/ctl/lib/local.sh"), action],
        cwd=root, env=environment, capture_output=True, text=True, timeout=10)
    return result, calls.read_text().splitlines() if calls.exists() else []


@pytest.mark.parametrize("action", ["stop_local_runtime", "stop_all", "check_port_available"])
def test_embedded_optin_uses_only_owned_listeners(tmp_path: Path, action: str):
    result, calls = run_policy(tmp_path, action)
    assert result.returncode == 0, result.stderr
    expected = ["owned backend 58321"]
    if action != "check_port_available":
        expected += ["owned vite 58322", "owned vite 58323"]
    assert calls == expected


@pytest.mark.parametrize("action", ["stop_local_runtime", "stop_all", "check_port_available"])
def test_owned_listener_refusal_never_falls_back_or_reports_success(tmp_path: Path, action: str):
    result, calls = run_policy(tmp_path, action, refuse=True)
    assert result.returncode == 23
    assert calls == ["owned backend 58321"]
    assert "runtime stopped" not in result.stdout


@pytest.mark.parametrize("refuse,prepared", [(False, True), (False, False), (True, True)])
def test_failed_start_releases_storage_only_after_confirmed_stop(tmp_path: Path, refuse, prepared):
    result, calls = run_policy(tmp_path, f"_cleanup_failed_local_startup {str(prepared).lower()}", refuse=refuse)
    if refuse:
        assert result.returncode == 23
        assert calls == ["owned backend 58321"]
    else:
        assert result.returncode == 0, result.stderr
        expected = ["owned backend 58321", "owned vite 58322", "owned vite 58323"]
        assert calls == expected + (["release"] if prepared else [])


@pytest.mark.parametrize("flag", ["0", "true", ""])
def test_legacy_defaults_do_not_select_owned_policy(tmp_path: Path, flag: str):
    result, calls = run_policy(tmp_path, "stop_all", flag=flag)
    assert result.returncode == 0, result.stderr
    assert calls == ["legacy-components", "legacy-docker", "legacy-ports", "legacy-deactivate"]
