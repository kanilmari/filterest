#!/usr/bin/env python3
# rolling_contract.py
# Binds optional rolling metadata to the authoritative Go release verifier.
# Connects unsigned assembly, signed bundles and installation payload inspection.
# Keeps contract declarations distinct from permission to activate parallel serving.
"""Python owns packaging and byte binding; Go owns semantics and authentication."""
from __future__ import annotations

import argparse
from copy import deepcopy
import hashlib
import json
from pathlib import Path
import sys

APP_ROOT = Path(__file__).resolve().parents[2]
if str(APP_ROOT) not in sys.path:
    sys.path.insert(0, str(APP_ROOT))

from server_tools.release import bundle_contract
from server_tools.release.prepare_release import regular_path
from server_tools.versioning.release_contract_v1 import canonical_json_line

CAPABILITY = "rolling_contract_v1"
DOMAIN = "filterest-rolling-contract/v1"
CONTRACT_NAME = "rolling_contract.v1.json"
SIGNATURES_NAME = "rolling_signatures.v1.json"
MAX_CONTRACT_BYTES = 4 << 20
DOCUMENT_FIELDS = frozenset({
    "schema_version", "contract_type", "publisher", "product", "composition_id",
    "minimum_trust_policy_revision", "created_at", "expires_at", "release_manifest_sha256",
    "old_build", "new_build", "schema_window", "release_class", "preparation", "rollback", "compatibility",
})
GENERATED_FIELDS = frozenset({"schema_version", "contract_type", "release_manifest_sha256", "new_build"})
SPECIFICATION_FIELDS = DOCUMENT_FIELDS - GENERATED_FIELDS


def required(manifest):
    """The already validated manifest, not directory presence, requires a contract."""
    return CAPABILITY in manifest["protocol"]["required_capabilities"]


def metadata_names(directory, manifest, *, signed):
    """Select an exact optional metadata state; a removed pair cannot downgrade it."""
    directory = Path(directory)
    names = {CONTRACT_NAME, SIGNATURES_NAME}
    if names & {row["name"] for row in manifest["artifacts"]}:
        raise bundle_contract.BundleError("rolling metadata cannot be a release manifest artifact")
    present = {name for name in names if (directory / name).exists() or (directory / name).is_symlink()}
    if not required(manifest):
        if present:
            raise bundle_contract.BundleError("rolling metadata lacks the signed required capability")
        return set()
    expected = names if signed else {CONTRACT_NAME}
    if present != expected:
        raise bundle_contract.BundleError("rolling capability requires exact contract metadata and the selected signature state")
    return expected


def validate_contract(data, manifest_path, *, bridge=None, expected_manifest_sha256=None):
    """Validate shape and final-manifest binding without claiming authentication."""
    if not isinstance(data, bytes) or not 0 < len(data) <= MAX_CONTRACT_BYTES:
        raise bundle_contract.BundleError("rolling contract is not bounded nonempty bytes")
    if expected_manifest_sha256 is None:
        expected_manifest_sha256 = hashlib.sha256(bundle_contract.bounded_input_bytes(manifest_path, 4 << 20)).hexdigest()
    report = bundle_contract.contract_command(
        ["validate-rolling", "--manifest", str(manifest_path)], data, bridge=bridge,
    )
    if report.get("contract_valid") is not True or report.get("runtime_activation_authorized") is not False:
        raise bundle_contract.BundleError("rolling validation did not provide its non-activation verdict")
    if report.get("manifest_sha256") != expected_manifest_sha256:
        raise bundle_contract.BundleError("manifest changed during rolling validation")
    if report.get("contract_sha256") != hashlib.sha256(data).hexdigest():
        raise bundle_contract.BundleError("rolling contract bytes differ from the validated input")
    return json.loads(data)


def write_unsigned_contract(directory, manifest_bytes, specification):
    """Derive cyclic fields only after final manifest bytes have been written."""
    if not isinstance(specification, dict) or set(specification) != SPECIFICATION_FIELDS:
        raise bundle_contract.BundleError("rolling specification must contain exactly the reviewed requirement fields")
    manifest = json.loads(manifest_bytes)
    if not required(manifest):
        raise bundle_contract.BundleError("rolling specification needs the manifest's required capability")
    contract = deepcopy(specification)
    contract.update(schema_version=1, contract_type="filterest_rolling",
        release_manifest_sha256=hashlib.sha256(manifest_bytes).hexdigest(),
        new_build={"identity": manifest["build_identity"], "published_commit": manifest["published_commit"],
                   "composition_revision": manifest["composition"]["revision"]})
    data = canonical_json_line(contract)
    manifest_path = regular_path(directory, bundle_contract.MANIFEST_NAME)
    validate_contract(data, manifest_path, expected_manifest_sha256=hashlib.sha256(manifest_bytes).hexdigest())
    if bundle_contract.bounded_input_bytes(manifest_path, 4 << 20) != manifest_bytes:
        raise bundle_contract.BundleError("manifest changed while assembling rolling metadata")
    with (directory / CONTRACT_NAME).open("xb") as output:
        output.write(data)
    return contract


