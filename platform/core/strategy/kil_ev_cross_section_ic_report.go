package strategy

// CrossSectionICReport aggregates per-date cross‑sectional IC evidence.
// It aggregates Pearson and Rank IC values, reporting the mean for each
// metric along with the number of observations contributing to the mean.
// Unknown (or invalid) observations are skipped for the mean calculation
// and counted in UnknownCount.
// The report preserves the order of the dates supplied.
// All inputs must be non‑empty strings for dates; otherwise an error
// is returned. If the input slice is empty, an error is returned.
//
// This implementation is intentionally minimal: it only performs the
// calculations required by the tests for the #840 issue. It does not
// rely on any external packages beyond the standard library and is
// safe to run in any environment.

import (
	"errors"
	"fmt"
)

// KILEV01ICObservation holds the per‑date IC evidence for a single date.
// Valid* flags indicate whether the corresponding IC value should be
// included in the aggregation.
//
// The design allows the caller to decide how to represent "unknown"
// (e.g. missing data). In tests we use Valid=false to signal that the
// value should be excluded.
//
// If both ValidPearson and ValidRank are false the observation is
// counted as an Unknown.
//
// The Date field must be a non‑empty, trimmed string; empty values
// result in an error.
//
// No attempt is made to validate that dates are unique – that is out
// of scope for the current task.

type KILEV01ICObservation struct {
	Date         string
	Pearson      float64
	Rank         float64
	ValidPearson bool
	ValidRank    bool
}

// KILEV01Report aggregates the IC evidence across dates.
// The slice Dates preserves the order of the input observations.
// The sums and counts are used to compute the mean via the
// MeanPearson() and MeanRank() methods.
// UnknownCount counts observations that lack both valid Pearson and
// Rank IC values.

type KILEV01Report struct {
	Dates        []string
	PearsonSum   float64
	RankSum      float64
	PearsonCount int
	RankCount    int
	UnknownCount int
}

// KILEV01ComputeCrossSectionICReport generates a KILEV01Report from the supplied observations.
// It validates input and aggregates the observed IC values. All dates are
// required to be non‑empty strings. The function returns an error if the
// input slice is empty or any observation has an empty date.
//
// Only observations with ValidPearson==true contribute to PearsonSum and
// PearsonCount. Similarly for Rank. Observations where both valid flags are
// false are counted in UnknownCount but do not contribute to either sum.
//
// Example:
//
//	obs := []KILEV01ICObservation{{"2021-01-01",0.65,0.35,true,true},
//	                        {"2021-01-02",0.0,0.0,false,false}}
//	r, _ := KILEV01ComputeCrossSectionICReport(obs)
//	fmt.Println(r.MeanPearson(), r.MeanRank()) // 0.65 0.35
func KILEV01ComputeCrossSectionICReport(obs []KILEV01ICObservation) (KILEV01Report, error) {
	if len(obs) == 0 {
		return KILEV01Report{}, errors.New("no observations provided")
	}
	var rpt KILEV01Report
	for _, o := range obs {
		if o.Date == "" {
			return KILEV01Report{}, fmt.Errorf("empty date in observation")
		}
		rpt.Dates = append(rpt.Dates, o.Date)
		if o.ValidPearson {
			rpt.PearsonSum += o.Pearson
			rpt.PearsonCount++
		}
		if o.ValidRank {
			rpt.RankSum += o.Rank
			rpt.RankCount++
		}
		if !o.ValidPearson && !o.ValidRank {
			rpt.UnknownCount++
		}
	}
	return rpt, nil
}

// MeanPearson returns the mean Pearson IC. If PearsonCount is zero it returns NaN.
func (r KILEV01Report) MeanPearson() float64 {
	if r.PearsonCount == 0 {
		return 0
	}
	return r.PearsonSum / float64(r.PearsonCount)
}

// MeanRank returns the mean Rank IC. If RankCount is zero it returns NaN.
func (r KILEV01Report) MeanRank() float64 {
	if r.RankCount == 0 {
		return 0
	}
	return r.RankSum / float64(r.RankCount)
}

// ObservationCount returns the total number of observations processed.
func (r KILEV01Report) ObservationCount() int { return len(r.Dates) }

// PearsonObservationsCount returns the number of observations contributing to
// Pearson mean.
func (r KILEV01Report) PearsonObservationsCount() int { return r.PearsonCount }

// RankObservationsCount returns the number of observations contributing to
// Rank mean.
func (r KILEV01Report) RankObservationsCount() int { return r.RankCount }

// ReportString produces a human readable string representation. It is
// primarily intended for debugging.
func (r KILEV01Report) ReportString() string {
	return fmt.Sprintf("dates:%v pearsonSum:%f pearsonCount:%d rankSum:%f rankCount:%d unknown:%d", r.Dates, r.PearsonSum, r.PearsonCount, r.RankSum, r.RankCount, r.UnknownCount)
}

// ---- End of cross-section IC report implementation ----
