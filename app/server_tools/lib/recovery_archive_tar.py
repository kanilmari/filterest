"""recovery_archive_tar.py: fail-closed tar framing for recovery archives.

Connects decoded gzip bytes with verify_archive member checks.
Refuses truncated headers, bad checksums, invalid PAX records and missing end blocks.
"""
from __future__ import annotations

import tempfile

if __package__:
    from .database_recovery_packet_io import RecoveryError
    from .recovery_key_safety import KeyScanner
else:
    from database_recovery_packet_io import RecoveryError
    from recovery_key_safety import KeyScanner

TAR_BLOCK = 512
TAR_ZERO = b"\0" * TAR_BLOCK
PAX_TYPES = {b"x", b"g"}
PAX_LIMIT = 1024 * 1024


def refuse() -> None:
    raise RecoveryError("Archive is truncated or corrupt")


def ascii_digits(text: str) -> bool:
    """Accept only ASCII decimal digits; Unicode digits are refused."""
    return bool(text) and all(character in "0123456789" for character in text)


def tar_number(field: bytes) -> int:
    """Read a tar octal or base-256 numeric field; refuse any other spelling."""
    if field and field[0] & 0x80:
        value = field[0] & 0x7F
        for byte in field[1:]:
            value = (value << 8) | byte
        return value
    nul = field.find(b"\0")
    if nul >= 0:
        if any(byte not in b"\0 " for byte in field[nul + 1:]):
            refuse()
        text = field[:nul].strip()
    else:
        text = field.strip()
    if not text:
        return 0
    if any(byte not in b"01234567" for byte in text):
        refuse()
    return int(text, 8)


def tar_header_checksum_ok(block: bytes) -> bool:
    """Accept the unsigned or signed checksum used by historical tar writers."""
    stored = tar_number(block[148:156])
    blank = block[:148] + b" " * 8 + block[156:]
    unsigned = sum(blank)
    signed = sum(byte if byte < 128 else byte - 256 for byte in blank)
    return stored in (unsigned, signed)


def parse_pax_records(payload: bytes) -> dict[str, str]:
    """Parse PAX records of the form '<len> <key>=<value>\\n'; refuse malformed framing."""
    records: dict[str, str] = {}
    offset = 0
    while offset < len(payload):
        if payload[offset] == 0:
            if any(payload[offset:]):
                refuse()
            break
        space = payload.find(b" ", offset)
        length_bytes = payload[offset:space] if space >= 0 else b""
        if space < 0 or not length_bytes or any(byte not in b"0123456789" for byte in length_bytes):
            refuse()
        length = int(length_bytes)
        if length <= space - offset + 1 or offset + length > len(payload):
            refuse()
        record = payload[offset:offset + length]
        if not record.endswith(b"\n") or b"=" not in record[space - offset + 1:-1]:
            refuse()
        key, value = record[space - offset + 1:-1].split(b"=", 1)
        if not key:
            refuse()
        decoded_key = key.decode("utf-8", "surrogateescape")
        decoded_value = value.decode("utf-8", "surrogateescape")
        if decoded_key == "size":
            if "size" in records or not ascii_digits(decoded_value):
                refuse()
        records[decoded_key] = decoded_value
        offset += length
    return records


def pax_size(records: dict[str, str]) -> int | None:
    """Return a PAX size override; refuse a non-integer or negative value."""
    if "size" not in records:
        return None
    text = records["size"]
    if not ascii_digits(text):
        refuse()
    return int(text)


def validate_header_fields(block: bytes) -> int:
    """Parse required numeric header fields and return the ustar payload size."""
    tar_number(block[100:108])
    tar_number(block[108:116])
    tar_number(block[116:124])
    size = tar_number(block[124:136])
    tar_number(block[136:148])
    for field in (block[329:337], block[337:345]):
        if field.strip(b"\0 "):
            tar_number(field)
    return size


