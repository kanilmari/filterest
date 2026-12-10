# test_relevant_checks_lock.py
# Exercises the planner's flock policy with one owned command and detached child.
# Connects real descriptor inheritance to suite serialization without PostgreSQL.
# Keeps lock files and process lifetime controls inside the test's own directory.
"""No shared suite lock, socket, service or database is used by this proof."""
from __future__ import annotations

from pathlib import Path
import shlex
import shutil
import subprocess
import sys
import time

import pytest

from relevant_checks import make_plan
from test_relevant_checks import fixture_repository


CHILD = """
from pathlib import Path
import sys,time
root=Path(sys.argv[1]); deadline=time.monotonic()+15
(root/'child-ready').touch()
while time.monotonic()<deadline and not (root/'child-stop').exists():
    if (root/'ping').exists(): (root/'pong').touch()
    time.sleep(.01)
(root/'child-stopped').touch()
"""
COMMAND = """
from pathlib import Path
import os,subprocess,sys,time
root=Path(sys.argv[1]); deadline=time.monotonic()+15
subprocess.Popen([sys.executable,'-c',sys.argv[2],str(root)],close_fds=False,
    start_new_session=True,stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
while time.monotonic()<deadline and not (root/'command-finish').exists(): time.sleep(.01)
os._exit(0)
"""


def wait_for(path: Path):
    deadline = time.monotonic() + 5
    while not path.exists() and time.monotonic() < deadline:
        time.sleep(.01)
    assert path.exists(), "owned process did not reach " + path.name


@pytest.mark.skipif(sys.platform != "linux" or shutil.which("flock") is None,
                    reason="the suite-lock process proof requires Linux util-linux flock")
@pytest.mark.parametrize("close_descriptor", [True, False], ids=["planned-close-policy", "inherited-fd-control"])
def test_suite_lock_tracks_command_lifetime_without_leaking_to_detached_child(fixture_repository, tmp_path, close_descriptor):
    root, _ = fixture_repository
    plan = make_plan(root, ["app/backend/core_components/widget/widget.go"])
    command = next(check["command"] for check in plan["heavy"] if check["kind"] == "go-postgres")
    words = shlex.split(command)
    prefix = words[words.index("flock"):words.index("/tmp/filterest_pg_suites.lock")]
    assert prefix == ["flock", "--close"]
    if not close_descriptor:
        prefix.remove("--close")  # The negative control recreates descriptor inheritance.
    control = tmp_path / "owned-process-control"; control.mkdir()
    lock = control / "suite.lock"
    worker = subprocess.Popen([*prefix, str(lock), sys.executable, "-c", COMMAND, str(control), CHILD],
                              stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    def competing_lock():
        return subprocess.run(["flock", "--nonblock", str(lock), sys.executable, "-c", "pass"],
                              capture_output=True, timeout=5).returncode
    try:
        wait_for(control / "child-ready")
        assert competing_lock() == 1, "serialization ended before the live test command"
        (control / "command-finish").touch()
        _, error = worker.communicate(timeout=5)
        assert worker.returncode == 0, error.decode()
        (control / "ping").touch(); wait_for(control / "pong")
        assert competing_lock() == (0 if close_descriptor else 1)
    finally:
        (control / "command-finish").touch(); (control / "child-stop").touch()
        try:
            worker.communicate(timeout=5)
        except subprocess.TimeoutExpired:
            worker.terminate(); worker.communicate(timeout=5)
        if (control / "child-ready").exists():
            wait_for(control / "child-stopped")
