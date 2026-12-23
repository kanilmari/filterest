#!/usr/bin/env python3
# publish_release.py
# Publishes fully verified public bundles authorized by chat approval or signatures.
# Connects reviewed final Git history and owner authorization to exact GitHub readback.
# Preserves existing tags/releases and reports partial remote operations truthfully.
"""Publish verified standalone Filterest assets through an explicit local command.

Binds reviewed Git history, final binaries, account policy and GitHub readback.
Planning is read-only; publication preserves existing tags and releases and
reports partial remote progress without deleting or overwriting remote state.
"""
from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

APP_ROOT = Path(__file__).resolve().parents[2]
if str(APP_ROOT) not in sys.path:
    sys.path.insert(0, str(APP_ROOT))

from server_tools.release import release_changelog
from server_tools.release.github_actions_policy import GitHubRead, audit_account_policy

from server_tools.lib.repository_details import load_repository_details, RepositoryDetailsError

BRANCH = "main"
REMOTE = "origin"
SHA = re.compile(r"[0-9a-f]{40}\Z")


class PublicationError(ValueError):
    """A failed publication boundary, optionally carrying partial remote state."""

    def __init__(self, message, remote_state=None):
        super().__init__(message)
        self.remote_state = remote_state


def command(arguments, *, text=True, input=None):
    details = load_repository_details()
    return subprocess.run(arguments, check=True, capture_output=True, text=text,
                          input=input, timeout=300, env={**os.environ, "GOWORK": "off", "GH_HOST": details.host,
                                                        "GIT_TERMINAL_PROMPT": "0", "GH_PROMPT_DISABLED": "1"})


def git(root, *arguments):
    return command(["git", "-C", str(root), *arguments]).stdout.strip()


class GitHub(GitHubRead):
    """The GitHub boundary; each operation names its host and repository."""

    def __init__(self):
        details = load_repository_details()
        super().__init__(command, host=details.host)

    def upload(self, tag, paths):
        details = load_repository_details()
        command(["gh", "release", "upload", tag, *map(str, paths),
                 "--repo", details.cli_repository])

    def download(self, asset_id):
        details = load_repository_details()
        return command(["gh", "api", "--hostname", details.host,
                        "-H", "Accept: application/octet-stream",
                        f"repos/{details.repository}/releases/assets/{asset_id}"], text=False).stdout


def audit_actions(github):
    details = load_repository_details()
    return audit_account_policy(details.owner, {details.owner + "/try_it_html"}, github=github,
                                required_repositories={details.repository})


def owner_approval_bytes(path, maximum=64 << 10):
    """Read operator-supplied authorization/evidence without following links."""
    from server_tools.release.bundle_contract import bounded_input_bytes
    if path is None:
        raise PublicationError("unsigned publication requires --owner-approval with the owner's chat approval")
    path = Path(path).absolute()
    if any(parent.is_symlink() for parent in (path, *path.parents)):
        raise PublicationError("owner approval path must not contain a symlink")
    return bounded_input_bytes(path, maximum)


