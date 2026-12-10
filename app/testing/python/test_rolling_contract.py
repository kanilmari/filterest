# test_rolling_contract.py
# Exercises authoritative Go coexistence checks through the Python release bridge.
# Connects real synthetic bundle assembly, detached proofs and installation readback.
# Uses only throwaway fixture history/keys; no database, Docker or live application.
"""A verified compatibility declaration never grants parallel runtime activation."""
from __future__ import annotations

from copy import deepcopy
from datetime import datetime, timedelta, timezone
import hashlib
import json
import os
from pathlib import Path
import subprocess

import pytest

from release_bundle_fixture import create_assets
from update_verification_fixture import (
    original_candidate, candidate, release_candidate, local_contract_bridge,
    unsigned_bundle, installation_bundle, bundle_go_tools,
)
from server_tools.release import build_bundle, bundle_contract, bundle_verifier, rolling_contract
from server_tools.update_verification import verify_update as update_verifier
from server_tools.versioning.release_contract_v1 import canonical_json_line

APP = Path(__file__).resolve().parents[2]


def reviewed_specification(manifest):
    """Use a complete different old identity and the exact declared old SQL route."""
    start = manifest["database"]["supported_starts"][0]
    old = deepcopy(manifest["build_identity"])
    old.update(app_version=start["app_version"], created_at="2026-09-10T00:00:00Z",
               ledger_record_sha256="d" * 64)
    old["source"]["commit"] = "b" * 40
    old["database"]["target_version"] = start["database_version"]
    old["build_id"] = f"filterest-{old['app_version']}-stable-runtime-{old['source']['commit'][:12]}"
    old["ledger_record_id"] = "build:" + old["build_id"]
    migrations = {row["id"]: row for row in manifest["database"]["migrations"]}
    route = [deepcopy(migrations[name]) for name in start["migration_ids"]]
    created = datetime.strptime(manifest["created_at"], "%Y-%m-%dT%H:%M:%SZ") + timedelta(seconds=1)
    return {"publisher": manifest["publisher"], "product": manifest["product"],
        "composition_id": manifest["composition"]["id"], "minimum_trust_policy_revision": 1,
        "created_at": created.strftime("%Y-%m-%dT%H:%M:%SZ"),
        "expires_at": (datetime.now(timezone.utc) + timedelta(days=1)).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "old_build": {"identity": old, "published_commit": "c" * 40,
                      "composition_revision": start["composition_revision"]},
        "schema_window": {"min_version": manifest["database"]["target_version"],
                          "max_version": manifest["database"]["target_version"]},
        "release_class": "R1" if route else "R0",
        "preparation": {"shared_effects": [{"id": "fixture_metadata", "kind": "metadata", "content_sha256": "e" * 64}] if route else [],
            "migrations": route, "max_lock_wait_ms": 1, "max_lock_hold_ms": 1, "max_total_ms": 2,
            "registrar_policy_sha256": "a" * 64, "grant_policy_sha256": "b" * 64},
        "rollback": {"eligible": True, "boundary": "while_schema_compatible"},
        "compatibility": {"api_protocol_version": 1, "old_browser_to_new_api": True,
            "new_browser_to_old_api": True, "asset_retention_seconds": 3600, "minimum_asset_generations": 2}}


def sign_pair(directory, policy, key_directory, bundle_go_tools):
    """The existing compiled Go fixture signer creates one fresh random key pair."""
    key_directory.mkdir()
    _, signer = bundle_go_tools
    result = subprocess.run([str(signer), str(directory / bundle_contract.MANIFEST_NAME), str(policy),
        str(directory / bundle_contract.SIGNATURES_NAME), str(key_directory / "fixture.container"),
        "rolling-contract-fixture", str(directory / rolling_contract.CONTRACT_NAME),
        str(directory / rolling_contract.SIGNATURES_NAME)], capture_output=True, timeout=30)
    assert result.returncode == 0, result.stderr.decode()
    assert result.stdout == b""


