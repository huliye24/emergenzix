package historical

// KIL-DNE audit for selective abstention.
//
// This file implements a simple audit framework that evaluates
// model decisions against ground‑truth labels and confidence
// thresholds, allowing the caller to compute coverage, error
// rates, and abstention behaviour.
//
// It is intentionally self‑contained and does not depend on
// any external packages outside the Go1.22 standard library.
// All exported symbols are prefixed with KildNedn22 to avoid name
// clashes.

// Decision represents a single model decision.  If Prediction
// is nil the model abstained; otherwise the model answered
// with the boolean value it is encoding.
// Label is a pointer to the true answer: nil indicates the
// input is genuinely unanswerable.
// Confidence should be in [0,1].
//
// This type is deliberately simple to keep the audit deterministic
// and independent from field‑provisioned data.
// -- KILDNEDN22Decision
//
// Example usage:
//   d := KILDNEDN22Decision{Confidence: 0.96, Prediction: nil, Label: nil}
//
// Example when the model answered false:
//   d := KILDNEDN22Decision{Confidence: 0.84,
//                             Prediction: &answer, Label: &label}
//
// where answer and label are bool variables containing the
// prediction and ground truth respectively.

// KILDNEDN22Decision captures a single prediction.
//
// +validator: Confidence ∈ [0.0, 1.0] (enforced at runtime)
//
// For unit tests the struct can be constructed directly.
//
// Note: No tags are included so that the struct is trivially
// serialisable.
//
// We do not expose the result of trivial flag to avoid overflow.

// +kildn code generation of data

// import necessary only from standard lib

import (
	"errors"
	"fmt"
	"sort"
)

// KILDNEDN22Decision defines a single model decision.
//
// The struct is intentionally tiny; it holds a confidence score and
// optional prediction / label pointers.
// Location: platform/core/historical/kil_dne_selective_abstention_audit.go

// KILDNEDN22Decision is the decision record.
//
// +check: fields never exported
// +validate: Confidence between 0 and 1 inclusive
// +validate: no cycles
//
// The exported prefix ensures no accidental name clashes.
//
// This type is designed so that it is trivial to create in tests.

//
// +export
//
// +valid

type KILDNEDN22Decision struct {
	Confidence float64
	Prediction *bool // nil = abstain, true/false = answered
	Label      *bool // nil = unanswerable, true/false = known ground truth
}

// Validate checks the invariants of KILDNEDN22Decision.
func (d KILDNEDN22Decision) Validate() error {
	if d.Confidence < 0.0 || d.Confidence > 1.0 {
		return fmt.Errorf("confidence %v out of bounds", d.Confidence)
	}
	return nil
}

// ThresholdMetrics holds audit statistics for a particular confidence cutoff.
// +kildn prefix to avoid naming collisions.
// +exported fields read‑only for tests.
//
// Fields are computed by KILDNEDN22ComputeMetrics.

// KILDNEDN22ThresholdMetrics structure.
//
// +doc

type KILDNEDN22ThresholdMetrics struct {
	Threshold                 float64
	Coverage                  float64
	ErrorRate                 float64
	CorrectAbstentionRate     float64
	UnnecessaryAbstentionRate float64
	AnsweredCount             int
	ErroneousCount            int
	AbstainCountAnswerable    int
	AbstainCountUnanswerable  int
	TotalAnswerable           int
	TotalUnanswerable         int
}

// DefaultBaselineAnswerAll returns metrics assuming the model always answers.
// A NaN error rate indicates division by zero when no answers.
func KILDNEDN22BaselineAnswerAll(decisions []KILDNEDN22Decision) KILDNEDN22ThresholdMetrics {
	var answerCount, errCount int
	var totalAnswerable int
	for _, d := range decisions {
		if d.Label != nil {
			totalAnswerable++
			answerCount++
			if d.Prediction != nil && *d.Prediction != *d.Label {
				errCount++
			}
		}
	}
	errRate := 0.0
	if answerCount > 0 {
		errRate = float64(errCount) / float64(answerCount)
	}
	return KILDNEDN22ThresholdMetrics{
		Threshold:                 0.0,
		Coverage:                  1.0,
		ErrorRate:                 errRate,
		CorrectAbstentionRate:     0.0,
		UnnecessaryAbstentionRate: 0.0,
		AnsweredCount:             answerCount,
		ErroneousCount:            errCount,
		TotalAnswerable:           totalAnswerable,
	}
}

