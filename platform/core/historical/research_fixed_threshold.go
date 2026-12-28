package historical

import (
	"math"
	"strconv"
)

// FixedThresholdResult describes the frozen threshold classification.
// Unit applies to counts; precision and recall are unitless strings,
// UNKNOWN if the corresponding denominator is zero or the input invalid.
// SampleCount is the number of scores supplied (not valid count).
type FixedThresholdResult struct {
	TP, FP, TN, FN                          int
	Precision, Recall, Unit                 string
	SampleCount, LabelCount, ValidSamples   int
	PrecisionDenominator, RecallDenominator int
	Status                                  string
	// Status is OK for valid nonempty pairs, EMPTY for no pairs,
	// INVALID for mismatch or nonfinite values. A zero metric denominator
	// remains UNKNOWN even with OK input.
}

func FixedThresholdStats(scores []float64, labels []bool, threshold float64) FixedThresholdResult {
	r := FixedThresholdResult{Precision: "UNKNOWN", Recall: "UNKNOWN", Unit: "count", SampleCount: len(scores), LabelCount: len(labels), Status: "INVALID"}
	if len(scores) != len(labels) || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
		return r
	}
	for _, v := range scores {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return r
		}
	}
	if len(scores) == 0 {
		r.Status = "EMPTY"
		return r
	}
	r.Status = "OK"
	r.ValidSamples = len(scores)
	for i, s := range scores {
		if s >= threshold {
			if labels[i] {
				r.TP++
			} else {
				r.FP++
			}
		} else if labels[i] {
			r.FN++
		} else {
			r.TN++
		}
	}
	r.PrecisionDenominator = r.TP + r.FP
	r.RecallDenominator = r.TP + r.FN
	if r.PrecisionDenominator != 0 {
		r.Precision = strconv.FormatFloat(float64(r.TP)/float64(r.PrecisionDenominator), 'f', -1, 64)
	}
	if r.RecallDenominator != 0 {
		r.Recall = strconv.FormatFloat(float64(r.TP)/float64(r.RecallDenominator), 'f', -1, 64)
	}
	return r
}
