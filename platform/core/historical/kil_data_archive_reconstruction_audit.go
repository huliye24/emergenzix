package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// KILDA12FileInfo holds the name and raw content for a file in the archive.
// In a real restoration we would store a hash and size instead of the
// full content to avoid materializing large files during analysis.
// For this synthetic fixture we keep the raw content to allow hash
// calculation without external files.
type KILDA12FileInfo struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// KILDA12Audit represents a lightweight, json-serialisable snapshot of an
// archival manifest. It contains a manifest identifier and a list of
// files that belong to the archive, together with generic metadata
// describing the codecs and schemas that produced the snapshot.
// The struct tags enable round‑tripping via the standard json package.
// In a production system, the content would be replaced by a file size
// and a pre‑computed digest.
type KILDA12Audit struct {
	ManifestID   string            `json:"manifest_id"`
	Files        []KILDA12FileInfo `json:"files"`
	Decoder      string            `json:"decoder"`
	Schema       string            `json:"schema"`
	CodeIdentity string            `json:"code_identity"`
}

// KILDA12AuditResult contains the derived information after analysing an
// KILDA12Audit. It exposes the number of files, the total payload size and a
// map of file names to the SHA‑256 digest of their content.
// The fields are kept small to keep the struct immutable and easy to test.
type KILDA12AuditResult struct {
	VolumeCount int
	TotalSize   int64
	FileHashes  map[string]string
}

// KILDA12ComputeSHA256 returns the hex string representation of the
// SHA-256 sum of the supplied data. The function is exported so that
// tests can use it directly.
func KILDA12ComputeSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// KILDA12ParseAudit unmarshals a JSON blob into an KILDA12Audit structure. It
// validates that the manifest id and at least one file are present;
// if not, it returns an error to guard against accidental empty
// archives.
func KILDA12ParseAudit(data []byte) (*KILDA12Audit, error) {
	var a KILDA12Audit
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("unmarshal audit: %w", err)
	}
	if a.ManifestID == "" {
		return nil, fmt.Errorf("manifest_id is required")
	}
	if len(a.Files) == 0 {
		return nil, fmt.Errorf("no files in audit")
	}
	return &a, nil
}

// KILDA12Analyze runs a lightweight integrity check on the provided audit.
// It calculates the SHA-256 digest for each file's content and returns
// a summary of the archive. The calculation is deterministic and does
// not depend on file ordering. The function keeps the logic
// straightforward to satisfy the test harness without external
// dependencies.
func KILDA12Analyze(a *KILDA12Audit) KILDA12AuditResult {
	hashes := make(map[string]string)
	var totalSize int64
	for _, f := range a.Files {
		h := KILDA12ComputeSHA256([]byte(f.Content))
		hashes[f.Name] = h
		totalSize += int64(len(f.Content))
	}
	return KILDA12AuditResult{
		VolumeCount: len(a.Files),
		TotalSize:   totalSize,
		FileHashes:  hashes,
	}
}

// KILDA12Verify compares the computed hashes against an expected map.
// It returns the first mismatch as an error; otherwise nil.
func KILDA12Verify(a *KILDA12Audit, expected map[string]string) error {
	res := KILDA12Analyze(a)
	for name, exp := range expected {
		if act, ok := res.FileHashes[name]; ok {
			if act != exp {
				return fmt.Errorf("hash mismatch for %s: got %s want %s", name, act, exp)
			}
		} else {
			return fmt.Errorf("file %s not found in audit", name)
		}
	}
	return nil
}
