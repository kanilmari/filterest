// rolling_contract_authentication.go
// Authenticates a later coexistence contract with independently provisioned trust.
// Reuses the manifest verifier and domain-separated detached Ed25519 primitives.
// Returns exact evidence digests without granting migration or serving permission.
package release_updates

import (
	"crypto/ed25519"
	"crypto/sha256"
	"fmt"
)

type VerifiedRollingContract struct {
	Contract            RollingContractV1
	ContractSHA256      string
	SignaturesSHA256    string
	Manifest            VerifiedManifest
	TrustPolicyRevision uint64
	KeyFingerprints     []string
}

// VerifyRollingContract authenticates both final manifest and contract before
// binding their instructions. The current build may be the named OLD build;
// it is deliberately not required to equal the manifest's new build identity.
func VerifyRollingContract(data, signatures, manifestBytes, manifestSignatures []byte, policy *TrustPolicyV1, options VerificationOptions) (*VerifiedRollingContract, error) {
	manifest, err := VerifyManifest(manifestBytes, manifestSignatures, policy, options)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > MaxRollingContractBytes {
		return nil, ErrInvalidRollingContract
	}
	scope, err := policyComposition(policy, options.CompositionID)
	if err != nil {
		return nil, err
	}
	envelope, err := parseSignatureEnvelope(signatures, RollingContractSignatureDomain)
	if err != nil {
		return nil, err
	}
	matched := verifyTrustedSignatures(data, envelope, scope.Keys, options.Now)
	if len(matched) == 0 {
		return nil, ErrUntrustedRelease
	}
	c, err := ParseRollingContract(data)
	if err != nil {
		return nil, err
	}
	if err := ValidateCanonicalReleaseJSON(data); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRollingContract, err)
	}
	if err := ValidateRollingManifestBinding(c, manifestBytes); err != nil {
		return nil, err
	}
	created, _ := contractTime(c.CreatedAt)
	expires, _ := contractTime(c.ExpiresAt)
	if created.After(options.Now) || !options.Now.Before(expires) ||
		c.MinimumTrustPolicyRevision > policy.PolicyRevision {
		return nil, fmt.Errorf("%w: expired, future or policy-incompatible rolling contract", ErrUntrustedRelease)
	}
	valid := []string{}
	for _, key := range scope.Keys {
		if containsFingerprint(matched, key.Fingerprint) && keyLiveAt(key, created) {
			valid = append(valid, key.Fingerprint)
		}
	}
	if len(valid) == 0 {
		return nil, ErrUntrustedRelease
	}
	return &VerifiedRollingContract{Contract: *c, ContractSHA256: fmt.Sprintf("%x", sha256.Sum256(data)),
		SignaturesSHA256: fmt.Sprintf("%x", sha256.Sum256(signatures)), Manifest: *manifest,
		TrustPolicyRevision: policy.PolicyRevision, KeyFingerprints: valid}, nil
}

// SignRollingContract is for owner-operated offline signing. The owner CLI also
// requires the exact target manifest and validates its binding before unlocking.
func SignRollingContract(data []byte, key ed25519.PrivateKey) (*SignatureEnvelopeV1, error) {
	if _, err := ParseRollingContract(data); err != nil {
		return nil, err
	}
	return signContractDocument(data, key, RollingContractSignatureDomain)
}