@pytest.fixture
def unsigned_rolling_bundle(unsigned_bundle, tmp_path):
    root, packet, commit, specification, oci, _ = unsigned_bundle
    specification = deepcopy(specification)
    specification["protocol"]["required_capabilities"].append(rolling_contract.CAPABILITY)
    preview = json.loads((packet / bundle_contract.MANIFEST_NAME).read_bytes())
    directory = tmp_path / "rolling-bundle"
    create_assets(root, directory)
    reviewed = reviewed_specification(preview)
    report = build_bundle.build_unsigned_bundle(root, directory, commit, specification, {"amd64": oci},
                                               rolling_specification=reviewed)
    return root, directory, commit, report


@pytest.fixture
def signed_rolling_bundle(unsigned_rolling_bundle, bundle_go_tools, tmp_path):
    root, directory, commit, report = unsigned_rolling_bundle
    policy = tmp_path / "rolling-operator-trust.json"
    sign_pair(directory, policy, tmp_path / "rolling-test-keys", bundle_go_tools)
    return root, directory, commit, policy, report


@pytest.fixture
def rolling_installation_bundle(installation_bundle, bundle_go_tools, tmp_path):
    inputs, observation, manifest = installation_bundle
    manifest["protocol"]["required_capabilities"].append(rolling_contract.CAPABILITY)
    directory = inputs["bundle"]
    data = canonical_json_line(manifest)
    (directory / bundle_contract.MANIFEST_NAME).write_bytes(data)
    rolling_contract.write_unsigned_contract(directory, data, reviewed_specification(manifest))
    sign_pair(directory, inputs["trust_policy"], tmp_path / "installation-rolling-keys", bundle_go_tools)
    inputs["expected_manifest_sha256"] = hashlib.sha256(data).hexdigest()
    observation["capabilities"] = list(manifest["protocol"]["required_capabilities"])
    return inputs, observation, manifest


@pytest.mark.parametrize("declared,signed,present,accepted", [
    (False, False, [], True), (False, True, [], True),
    (False, False, [rolling_contract.CONTRACT_NAME], False),
    (False, True, [rolling_contract.CONTRACT_NAME, rolling_contract.SIGNATURES_NAME], False),
    (True, False, [], False), (True, False, [rolling_contract.CONTRACT_NAME], True),
    (True, False, [rolling_contract.CONTRACT_NAME, rolling_contract.SIGNATURES_NAME], False),
    (True, True, [], False), (True, True, [rolling_contract.CONTRACT_NAME], False),
    (True, True, [rolling_contract.SIGNATURES_NAME], False),
    (True, True, [rolling_contract.CONTRACT_NAME, rolling_contract.SIGNATURES_NAME], True),
])
def test_metadata_state_cannot_downgrade_or_orphan_a_selected_contract(tmp_path, declared, signed, present, accepted):
    manifest = {"protocol": {"required_capabilities": [rolling_contract.CAPABILITY] if declared else []}, "artifacts": []}
    for name in present:
        (tmp_path / name).write_bytes(b"fixture")
    if accepted:
        assert rolling_contract.metadata_names(tmp_path, manifest, signed=signed) == set(present)
    else:
        with pytest.raises(bundle_contract.BundleError):
            rolling_contract.metadata_names(tmp_path, manifest, signed=signed)


def test_builder_creates_non_circular_unsigned_draft(unsigned_rolling_bundle):
    root, directory, commit, report = unsigned_rolling_bundle
    data = (directory / bundle_contract.MANIFEST_NAME).read_bytes()
    manifest = json.loads(data)
    contract = json.loads((directory / rolling_contract.CONTRACT_NAME).read_bytes())
    assert contract["release_manifest_sha256"] == hashlib.sha256(data).hexdigest()
    assert contract["new_build"] == {"identity": manifest["build_identity"],
        "published_commit": manifest["published_commit"], "composition_revision": manifest["composition"]["revision"]}
    assert rolling_contract.CONTRACT_NAME not in {row["name"] for row in manifest["artifacts"]}
    assert rolling_contract.CONTRACT_NAME in report["assets"]
    assert not (directory / rolling_contract.SIGNATURES_NAME).exists()
    assert report["publication_ready"] is False and report["signed"] is False
    assert bundle_verifier.verify_unsigned_bundle(root, directory, commit)["manifest_sha256"] == report["manifest_sha256"]


