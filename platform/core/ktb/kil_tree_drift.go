package ktb

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

// TreeRecord represents a snapshot of a file tree.
// It holds the sorted list of file paths relative to a root.
// The paths should be unique.
//
// The struct is intentionally minimal as the goal is to be pure and testable.
// All methods are deterministic and use only standard library.
//
// TreeRecord does not depend on external state, so it can be constructed directly.
//
// Example:
//   tr := NewTreeRecord([]string{"a/b.txt", "c/d.txt"})
//   hash := tr.Hash()
//
// The Hash value is deterministic across executions and can serve as a stable
// fingerprint of the tree content (but not of the file contents, only the set
// of paths).
//
// Diff computes a minimal set of differences between two records: files that
// are present in r but not in other ("-"), and files that are present in other
// but not in r ("+").  The result is a slice of strings in the form
//   "+ path"
//   "- path"
// which is sufficient for unit testing.

type TreeRecord struct {
	Paths []string
}

// NewTreeRecord creates a TreeRecord from the given slice of paths.
// It copies the slice, sorts it, and removes duplicates.
func NewTreeRecord(paths []string) *TreeRecord {
	dupes := make(map[string]struct{})
	uniq := []string{}
	for _, p := range paths {
		if _, ok := dupes[p]; ok {
			continue
		}
		dupes[p] = struct{}{}
		uniq = append(uniq, p)
	}
	sort.Strings(uniq)
	return &TreeRecord{Paths: uniq}
}

// Hash returns a hex-encoded SHA256 hash of the joined paths separated by a
// null byte.  Embedded NUL remains ambiguous under this legacy format.
func (t *TreeRecord) Hash() string {
	// Keep tiny records cheap. Large records use one bounded staging buffer.
	if len(t.Paths) < 16 {
		var buf bytes.Buffer
		for i, p := range t.Paths {
			if i > 0 {
				buf.WriteByte(0)
			}
			buf.WriteString(p)
		}
		h := sha256.Sum256(buf.Bytes())
		return hex.EncodeToString(h[:])
	}
	var buf [4096]byte
	h := sha256.New()
	pos := 0
	for i, p := range t.Paths {
		if i > 0 {
			buf[pos] = 0
			pos++
		}
		for len(p) > 0 {
			n := copy(buf[pos:], p)
			pos += n
			p = p[n:]
			if pos == len(buf) {
				h.Write(buf[:])
				pos = 0
			}
		}
		if pos == len(buf) {
			h.Write(buf[:])
			pos = 0
		}
	}
	h.Write(buf[:pos])
	return hex.EncodeToString(h.Sum(nil))
}

// Diff returns the set differences between two records as a slice of
// strings.  Each element starts with a sign: "+" for a path that is only
// present in other, and "-" for a path only present in t.
// The slice is sorted lexicographically to make tests deterministic.
func (t *TreeRecord) Diff(other *TreeRecord) []string {
	// Two-pointer walk over sorted slices.
	i, j := 0, 0
	res := []string{}
	for i < len(t.Paths) && j < len(other.Paths) {
		if t.Paths[i] == other.Paths[j] {
			i++
			j++
			continue
		}
		if t.Paths[i] < other.Paths[j] {
			res = append(res, "-"+t.Paths[i])
			i++
		} else {
			res = append(res, "+"+other.Paths[j])
			j++
		}
	}
	for i < len(t.Paths) {
		res = append(res, "-"+t.Paths[i])
		i++
	}
	for j < len(other.Paths) {
		res = append(res, "+"+other.Paths[j])
		j++
	}
	sort.Slice(res, func(i, j int) bool {
		ri := len(res[i]) > 0 && res[i][0] == '-'
		rj := len(res[j]) > 0 && res[j][0] == '-'
		if ri != rj {
			return ri
		}
		return res[i] < res[j]
	})
	return res
}
