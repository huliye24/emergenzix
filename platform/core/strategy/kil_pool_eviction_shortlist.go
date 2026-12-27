package strategy

import (
	"errors"
	"math"
	"sort"
)

// isFinite reports whether f is a finite (not NaN or ±Inf) number.
func KILAP04isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// Candidate represents a single entry in the KIL pool.
// ID is a unique identifier.
// Weight is the absolute standardized research coefficient.
// Evidence indicates whether validated contribution evidence was supplied.
// An accompanying redundancy field is omitted because it is not required for
// the eviction shortlist logic; test code can embed it if needed.
// The struct is intentionally minimal to keep the API simple.
// All fields are exported for test visibility.
type KILAP04Candidate struct {
	ID       string
	Weight   float64
	Evidence bool
}

// CandidateRemovalShortlist generates a deterministic shortlist of candidate
// identifiers that should be evicted to bring the pool size within the
// specified capacity. The algorithm imposes the following rules:
//  1. IDs must be unique; duplicate IDs result in an error.
//  2. All non‑finite weights (NaN or ±Inf) result in an error.
//  3. Candidates lacking evidence cannot be evicted; they are preserved.
//  4. If the total number of candidates is less than or equal to capacity
//     no candidates are evicted.
//  5. When eviction is required, candidates are ordered first by ascending
//     absolute weight. In case of a tie, IDs are sorted lexicographically.
//  6. Eviction stops once the pool size meets the desired capacity.
//  7. If it is impossible to achieve the target capacity without evicting
//     evidence‑less candidates, an error is returned.
//
// The returned slice contains identifiers in the same sorted order.
func KILAP04CandidateRemovalShortlist(cand []KILAP04Candidate, capacity int) ([]string, error) {
	if capacity < 0 {
		return nil, errors.New("negative capacity")
	}
	// Map to verify unique IDs and detect duplicates.
	seen := make(map[string]bool, len(cand))
	for _, c := range cand {
		if seen[c.ID] {
			return nil, errors.New("duplicate candidate ID: " + c.ID)
		}
		seen[c.ID] = true
		if !KILAP04isFinite(c.Weight) {
			return nil, errors.New("non‑finite weight for candidate: " + c.ID)
		}
	}

	// Count how many can be removed without violating evidence.
	var removable []KILAP04Candidate
	for _, c := range cand {
		if c.Evidence {
			removable = append(removable, c)
		}
	}

	if len(cand) <= capacity {
		return []string{}, nil
	}
	needToRemove := len(cand) - capacity
	if len(removable) < needToRemove {
		// Cannot meet capacity while preserving all evidenceless candidates.
		return nil, errors.New("insufficient evidenced candidates to meet capacity")
	}

	// Sort removable by weight ascending (using absolute value), then ID lexicographic.
	sort.Slice(removable, func(i, j int) bool {
		ai := math.Abs(removable[i].Weight)
		aj := math.Abs(removable[j].Weight)
		if ai != aj {
			return ai < aj
		}
		return removable[i].ID < removable[j].ID
	})

	shortlist := make([]string, needToRemove)
	for i := 0; i < needToRemove; i++ {
		shortlist[i] = removable[i].ID
	}
	return shortlist, nil
}

// MinAbsoluteWeight returns the smallest absolute weight among all candidates.
// It returns an error if the candidate slice is empty.
func KILAP04MinAbsoluteWeight(cand []KILAP04Candidate) (float64, error) {
	if len(cand) == 0 {
		return 0, errors.New("no candidates")
	}
	min := math.Abs(cand[0].Weight)
	for _, c := range cand[1:] {
		w := math.Abs(c.Weight)
		if w < min {
			min = w
		}
	}
	return min, nil
}