def test_signed_bundle_authenticates_the_same_go_contract_without_activation(signed_rolling_bundle):
    root, directory, commit, policy, _ = signed_rolling_bundle
    report = bundle_verifier.verify_signed_bundle(root, directory, commit, policy, 1)
    rolling = report["signature_verification"]["rolling_contract_verification"]
    assert rolling["contract_valid"] is True and rolling["authenticated"] is True
    assert rolling["runtime_activation_authorized"] is False
    assert rolling["manifest_sha256"] == report["manifest_sha256"]
    for name, key in [(rolling_contract.CONTRACT_NAME, "contract_sha256"),
                      (rolling_contract.SIGNATURES_NAME, "rolling_signatures_sha256")]:
        assert rolling[key] == report["assets"][name] == hashlib.sha256((directory / name).read_bytes()).hexdigest()


@pytest.mark.parametrize("participant", ["old_build", "new_build"])
def test_old_bridge_verifies_later_manifest_and_its_own_exact_build(signed_rolling_bundle, participant):
    _, directory, _, policy, _ = signed_rolling_bundle
    contract = json.loads((directory / rolling_contract.CONTRACT_NAME).read_bytes())
    report = bundle_contract.contract_command(["verify-rolling", "--manifest", str(directory / bundle_contract.MANIFEST_NAME),
        "--signatures", str(directory / bundle_contract.SIGNATURES_NAME), "--trust-policy", str(policy),
        "--composition", "filterest", "--minimum-trust-policy-revision", "1",
        "--rolling-contract", str(directory / rolling_contract.CONTRACT_NAME),
        "--rolling-signatures", str(directory / rolling_contract.SIGNATURES_NAME),
        "--running-build-id", contract[participant]["identity"]["build_id"], "--database-version", "2.0.0"])
    assert report["authenticated"] is True and report["compatibility_checked"] is True
    assert report["runtime_activation_authorized"] is False


@pytest.mark.parametrize("build,version", [("unknown-build", "2.0.0"), ("old", "1.9.9"), ("old", "2.0.1")])
def test_bridge_refuses_unknown_build_or_schema_outside_both_bounds(signed_rolling_bundle, build, version):
    _, directory, _, policy, _ = signed_rolling_bundle
    contract = json.loads((directory / rolling_contract.CONTRACT_NAME).read_bytes())
    with pytest.raises(bundle_contract.BundleError):
        bundle_contract.contract_command(["verify-rolling", "--manifest", str(directory / bundle_contract.MANIFEST_NAME),
            "--signatures", str(directory / bundle_contract.SIGNATURES_NAME), "--trust-policy", str(policy),
            "--composition", "filterest", "--minimum-trust-policy-revision", "1",
            "--rolling-contract", str(directory / rolling_contract.CONTRACT_NAME),
            "--rolling-signatures", str(directory / rolling_contract.SIGNATURES_NAME),
            "--running-build-id", contract["old_build"]["identity"]["build_id"] if build == "old" else build,
            "--database-version", version])


@pytest.mark.parametrize("remove", [[rolling_contract.CONTRACT_NAME], [rolling_contract.SIGNATURES_NAME],
    [rolling_contract.CONTRACT_NAME, rolling_contract.SIGNATURES_NAME]])
def test_stripping_any_required_metadata_refuses_before_payload(signed_rolling_bundle, remove):
    root, directory, commit, policy, _ = signed_rolling_bundle
    for name in remove:
        (directory / name).unlink()
    with pytest.raises(bundle_contract.BundleError, match="requires exact"):
        bundle_verifier.verify_signed_bundle(root, directory, commit, policy, 1)


@pytest.mark.parametrize("change", ["wrong_domain", "tampered", "swapped_manifest", "expired"])
def test_real_signature_verification_refuses_substitution(signed_rolling_bundle, bundle_go_tools, tmp_path, change):
    root, directory, commit, policy, _ = signed_rolling_bundle
    path = directory / rolling_contract.CONTRACT_NAME
    if change == "wrong_domain":
        (directory / rolling_contract.SIGNATURES_NAME).write_bytes((directory / bundle_contract.SIGNATURES_NAME).read_bytes())
    elif change == "tampered":
        path.write_bytes(path.read_bytes() + b" ")
    elif change == "swapped_manifest":
        manifest_path = directory / bundle_contract.MANIFEST_NAME
        manifest = json.loads(manifest_path.read_bytes()); manifest["release_id"] += "-different"
        manifest_path.write_bytes(canonical_json_line(manifest))
        sign_pair(directory, policy, tmp_path / "swapped-test-keys", bundle_go_tools)
    else:
        contract = json.loads(path.read_bytes()); contract["expires_at"] = "2026-09-12T00:00:00Z"
        path.write_bytes(canonical_json_line(contract))
        sign_pair(directory, policy, tmp_path / "expired-test-keys", bundle_go_tools)
    with pytest.raises(bundle_contract.BundleError):
        bundle_verifier.verify_signed_bundle(root, directory, commit, policy, 1)


