"""test_database_recovery_update_seal.py: the updater's one whole-packet check.

Connects the whole-update packet fixtures with the seal that runs during an update.
Proves that the seal captures the packet once, lists the captured dump, refuses a
published packet that differs from the sealed bytes, refuses unauthenticated extras
and keeps every durability step fatal.
"""
from __future__ import annotations

import gzip
import json
import os
import re

import pytest

from server_tools.lib import database_recovery as recovery
from server_tools.lib import database_recovery_update as update
from test_database_recovery import packet, calls  # noqa: F401  (fixture)
from test_database_recovery_update import whole_packet, run_update_packet, seal_with_tools  # noqa: F401  (fixture)


def reseal(packet, monkeypatch=None, *, after_publish=None, environment=None):
    """Remove the completion record and seal again, optionally changing the folder
    right after the record is published (before the seal's own confirmation)."""
    (packet['backup'] / update.RECORD).unlink()
    if after_publish is not None:
        original = recovery.publish_file
        def publish(source, target, **options):
            original(source, target, **options)
            if target.name == update.RECORD:
                after_publish(packet['backup'])
        monkeypatch.setattr(recovery, 'publish_file', publish)
    seal_with_tools(dict(packet['environment'], **(environment or {})), packet['backup'],
                    packet['root'], packet['profile'], [packet['settings']])


def packet_key(packet):
    return recovery.packet_key(packet['root'], packet['profile'], [packet['settings']])


def add_log(folder, content, name='database-tool-1111111111111111.log'):
    log = folder / name
    log.write_bytes(content)
    log.chmod(0o600)


@pytest.mark.parametrize('whole_packet', ['native', 'docker'], indirect=True)
def test_seal_is_the_one_whole_packet_capture_and_lists_the_captured_dump(whole_packet, monkeypatch):
    packet = whole_packet
    captured, listed = [], []
    original_snapshot, original_list = recovery.snapshot_packet, recovery.Database.list_dump
    def counting(folder, destination, key, **options):
        captured.append(destination.name)
        return original_snapshot(folder, destination, key, **options)
    def listing(self, path):
        listed.append((path.parent.name, path.name))
        return original_list(self, path)
    monkeypatch.setattr(recovery, 'snapshot_packet', counting)
    monkeypatch.setattr(recovery.Database, 'list_dump', listing)
    packet['log'].unlink(missing_ok=True)
    reseal(packet)
    assert captured == ['update_snapshot']
    assert listed == [('update_snapshot', 'database.dump')]
    assert [call['arguments'] for call in calls(packet)] == [['--list']]
    record = update.authenticated_update_record(packet['backup'] / update.RECORD, packet['profile'], packet_key(packet))
    assert set(record['files']) == update.packet_files(packet['backup'], json.loads(
        (packet['backup'] / recovery.RECORD).read_text()))
    assert run_update_packet(packet, 'verify').returncode == 0


@pytest.mark.parametrize('whole_packet', ['native', 'docker'], indirect=True)
def test_seal_refuses_an_unreadable_dump_catalogue_before_writing_its_record(whole_packet):
    packet = whole_packet
    with pytest.raises(recovery.RecoveryError):
        reseal(packet, environment={'RECOVERY_TEST_FAIL': 'pg_restore'})
    assert not (packet['backup'] / update.RECORD).exists()


def test_seal_refuses_settings_changed_after_archiving(whole_packet):
    packet = whole_packet
    packet['settings'].write_text(packet['settings'].read_text() + 'DB_NAME=changed_after_archiving\n')
    with pytest.raises(recovery.RecoveryError, match='Protected settings differ'):
        reseal(packet)
    assert not (packet['backup'] / update.RECORD).exists()


