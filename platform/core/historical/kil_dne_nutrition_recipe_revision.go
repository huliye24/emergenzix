package historical

import (
	"fmt"
)

// KILDNEDN04RecipeRevision represents a KIL-DNE nutrition recipe revision.
// It contains an immutable snapshot of the recipe as well as parent and receipt
// information that allows cross‑referencing between revisions.
// Users must provide non‑empty IDs, parent identifiers, and a receipt that
// records how the evidence was gathered. Evidence is a slice of opaque
// strings – in real deployments this would be a hash or digest. For unit
// tests we keep it as simple strings.
// The struct and its helpers are deliberately minimal; other parts of the
// system may embed or extend it.

type KILDNEDN04RecipeRevision struct {
	ID       string   // Unique identifier for this revision
	Parent   string   // Identifier of the parent revision; empty for root
	Receipt  string   // Receipt token that proves the evidence was captured
	Evidence []string // Ordered list of evidence identifiers
}

// Validate checks that a KILDNEDN04RecipeRevision is complete and internally consistent.
// The function returns the first error encountered; it never returns nil
// unless the revision is fully valid.
func (r *KILDNEDN04RecipeRevision) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("validation error: empty ID")
	}
	if r.Receipt == "" {
		return fmt.Errorf("validation error: empty receipt")
	}
	for i, e := range r.Evidence {
		if e == "" {
			return fmt.Errorf("validation error: evidence at index %d is empty", i)
		}
	}
	return nil
}

// KILDNEDN04ValidateAll validates a slice of KILDNEDN04RecipeRevision values.  It collects all
// errors found and returns the slice – which will be empty if all
// revisions are valid.
func KILDNEDN04ValidateAll(revs []KILDNEDN04RecipeRevision) []error {
	var errs []error
	ids := make(map[string]struct{}, len(revs))
	for i, r := range revs {
		if err := r.Validate(); err != nil {
			errs = append(errs, fmt.Errorf("revision %d: %w", i, err))
		}
		if _, exists := ids[r.ID]; exists {
			errs = append(errs, fmt.Errorf("revision %d: duplicate ID %s", i, r.ID))
		} else {
			ids[r.ID] = struct{}{}
		}
	}
	return errs
}