@pytest.mark.parametrize("change", ["schema", "unknown", "null", "duplicate", "noncanonical", "range", "unknown_effect"])
def test_python_validation_uses_the_same_closed_go_parser(unsigned_rolling_bundle, change):
    _, directory, _, _ = unsigned_rolling_bundle
    data = (directory / rolling_contract.CONTRACT_NAME).read_bytes()
    contract = json.loads(data)
    if change == "schema": contract["schema_version"] = 2
    elif change == "unknown": contract["extra"] = True
    elif change == "null": contract["preparation"]["migrations"] = None
    elif change == "range": contract["schema_window"]["max_version"] = "1.0.0"
    elif change == "unknown_effect": contract["preparation"]["shared_effects"] = [{"id": "effect", "kind": "unknown", "content_sha256": "a" * 64}]
    if change == "duplicate": data = data.replace(b'"schema_version":1', b'"schema_version":1,"schema_version":1', 1)
    elif change == "noncanonical": data = json.dumps(contract, indent=2).encode()
    else: data = canonical_json_line(contract)
    with pytest.raises(bundle_contract.BundleError):
        rolling_contract.validate_contract(data, directory / bundle_contract.MANIFEST_NAME)


def test_change_after_go_authentication_is_detected_before_python_interpretation(signed_rolling_bundle, local_contract_bridge, monkeypatch):
    root, directory, _, policy, _ = signed_rolling_bundle
    def command(arguments, data=None, *, bridge=None):
        report = local_contract_bridge(arguments, data, bridge=bridge)
        if arguments[0] == "verify-rolling":
            path = directory / rolling_contract.CONTRACT_NAME
            path.write_bytes(path.read_bytes() + b" ")
        return report
    monkeypatch.setattr(bundle_contract, "contract_command", command)
    with pytest.raises(bundle_contract.BundleError, match="changed during rereading"):
        bundle_contract.authenticate_manifest(root, directory, policy, 1)


def test_change_between_authentication_and_payload_is_detected(signed_rolling_bundle, monkeypatch):
    root, directory, commit, policy, _ = signed_rolling_bundle
    inspect = bundle_verifier.verify_bundle_payload
    def changed(*args, **kwargs):
        path = directory / rolling_contract.SIGNATURES_NAME
        path.write_bytes(path.read_bytes() + b" ")
        return inspect(*args, **kwargs)
    monkeypatch.setattr(bundle_verifier, "verify_bundle_payload", changed)
    with pytest.raises(bundle_contract.BundleError, match="metadata changed"):
        bundle_verifier.verify_signed_bundle(root, directory, commit, policy, 1)


def test_unsigned_draft_refuses_go_validation_against_a_temporarily_swapped_manifest(
    unsigned_rolling_bundle, local_contract_bridge, monkeypatch,
):
    root, directory, commit, _ = unsigned_rolling_bundle
    manifest_path = directory / bundle_contract.MANIFEST_NAME
    original = manifest_path.read_bytes()
    replacement = json.loads(original); replacement["release_id"] += "-temporary"
    changed_manifest = canonical_json_line(replacement)
    contract_path = directory / rolling_contract.CONTRACT_NAME
    contract = json.loads(contract_path.read_bytes())
    contract["release_manifest_sha256"] = hashlib.sha256(changed_manifest).hexdigest()
    contract_path.write_bytes(canonical_json_line(contract))
    def command(arguments, data=None, *, bridge=None):
        if arguments[0] != "validate-rolling":
            return local_contract_bridge(arguments, data, bridge=bridge)
        manifest_path.write_bytes(changed_manifest)
        try:
            # The real Go validator sees a consistent second pair; Python must
            # still refuse because it selected the original manifest first.
            return local_contract_bridge(arguments, data, bridge=bridge)
        finally:
            manifest_path.write_bytes(original)
    monkeypatch.setattr(bundle_contract, "contract_command", command)
    with pytest.raises(bundle_contract.BundleError, match="manifest changed during rolling validation"):
        bundle_verifier.verify_unsigned_bundle(root, directory, commit)
    assert manifest_path.read_bytes() == original


