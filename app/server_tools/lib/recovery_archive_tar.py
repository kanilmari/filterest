"""recovery_archive_tar.py: fail-closed tar framing for recovery archives.

Connects decoded gzip bytes with verify_archive member checks.
Refuses truncated headers, bad checksums and missing end-of-archive blocks.
"""
from __future__ import annotations

if __package__:
    from .database_recovery_packet_io import RecoveryError
else:
    from database_recovery_packet_io import RecoveryError

TAR_BLOCK = 512
TAR_ZERO = b"\0" * TAR_BLOCK


def tar_number(field: bytes) -> int:
    """Read a tar octal or base-256 numeric field; refuse any other spelling."""
    if field and field[0] & 0x80:
        value = field[0] & 0x7F
        for byte in field[1:]:
            value = (value << 8) | byte
        return value
    text = field.split(b"\0", 1)[0].strip()
    if not text:
        return 0
    if any(byte not in b"01234567" for byte in text):
        raise RecoveryError("Archive is truncated or corrupt")
    return int(text, 8)


def tar_header_checksum_ok(block: bytes) -> bool:
    """Accept the unsigned or signed checksum used by historical tar writers."""
    stored = tar_number(block[148:156])
    blank = block[:148] + b" " * 8 + block[156:]
    unsigned = sum(blank)
    signed = sum(byte if byte < 128 else byte - 256 for byte in blank)
    return stored in (unsigned, signed)


class TarFraming:
    """Require 512-byte headers, valid checksums, and two end-of-archive zero blocks."""

    def __init__(self):
        self.pending = bytearray()
        self.payload = 0
        self.zeros = 0
        self.ended = False

    def refuse(self) -> None:
        raise RecoveryError("Archive is truncated or corrupt")

    def feed(self, chunk: bytes) -> None:
        self.pending.extend(chunk)
        while len(self.pending) >= TAR_BLOCK:
            block = bytes(self.pending[:TAR_BLOCK])
            del self.pending[:TAR_BLOCK]
            self._block(block)

    def _block(self, block: bytes) -> None:
        if self.ended:
            if block != TAR_ZERO:
                self.refuse()
            return
        if self.payload:
            self.payload -= TAR_BLOCK
            return
        if block == TAR_ZERO:
            self.zeros += 1
            self.ended = self.zeros >= 2
            return
        if self.zeros or not tar_header_checksum_ok(block):
            self.refuse()
        size = tar_number(block[124:136])
        self.payload = ((size + TAR_BLOCK - 1) // TAR_BLOCK) * TAR_BLOCK

    def close(self) -> None:
        if self.pending or self.payload or not self.ended:
            self.refuse()
