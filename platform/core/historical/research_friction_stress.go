package historical

import (
	"errors"
	"fmt"
	"math"
)

// Opportunity represents a candidate vs. control pair for friction analysis.
// All values are in float64 and must be finite. Cost fields must be non‑negative.
// The ID is used to ensure no duplicate pairs are processed.
//
// Fields:
//   - ID: unique identifier for the opportunity.
//   - GrossC: gross (pnl) outcome for the candidate arm.
//   - GrossB: gross outcome for the control arm.
//   - CostC: baseline friction cost for the candidate arm.
//   - CostB: baseline friction cost for the control arm.
//
// The function ComputeResearchFrictionStress performs the paired sensitivity
// calculation across a supplied grid of cost multipliers.
// It returns a slice of MultiplierResult, one per multiplier in the input order.
// An error is returned if any input is malformed, duplicate IDs are found,
// or a calculations overflows with NaN or Inf.
// Input slices are not mutated.
//
// Examples of invalid inputs include:
//   • Duplicate IDs
//   • Negative cost values
//   • Non‑finite (NaN, Inf) numbers in any field
//   • Cost multiplier values that are negative or non‑finite

// Opportunity represents a candidate vs. control pair for friction analysis.
type T900x164Opportunity struct {
	ID     string
	GrossC float64
	GrossB float64
	CostC  float64
	CostB  float64
}

// PairDiff captures the net paired differential for a single opportunity
// at a given multiplier.
type T900x164PairDiff struct {
	OpportunityID string
	NetDiff       float64
}

// MultiplierResult represents the aggregated results for a single multiplier.
type T900x164MultiplierResult struct {
	Multiplier float64
	TotalCount int
	MeanDiff   float64
	NegCount   int
	ZeroCount  int
	PosCount   int
	PairDiffs  []T900x164PairDiff
}

// isFinite checks whether a float64 is neither Inf nor NaN.
func T900x164isFinite(v float64) bool {
	return !math.IsInf(v, 0) && !math.IsNaN(v)
}

// ComputeResearchFrictionStress computes the paired sensitivity table across a
// caller‐predefined cost multiplier grid. The input slice of opportunities may
// be empty; the returned slice will then be empty. An error is returned if
// duplicate opportunity IDs are found, if any cost value is negative, if any
// value in the operands or multiplier grid is not finite, or if a calculation
// results in an infinite or NaN value.
func T900x164ComputeResearchFrictionStress(opps []T900x164Opportunity, multipliers []float64) ([]T900x164MultiplierResult, error) {
	// Validate multipliers first
	for idx, m := range multipliers {
		if !T900x164isFinite(m) {
			return nil, fmt.Errorf("multiplier[%d] not finite: %v", idx, m)
		}
		if m < 0 {
			return nil, fmt.Errorf("multiplier[%d] negative: %v", idx, m)
		}
	}

	// Duplicate ID check – use a map
	idSet := make(map[string]struct{}, len(opps))
	for i, o := range opps {
		if _, exists := idSet[o.ID]; exists {
			return nil, fmt.Errorf("duplicate opportunity ID %q at index %d", o.ID, i)
		}
		idSet[o.ID] = struct{}{}
	}

	// Validate each opportunity independently
	for i, o := range opps {
		if !T900x164isFinite(o.GrossC) || !T900x164isFinite(o.GrossB) {
			return nil, fmt.Errorf("opportunity %q at index %d has non‑finite gross values", o.ID, i)
		}
		if !T900x164isFinite(o.CostC) || !T900x164isFinite(o.CostB) {
			return nil, fmt.Errorf("opportunity %q at index %d has non‑finite cost values", o.ID, i)
		}
		if o.CostC < 0 || o.CostB < 0 {
			return nil, fmt.Errorf("opportunity %q at index %d has negative cost: %f, %f", o.ID, i, o.CostC, o.CostB)
		}
	}

	// Prepare results per multiplier
	results := make([]T900x164MultiplierResult, len(multipliers))
	for mi, m := range multipliers {
		var sum float64
		var neg, zero, pos int
		pairDiffs := make([]T900x164PairDiff, len(opps))
		for i, o := range opps {
			valC := o.GrossC - m*o.CostC
			valB := o.GrossB - m*o.CostB
			net := valC - valB
			if !T900x164isFinite(net) {
				return nil, fmt.Errorf("calculation produced non‑finite result for opportunity %q (multiplier=%v)", o.ID, m)
			}
			sum += net
			if net < 0 {
				neg++
			} else if net == 0 {
				zero++
			} else {
				pos++
			}
			pairDiffs[i] = T900x164PairDiff{OpportunityID: o.ID, NetDiff: net}
		}
		total := len(opps)
		mean := 0.0
		if total > 0 {
			mean = sum / float64(total)
		}
		results[mi] = T900x164MultiplierResult{
			Multiplier: m,
			TotalCount: total,
			MeanDiff:   mean,
			NegCount:   neg,
			ZeroCount:  zero,
			PosCount:   pos,
			PairDiffs:  pairDiffs,
		}
	}

	return results, nil
}

// ValidateOpportunity is a helper that validates a single Opportunity.
// It mirrors the checks performed in ComputeResearchFrictionStress.
func T900x164ValidateOpportunity(o T900x164Opportunity) error {
	if !T900x164isFinite(o.GrossC) || !T900x164isFinite(o.GrossB) {
		return errors.New("non‑finite gross value")
	}
	if o.CostC < 0 || o.CostB < 0 {
		return errors.New("negative cost value")
	}
	if !T900x164isFinite(o.CostC) || !T900x164isFinite(o.CostB) {
		return errors.New("non‑finite cost value")
	}
	return nil
}
