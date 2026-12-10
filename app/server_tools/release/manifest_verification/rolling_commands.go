// rolling_commands.go
// Exposes the same rolling-contract authority to Python packaging and inspections.
// Reads bounded documents with operator-selected trust, build and schema inputs.
// Reports authentication and compatibility separately from unsupported activation.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	release "easelect/backend/core_components/release_updates"
)

func inspectRolling(arguments []string, input io.Reader, output io.Writer) error {
	if arguments[0] == "rolling-info" {
		if len(arguments) != 1 {
			return errors.New("rolling-info takes no arguments")
		}
		return json.NewEncoder(output).Encode(map[string]any{
			"schema_version": 1, "domain": release.RollingContractSignatureDomain,
			"capability": release.RollingContractCapability, "max_contract_bytes": release.MaxRollingContractBytes,
			"rolling_serving_supported": false,
		})
	}
	flags := flag.NewFlagSet(arguments[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	manifestPath := flags.String("manifest", "", "Exact canonical target manifest")
	var signaturesPath, contractPath, contractSignaturesPath, policyPath, composition, buildID, databaseVersion *string
	var revision *uint64
	if arguments[0] == "verify-rolling" {
		signaturesPath = flags.String("signatures", "", "Target manifest proofs")
		contractPath = flags.String("rolling-contract", "", "Canonical rolling contract")
		contractSignaturesPath = flags.String("rolling-signatures", "", "Rolling domain proofs")
		policyPath = flags.String("trust-policy", "", "Independently provisioned protected trust")
		composition = flags.String("composition", "", "Independent composition scope")
		revision = flags.Uint64("minimum-trust-policy-revision", 0, "Independent policy revision floor")
		buildID = flags.String("running-build-id", "", "Independent running build identity")
		databaseVersion = flags.String("database-version", "", "Observed schema version")
	}
	if err := flags.Parse(arguments[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || *manifestPath == "" {
		return errors.New("exact target manifest and no positional arguments are required")
	}
	manifest, err := release.ReadReleaseInputFile(*manifestPath, release.MaxManifestBytes)
	if err != nil {
		return err
	}
	if arguments[0] == "validate-rolling" {
		data, err := io.ReadAll(io.LimitReader(input, release.MaxRollingContractBytes+1))
		if err != nil {
			return err
		}
		contract, err := release.ParseRollingContract(data)
		if err != nil {
			return err
		}
		if err := release.ValidateCanonicalReleaseJSON(data); err != nil {
			return err
		}
		if err := release.ValidateRollingManifestBinding(contract, manifest); err != nil {
			return err
		}
		return json.NewEncoder(output).Encode(map[string]any{
			"contract_valid": true, "runtime_activation_authorized": false,
			"manifest_sha256": fmt.Sprintf("%x", sha256.Sum256(manifest)),
			"contract_sha256": fmt.Sprintf("%x", sha256.Sum256(data)),
		})
	}
	if *signaturesPath == "" || *contractPath == "" || *contractSignaturesPath == "" ||
		*policyPath == "" || *composition == "" || *revision == 0 || (*buildID == "") != (*databaseVersion == "") {
		return errors.New("both signed documents, independent trust/scope/floor and either both build/schema inputs or neither are required")
	}
	policy, err := release.ReadTrustPolicyFile(*policyPath)
	if err != nil {
		return err
	}
	proofs, err := release.ReadReleaseInputFile(*signaturesPath, release.MaxSignatureBytes)
	if err != nil {
		return err
	}
	data, err := release.ReadReleaseInputFile(*contractPath, release.MaxRollingContractBytes)
	if err != nil {
		return err
	}
	contractProofs, err := release.ReadReleaseInputFile(*contractSignaturesPath, release.MaxSignatureBytes)
	if err != nil {
		return err
	}
	verified, err := release.VerifyRollingContract(data, contractProofs, manifest, proofs, policy,
		release.VerificationOptions{CompositionID: *composition, MinimumTrustPolicyRevision: *revision, Now: time.Now().UTC()})
	if err != nil {
		return err
	}
	if *buildID != "" {
		if err := release.ValidateRollingBuildSchema(&verified.Contract, *buildID, *databaseVersion); err != nil {
			return err
		}
	}
	return json.NewEncoder(output).Encode(map[string]any{
		"contract_valid": true, "authenticated": true, "runtime_activation_authorized": false,
		"contract_sha256": verified.ContractSHA256, "rolling_signatures_sha256": verified.SignaturesSHA256,
		"manifest_sha256": verified.Manifest.ManifestSHA256, "signatures_sha256": fmt.Sprintf("%x", sha256.Sum256(proofs)),
		"trust_policy_revision": verified.TrustPolicyRevision, "key_fingerprints": verified.KeyFingerprints,
		"compatibility_checked": *buildID != "",
	})
}
