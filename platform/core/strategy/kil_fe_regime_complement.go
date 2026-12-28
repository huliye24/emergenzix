package strategy

import "fmt"

// KILFEBenchmark represents a matched evaluation record for a
// factor's contribution within an asset×regime cell.
// The Lift value indicates a finite per‑cell lift; positive values
// mean the factor helps, negative means it fails, zero (or within
// the +/- threshold) is considered neutral.
// Only one record per asset, regime, and factor combination is
// allowed; duplicates trigger an error.
//
// The function is pure and independent of any execution state.
type KILFE10KILFEBenchmark struct {
	Asset  string
	Regime string
	Factor string
	Lift   float64
}

// ComplementStats aggregates complementary contribution results across
// all asset×regime cells. The counts are deterministic and do not
// depend on the order of input records.
//
// Total is the number of unique cells considered.
// PosOnly counts cells where at least one factor is helpful but none
// is failing. NegOnly counts cells with at least one failing factor
// but no helpful ones. Complement counts cells where both a helping
// and a failing factor are present. Unknown counts cells that have
// no strictly positive or negative lift.
//
// The struct is immutable after creation.
//
// The API is intentionally minimal to facilitate testing and
// integration.
//
// Go 1.22 – pure stdlib, no side effects.
//
// Example:
//	records := []KILFEBenchmark{…}
//	stats, err := KILFEComputeComplement(records, 0.01)
//	if err != nil {…}
//	println(stats.Complement)
//
// Author: Codex.
//
// @TODO: Add optional context metadata if needed.
//
// End.
//
// tum.
//
// Note: The package tests in kil_fe_regime_complement_test.go
// validate the behaviour.

// ComplementStats is exported for test verification.
type KILFE10ComplementStats struct {
	Total      int
	PosOnly    int
	NegOnly    int
	Complement int
	Unknown    int
}

// KILFEComputeComplement analyzes the supplied evaluation records
// using the provided threshold to classify lift into positive, negative
// or neutral. It returns aggregated counts across asset×regime cells.
//
// Errors:
//   - returns an error if duplicate Asset×Regime×Factor records
//     are detected.
//   - returns nil if records slice is empty; counts will be zeros.
func KILFE10KILFEComputeComplement(records []KILFE10KILFEBenchmark, threshold float64) (KILFE10ComplementStats, error) {
	// Validation of uniqueness.
	seen := make(map[string]struct{})
	cellInfo := make(map[string][2]bool) // cellKey -> [pos, neg]

	for _, r := range records {
		if r.Asset == "" || r.Regime == "" || r.Factor == "" {
			return KILFE10ComplementStats{}, fmt.Errorf("record has empty Asset/Regime/Factor: %+v", r)
		}
		key := fmt.Sprintf("%s|%s|%s", r.Asset, r.Regime, r.Factor)
		if _, exists := seen[key]; exists {
			return KILFE10ComplementStats{}, fmt.Errorf("duplicate record for asset %s, regime %s, factor %s", r.Asset, r.Regime, r.Factor)
		}
		seen[key] = struct{}{}

		cellKey := fmt.Sprintf("%s|%s", r.Asset, r.Regime)
		info := cellInfo[cellKey]
		// classify lift
		if r.Lift > threshold {
			info[0] = true // positive
		} else if r.Lift < -threshold {
			info[1] = true
		}
		cellInfo[cellKey] = info
	}

	stats := KILFE10ComplementStats{Total: len(cellInfo)}
	for _, info := range cellInfo {
		pos, neg := info[0], info[1]
		if pos && neg {
			stats.Complement++
		} else if pos {
			stats.PosOnly++
		} else if neg {
			stats.NegOnly++
		} else {
			stats.Unknown++
		}
	}
	return stats, nil
}