def test_installation_verifier_pins_both_sidecars_without_execution(rolling_installation_bundle):
    inputs, observation, _ = rolling_installation_bundle
    result = update_verifier.verify_update(observation=observation, **inputs)
    assert result["verdict"] == "accepted", result
    assert result["execution_ready"] is False
    assert all(step["result"] == "passed" for step in result["steps"])
    rolling = result["signature_verification"]["rolling_contract_verification"]
    assert rolling["runtime_activation_authorized"] is False
    assert result["artifacts"][rolling_contract.CONTRACT_NAME] == rolling["contract_sha256"]
    assert result["artifacts"][rolling_contract.SIGNATURES_NAME] == rolling["rolling_signatures_sha256"]


def test_installation_verifier_refuses_post_authentication_sidecar_change(rolling_installation_bundle, monkeypatch):
    inputs, observation, _ = rolling_installation_bundle
    inspect = update_verifier.inspect_bundle
    def changed(*args, **kwargs):
        path = inputs["bundle"] / rolling_contract.CONTRACT_NAME
        path.write_bytes(path.read_bytes() + b" ")
        return inspect(*args, **kwargs)
    monkeypatch.setattr(update_verifier, "inspect_bundle", changed)
    result = update_verifier.verify_update(observation=observation, **inputs)
    assert result["verdict"] == "refused", result
    assert result["reasons"][0]["code"] == "inspect_payloads"
    assert "metadata changed" in result["reasons"][0]["message"]


def test_shipped_source_declarations_match_actual_go_support(local_contract_bridge):
    result = rolling_contract.check_source(APP.parent)
    assert result["rolling_contract_source_support"] == "verified"
    assert result["rolling_serving_supported"] is False
    assert result["runtime_activation_authorized"] is False


@pytest.mark.parametrize("change", ["symlink", "fifo", "directory"])
def test_selected_contract_must_be_a_bounded_regular_file(signed_rolling_bundle, tmp_path, change):
    root, directory, commit, policy, _ = signed_rolling_bundle
    path = directory / rolling_contract.CONTRACT_NAME
    original = path.read_bytes(); path.unlink()
    if change == "symlink":
        other = tmp_path / "aliased-contract.json"; other.write_bytes(original); path.symlink_to(other)
    elif change == "fifo": os.mkfifo(path, 0o600)
    else: path.mkdir()
    with pytest.raises((bundle_contract.BundleError, ValueError)):
        bundle_verifier.verify_signed_bundle(root, directory, commit, policy, 1)


@pytest.mark.parametrize("selection", ["capability_without_specification", "specification_without_capability"])
def test_builder_requires_reviewed_contract_selection_together(unsigned_bundle, tmp_path, selection):
    root, packet, commit, specification, oci, _ = unsigned_bundle
    specification = deepcopy(specification)
    reviewed = None
    if selection == "capability_without_specification":
        specification["protocol"]["required_capabilities"].append(rolling_contract.CAPABILITY)
    else:
        reviewed = reviewed_specification(json.loads((packet / bundle_contract.MANIFEST_NAME).read_bytes()))
    directory = tmp_path / "refused-selection"
    create_assets(root, directory)
    with pytest.raises(bundle_contract.BundleError, match="selected together"):
        build_bundle.build_unsigned_bundle(root, directory, commit, specification, {"amd64": oci},
                                           rolling_specification=reviewed)
    assert not (directory / bundle_contract.MANIFEST_NAME).exists()
    assert not (directory / rolling_contract.CONTRACT_NAME).exists()


