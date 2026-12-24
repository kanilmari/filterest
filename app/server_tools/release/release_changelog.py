"""Cut the cumulative release history and verify it at each release gate.

This module also runs directly from a source checkout, without project imports.
Keep the transformation deterministic so promotion can replay it from Git.
"""
import argparse
from dataclasses import dataclass
import datetime as dt
from pathlib import Path
import re
import sys
from zoneinfo import ZoneInfo

CHANGELOG = "CHANGELOG.md"
RELEASE_TIMEZONE = ZoneInfo("Europe/Helsinki")
VERSION_HEADING = re.compile(r"## \[(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)\] - (\d{4}-\d{2}-\d{2})\Z")
UNRELEASED = "## [Unreleased]"


class ChangelogError(ValueError):
    """The source history or its proposed release cut is invalid."""


@dataclass(frozen=True)
class Section:
    version: str | None
    date: str | None
    line: int
    body: tuple[str, ...]


def entries(section):
    return tuple(line for line in section.body if line.strip())


def parse(text):
    """Index headings by one-based line number, preserving original line endings."""
    lines = text.splitlines(keepends=True)
    headings = [(n, line.rstrip("\r\n")) for n, line in enumerate(lines, 1) if line.startswith("## ")]
    if not headings or headings[0][1] != UNRELEASED or sum(h == UNRELEASED for _, h in headings) != 1:
        raise ChangelogError("exactly one '## [Unreleased]' heading must appear above every version section")
    sections = []
    seen = set()
    previous = None
    for index, (number, heading) in enumerate(headings):
        end = headings[index + 1][0] - 1 if index + 1 < len(headings) else len(lines)
        body = tuple(lines[number:end])
        if index == 0:
            sections.append(Section(None, None, number, body))
            continue
        match = VERSION_HEADING.fullmatch(heading)
        if not match:
            raise ChangelogError(f"line {number}: heading {heading!r} must read "
                                 "'## [<major>.<minor>.<patch>] - <YYYY-MM-DD>'")
        version = ".".join(match.groups()[:3])
        date = match[4]
        try:
            dt.date.fromisoformat(date)
        except ValueError as error:
            raise ChangelogError(f"line {number}: invalid date {date}") from error
        parts = tuple(map(int, match.groups()[:3]))
        if version in seen:
            raise ChangelogError(f"line {number}: duplicate version [{version}]")
        if previous is not None:
            if parts >= previous:
                raise ChangelogError(f"line {number}: versions must be strictly descending")
            if date > sections[-1].date:
                raise ChangelogError(f"line {number}: dates must be non-increasing")
        if not any(line.startswith("- ") and line[2:].strip() for line in body):
            raise ChangelogError(f"section [{version}] has no entries")
        seen.add(version)
        previous = parts
        sections.append(Section(version, date, number, body))
    return lines[:headings[0][0] - 1], sections


def release_date(created_at: str) -> str:
    try:
        if not re.fullmatch(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ", created_at):
            raise ValueError
        timestamp = dt.datetime.strptime(created_at, "%Y-%m-%dT%H:%M:%SZ")
        return timestamp.replace(tzinfo=dt.timezone.utc).astimezone(RELEASE_TIMEZONE).date().isoformat()
    except (ValueError, OverflowError) as error:
        raise ChangelogError(f"invalid UTC created_at: {created_at!r}") from error


def finalize(text, version, date):
    preamble, sections = parse(text)
    pending = entries(sections[0])
    existing = next((s for s in sections if s.version == version), None)
    summary = {"version": version, "date": date, "entries_moved": len(pending),
               "already_finalized": existing is not None}
    if existing:
        if pending:
            raise ChangelogError(f"entries exist both under [Unreleased] and under an existing [{version}] section; "
                                 "keep them only under [Unreleased] and let release preparation write the version heading")
        if existing.date != date:
            raise ChangelogError(f"[{version}] is already dated {existing.date}, but this candidate is dated {date} (Europe/Helsinki)")
        return text, summary
    if not pending:
        raise ChangelogError(f"no entries under [Unreleased] to release as {version}; record this release's changes there first")

    # Trim only whole blank lines. Preserve indentation, trailing spaces,
    # comments and line endings inside the reviewed body and older history.
    body = sections[0].body
    start, end = body.index(pending[0]), len(body)
    while not body[end - 1].strip():
        end -= 1
    cut = "".join(preamble) + f"{UNRELEASED}\n\n## [{version}] - {date}\n\n"
    cut += "".join(body[start:end])
    if not cut.endswith("\n"):
        cut += "\n"
    if len(sections) > 1:
        cut += "\n" + "".join(text.splitlines(keepends=True)[sections[1].line - 1:])
    parse(cut)
    return cut, summary


def version_section(sections, version):
    for section in sections[1:]:
        if section.version == version:
            return section
    raise ChangelogError(f"no '## [{version}] - YYYY-MM-DD' section")


def require_release_ready(text, version, date):
    _, sections = parse(text)
    count = len(entries(sections[0]))
    if count:
        raise ChangelogError(f"{count} unversioned entries remain under [Unreleased]; "
                             "a release must not leave publishable changes without a version")
    section = version_section(sections, version)
    if section != sections[1]:
        raise ChangelogError(f"[{version}] must be the newest version section, directly below [Unreleased]")
    if section.date != date:
        raise ChangelogError(f"[{version}] is dated {section.date}, expected {date} "
                             "(Europe/Helsinki date of the candidate's creation time)")


def check_source(text, current_version):
    _, sections = parse(text)
    version_section(sections, current_version)


def read_changelog(path):
    try:
        return path.read_bytes().decode("utf-8")
    except FileNotFoundError as error:
        raise ChangelogError("CHANGELOG.md is missing") from error
    except (OSError, UnicodeError) as error:
        raise ChangelogError(str(error)) from error


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", required=True)
    parser.add_argument("--target", type=Path, required=True)
    args = parser.parse_args(argv)
    try:
        text = read_changelog(args.target / CHANGELOG)
        version = (args.target / "app/VERSION_APP").read_text(encoding="utf-8").strip()
        check_source(text, version)
    except (OSError, ValueError) as error:
        print(f"release changelog check failed: {error}", file=sys.stderr)
        return 1
    print(f"Release changelog check passed for [{version}].")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
