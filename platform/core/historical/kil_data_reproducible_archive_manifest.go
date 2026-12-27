package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// KILDA10FileEntry represents a single file within the immutable manifest.
// Path must be relative, Size is the file size in bytes, and Hash is the hex-encoded SHA256 checksum.
// Optional Classification and Authorization fields are kept for future extensions.
// All paths are validated to be relative and contain no traversal components.

type KILDA10FileEntry struct {
	Path           string
	Size           int64
	Hash           string
	Classification string
	Authorization  string
}

// KILDA10Manifest describes the contents of a reproducible archive.
// Items are sorted by Path to guarantee deterministic ordering.

type KILDA10Manifest struct {
	RawVersion  string
	Commit      string
	Source      string
	ArchiveDate string
	Items       []KILDA10FileEntry
}

// NewKILDA10Manifest walks the provided root directory and builds a KILDA10Manifest.
// It returns an error for invalid paths, duplicate relative paths, or I/O failures.
func NewKILDA10Manifest(root string, rawVersion string, commit string, source string, archiveDate string) (*KILDA10Manifest, error) {
	entries := make([]KILDA10FileEntry, 0)
	seen := make(map[string]bool)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		clean := filepath.Clean(rel)
		if filepath.IsAbs(clean) || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
			return fmt.Errorf("invalid relative path %s", clean)
		}
		if seen[clean] {
			return fmt.Errorf("duplicate path %s", clean)
		}
		seen[clean] = true

		info, err := d.Info()
		if err != nil {
			return err
		}
		size := info.Size()

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		hash := sha256.Sum256(data)

		entries = append(entries, KILDA10FileEntry{
			Path:           clean,
			Size:           size,
			Hash:           hex.EncodeToString(hash[:]),
			Classification: "",
			Authorization:  "",
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Deterministic sorting by path
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})

	return &KILDA10Manifest{
		RawVersion:  rawVersion,
		Commit:      commit,
		Source:      source,
		ArchiveDate: archiveDate,
		Items:       entries,
	}, nil
}

// MarshalJSON returns a JSON representation of the manifest.
func (m *KILDA10Manifest) MarshalJSON() ([]byte, error) {
	return json.Marshal(m)
}