@pytest.mark.parametrize("field", ["new_build", "release_manifest_sha256"])
def test_reviewed_specification_cannot_override_generated_pins(unsigned_rolling_bundle, field):
    _, directory, _, _ = unsigned_rolling_bundle
    data = (directory / bundle_contract.MANIFEST_NAME).read_bytes()
    reviewed = reviewed_specification(json.loads(data)); reviewed[field] = "injected"
    with pytest.raises(bundle_contract.BundleError, match="exactly the reviewed"):
        rolling_contract.write_unsigned_contract(directory, data, reviewed)


@pytest.fixture
def shared_go_rolling_pair(tmp_path, bundle_go_tools, local_contract_bridge):
    """Use exactly the two canonical byte files consumed by the Go unit suite."""
    fixtures = APP / "backend/core_components/release_updates/testdata/test_only"
    directory = tmp_path / "shared-go-pair"; directory.mkdir()
    for source, target in [("rolling_manifest.json", bundle_contract.MANIFEST_NAME),
                           ("rolling_contract.json", rolling_contract.CONTRACT_NAME)]:
        (directory / target).write_bytes((fixtures / source).read_bytes())
    policy = tmp_path / "shared-go-independent-trust.json"
    sign_pair(directory, policy, tmp_path / "shared-go-random-keys", bundle_go_tools)
    return directory, policy


@pytest.mark.parametrize("case", ["old", "new", "unknown_build", "below", "above", "wrong_domain", "changed_manifest"])
def test_shared_go_bytes_authentication_and_schema_parity(shared_go_rolling_pair, case):
    directory, policy = shared_go_rolling_pair
    contract = json.loads((directory / rolling_contract.CONTRACT_NAME).read_bytes())
    build = contract["new_build" if case == "new" else "old_build"]["identity"]["build_id"]
    version = contract["schema_window"]["min_version"]
    if case == "unknown_build": build = "unrelated-build"
    elif case == "below": version = "0.0.0"
    elif case == "above": version = "9999.0.0"
    elif case == "wrong_domain":
        (directory / rolling_contract.SIGNATURES_NAME).write_bytes((directory / bundle_contract.SIGNATURES_NAME).read_bytes())
    elif case == "changed_manifest":
        path = directory / bundle_contract.MANIFEST_NAME; path.write_bytes(path.read_bytes() + b" ")
    arguments = ["verify-rolling", "--manifest", str(directory / bundle_contract.MANIFEST_NAME),
        "--signatures", str(directory / bundle_contract.SIGNATURES_NAME), "--trust-policy", str(policy),
        "--composition", "filterest", "--minimum-trust-policy-revision", "1",
        "--rolling-contract", str(directory / rolling_contract.CONTRACT_NAME),
        "--rolling-signatures", str(directory / rolling_contract.SIGNATURES_NAME),
        "--running-build-id", build, "--database-version", version]
    if case in {"old", "new"}:
        result = bundle_contract.contract_command(arguments)
        assert result["contract_valid"] is True and result["authenticated"] is True
        assert result["compatibility_checked"] is True and result["runtime_activation_authorized"] is False
    else:
        with pytest.raises(bundle_contract.BundleError):
            bundle_contract.contract_command(arguments)


@pytest.mark.parametrize("case", ["valid", "schema", "duplicate", "unknown", "null", "manifest_hash", "migration_mode"])
def test_shared_go_bytes_closed_parser_parity(shared_go_rolling_pair, case):
    directory, _ = shared_go_rolling_pair
    path = directory / rolling_contract.CONTRACT_NAME
    data = path.read_bytes(); contract = json.loads(data)
    if case == "schema": contract["schema_version"] = 2
    elif case == "unknown": contract["extra"] = True
    elif case == "null": contract["preparation"]["migrations"] = None
    elif case == "manifest_hash": contract["release_manifest_sha256"] = "0" * 64
    elif case == "migration_mode": contract["preparation"]["migrations"][0]["transaction_policy"] = "unknown"
    if case == "duplicate": data = data.replace(b'"schema_version":1', b'"schema_version":1,"schema_version":1', 1)
    else: data = canonical_json_line(contract)
    if case == "valid":
        assert rolling_contract.validate_contract(data, directory / bundle_contract.MANIFEST_NAME) == contract
    else:
        with pytest.raises(bundle_contract.BundleError):
            rolling_contract.validate_contract(data, directory / bundle_contract.MANIFEST_NAME)
