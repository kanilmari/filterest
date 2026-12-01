# test_update_handoff.py
# Covers ordinary Docker startups and the boundaries of an optional coordinated update.
# No root ownership, Docker service or network is needed for these decisions.
from importlib.util import module_from_spec, spec_from_file_location
from pathlib import Path

import pytest


path = Path(__file__).resolve().parents[2] / "server_tools/lib/update_handoff.py"
spec = spec_from_file_location("update_handoff", path)
handoff = module_from_spec(spec)
spec.loader.exec_module(handoff)


@pytest.mark.parametrize("for_update", [False, True])
def test_uncoordinated_start_does_not_require_a_checkpoint(tmp_path, monkeypatch, for_update):
    monkeypatch.setattr(handoff, "STATE_ROOT", tmp_path / "unused")
    handoff.wait(tmp_path, for_update, "")


def test_coordinated_update_refuses_missing_registration(tmp_path, monkeypatch):
    monkeypatch.setattr(handoff, "STATE_ROOT", tmp_path / "unused")
    with pytest.raises(ValueError):
        handoff.wait(tmp_path, True, "a" * 64)


def test_dangling_registration_cannot_be_treated_as_an_ordinary_start(tmp_path, monkeypatch):
    state = tmp_path / "state"
    state.mkdir()
    monkeypatch.setattr(handoff, "STATE_ROOT", state)
    (state / handoff.sha(str(tmp_path).encode())).symlink_to(tmp_path / "missing")
    with pytest.raises((OSError, ValueError)):
        handoff.wait(tmp_path, True, "")


def test_aliased_installation_is_rejected(tmp_path, monkeypatch):
    monkeypatch.setattr(handoff, "STATE_ROOT", tmp_path / "unused")
    alias = tmp_path / "alias"
    alias.symlink_to(tmp_path, target_is_directory=True)
    with pytest.raises(ValueError):
        handoff.wait(alias, True, "")