def _rewrite_same_size(path):
    data = bytearray(path.read_bytes())
    data[len(data) // 2] ^= 0xFF
    path.write_bytes(bytes(data))


@pytest.mark.parametrize('change,message', [
    (lambda folder: _rewrite_same_size(folder / 'storage.tar.gz'), 'checksum failed after sealing: storage.tar.gz'),
    (lambda folder: _rewrite_same_size(folder / update.MANIFEST), 'checksum failed after sealing: manifest.txt'),
    (lambda folder: (folder / update.RECORD).write_bytes(
        (folder / update.RECORD).read_bytes().replace(b'"profile"', b'"Profile"')), 'completion record changed after sealing'),
    (lambda folder: os.link(folder / 'storage.tar.gz', folder.parent / 'hard-link-elsewhere'), 'without links'),
    (lambda folder: (folder / 'storage.tar.gz').unlink(), 'lost an artifact after sealing'),
    (lambda folder: (folder / 'late.partial').write_text('x'), 'incomplete'),
    (lambda folder: add_log(folder, b'not a tool log\n', name='unknown-extra.bin'), 'unauthenticated extra file: unknown-extra.bin'),
    (lambda folder: (folder.parents[1] / 'data/storage/late-link').symlink_to('/etc/hostname'), 'Update archive preflight refuses symbolic links'),
], ids=['archive-bytes', 'manifest-bytes', 'record', 'hard-link', 'missing', 'partial', 'unknown-extra', 'live-root-link'])
def test_seal_confirms_the_published_packet_holds_the_sealed_bytes(whole_packet, monkeypatch, change, message):
    packet = whole_packet
    with pytest.raises(recovery.RecoveryError, match=re.escape(message)):
        reseal(packet, monkeypatch, after_publish=change)


def test_seal_refuses_a_packet_folder_no_longer_owned_by_the_operator(whole_packet, monkeypatch):
    packet = whole_packet
    real = os.getuid()
    def foreign(folder):
        monkeypatch.setattr(os, 'getuid', lambda: real + 1)
    with pytest.raises(recovery.RecoveryError, match='owned by the operator'):
        reseal(packet, monkeypatch, after_publish=foreign)


def test_seal_accepts_tool_logs_and_scans_them_raw_and_decoded(whole_packet, monkeypatch):
    packet = whole_packet
    key = packet_key(packet)
    reseal(packet, monkeypatch, after_publish=lambda folder: add_log(
        folder, b'pg_restore finished\n', name='database-tool-0000000000000000.log'))
    monkeypatch.undo()
    middle = len(key) // 2
    leaks = {
        'raw': b'before ' + key + b' after\n',
        'gzip': gzip.compress(b'before ' + key + b' after\n'),
        'split-gzip-streams': gzip.compress(b'before ' + key[:middle]) + gzip.compress(key[middle:] + b' after\n'),
    }
    for label, content in leaks.items():
        with pytest.raises(recovery.RecoveryError):
            reseal(packet, monkeypatch, after_publish=lambda folder: add_log(folder, content))
        monkeypatch.undo()
        # The refused seal had already published its record; the next reseal replaces it.
        (packet['backup'] / 'database-tool-1111111111111111.log').unlink()


@pytest.mark.parametrize('stage', ['before-record', 'confirmation', 'parent-folders'])
def test_every_durability_step_stops_the_seal(whole_packet, monkeypatch, stage):
    packet = whole_packet
    def failing(descriptor):
        raise OSError(5, 'synthetic fsync failure')
    if stage == 'before-record':
        monkeypatch.setattr(update, '_sync_packet_files', lambda target, files: failing(0))
        with pytest.raises(recovery.RecoveryError, match='synthetic fsync failure'):
            reseal(packet)
        assert not (packet['backup'] / update.RECORD).exists()
        return
    if stage == 'confirmation':
        change = lambda folder: monkeypatch.setattr(update.os, 'fsync', failing)
    else:
        monkeypatch.setattr(update, '_sync_parent_folders', lambda target, root: failing(0))
        change = lambda folder: None
    with pytest.raises(recovery.RecoveryError, match='synthetic fsync failure'):
        reseal(packet, monkeypatch, after_publish=change)


def _gzip_deflate_payload(data: bytes) -> bytes:
    """Return the stored deflate payload; refuse compressed blocks."""
    assert data[:2] == b'\x1f\x8b'
    flags = data[3]
    offset = 10
    if flags & 0x04:
        extra = int.from_bytes(data[offset:offset + 2], 'little')
        offset += 2 + extra
    if flags & 0x08:
        offset = data.index(b'\0', offset) + 1
    if flags & 0x10:
        offset = data.index(b'\0', offset) + 1
    if flags & 0x02:
        offset += 2
    payload = bytearray()
    while True:
        header = data[offset]
        assert (header >> 1) & 3 == 0  # BTYPE 00: uncompressed stored block
        offset += 1
        length = int.from_bytes(data[offset:offset + 2], 'little')
        complement = int.from_bytes(data[offset + 2:offset + 4], 'little')
        assert complement == (length ^ 0xFFFF)
        offset += 4
        payload.extend(data[offset:offset + length])
        offset += length
        if header & 1:
            break
    assert offset + 8 == len(data)
    return bytes(payload)


def test_update_archives_use_gzip_store_mode_and_still_extract(whole_packet):
    packet = whole_packet
    for name in ('storage.tar.gz', 'bootstrap.tar.gz', 'installation_settings.tar.gz'):
        data = (packet['backup'] / name).read_bytes()
        payload = _gzip_deflate_payload(data)
        assert payload == gzip.decompress(data), name
    destination = packet['root'] / 'backups/level-one-staging'
    result = run_update_packet(packet, 'extract', '--destination', str(destination))
    assert result.returncode == 0, result.stdout + result.stderr
    assert (destination / 'data/storage/saved.txt').read_text() == 'backed-up storage'
