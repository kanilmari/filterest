// rolling_input.go
// Validates the owner's exact final-manifest binding before a key is unlocked.
// Shares the release parser with build and inspection tools, without new trust.
// Keeps the terminal-only encrypted-key custody of the existing signing command.
package main

import (
	"errors"

	release "easelect/backend/core_components/release_updates"
)

func validateRollingSigningInput(data []byte, manifestPath, product string) error {
	contract, err := release.ParseRollingContract(data)
	if err != nil {
		return err
	}
	if contract.CompositionID != product {
		return errors.New("signing product does not match rolling composition")
	}
	manifest, err := readInput(manifestPath, release.MaxManifestBytes)
	if err != nil {
		return err
	}
	return release.ValidateRollingManifestBinding(contract, manifest)
}
