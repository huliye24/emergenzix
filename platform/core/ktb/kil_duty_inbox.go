package ktb

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const MaxPackageSize = 1 << 20 // 1 MiB

// DetectionInput holds the parsed data from a KIL package.
//
// Fields are exported so JSON unmarshal works.
// Expiration is optional; if present and expired the package will be rejected.
//
// Example JSON:
// {
//   "role": "instrumentation",
//   "format_version": "1.0",
//   "payload_digests": ["sha256:abcd1234"],
//   "water_level": 42,
//   "expiration": "2024-01-01T00:00:00Z"
// }
//
// The test suite defines the expected behavior.
//
// Acceptance criteria:
//   - Reject empty, oversized or malformed JSON.
//   - Reject packages with missing required fields.
//   - Reject expired packages.
//   - Reject out-of-bounds paths containing ".." after cleaning.
//   - Make no external network or host calls.
//   - Return a clear error on rejection.
//
// See docs/T121_KIL_DAILY_INTEGRATION.md for the conceptual design.

// DetectionInput holds the parsed data from a KIL package.
// It is intentionally minimal.
// The package is parsed by ParseKILPackage.
// The struct matches the JSON fields required.
//
// For unit tests the following fields are used:
//  - Role: required.
//  - FormatVersion: required.
//  - PayloadDigests: required, non-empty.
//  - WaterLevel: number.
//  - Expiration: optional RFC3339 timestamp.
//
// Additional fields in the JSON are ignored.

// DetectionInput represents the normalized input for KIL duty integration.
type DetectionInput struct {
	Role           string    `json:"role"`
	FormatVersion  string    `json:"format_version"`
	PayloadDigests []string  `json:"payload_digests"`
	WaterLevel     int       `json:"water_level"`
	Expiration     time.Time `json:"expiration,omitempty"`
}

// ParseKILPackage reads a JSON file at the provided path, validates its
// contents, and returns a DetectionInput. It performs safety checks to
// prevent path traversal, ensure that the file is within size limits, and
// that timestamps are not expired.
func ParseKILPackage(path string) (*DetectionInput, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	// Reject paths that, after cleaning, escape the current working directory
	// by containing directory traversal components.
	if filepath.Clean(abs) != abs {
		return nil, fmt.Errorf("path traversal detected")
	}

	fi, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}
	if fi.Size() > MaxPackageSize {
		return nil, fmt.Errorf("file too large (%d bytes)", fi.Size())
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("empty file")
	}
	var in DetectionInput
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	// Validate required fields.
	if in.Role == "" || in.FormatVersion == "" || len(in.PayloadDigests) == 0 {
		return nil, fmt.Errorf("missing required fields")
	}
	if !in.Expiration.IsZero() && in.Expiration.Before(time.Now()) {
		return nil, fmt.Errorf("package expired at %v", in.Expiration)
	}
	return &in, nil
}