class TarFraming:
    """Require 512-byte headers, valid fields, PAX sizes, and two end-of-archive zero blocks."""

    def __init__(self):
        self.pending = bytearray()
        self.payload = 0
        self.payload_size = 0
        self.zeros = 0
        self.ended = False
        self.members = 0
        self.collecting_pax = b""
        self.pax_bytes = bytearray()
        self.local_pax: dict[str, str] = {}
        self.global_pax: dict[str, str] = {}
        self.local_pax_pending = False

    def feed(self, chunk: bytes) -> None:
        self.pending.extend(chunk)
        while len(self.pending) >= TAR_BLOCK:
            block = bytes(self.pending[:TAR_BLOCK])
            del self.pending[:TAR_BLOCK]
            self._block(block)

    def _block(self, block: bytes) -> None:
        if self.ended:
            if block != TAR_ZERO:
                refuse()
            return
        if self.payload:
            if self.collecting_pax:
                self.pax_bytes.extend(block)
            self.payload -= TAR_BLOCK
            if self.payload == 0 and self.collecting_pax:
                records = parse_pax_records(bytes(self.pax_bytes[:self.payload_size]))
                if self.collecting_pax == b"g":
                    self.global_pax.update(records)
                else:
                    if self.local_pax_pending:
                        refuse()
                    self.local_pax = records
                    self.local_pax_pending = True
                self.collecting_pax = b""
                self.pax_bytes.clear()
            return
        if block == TAR_ZERO:
            self.zeros += 1
            self.ended = self.zeros >= 2
            return
        if self.zeros or not tar_header_checksum_ok(block):
            refuse()
        size = validate_header_fields(block)
        kind = block[156:157]
        if kind in PAX_TYPES:
            if size > PAX_LIMIT or (kind == b"x" and self.local_pax_pending):
                refuse()
            self.collecting_pax = kind
            self.pax_bytes.clear()
        else:
            if kind not in {b"L", b"K"}:
                override = pax_size(self.local_pax)
                if override is None:
                    override = pax_size(self.global_pax)
                if override is not None:
                    size = override
                self.members += 1
                self.local_pax = {}
                self.local_pax_pending = False
        self.payload_size = size
        self.payload = ((size + TAR_BLOCK - 1) // TAR_BLOCK) * TAR_BLOCK

    def close(self) -> None:
        if self.pending or self.payload or self.collecting_pax or self.local_pax_pending or not self.ended:
            refuse()


class DecodedArchiveScanner:
    """Scan decoded gzip bytes once and let tarfile seek within that single pass."""

    def __init__(self, source, key):
        self.source = source
        self.scanner = KeyScanner(key) if key is not None else None
        self.framing = TarFraming()
        self.buffer = tempfile.SpooledTemporaryFile(max_size=8 * 1024 * 1024)
        self.position = 0
        self.filled = 0

    def readable(self) -> bool:
        return True

    def seekable(self) -> bool:
        return True

    def tell(self) -> int:
        return self.position

    def seek(self, offset: int, whence: int = 0) -> int:
        if whence == 1:
            offset += self.position
        elif whence == 2:
            while self._fill(1024 * 1024):
                pass
            offset += self.filled
        if offset < 0:
            refuse()
        self.position = offset
        return self.position

    def _fill(self, size: int) -> bytes:
        chunk = self.source.read(size)
        if not chunk:
            return b""
        if self.scanner is not None:
            self.scanner.check(chunk)
        self.framing.feed(chunk)
        self.buffer.seek(self.filled)
        self.buffer.write(chunk)
        self.filled += len(chunk)
        return chunk

    def read(self, size: int = -1) -> bytes:
        if size is None or size < 0:
            chunks = []
            while True:
                chunk = self.read(1024 * 1024)
                if not chunk:
                    return b"".join(chunks)
                chunks.append(chunk)
        while self.position > self.filled:
            if not self._fill(min(1024 * 1024, self.position - self.filled)):
                return b""
        if self.position < self.filled:
            self.buffer.seek(self.position)
            chunk = self.buffer.read(min(size, self.filled - self.position))
            self.position += len(chunk)
            if len(chunk) == size:
                return chunk
            return chunk + self.read(size - len(chunk))
        chunk = self._fill(size)
        self.position += len(chunk)
        return chunk

    def finish(self) -> None:
        while self.read(1024 * 1024):
            pass
        self.framing.close()
        self.buffer.close()
