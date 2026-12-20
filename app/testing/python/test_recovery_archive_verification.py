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


def _write_checksum(block: bytearray) -> None:
    block[148:156] = b"        "
    block[148:156] = ("%06o\0 " % sum(block)).encode()


def _pax_record(key: str, value: str) -> bytes:
    body = f" {key}={value}\n".encode()
    for digits in range(1, 8):
        record = f"{digits + len(body)}".encode() + body
        if len(record) == digits + len(body):
            return record
    raise AssertionError("PAX record length did not stabilize")


def _tar_header(name: str, size: int, typeflag: bytes = b"0") -> bytes:
    block = bytearray(512)
    encoded = name.encode()
    block[0:len(encoded)] = encoded
    block[100:108] = b"0000644\0"
    block[108:116] = b"0000000\0"
    block[116:124] = b"0000000\0"
    block[124:136] = f"{size:011o}\0".encode()
    block[136:148] = b"00000000000\0"
    block[156:157] = typeflag
    block[257:263] = b"ustar\0"
    block[263:265] = b"00"
    _write_checksum(block)
    return bytes(block)


def test_pax_size_record_covers_eight_gibibytes_and_rejects_malformed_records():
    from server_tools.lib.recovery_archive_tar import parse_pax_records, pax_size

    records = parse_pax_records(_pax_record("size", str(8 * 1024 ** 3)))
    assert pax_size(records) == 8 * 1024 ** 3
    for payload in (b"8 size=1\n", b"12 size=abc\n", b"11 size=-1\n", b"10 size=1"):
        with pytest.raises(RecoveryError):
            parsed = parse_pax_records(payload)
            pax_size(parsed)


def test_verify_archive_accepts_pax_size_when_ustar_size_is_zero(tmp_path):
    path = tmp_path / "pax-size.tar.gz"
    payload = b"media"
    record = _pax_record("size", str(len(payload)))
    padding = b"\0" * ((512 - (len(record) % 512)) % 512)
    raw = (
        _tar_header("././@PaxHeader", len(record), b"x")
        + record + padding
        + _tar_header("data/storage/safe", 0)
        + payload + b"\0" * (512 - len(payload))
        + b"\0" * 1024
    )
    path.write_bytes(gzip.compress(raw, compresslevel=0, mtime=0))
    path.chmod(0o600)
    archives.verify_archive(path, ("data/storage",), key=TEST_KEY)

    pax_archive = tmp_path / "pax-comment.tar.gz"
    with tarfile.open(pax_archive, "w:gz", compresslevel=0) as archive:
        member = tarfile.TarInfo("data/storage/safe")
        member.size = len(payload)
        member.pax_headers = {"comment": "ok"}
        archive.addfile(member, io.BytesIO(payload))
    pax_archive.chmod(0o600)
    archives.verify_archive(pax_archive, ("data/storage",), key=TEST_KEY)


def test_verify_archive_refuses_malformed_pax_header(tmp_path):
    path = tmp_path / "bad-pax.tar.gz"
    record = b"12 size=abc\n"
    padding = b"\0" * (512 - len(record))
    raw = (
        _tar_header("././@PaxHeader", len(record), b"x")
        + record + padding
        + _tar_header("data/storage/safe", 5)
        + b"media" + b"\0" * 507
        + b"\0" * 1024
    )
    path.write_bytes(gzip.compress(raw, compresslevel=0, mtime=0))
    path.chmod(0o600)
    with pytest.raises(RecoveryError):
        archives.verify_archive(path, ("data/storage",), key=TEST_KEY)


def test_verify_archive_refuses_checksum_valid_corrupt_mode_on_second_header(tmp_path):
    path = tmp_path / "packet.tar.gz"
    _write_archive(path, {
        "data/storage/first.txt": b"first\n",
        "data/storage/second.txt": b"second\n",
        "data/storage/third.txt": b"third\n",
    })

    def mutate(raw: bytearray) -> None:
        raw[1124:1132] = b"!!!!!!!!"
        block = raw[1024:1536]
        _write_checksum(block)
        raw[1024:1536] = block

    _rewrite_inner_tar(path, mutate)
    with gzip.open(path, "rb") as decoded:
        decoded.read()
    with tarfile.open(path, "r:gz") as archive:
        assert archive.getnames() == ["data/storage/first.txt"]
    with pytest.raises(RecoveryError):
        archives.verify_archive(path, ("data/storage",), key=TEST_KEY)


def test_pax_size_rejects_unicode_digits_and_duplicate_size_records():
    from server_tools.lib.recovery_archive_tar import parse_pax_records, pax_size

    for value in ("²", "١٢"):
        with pytest.raises(RecoveryError):
            pax_size({"size": value})
    payload = _pax_record("size", "-1") + _pax_record("size", "5")
    with pytest.raises(RecoveryError):
        parse_pax_records(payload)


def _write_pax_archive(path: Path, headers: list[tuple[bytes, bytes]], ustar_size: int, payload: bytes) -> None:
    raw = b""
    for kind, record in headers:
        raw += _tar_header("././@PaxHeader", len(record), kind)
        raw += record + b"\0" * ((512 - (len(record) % 512)) % 512)
    raw += _tar_header("data/storage/safe", ustar_size)
    raw += payload + b"\0" * ((512 - (len(payload) % 512)) % 512)
    raw += b"\0" * 1024
    path.write_bytes(gzip.compress(raw, compresslevel=0, mtime=0))
    path.chmod(0o600)


def test_verify_archive_refuses_consecutive_local_pax_headers(tmp_path):
    path = tmp_path / "consecutive-pax.tar.gz"
    _write_pax_archive(path, [
        (b"x", _pax_record("size", "0")),
        (b"x", _pax_record("size", "5")),
    ], 0, b"media")
    with tarfile.open(path, "r:gz") as archive:
        member = archive.getmember("data/storage/safe")
        assert member.size == 0
        assert archive.extractfile(member).read() == b""
    with pytest.raises(RecoveryError):
        archives.verify_archive(path, ("data/storage",), key=TEST_KEY)


def test_verify_archive_accepts_global_pax_size(tmp_path):
    path = tmp_path / "global-pax.tar.gz"
    _write_pax_archive(path, [(b"g", _pax_record("size", "5"))], 0, b"media")
    archives.verify_archive(path, ("data/storage",), key=TEST_KEY)


def test_verify_archive_refuses_trailing_junk_after_numeric_nul(tmp_path):
    path = tmp_path / "packet.tar.gz"
    _write_archive(path, {"data/storage/safe": b"media"})

    def mutate(raw: bytearray) -> None:
        raw[100:108] = b"0\0!!!!!!"
        block = raw[0:512]
        _write_checksum(block)
        raw[0:512] = block

    _rewrite_inner_tar(path, mutate)
    with pytest.raises(RecoveryError):
        archives.verify_archive(path, ("data/storage",), key=TEST_KEY)