def unique_approval_fields(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise PublicationError("owner approval contains duplicate fields")
        result[key] = value
    return result


def read_owner_approval(path, commit, manifest_sha256, created_at):
    """Keep the ordinary seven-field, post-build owner approval contract."""
    details = load_repository_details()
    approval = json.loads(owner_approval_bytes(path), object_pairs_hook=unique_approval_fields)
    fields = {"schema_version", "approval_type", "owner", "approved_at", "wording",
              "published_commit", "manifest_sha256"}
    if (not isinstance(approval, dict) or set(approval) != fields
            or type(approval["schema_version"]) is not int or approval["schema_version"] != 1
            or approval["approval_type"] != "owner_chat_approval" or approval["owner"] != details.owner
            or approval["published_commit"] != commit or approval["manifest_sha256"] != manifest_sha256
            or not isinstance(approval["wording"], str) or not approval["wording"].strip()):
        raise PublicationError("owner approval must record the owner's chat wording and exact reviewed commit/manifest")
    timestamp = approval["approved_at"]
    if not isinstance(timestamp, str) or not re.fullmatch(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z", timestamp):
        raise PublicationError("owner approval timestamp must be UTC YYYY-MM-DDTHH:MM:SSZ")
    approved = dt.datetime.strptime(timestamp, "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=dt.timezone.utc)
    if timestamp < created_at or approved > dt.datetime.now(dt.timezone.utc):
        raise PublicationError("owner approval must follow the published identity and cannot be in the future")
    return approval


def read_owner_advance_approval(path, commit, manifest_sha256, created_at, version):
    """Separate conditional chat authorization from later, reviewed-byte binding.

    Both are agent records, not signatures. A transcript date is deliberately
    not promoted into an invented precise chat approval timestamp.
    """
    from zoneinfo import ZoneInfo, ZoneInfoNotFoundError

    record = json.loads(owner_approval_bytes(path), object_pairs_hook=unique_approval_fields)
    fields = {"schema_version", "approval_type", "owner", "authorization", "binding"}
    if (not isinstance(record, dict) or set(record) != fields
            or type(record["schema_version"]) is not int or record["schema_version"] != 1
            or record["approval_type"] != "owner_chat_advance_approval"
            or record["owner"] != load_repository_details().owner):
        raise PublicationError("advance approval must identify the owner and explicit authorization/binding mode")
    authorization, binding = record["authorization"], record["binding"]
    auth_fields = {"chat_date", "chat_timezone", "recorded_at", "wording", "target_version"}
    binding_fields = {"published_commit", "manifest_sha256", "bound_at", "review_completed_at",
                      "review_file", "review_sha256"}
    if (not isinstance(authorization, dict) or set(authorization) != auth_fields
            or not isinstance(binding, dict) or set(binding) != binding_fields
            or any(not isinstance(value, str) or not value.strip()
                   for value in [*authorization.values(), *binding.values()])):
        raise PublicationError("advance approval requires exact nonempty provenance and final-binding fields")
    if (not re.fullmatch(r"\d+\.\d+\.\d+", authorization["target_version"])
            or authorization["target_version"] != version
            or not SHA.fullmatch(binding["published_commit"]) or binding["published_commit"] != commit
            or not re.fullmatch(r"[0-9a-f]{64}", binding["manifest_sha256"])
            or binding["manifest_sha256"] != manifest_sha256):
        raise PublicationError("advance approval must bind the declared target version and exact reviewed commit/manifest")

    def timestamp(value, label):
        if not re.fullmatch(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z", value):
            raise PublicationError(label + " must be UTC YYYY-MM-DDTHH:MM:SSZ")
        return dt.datetime.strptime(value, "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=dt.timezone.utc)

    if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", authorization["chat_date"]):
        raise PublicationError("advance authorization chat_date must be the known local YYYY-MM-DD")
    try:
        chat_date = dt.date.fromisoformat(authorization["chat_date"])
        timezone = ZoneInfo(authorization["chat_timezone"])
    except (ValueError, ZoneInfoNotFoundError) as error:
        raise PublicationError("advance authorization needs a real local chat date and IANA timezone") from error
    recorded = timestamp(authorization["recorded_at"], "transcript recorded_at")
    reviewed = timestamp(binding["review_completed_at"], "review_completed_at")
    bound = timestamp(binding["bound_at"], "bound_at")
    published = timestamp(created_at, "published identity created_at")
    if (chat_date > recorded.astimezone(timezone).date() or recorded > reviewed
            or not published <= reviewed <= bound <= dt.datetime.now(dt.timezone.utc)):
        raise PublicationError("advance binding must follow the actual completed final review; provenance cannot be future-dated")

    # Keep evidence next to the explicit operator record, outside the payload.
    # Require the actual reviewer output to name the tuple, so an old PASS for
    # another version/commit/bundle cannot be replayed as final-byte approval.
    name = binding["review_file"]
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.-]{0,127}", name):
        raise PublicationError("review_file must be a plain sibling evidence filename")
    evidence = owner_approval_bytes(Path(path).absolute().parent / name, 1 << 20)
    if (not re.fullmatch(r"[0-9a-f]{64}", binding["review_sha256"])
            or hashlib.sha256(evidence).hexdigest() != binding["review_sha256"]):
        raise PublicationError("advance review evidence bytes changed")
    try:
        report = evidence.decode("utf-8")
    except UnicodeDecodeError as error:
        raise PublicationError("advance review evidence must be valid UTF-8") from error
    verdicts = [line.strip().strip("*").strip()
                for line in re.findall(r"(?m)^[ \t]*(?:\*\*)?VERDICT:.*$", report)]
    # A quoted, bulleted or differently cased contradictory verdict still
    # makes the report ambiguous; accepting only its final-looking line would
    # hide that contradiction. The accepted PASS itself stays a plain/bold line.
    verdict_markers = re.findall(r"(?i)\bVERDICT(?:\*\*)?[ \t]*:", report)
    limitations = re.search(r"(?m)^[ \t]*(?:\*\*)?Not verified(?:\*\*)?:(?:\*\*)?(?:[ \t].*)?$", report)
    target = f"PUBLICATION_TARGET: {version} {commit} {manifest_sha256}"
    targets = re.findall(r"(?m)^PUBLICATION_TARGET:.*$", report)
    if len(verdict_markers) != 1 or verdicts != ["VERDICT: PASS"] or targets != [target] or not limitations:
        raise PublicationError("advance approval needs one PASS review naming the exact final publication target and limitations")
    return record


def inspect_local(root, expected_commit, expected_version, assets_dir, trust_policy=None,
                  minimum_trust_policy_revision=None, owner_approval=None, owner_advance_approval=None):
    """Bind final release history and every distributed byte before network work."""
    from server_tools.release.bundle_contract import SIGNATURES_NAME
    from server_tools.release.bundle_verifier import verify_signed_bundle, verify_unsigned_bundle
    from server_tools.release.promote_release import validate_published_source

    details = load_repository_details()
    if not SHA.fullmatch(expected_commit):
        raise PublicationError("--published-commit must be a full lowercase Git commit")
    if Path(git(root, "rev-parse", "--show-toplevel")).resolve() != root:
        raise PublicationError("target must own the standalone Git repository")
    if git(root, "branch", "--show-current") != BRANCH:
        raise PublicationError("publication requires the approved main branch")
    allowed_urls = details.remote_urls()
    for options in (["--all"], ["--all", "--push"]):
        urls = git(root, "remote", "get-url", *options, REMOTE).splitlines()
        if len(urls) != 1 or urls[0] not in allowed_urls:
            raise PublicationError("origin must have one approved GitHub fetch and push URL")
    if git(root, "config", "--type=bool", "--default=false", "--get", "remote.origin.mirror") != "false":
        raise PublicationError("origin mirror pushes are not permitted for release publication")
    history = validate_published_source(root, expected_commit)
    local_tag = "refs/tags/v" + expected_version
    if git(root, "for-each-ref", "--format=%(refname)", local_tag):
        raise PublicationError("local release tag already exists; existing tags are never replaced")
    version = (root / "app/VERSION_APP").read_text().strip()
    if version != expected_version:
        raise PublicationError("--expect-version does not match the final published source")
    # Any signature entry (including a broken symlink) or explicit trust input
    # selects the existing signed path. Failed signing must never fall back.
    signatures = assets_dir / SIGNATURES_NAME
    signed = signatures.exists() or signatures.is_symlink() or trust_policy is not None or minimum_trust_policy_revision is not None
    approval = None
    if owner_approval is not None and owner_advance_approval is not None:
        raise PublicationError("select exactly one owner approval mode")
    if signed:
        if owner_advance_approval is not None:
            raise PublicationError("advance chat approval cannot replace selected signed verification")
        assets = verify_signed_bundle(root, assets_dir, expected_commit, trust_policy, minimum_trust_policy_revision,
                                      composition="filterest")
    else:
        if owner_approval is None and owner_advance_approval is None:
            raise PublicationError("unsigned publication requires --owner-approval with the owner's chat approval")
        approval_path = Path(owner_approval or owner_advance_approval).resolve()
        if approval_path == assets_dir or assets_dir in approval_path.parents:
            raise PublicationError("owner approval must be outside the bundle directory")
        assets = verify_unsigned_bundle(root, assets_dir, expected_commit)
        if assets["composition"]["id"] != "filterest":
            raise PublicationError("public publication requires the Filterest-only composition")
        if owner_advance_approval is not None:
            approval = read_owner_advance_approval(owner_advance_approval, expected_commit, assets["manifest_sha256"],
                                                  history["published_identity"]["created_at"], expected_version)
        else:
            approval = read_owner_approval(owner_approval, expected_commit, assets["manifest_sha256"],
                                           history["published_identity"]["created_at"])
    if assets.get("app_version") != version or assets.get("source_commit") != expected_commit:
        raise PublicationError("asset verification does not identify the final version and commit")
    notes = (root / "app/docs/publication/RELEASE_NOTES.md").read_text(encoding="utf-8")
    if not notes.strip():
        raise PublicationError("reviewed release notes must not be empty")
    try:
        date = release_changelog.release_date(history["candidate_identity"]["created_at"])
        text = release_changelog.read_changelog(root / release_changelog.CHANGELOG)
        release_changelog.require_release_ready(text, version, date)
        if date > dt.datetime.now(release_changelog.RELEASE_TIMEZONE).date().isoformat():
            raise PublicationError(f"CHANGELOG.md: [{version}] is dated in the future ({date}, Europe/Helsinki)")
    except release_changelog.ChangelogError as error:
        raise PublicationError(f"CHANGELOG.md: {error}") from error
    return {"repository": details.repository, "branch": BRANCH, "published_commit": expected_commit,
            "version": version, "tag": "v" + version, "history": history, "verified_assets": assets,
            "release_notes": notes, "signing_status": "signed" if signed else "unsigned",
            **({"owner_approval": approval} if approval is not None else {})}


def read_remote_refs(root, tag):
    result = git(root, "ls-remote", REMOTE, "refs/heads/" + BRANCH,
                 "refs/tags/" + tag, "refs/tags/" + tag + "^{}")
    refs = {}
    expected = {"refs/heads/" + BRANCH, "refs/tags/" + tag, "refs/tags/" + tag + "^{}"}
    for line in result.splitlines():
        fields = line.split()
        if len(fields) != 2 or not SHA.fullmatch(fields[0]) or fields[1] not in expected or fields[1] in refs:
            raise PublicationError("Git remote returned malformed or unexpected refs")
        refs[fields[1]] = fields[0]
    if "refs/heads/" + BRANCH not in refs:
        raise PublicationError("approved remote main branch is missing")
    return refs


def inspect_remote(root, local, github):
    """Reject existing release/tag state and any branch that cannot fast-forward."""
    details = load_repository_details()
    policy = audit_actions(github)
    repository = github.api("repos/" + details.repository)
    if (not isinstance(repository, dict) or repository.get("full_name") != details.repository
            or not isinstance(repository.get("owner"), dict) or repository["owner"].get("login") != details.owner
            or repository.get("private") is not False or repository.get("archived") is not False
            or repository.get("disabled") is not False or not isinstance(repository.get("permissions"), dict)
            or repository["permissions"].get("push") is not True):
        raise PublicationError("GitHub target must be the approved public active repository with push permission")
    refs = read_remote_refs(root, local["tag"])
    if any(ref.startswith("refs/tags/") for ref in refs):
        raise PublicationError("release tag already exists; existing tags are never replaced")
    remote_commit = refs["refs/heads/" + BRANCH]
    try:
        git(root, "merge-base", "--is-ancestor", remote_commit, local["published_commit"])
    except subprocess.CalledProcessError as error:
        raise PublicationError("remote main is ahead, divergent, or unavailable locally; fetch and reconcile before publication") from error
    releases = github.pages(f"repos/{details.repository}/releases?per_page=100")
    for release in releases:
        if not isinstance(release, dict) or not isinstance(release.get("tag_name"), str):
            raise PublicationError("GitHub release inventory is malformed")
        if release["tag_name"] == local["tag"]:
            raise PublicationError("GitHub release already exists; existing releases are never replaced")
    return {"main_commit": remote_commit, "actions_policy": policy}


def verify_refs(root, local):
    refs = read_remote_refs(root, local["tag"])
    commit = local["published_commit"]
    if refs.get("refs/heads/" + BRANCH) != commit:
        raise PublicationError("remote main no longer identifies the published commit")
    target = refs.get("refs/tags/" + local["tag"] + "^{}", refs.get("refs/tags/" + local["tag"]))
    if target != commit:
        raise PublicationError("remote release tag does not identify the published commit")
    return refs


def verify_release(github, release_id, local, *, draft):
    """Download every remote asset; names and hashes must equal the local set."""
    details = load_repository_details()
    release = github.api(f"repos/{details.repository}/releases/{release_id}")
    if (not isinstance(release, dict) or release.get("id") != release_id
            or release.get("tag_name") != local["tag"] or release.get("name") != "Filterest " + local["version"]
            or release.get("draft") is not draft or release.get("prerelease") is not False):
        raise PublicationError("GitHub release identity or maturity changed")
    if release.get("body") != local["release_notes"]:
        raise PublicationError("GitHub release notes differ from reviewed source")
    assets = github.pages(f"repos/{details.repository}/releases/{release_id}/assets?per_page=100")
    actual = {}
    remote_sizes = {}
    expected = local["verified_assets"]["assets"]
    sizes = local["verified_assets"]["sizes"]
    for asset in assets:
        if (not isinstance(asset, dict) or not isinstance(asset.get("name"), str)
                or type(asset.get("id")) is not int or asset["id"] <= 0
                or asset.get("state") != "uploaded" or asset["name"] in actual or asset["id"] in actual.values()
                or type(asset.get("size")) is not int or asset["size"] <= 0):
            raise PublicationError("GitHub release asset inventory is incomplete or malformed")
        actual[asset["name"]] = asset["id"]
        remote_sizes[asset["name"]] = asset["size"]
        if asset.get("digest") is not None and asset["name"] in expected and asset["digest"] != "sha256:" + expected[asset["name"]]:
            raise PublicationError("GitHub uploaded asset digest differs from the verified bundle")
    if set(actual) != set(expected):
        raise PublicationError("GitHub release asset names differ from the complete verified local set")
    if remote_sizes != sizes:
        raise PublicationError("GitHub uploaded asset sizes differ from the verified bundle")
    hashes = {}
    for name, asset_id in sorted(actual.items()):
        data = github.download(asset_id)
        if len(data) != sizes[name]:
            raise PublicationError("GitHub downloaded asset size differs from the verified bundle")
        hashes[name] = hashlib.sha256(data).hexdigest()
    if hashes != expected:
        raise PublicationError("GitHub release asset bytes differ from the verified local build")
    return {"release_id": release_id, "url": release.get("html_url"), "asset_sha256": hashes}


def publish(args, github=None):
    """Plan by default, or publish once after repeating all local/remote guards."""
    details = load_repository_details()
    github = github or GitHub()
    root, assets_dir = args.target.resolve(), args.assets_dir.resolve()
    policy = getattr(args, "trust_policy", None)
    revision = getattr(args, "minimum_trust_policy_revision", None)
    approval = getattr(args, "owner_approval", None)
    advance = getattr(args, "owner_advance_approval", None)
    local = inspect_local(root, args.published_commit, args.expect_version, assets_dir, policy, revision, approval, advance)
    remote = inspect_remote(root, local, github)
    report = {key: value for key, value in local.items() if key != "release_notes"}
    report.update({"mode": "plan", "remote": remote, "publication_verified": False})
    if not args.apply:
        return report

    state = {"phase": "preflight", "repository": details.repository, "tag": local["tag"],
             "published_commit": args.published_commit, "release_id": None}
    try:
        refreshed = inspect_local(root, args.published_commit, args.expect_version, assets_dir, policy, revision, approval, advance)
        if refreshed != local:
            raise PublicationError("local publication inputs changed after planning")
        remote = inspect_remote(root, local, github)
        state["phase"] = "push_requested"
        # Explicit refs avoid push.default and automatic followed tags. Mirror
        # configuration is refused in preflight. No local tag is created;
        # --atomic prevents a branch-only Git push result.
        git(root, "-c", "push.followTags=false", "push", "--atomic", REMOTE,
            local["published_commit"] + ":refs/heads/" + BRANCH,
            local["published_commit"] + ":refs/tags/" + local["tag"])
        state["phase"] = "refs_pushed"
        verify_refs(root, local)
        state["phase"] = "draft_creation_requested"
        draft = github.api(f"repos/{details.repository}/releases", method="POST", payload={
            "tag_name": local["tag"], "target_commitish": local["published_commit"],
            "name": "Filterest " + local["version"], "body": local["release_notes"],
            "draft": True, "prerelease": False,
        })
        if not isinstance(draft, dict) or type(draft.get("id")) is not int or draft["id"] <= 0:
            raise PublicationError("GitHub did not identify the created draft")
        state.update({"phase": "draft_created", "release_id": draft["id"]})
        release_id = draft["id"]
        # Verify identity before upload; contents are checked after all uploads.
        if draft.get("tag_name") != local["tag"] or draft.get("draft") is not True:
            raise PublicationError("created draft does not identify the selected release")
        state["phase"] = "asset_upload_requested"
        github.upload(local["tag"], [assets_dir / name for name in sorted(local["verified_assets"]["assets"])])
        state["phase"] = "assets_uploaded"
        verify_release(github, release_id, local, draft=True)
        verify_refs(root, local)
        # Recheck final bytes and source before making the verified draft public.
        if inspect_local(root, args.published_commit, args.expect_version, assets_dir, policy, revision, approval, advance) != local:
            raise PublicationError("local publication inputs changed during upload")
        audit_actions(github)
        state["phase"] = "publication_requested"
        github.api(f"repos/{details.repository}/releases/{release_id}", method="PATCH",
                   payload={"draft": False})
        state["phase"] = "release_published"
        readback = verify_release(github, release_id, local, draft=False)
        refs = verify_refs(root, local)
        state["phase"] = "verified"
        report.update({"mode": "published", "publication_verified": True,
                       "remote": remote, "remote_state": state, "readback": readback, "remote_refs": refs})
        return report
    except Exception as error:
        raise PublicationError(str(error), state) from error


def parse_args(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument("--target", type=Path, default=APP_ROOT.parent)
    parser.add_argument("--expect-version", required=True)
    parser.add_argument("--published-commit", required=True)
    parser.add_argument("--assets-dir", type=Path, required=True)
    authorization = parser.add_mutually_exclusive_group()
    authorization.add_argument("--owner-approval", type=Path,
                        help="Agent-recorded owner chat approval JSON for unsigned publication, outside the bundle")
    authorization.add_argument("--owner-advance-approval", type=Path,
                        help="Explicit advance chat authorization and later final-review binding JSON, outside the bundle")
    parser.add_argument("--trust-policy", type=Path,
                        help="Protected independently provisioned policy outside source and bundle")
    parser.add_argument("--minimum-trust-policy-revision", type=int,
                        help="Independent operator revision floor retained outside release/restoration data")
    parser.add_argument("--apply", action="store_true", help="Publish the verified new release")
    parser.add_argument("--json", action="store_true")
    return parser.parse_args(argv)


def main(argv=None):
    args = parse_args(argv)
    try:
        details = load_repository_details()
        report = publish(args)
    except RepositoryDetailsError as error:
        print(str(error), file=sys.stderr)
        return 1
    except Exception as error:
        failure = {"error": str(error), "publication_verified": False,
                   "remote_state": getattr(error, "remote_state", None)}
        print(json.dumps(failure, indent=2), file=sys.stderr)
        return 1
    if args.json:
        print(json.dumps(report, indent=2))
    else:
        print(f"Filterest {report['version']}: {report['mode']}")
        print(f"Target: {details.repository} {report['tag']} at {report['published_commit']}")
        print("Publication verified: " + str(report["publication_verified"]).lower())
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
