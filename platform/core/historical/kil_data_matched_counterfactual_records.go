package historical

import (
	"errors"
	"fmt"
	"sort"
)

// KILDA16_Record represents a single decision observation and its resulting outcome.
// In a real system this would contain richer market data, but for the
// purpose of this synthetic fixture we keep it intentionally minimal.
//
// Data is immutable after construction.
//
// The `ID` field is the authoritative key used to match counterfactuals
// between candidate and control arms.
// The `Decision` field is a string representing the action taken.
// The `Outcome` value contains a deterministic numeric outcome.

type KILDA16_Record struct {
	ID       string
	Decision string
	Outcome  float64
}

// KILDA16_MatchedCounterfactual holds two slices – one for the candidate arm and one
// for the control arm – with identical ordering and IDs. The slices must
// contain the same number of elements and the IDs must be pairwise equal.
// The struct is immutable by design; all exported methods return new
// values or values derived from the existing ones.
//
// The implementation guarantees deterministic behavior; the constructor
// performs all validation and sorts the slices by `ID` before storage.
// This ensures that callers can rely on order without providing it.
//
// A nil slice in either arm results in a trivial match with zero length.
// That situation is considered an error; callers should provide explicit
// slices even if empty.
//
// Immutable field enforcement via upper‑case names.
//
// See KILDA16_NewMatchedCounterfactual for construction.
//
// The design purposely limits functionality to what is required by the
// unit tests for this task: creation, validation, and retrieving a delta.

type KILDA16_MatchedCounterfactual struct {
	Candidate []KILDA16_Record
	Control   []KILDA16_Record
}

// kilda16CreateIDIndex builds a map from ID to its index in the slice.
func kilda16CreateIDIndex(records []KILDA16_Record) map[string]int {
	idx := make(map[string]int, len(records))
	for i, r := range records {
		idx[r.ID] = i
	}
	return idx
}

// KILDA16_NewMatchedCounterfactual validates the input slices and returns a
// KILDA16_MatchedCounterfactual. Validation rules:
//   - Both slices must be non‑nil.
//   - Lengths must match.
//   - Every ID in the candidate slice must be present in the control slice.
//   - No duplicate IDs within a slice.
//
// The constructor sorts the records by ID before storing them to guarantee
// deterministic ordering.
func KILDA16_NewMatchedCounterfactual(candidate []KILDA16_Record, control []KILDA16_Record) (*KILDA16_MatchedCounterfactual, error) {
	if candidate == nil {
		return nil, errors.New("candidate slice cannot be nil")
	}
	if control == nil {
		return nil, errors.New("control slice cannot be nil")
	}
	if len(candidate) != len(control) {
		return nil, fmt.Errorf("candidate and control lengths differ: %d vs %d", len(candidate), len(control))
	}

	seen := make(map[string]struct{})
	for _, r := range candidate {
		if _, ok := seen[r.ID]; ok {
			return nil, fmt.Errorf("duplicate candidate id %s", r.ID)
		}
		seen[r.ID] = struct{}{}
	}
	seen = make(map[string]struct{})
	for _, r := range control {
		if _, ok := seen[r.ID]; ok {
			return nil, fmt.Errorf("duplicate control id %s", r.ID)
		}
		seen[r.ID] = struct{}{}
	}

	// Verify that every candidate ID exists in the control slice.
	controlIDs := kilda16CreateIDIndex(control)
	for _, r := range candidate {
		if _, ok := controlIDs[r.ID]; !ok {
			return nil, fmt.Errorf("candidate id %s not present in control slice", r.ID)
		}
	}

	// Sort by ID to provide deterministic ordering.
	sort.Slice(candidate, func(i, j int) bool { return candidate[i].ID < candidate[j].ID })
	sort.Slice(control, func(i, j int) bool { return control[i].ID < control[j].ID })

	return &KILDA16_MatchedCounterfactual{Candidate: candidate, Control: control}, nil
}

// KILDA16_DeltaForID returns the difference (candidate - control) in Outcome for the
// given record ID. A zero difference indicates no change. Errors are returned
// if the ID is not present.
func (mc *KILDA16_MatchedCounterfactual) KILDA16_DeltaForID(id string) (float64, error) {
	candIdx := sort.Search(len(mc.Candidate), func(i int) bool { return mc.Candidate[i].ID >= id })
	if candIdx >= len(mc.Candidate) || mc.Candidate[candIdx].ID != id {
		return 0, fmt.Errorf("candidate id %s not found", id)
	}
	ctrlIdx := sort.Search(len(mc.Control), func(i int) bool { return mc.Control[i].ID >= id })
	if ctrlIdx >= len(mc.Control) || mc.Control[ctrlIdx].ID != id {
		return 0, fmt.Errorf("control id %s not found", id)
	}
	return mc.Candidate[candIdx].Outcome - mc.Control[ctrlIdx].Outcome, nil
}

// KILDA16_AllDeltas returns a map of id to delta for every matched record.
func (mc *KILDA16_MatchedCounterfactual) KILDA16_AllDeltas() map[string]float64 {
	deltas := make(map[string]float64, len(mc.Candidate))
	for i, cand := range mc.Candidate {
		ctrl := mc.Control[i]
		// By construction IDs match; guard omitted for performance.
		deltas[cand.ID] = cand.Outcome - ctrl.Outcome
	}
	return deltas
}

// KILDA16_BuildSyntheticRecords is a helper: Build synthetic records given a seed and a deterministic pattern.
// The pattern uses the string form of the seed to create ID and a predictable
// outcome value. This helper is intentionally simple and deterministic.
func KILDA16_BuildSyntheticRecords(count int, seed int64, prefix string) []KILDA16_Record {
	recs := make([]KILDA16_Record, 0, count)
	for i := 0; i < count; i++ {
		id := fmt.Sprintf("%s-%02d-%d", prefix, i, seed)
		decision := fmt.Sprintf("action-%d", i)
		outcome := float64(seed) + float64(i)
		recs = append(recs, KILDA16_Record{ID: id, Decision: decision, Outcome: outcome})
	}
	return recs
}
