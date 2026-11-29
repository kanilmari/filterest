"""test_ctl_vite_contract_static.py
Verifies the native ctl Vite/HMR startup contract.
Bridges shell startup helpers and the documented local development ports.
Exists so port 5173 failures stay visible instead of becoming silent regressions.
"""

from pathlib import Path


PUBLIC_SOURCE_ROOT = Path(__file__).resolve().parents[2]
LOCAL_SH = PUBLIC_SOURCE_ROOT / "server_tools/ctl/lib/local.sh"
COMMON_SH = PUBLIC_SOURCE_ROOT / "server_tools/ctl/lib/common.sh"


def test_vite_startup_checks_http_readiness_when_port_is_busy() -> None:
    source = LOCAL_SH.read_text(encoding="utf-8")

    assert "_vite_dev_server_is_ready()" in source
    assert 'if _vite_dev_server_is_ready "$vite_port"; then' in source
    assert "Port ${vite_port} is in use, but Vite did not respond" in source
    assert "return 1" in source


def test_local_start_keeps_backend_up_but_reports_hmr_failure() -> None:
    source = LOCAL_SH.read_text(encoding="utf-8")

    assert 'if ! _start_vite_dev "$db_env_file"; then' in source
    assert "Continuing because Go backend is healthy, but Vite/HMR is unavailable." in source
    assert "print_success" in source


def test_success_message_reports_missing_hmr_port() -> None:
    source = COMMON_SH.read_text(encoding="utf-8")

    assert '_vite_dev_server_is_ready "$vite_port"' in source
    assert "HMR Dev:     not responding on http://localhost:${vite_port}" in source
