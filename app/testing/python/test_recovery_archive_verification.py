"""test_recovery_archive_verification.py
Prove store-mode gzip archives and single-pass fail-closed verification.
Connect recovery_archives.py writers and readers to standard tarfile/gzip tools.
Keep malicious, truncated and corrupt packets refused without a second full scan.
"""
from __future__ import annotations

import gzip
import io
from pathlib import Path
import tarfile

import pytest

from server_tools.lib import recovery_archives as archives
from server_tools.lib.database_recovery_packet_io import RecoveryError


TEST_KEY = b"k" * 32


def _write_archive(path: Path, members: dict[str, bytes]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with tarfile.open(path, "w:gz", compresslevel=archives.ARCHIVE_COMPRESSLEVEL) as archive:
        for name, payload in members.items():
            info = tarfile.TarInfo(name)
            info.size = len(payload)
            archive.addfile(info, io.BytesIO(payload))
    path.chmod(0o600)


def test_compresslevel_zero_writes_standard_gzip_tar(tmp_path):
    assert archives.ARCHIVE_COMPRESSLEVEL == 0
    path = tmp_path / "settings.tar.gz"
    _write_archive(path, {"keys/runtime.env": b"setting=1\n"})
    with gzip.open(path, "rb") as decoded:
        raw = decoded.read()
    assert raw.startswith(b"keys/runtime.env") or b"keys/runtime.env" in raw
    with tarfile.open(path, "r:gz") as archive:
        assert archive.getnames() == ["keys/runtime.env"]
        assert archive.extractfile("keys/runtime.env").read() == b"setting=1\n"
    archives.verify_archive(path, ("keys",), key=TEST_KEY)


def test_verify_archive_reads_the_file_in_one_pass(tmp_path, monkeypatch):
    path = tmp_path / "storage.tar.gz"
    _write_archive(path, {"data/storage/upload.txt": b"media\n"})
    opens = []
    real_gzip_open = gzip.open
    real_tarfile_open = tarfile.open

    def counting_gzip_open(filename, *args, **kwargs):
        opens.append(("gzip", str(filename)))
        return real_gzip_open(filename, *args, **kwargs)

    def counting_tarfile_open(name=None, *args, **kwargs):
        if name is not None:
            opens.append(("tarfile", str(name)))
        return real_tarfile_open(name, *args, **kwargs)

    monkeypatch.setattr(archives.gzip, "open", counting_gzip_open)
    monkeypatch.setattr(archives.tarfile, "open", counting_tarfile_open)
    archives.verify_archive(path, ("data/storage",), key=TEST_KEY)
    assert opens == [("gzip", str(path))]


@pytest.mark.parametrize("damage", ["truncate", "corrupt", "traversal", "symlink", "outside"])
def test_verify_archive_refuses_damaged_or_malicious_members(tmp_path, damage):
    path = tmp_path / "packet.tar.gz"
    if damage == "truncate":
        _write_archive(path, {"data/storage/upload.txt": b"media\n"})
        path.write_bytes(path.read_bytes()[:20])
        path.chmod(0o600)
    elif damage == "corrupt":
        path.write_bytes(b"not-a-gzip-archive")
        path.chmod(0o600)
    else:
        with tarfile.open(path, "w:gz") as archive:
            if damage == "traversal":
                info = tarfile.TarInfo("data/storage/../../keys/secret")
                info.size = 4
                archive.addfile(info, io.BytesIO(b"nope"))
            elif damage == "symlink":
                info = tarfile.TarInfo("data/storage/link")
                info.type = tarfile.SYMTYPE
                info.linkname = "upload.txt"
                archive.addfile(info)
            else:
                info = tarfile.TarInfo("etc/passwd")
                info.size = 4
                archive.addfile(info, io.BytesIO(b"root"))
        path.chmod(0o600)
    with pytest.raises(RecoveryError):
        archives.verify_archive(path, ("data/storage",), key=TEST_KEY)


def _rewrite_inner_tar(path: Path, mutate) -> None:
    raw = bytearray(gzip.decompress(path.read_bytes()))
    mutate(raw)
    path.write_bytes(gzip.compress(bytes(raw), compresslevel=0, mtime=0))
    path.chmod(0o600)


@pytest.mark.parametrize("damage", ["corrupt_second_header", "truncate_second_header"])
def test_verify_archive_refuses_damaged_inner_tar_inside_valid_gzip(tmp_path, damage):
    path = tmp_path / "packet.tar.gz"
    _write_archive(path, {
        "data/storage/first.txt": b"first\n",
        "data/storage/second.txt": b"second\n",
    })

    def mutate(raw: bytearray) -> None:
        if damage == "corrupt_second_header":
            raw[1024] ^= 0xFF
        else:
            del raw[1024 + 100:]

    _rewrite_inner_tar(path, mutate)
    with gzip.open(path, "rb") as decoded:
        decoded.read()
    with pytest.raises(RecoveryError):
        archives.verify_archive(path, ("data/storage",), key=TEST_KEY)
