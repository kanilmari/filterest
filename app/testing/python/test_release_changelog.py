"""Protect historical release boundaries and the deterministic changelog cut.

Exercise the same parser through preparation, release readiness and the
standalone source check, including the missing-version regression in #1066.
"""
from pathlib import Path
import sys

import pytest

ROOT = Path(__file__).resolve().parents[3]
if str(ROOT / "app") not in sys.path:
    sys.path.insert(0, str(ROOT / "app"))
from server_tools.release import release_changelog as changelog


PREAMBLE = "<!-- history  -->\r\n# Changelog\n\n"
EMPTY = "## [Unreleased]\n\n"
BODY = "- First change.  \n\n<!-- keep this -->\n- Second change.\n"
OLD = "## [1.2.3] - 2026-09-01\n\n- Previous release.\n"
CURRENT = "## [1.2.4] - 2026-09-11\n\n"
SOURCE = PREAMBLE + EMPTY + " \n" + BODY + "\n \n" + OLD
CUT = PREAMBLE + EMPTY + CURRENT + BODY + "\n" + OLD
HEADING_ERROR = "exactly one '## [Unreleased]' heading must appear above every version section"
MALFORMED = ("line 3: heading '## [1.2.4]- 2026-09-11' must read "
             "'## [<major>.<minor>.<patch>] - <YYYY-MM-DD>'")
MISSING = "no '## [1.2.4] - YYYY-MM-DD' section"


def test_repository_history_preserves_release_boundaries():
    text = (ROOT / "CHANGELOG.md").read_bytes().decode()
    changelog.check_source(text, (ROOT / "app/VERSION_APP").read_text().strip())
    _, sections = changelog.parse(text)
    history = {s.version: s for s in sections[1:]}
    for version, date, count in (("9.7.0", "2026-12-19", 7), ("9.6.28", "2026-12-12", 13),
                                 ("9.6.27", "2026-12-07", 4)):
        section = history[version]
        assert section.date == date
        assert len(changelog.entries(section)) == count
        assert sum(line.startswith("- ") for line in section.body) == count
    for section in sections[sections.index(history["9.7.0"]):]:
        for line in section.body:
            assert not line.startswith(("- Update archives now use standard gzip store mode.",
                                        "- A version-only application bump no longer starts the heavy installation suite"))


@pytest.mark.parametrize("timestamp,expected", [
    ("2026-12-19T21:59:59Z", "2026-12-19"),
    ("2026-12-19T22:00:00Z", "2026-12-20"),
    ("2026-06-30T21:00:00Z", "2026-07-01"),
])
def test_helsinki_dates(timestamp, expected):
    assert changelog.release_date(timestamp) == expected


@pytest.mark.parametrize("timestamp", ["yesterday", "2026-02-29T00:00:00Z", "2026-1-01T00:00:00Z"])
def test_invalid_timestamp(timestamp):
    with pytest.raises(changelog.ChangelogError) as failure:
        changelog.release_date(timestamp)
    assert str(failure.value) == f"invalid UTC created_at: {timestamp!r}"


def test_exact_cut_and_repeat():
    text, summary = changelog.finalize(SOURCE, "1.2.4", "2026-09-11")
    assert text == CUT
    assert summary == {"version": "1.2.4", "date": "2026-09-11", "entries_moved": 3, "already_finalized": False}
    changelog.require_release_ready(text, "1.2.4", "2026-09-11")
    assert changelog.finalize(text, "1.2.4", "2026-09-11") == (
        CUT, {"version": "1.2.4", "date": "2026-09-11", "entries_moved": 0, "already_finalized": True})


@pytest.mark.parametrize("text,message", [
    (EMPTY + OLD, "no entries under [Unreleased] to release as 1.2.4; record this release's changes there first"),
    (EMPTY + BODY + CURRENT + BODY, "entries exist both under [Unreleased] and under an existing [1.2.4] section; "
     "keep them only under [Unreleased] and let release preparation write the version heading"),
    (CUT.replace("09-11", "09-10"), "[1.2.4] is already dated 2026-09-10, but this candidate is dated 2026-09-11 (Europe/Helsinki)"),
    (EMPTY + CURRENT.replace("] -", "]-") + BODY, MALFORMED),
    (EMPTY + EMPTY, HEADING_ERROR),
    (OLD + EMPTY, HEADING_ERROR),
    (OLD, HEADING_ERROR),
    (EMPTY + OLD + OLD, "line 6: duplicate version [1.2.3]"),
    (EMPTY + OLD + CURRENT + BODY, "line 6: versions must be strictly descending"),
    (EMPTY + CURRENT + "- Change\n" + OLD.replace("09-01", "09-12"), "line 6: dates must be non-increasing"),
])
def test_finalize_refuses_invalid_source(text, message):
    with pytest.raises(changelog.ChangelogError) as failure:
        changelog.finalize(text, "1.2.4", "2026-09-11")
    assert str(failure.value) == message


@pytest.mark.parametrize("text,message", [
    (EMPTY + "- Late\n" + CURRENT + BODY, "1 unversioned entries remain under [Unreleased]; "
     "a release must not leave publishable changes without a version"),
    (EMPTY + OLD, MISSING),
    (EMPTY + CURRENT + OLD, "section [1.2.4] has no entries"),
    (EMPTY + CURRENT.replace("09-11", "13-01") + BODY, "line 3: invalid date 2026-13-01"),
    (CUT.replace("09-11", "09-10"), "[1.2.4] is dated 2026-09-10, expected 2026-09-11 "
     "(Europe/Helsinki date of the candidate's creation time)"),
    (EMPTY + CURRENT.replace("1.2.4", "1.2.5") + BODY + CURRENT + BODY,
     "[1.2.4] must be the newest version section, directly below [Unreleased]"),
    (EMPTY + CURRENT.replace("] -", "]-") + BODY, MALFORMED),
])
def test_release_readiness_refusals(text, message):
    with pytest.raises(changelog.ChangelogError) as failure:
        changelog.require_release_ready(text, "1.2.4", "2026-09-11")
    assert str(failure.value) == message


def test_unreleased_entries_cannot_substitute_for_current_version():
    changelog.check_source(SOURCE, "1.2.3")
    with pytest.raises(changelog.ChangelogError) as failure:
        changelog.check_source(SOURCE, "1.2.4")
    assert str(failure.value) == MISSING


def test_cli_checks_target_version_and_reports_failures(tmp_path, capsys):
    (tmp_path / "app").mkdir()
    marker = tmp_path / "app/VERSION_APP"
    marker.write_text("1.2.3\n")
    args = ["--check", "--target", str(tmp_path)]
    assert changelog.main(args) == 1
    assert capsys.readouterr() == ("", "release changelog check failed: CHANGELOG.md is missing\n")
    (tmp_path / "CHANGELOG.md").write_text(SOURCE)
    assert changelog.main(args) == 0
    assert capsys.readouterr() == ("Release changelog check passed for [1.2.3].\n", "")
    marker.write_text("1.2.4\n")
    assert changelog.main(args) == 1
    assert capsys.readouterr() == ("", f"release changelog check failed: {MISSING}\n")


def test_first_release_preserves_body_whitespace_and_adds_final_newline():
    text = EMPTY + "\n- First.  \r\n\r\n- Last.  "
    assert changelog.finalize(text, "1.2.4", "2026-09-11") == (
        EMPTY + CURRENT + "- First.  \r\n\r\n- Last.  \n",
        {"version": "1.2.4", "date": "2026-09-11", "entries_moved": 2, "already_finalized": False})
