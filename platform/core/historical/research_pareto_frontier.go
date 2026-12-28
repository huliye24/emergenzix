package historical

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Candidate represents a strategy candidate with its metrics.
// ID uniquely identifies the candidate; ContractID identifies the contract the candidate belongs to.
// Score is the metric to maximize; Cost and Downside are metrics to minimize.
// All metrics must be finite and non‑negative for Cost and Downside.
// All candidates passed to DiagnosePareto must share the same ContractID.
// The current implementation assumes a fixed contract; the function validates it.
// It returns a deterministic list of best (non‑dominated) candidate IDs, and a map of leaked dominated IDs
// to the lexicographically lowest witness that dominated it.
// The function rejects duplicate IDs, non‑finite or negative cost/downside values, or contract mismatches.
// No candidate is promoted or weighted; the function merely diagnoses dominance.
//
// The algorithm runs in O(n²) comparisons limited to ~2048 as per acceptance.

const T900x170MaxCandidates = 2048

type T900x170Candidate struct {
	ID         string
	ContractID string
	Score      float64
	Cost       float64
	Downside   float64
}

// DominatedReason holds the witness id that dominates the candidate and the witness's score.
// The witness is the lexicographically smallest ID that dominates the candidate.
// DenominatorScore is the witness's score (legacy field, not a sample count).
// Denominator is the number of candidate rows in the frozen cohort.
//
// This type is used in tests and diagnostics. The implementation guarantees deterministic witness selection.

type T900x170DominatedReason struct {
	Witness          string
	DenominatorScore float64
	Denominator      int
}

// isFinite checks if the value is neither NaN nor infinite.
func t900x170ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}

type T900x170ParetoReport struct {
	Status          string
	Expected, Valid int
	Frontier        []string
	Dominated       map[string]T900x170DominatedReason
}

// T900x170AuditPareto reports the cohort denominator for every outcome,
// including an explicitly empty cohort. On invalid data the entire cohort is
// rejected and no partial valid result is returned.
func T900x170AuditPareto(c []*T900x170Candidate) (T900x170ParetoReport, error) {
	r := T900x170ParetoReport{Status: "INVALID", Expected: len(c)}
	nd, dom, e := t900x170Diagnose(c)
	if e != nil {
		return r, e
	}
	r.Valid = len(c)
	r.Frontier = nd
	r.Dominated = dom
	r.Status = "OK"
	if len(c) == 0 {
		r.Status = "EMPTY"
	}
	return r, nil
}

func T900x170isFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

// DiagnosePareto implements the Pareto frontier logic.
// It validates the input slice for uniqueness, finiteness, negative cost/downside, and contract matching.
// Return nil, nil, and an error if validation fails.
// Otherwise, it returns sorted non‑dominated candidate IDs and a map of dominated IDs to their lexicographically smallest witness.
func T900x170DiagnosePareto(c []*T900x170Candidate) ([]string, map[string]T900x170DominatedReason, error) {
	r, e := T900x170AuditPareto(c)
	return r.Frontier, r.Dominated, e
}
func t900x170Diagnose(c []*T900x170Candidate) ([]string, map[string]T900x170DominatedReason, error) {
	if len(c) > T900x170MaxCandidates {
		return nil, nil, errors.New("candidate budget exceeded")
	}
	if len(c) == 0 {
		return []string{}, map[string]T900x170DominatedReason{}, nil
	}

	idSet := make(map[string]struct{}, len(c))
	var contract string
	for i, cand := range c {
		if cand == nil || !t900x170ID(cand.ID) || !t900x170ID(cand.ContractID) {
			return nil, nil, errors.New("missing candidate or invalid identity")
		}
		if _, ok := idSet[cand.ID]; ok {
			return nil, nil, fmt.Errorf("dupID %q", cand.ID)
		}
		idSet[cand.ID] = struct{}{}

		if !T900x170isFinite(cand.Score) || !T900x170isFinite(cand.Cost) || !T900x170isFinite(cand.Downside) {
			return nil, nil, fmt.Errorf("nonfin %q", cand.ID)
		}
		if cand.Cost < 0 || cand.Downside < 0 {
			return nil, nil, fmt.Errorf("neg %q", cand.ID)
		}
		if i == 0 {
			contract = cand.ContractID
			if contract == "" {
				return nil, nil, errors.New("empty contr")
			}
		} else if cand.ContractID != contract {
			return nil, nil, fmt.Errorf("contr %q mismatch %q", cand.ID, cand.ContractID)
		}
	}

	// Helper to decide if a dominates b.
	dominates := func(a, b *T900x170Candidate) bool {
		// a dominates b if a is no worse on all metrics and strictly better on at least one.
		if a.Score < b.Score || a.Cost > b.Cost || a.Downside > b.Downside {
			return false
		}
		return a.Score > b.Score || a.Cost < b.Cost || a.Downside < b.Downside
	}

	ndSet := make(map[string]struct{}, len(c))
	for _, cand := range c {
		ndSet[cand.ID] = struct{}{}
	}
	domInfo := make(map[string]T900x170DominatedReason, len(c))

	for i := 0; i < len(c); i++ {
		for j := i + 1; j < len(c); j++ {
			a, b := c[i], c[j]
			if dominates(a, b) {
				delete(ndSet, b.ID)
				if e, ok := domInfo[b.ID]; !ok || a.ID < e.Witness {
					domInfo[b.ID] = T900x170DominatedReason{Witness: a.ID, DenominatorScore: a.Score, Denominator: len(c)}
				}
			} else if dominates(b, a) {
				delete(ndSet, a.ID)
				if e, ok := domInfo[a.ID]; !ok || b.ID < e.Witness {
					domInfo[a.ID] = T900x170DominatedReason{Witness: b.ID, DenominatorScore: b.Score, Denominator: len(c)}
				}
			}
		}
	}

	nd := make([]string, 0, len(ndSet))
	for id := range ndSet {
		nd = append(nd, id)
	}
	sort.Strings(nd)
	return nd, domInfo, nil
}