def validate_unsigned_metadata(directory, manifest, *, expected_manifest_sha256, bridge=None):
    """An unsigned draft remains useful for review, but cannot establish trust."""
    if not metadata_names(directory, manifest, signed=False):
        return {}
    path = regular_path(directory, CONTRACT_NAME)
    data = bundle_contract.bounded_input_bytes(path, MAX_CONTRACT_BYTES)
    validate_contract(data, regular_path(directory, bundle_contract.MANIFEST_NAME), bridge=bridge,
                      expected_manifest_sha256=expected_manifest_sha256)
    if bundle_contract.bounded_input_bytes(path, MAX_CONTRACT_BYTES) != data:
        raise bundle_contract.BundleError("rolling draft changed during validation")
    return {CONTRACT_NAME: hashlib.sha256(data).hexdigest()}


def authenticate_metadata(directory, manifest, arguments, manifest_report, *, bridge=None):
    """Authenticate selected sidecars and bind every reread byte to the Go report."""
    if not metadata_names(directory, manifest, signed=True):
        return None
    contract = regular_path(directory, CONTRACT_NAME)
    proofs = regular_path(directory, SIGNATURES_NAME)
    report = bundle_contract.contract_command([
        "verify-rolling", *arguments[1:], "--rolling-contract", str(contract),
        "--rolling-signatures", str(proofs),
    ], bridge=bridge)
    if (report.get("contract_valid") is not True or report.get("authenticated") is not True
            or report.get("runtime_activation_authorized") is not False):
        raise bundle_contract.BundleError("rolling authentication did not provide its non-activation verdict")
    for key in ("manifest_sha256", "signatures_sha256", "trust_policy_revision"):
        if report.get(key) != manifest_report.get(key):
            raise bundle_contract.BundleError("release evidence changed during rolling authentication")
    for name, key, maximum in (
        (CONTRACT_NAME, "contract_sha256", MAX_CONTRACT_BYTES),
        (SIGNATURES_NAME, "rolling_signatures_sha256", bundle_contract.MAX_SIGNATURE_BYTES),
        (bundle_contract.MANIFEST_NAME, "manifest_sha256", 4 << 20),
        (bundle_contract.SIGNATURES_NAME, "signatures_sha256", bundle_contract.MAX_SIGNATURE_BYTES),
    ):
        digest = hashlib.sha256(bundle_contract.bounded_input_bytes(regular_path(directory, name), maximum)).hexdigest()
        if report.get(key) != digest:
            raise bundle_contract.BundleError("rolling authentication bytes changed during rereading: " + name)
    return report


def require_authenticated_hashes(authentication, hashes, *, signatures_required=False):
    """Payload inspection must see the exact metadata previously authenticated."""
    expected = {bundle_contract.MANIFEST_NAME: authentication["manifest_sha256"]}
    if signatures_required and "signatures_sha256" not in authentication:
        raise bundle_contract.BundleError("authenticated release signature digest is missing")
    if "signatures_sha256" in authentication:
        expected[bundle_contract.SIGNATURES_NAME] = authentication["signatures_sha256"]
    rolling = authentication.get("rolling_contract_verification")
    if rolling is not None:
        expected.update({CONTRACT_NAME: rolling["contract_sha256"], SIGNATURES_NAME: rolling["rolling_signatures_sha256"]})
    if any(hashes.get(name) != digest for name, digest in expected.items()):
        raise bundle_contract.BundleError("authenticated release metadata changed during payload verification")


def check_source(root, *, bridge=None):
    """Keep shipped declarations aligned with the actual checked tree's Go bridge."""
    info = bundle_contract.contract_command(["rolling-info"], bridge=bridge)
    expected = {"schema_version": 1, "domain": DOMAIN, "capability": CAPABILITY,
                "max_contract_bytes": MAX_CONTRACT_BYTES, "rolling_serving_supported": False}
    if any(info.get(key) != value for key, value in expected.items()):
        raise bundle_contract.BundleError("Go rolling support declaration differs from packaging")
    schemas = Path(root) / "app/server_tools/versioning"
    schema = json.loads(regular_path(schemas, "rolling_contract.v1.schema.json").read_bytes())
    signatures = json.loads(regular_path(schemas, "release_signatures.v1.schema.json").read_bytes())
    if (schema.get("type") != "object" or schema.get("additionalProperties") is not False
            or set(schema.get("required", [])) != DOCUMENT_FIELDS
            or set(schema.get("properties", {})) != DOCUMENT_FIELDS
            or schema["properties"]["schema_version"].get("const") != 1
            or schema["properties"]["contract_type"].get("const") != "filterest_rolling"
            or "Go parser is the authority" not in schema.get("description", "")
            or DOMAIN not in signatures.get("properties", {}).get("domain", {}).get("enum", [])):
        raise bundle_contract.BundleError("shipped rolling schema/domain declarations differ from Go support")
    return {"rolling_contract_source_support": "verified", **expected, "runtime_activation_authorized": False}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument("--check-source", action="store_true", required=True)
    parser.add_argument("--target", type=Path, default=APP_ROOT.parent)
    args = parser.parse_args(argv)
    try:
        result = check_source(args.target)
    except Exception as error:
        print("Rolling contract source check failed: " + str(error), file=sys.stderr)
        return 1
    print(json.dumps(result, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
