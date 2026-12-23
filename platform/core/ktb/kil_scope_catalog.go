package ktb

import (
	"errors"
	"path/filepath"
	"strings"
)

// KILScopeCatalog holds a mapping from an ID to allowed filesystem paths or prefixes.
// The allowed paths can be absolute or relative. Wildcard patterns are supported via a trailing `*`.
// The catalog is purely in-memory and does not persist.
// It is used to validate that requested file access stays within an allowed boundary.
//
// Example usage:
//  catalog := ktb.NewKILScopeCatalog(map[string][]string{"myid": {"/tmp/safe/*"}})
//  if err := catalog.Validate("myid", "/tmp/safe/file.txt"); err != nil { /* handle */ }
//
// The validation logic is intentionally conservative: a path is accepted only if it resolves
// (via EvalSymlinks and abs normalization) to a location that has one of the allowed prefixes.

// KILScopeCatalog stores the mapping.
type KILScopeCatalog struct {
	scopes map[string][]string
}

// NewKILScopeCatalog constructs a catalog from the provided mapping.
func NewKILScopeCatalog(scopes map[string][]string) *KILScopeCatalog {
	return &KILScopeCatalog{scopes: scopes}
}

// Validate checks whether the target path is within the allowed scope for the given id.
// It returns nil if allowed, else an error describing the mismatch.
func (c *KILScopeCatalog) Validate(id, target string) error {
	patterns, ok := c.scopes[id]
	if !ok {
		return errors.New("unknown id in catalog")
	}
	// Resolve the target path to its absolute form and resolve symlinks.
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	resolvedTarget, err := filepath.EvalSymlinks(absTarget)
	if err != nil {
		return err
	}
	resolvedTarget = filepath.Clean(resolvedTarget)

	for _, pat := range patterns {
		// Resolve pattern to absolute path or keep relative.
		absPat, err := filepath.Abs(pat)
		if err == nil {
			pat = absPat
		}
		pat = filepath.Clean(pat)
		// Wildcard handling.
		if strings.HasSuffix(pat, "*") {
			base := strings.TrimSuffix(pat, "*")
			if strings.HasPrefix(resolvedTarget, base) {
				return nil
			}
		}
		if resolvedTarget == pat || strings.HasPrefix(resolvedTarget, pat+string(filepath.Separator)) {
			return nil
		}
	}
	return errors.New("path not within allowed catalog scope")
}

// String provides a human readable representation of the catalog.
func (c *KILScopeCatalog) String() string {
	var b strings.Builder
	for id, pats := range c.scopes {
		b.WriteString(id + ": ")
		b.WriteString(strings.Join(pats, ", "))
		b.WriteString("\n")
	}
	return b.String()
}