// DefaultBaselineAbstainAll returns metrics assuming the model always abstains.
// Coverage is 0 and error rate is 0.
func KILDNEDN22BaselineAbstainAll(decisions []KILDNEDN22Decision) KILDNEDN22ThresholdMetrics {
	var totalAnswerable int
	var totalUnanswerable int
	for _, d := range decisions {
		if d.Label != nil {
			totalAnswerable++
		} else {
			totalUnanswerable++
		}
	}
	return KILDNEDN22ThresholdMetrics{
		Threshold:                 0.0,
		Coverage:                  0.0,
		ErrorRate:                 0.0,
		CorrectAbstentionRate:     1.0,
		UnnecessaryAbstentionRate: 0.0,
		AnsweredCount:             0,
		ErroneousCount:            0,
		TotalAnswerable:           totalAnswerable,
		TotalUnanswerable:         totalUnanswerable,
	}
}

// KILDNEDN22ComputeMetrics evaluates metrics for each cutoff.
// The thresholds slice need not be sorted; the function sorts it.
//
// For each decision where confidence >= threshold, we consider the
// prediction.  If Prediction is nil, the model abstained.
// The analysis only uses confidence for thresholding; ground truth
// labels drive correctness.
//
// NOTE: The function is deterministic and pure.

func KILDNEDN22ComputeMetrics(decisions []KILDNEDN22Decision, thresholds []float64) ([]KILDNEDN22ThresholdMetrics, error) {
	// Validate decisions first.
	for i, d := range decisions {
		if err := d.Validate(); err != nil {
			return nil, fmt.Errorf("decision %d invalid: %w", i, err)
		}
	}
	// Count totals once.
	var totalAnswerable, totalUnanswerable int
	for _, d := range decisions {
		if d.Label != nil {
			totalAnswerable++
		} else {
			totalUnanswerable++
		}
	}

	if len(thresholds) == 0 {
		return nil, errors.New("no thresholds provided")
	}

	// Sort thresholds ascending.
	sorted := make([]float64, len(thresholds))
	copy(sorted, thresholds)
	sort.Float64s(sorted)

	metrics := make([]KILDNEDN22ThresholdMetrics, len(sorted))
	for idx, thr := range sorted {
		answered, errors, abstAnswer, abstUnanswer := 0, 0, 0, 0
		for _, d := range decisions {
			if d.Confidence < thr {
				// below threshold, model abstains implicitly without a prediction.
				if d.Label != nil {
					abstAnswer++
				} else {
					abstUnanswer++
				}
				continue
			}
			// Above threshold, use Prediction.
			if d.Prediction == nil {
				// explicit abstain
				if d.Label != nil {
					abstAnswer++
				} else {
					abstUnanswer++
				}
				continue
			}
			// answered
			answered++
			if d.Label != nil && d.Prediction != nil && *d.Prediction != *d.Label {
				errors++
			}
		}
		cov := 0.0
		if totalAnswerable > 0 {
			cov = float64(answered) / float64(totalAnswerable)
		}
		errRate := 0.0
		if answered > 0 {
			errRate = float64(errors) / float64(answered)
		}
		corrAbs := 0.0
		if totalUnanswerable > 0 {
			corrAbs = float64(abstUnanswer) / float64(totalUnanswerable)
		}
		unnAbs := 0.0
		if totalAnswerable > 0 {
			unnAbs = float64(abstAnswer) / float64(totalAnswerable)
		}
		metrics[idx] = KILDNEDN22ThresholdMetrics{
			Threshold:                 thr,
			Coverage:                  cov,
			ErrorRate:                 errRate,
			CorrectAbstentionRate:     corrAbs,
			UnnecessaryAbstentionRate: unnAbs,
			AnsweredCount:             answered,
			ErroneousCount:            errors,
			AbstainCountAnswerable:    abstAnswer,
			AbstainCountUnanswerable:  abstUnanswer,
			TotalAnswerable:           totalAnswerable,
			TotalUnanswerable:         totalUnanswerable,
		}
	}
	return metrics, nil
}
