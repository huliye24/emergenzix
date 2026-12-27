package historical

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
)

// KILDNEDN02Status represents validation outcome for a recipe.
// Valid values are "OK" or "HOLD".
// The "HOLD" status indicates that the recipe cannot be dispatched
// due to invalid or missing mandatory information.
type KILDNEDN02Status string

const (
	KILDNEDN02StatusOk   KILDNEDN02Status = "OK"
	KILDNEDN02StatusHold KILDNEDN02Status = "HOLD"
)

// KILDNEDN02Sample contains a single data point for the recipe.
// Sample fields are intentionally minimal: we only track the
// identifier, label, source, a numeric value, and flags for stale
// or unrecognised records.
// Presence of erroneous flags causes the recipe to be held.
type KILDNEDN02Sample struct {
	ID        string
	Label     string
	Source    string
	Value     float64
	IsStale   bool
	IsUnknown bool
}

// KILDNEDN02Recipe defines the bounded data contract for a KIL-DNE task.
// All public fields are prefixed with KILDNEDN02 to avoid symbol
// collisions with other packages.
type KILDNEDN02Recipe struct {
	Kind              string
	Market            string
	Regime            string
	CorrectNegative   bool
	Rare              string
	RepetitionLimit   int
	ComputeTokenProxy int
	SampleMix         []KILDNEDN02Sample
}

// KILDNEDN02Validate verifies that a recipe conforms to the contract.
// Missing mandatory fields, negative token budget, or duplicate samples
// exceeding the repetition limit are all marked as HOLD.  Stale or
// unknown samples also result in HOLD.
func KILDNEDN02Validate(rec *KILDNEDN02Recipe) KILDNEDN02Status {
	if rec == nil {
		return KILDNEDN02StatusHold
	}
	if rec.Kind == "" || rec.Market == "" || rec.Regime == "" {
		return KILDNEDN02StatusHold
	}
	if rec.RepetitionLimit < 1 {
		return KILDNEDN02StatusHold
	}
	if rec.ComputeTokenProxy < 0 {
		return KILDNEDN02StatusHold
	}
	idCount := make(map[string]int)
	for _, s := range rec.SampleMix {
		if s.ID == "" {
			return KILDNEDN02StatusHold
		}
		idCount[s.ID]++
		if idCount[s.ID] > rec.RepetitionLimit {
			return KILDNEDN02StatusHold
		}
		if s.IsUnknown || s.IsStale {
			return KILDNEDN02StatusHold
		}
	}
	return KILDNEDN02StatusOk
}

// KILDNEDN02Hash deterministically hashes a recipe.
// The samples are sorted by ID before hashing to guarantee
// consistent ordering.  The resulting hexadecimal string is
// suitable for use as a unique key.
func KILDNEDN02Hash(rec *KILDNEDN02Recipe) (string, error) {
	if rec == nil {
		return "", fmt.Errorf("nil recipe")
	}
	// Sort samples by ID for deterministic order.
	sorted := make([]KILDNEDN02Sample, len(rec.SampleMix))
	copy(sorted, rec.SampleMix)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	// Copy recipe with sorted samples.
	copyRec := *rec
	copyRec.SampleMix = sorted
	b, err := json.Marshal(copyRec)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum), nil
}
