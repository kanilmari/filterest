// input_files.go
// Loads explicit operator-selected rolling inputs through bounded release readers.
// Keeps independent trust outside the application and candidate document roots.
// Refuses ambiguous paths and revision floors before interpreting signed claims.
package rolling_admission

import (
	"os"
	"path/filepath"
	"strconv"
)

type inputFiles struct {
	contract, signatures, manifest, manifestSignatures, policy string
	composition                                                string
	revision                                                   uint64
}

func environmentInputs() (inputFiles, error) {
	value := inputFiles{
		contract:           os.Getenv("FILTEREST_ROLLING_CONTRACT_FILE"),
		signatures:         os.Getenv("FILTEREST_ROLLING_SIGNATURES_FILE"),
		manifest:           os.Getenv("FILTEREST_ROLLING_TARGET_MANIFEST_FILE"),
		manifestSignatures: os.Getenv("FILTEREST_ROLLING_TARGET_SIGNATURES_FILE"),
		policy:             os.Getenv("FILTEREST_ROLLING_TRUST_POLICY_FILE"),
		composition:        os.Getenv("FILTEREST_ROLLING_COMPOSITION"),
	}
	text := os.Getenv("FILTEREST_ROLLING_MINIMUM_TRUST_POLICY_REVISION")
	var err error
	value.revision, err = strconv.ParseUint(text, 10, 64)
	if err != nil || value.revision == 0 || strconv.FormatUint(value.revision, 10) != text || value.composition == "" {
		return inputFiles{}, ErrInvalidConfig
	}
	for _, path := range []string{value.contract, value.signatures, value.manifest, value.manifestSignatures, value.policy} {
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return inputFiles{}, ErrInvalidConfig
		}
	}
	return value, nil
}

func validateIndependentPolicy(path, applicationRoot string, inputs inputFiles) error {
	// An app/ source root belongs to its surrounding installation/source tree.
	// Trust is independently provisioned, never read from that release's files.
	boundary, err := filepath.Abs(applicationRoot)
	if err != nil {
		return ErrInvalidConfig
	}
	boundary, err = filepath.EvalSymlinks(boundary)
	if err != nil {
		return ErrInvalidConfig
	}
	if filepath.Base(boundary) == "app" {
		boundary = filepath.Dir(boundary)
	}
	for _, root := range []string{boundary, filepath.Dir(inputs.contract), filepath.Dir(inputs.manifest)} {
		root, err := filepath.EvalSymlinks(root)
		if err != nil {
			return ErrInvalidConfig
		}
		if !outsideRoot(root, path) {
			return ErrInvalidConfig
		}
	}
	for current := path; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return ErrInvalidConfig
		}
		if current == filepath.Dir(current) {
			break
		}
	}
	return nil
}

func outsideRoot(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && (relative == ".." || len(relative) >= 3 && relative[:3] == ".."+string(filepath.Separator))
}
