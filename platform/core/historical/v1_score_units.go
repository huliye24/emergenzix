package historical

import "math"

// ScoreUnit represents a single report entry derived from a historical arm result.
// It contains economic information calculated only when all required data is present.
// The struct fields are intentionally simple and serializable.
//
// The intent is to separate runner output (ArmResult) from report consumption.
// The report logic lives in this file.

type ScoreUnit struct {
	Symbol   string
	Strategy string
	Position float64
	Equity   float64
	Profit   float64
	Failure  string
}

// ScoreUnitsFromResult converts an ExperimentResult into a slice of ScoreUnit.
// The profit is calculated as:
//
//	Profit = Equity - startCapital - costBase
//
// If any of these components is missing or non‑finite, Profit is set to 0.
//
// Parameters startCapital and costBase are optional. Pass nil if the value
// is not available for a given arm.
func ScoreUnitsFromResult(res *ExperimentResult, startCapital, costBase *float64) []ScoreUnit {
	if res == nil {
		return nil
	}
	units := make([]ScoreUnit, 0, len(res.ArmResults))
	for _, ar := range res.ArmResults {
		var profit float64
		// Only compute profit if EquitySummary is finite and both caps are provided.
		if ar.EquitySummary != 0 && !math.IsNaN(ar.EquitySummary) && !math.IsInf(ar.EquitySummary, 0) && startCapital != nil && costBase != nil {
			profit = ar.EquitySummary - *startCapital - *costBase
			if profit < 0 {
				// Profit may be negative; keep the value.
			}
		} else {
			profit = 0
		}
		units = append(units, ScoreUnit{
			Symbol:   ar.Symbol,
			Strategy: ar.StrategyID,
			Position: ar.Position,
			Equity:   ar.EquitySummary,
			Profit:   profit,
			Failure:  ar.Failure,
		})
	}
	return units
}

// IsFinite reports whether a float64 is neither NaN nor ±Inf.
func IsFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}
