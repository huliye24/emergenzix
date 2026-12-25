package historical

import (
    "errors"
    "math"
    "time"
)

// ComparisonInput encapsulates immutable data for baseline or candidate.
// It is intentionally simple: all fields are verified by the caller.
// In real system, this would likely be a subset of a larger strategy meta record.

type ComparisonInput struct {
    ID                    string
    Version               string
    PreRegTime            time.Time // preregistration time
    HoldoutStart          time.Time
    HoldoutEnd            time.Time
    CohortID              string
    CostModelID           string
    DataID                string
    SplitID               string
    MeasurementID         string
    HypothesisID          string
    EvidenceVerified      bool
    HoldoutUsedForTuning  bool
    RiskBudgetRelaxed     bool
    LowerBound            float64
    UpperBound            float64
    PairedLowerBound      float64
    PairedUpperBound      float64
    SampleSize            int
    RiskSatisfied         bool
}

// ComparisonResult holds the outcome of the comparison.
// Status indicates the overall result: "improvement", "inconclusive",
// "worse", "risk_regression", or "invalid".
// If Status == "invalid", Error will contain details.

type ComparisonResult struct {
    Status         string
    LowerBound     float64
    UpperBound     float64
    RiskSatisfied  bool
    Err            error
}

const minSampleSize = 30

// CompareStrategyRepair compares a baseline vs candidate under a frozen holdout and preregistered
// contract. A threshold is required to be exceeded by candidate's lower bound.
// It returns a ComparisonResult. The function performs extensive validation as
// specified in the task.
func CompareStrategyRepair(baseline, candidate ComparisonInput, threshold float64) ComparisonResult {
    // preliminary checks
    if baseline.ID == "" || candidate.ID == "" {
        return resultError("empty strategy ID")
    }
    if baseline.ID == candidate.ID {
        // same strategy ID but not relevant, allow different versions
    }
    if baseline.Version == candidate.Version {
        return resultError("distinct versions required")
    }
    // holdout window must be valid and identical
    if !baseline.HoldoutStart.Before(baseline.HoldoutEnd) || !candidate.HoldoutStart.Before(candidate.HoldoutEnd) {
        return resultError("invalid holdout window")
    }
    if !baseline.HoldoutStart.Equal(candidate.HoldoutStart) || !baseline.HoldoutEnd.Equal(candidate.HoldoutEnd) {
        return resultError("holdout windows differ")
    }
    // frozen data/split/measurement contract and hypothesis must be identical
    if baseline.DataID == "" || candidate.DataID != baseline.DataID {
        return resultError("data identities differ or missing")
    }
    if baseline.SplitID == "" || candidate.SplitID != baseline.SplitID {
        return resultError("split identities differ or missing")
    }
    if baseline.MeasurementID == "" || candidate.MeasurementID != baseline.MeasurementID {
        return resultError("measurement contracts differ or missing")
    }
    if baseline.HypothesisID == "" || candidate.HypothesisID != baseline.HypothesisID {
        return resultError("repair hypothesis identity differs or missing")
    }
    if baseline.EvidenceVerified != true || candidate.EvidenceVerified != true {
        return resultError("evidence is not verified")
    }
    if baseline.HoldoutUsedForTuning || candidate.HoldoutUsedForTuning {
        return resultError("holdout was already used for tuning")
    }
    if baseline.RiskBudgetRelaxed || candidate.RiskBudgetRelaxed {
        return resultError("risk budget relaxation is forbidden")
    }
    // cohort and cost model should match
    if baseline.CohortID != candidate.CohortID {
        return resultError("cohort IDs differ")
    }
    if baseline.CostModelID != candidate.CostModelID {
        return resultError("cost model IDs differ")
    }
    // sample support
    if baseline.SampleSize < minSampleSize || candidate.SampleSize < minSampleSize {
        return resultError("insufficient sample support")
    }
    // Non‑finite values and ordered interval bounds, including the paired
    // candidate-minus-baseline net-advantage interval.
    if !isFinite(baseline.LowerBound) || !isFinite(baseline.UpperBound) || !isFinite(candidate.LowerBound) || !isFinite(candidate.UpperBound) ||
        !isFinite(candidate.PairedLowerBound) || !isFinite(candidate.PairedUpperBound) ||
        !isFinite(threshold) || baseline.LowerBound > baseline.UpperBound || candidate.LowerBound > candidate.UpperBound ||
        candidate.PairedLowerBound > candidate.PairedUpperBound {
        return resultError("non‑finite or reversed bounds")
    }
    // preregistration must be strictly before the holdout starts
    if !baseline.PreRegTime.Before(baseline.HoldoutStart) || !candidate.PreRegTime.Before(candidate.HoldoutStart) {
        return resultError("late preregistration")
    }

    // risk regression check
    if baseline.RiskSatisfied && !candidate.RiskSatisfied {
        return ComparisonResult{Status: "risk_regression", Err: nil}
    }
    if !baseline.RiskSatisfied {
        // baseline already invalid risk, candidate cannot be considered improvement
        return ComparisonResult{Status: "risk_regression", Err: nil}
    }

    // Effect comparison uses the caller-supplied paired net-advantage
    // interval (candidate minus baseline), never a per-strategy interval.
    if candidate.PairedLowerBound > threshold {
        return ComparisonResult{Status: "improvement", LowerBound: candidate.PairedLowerBound, UpperBound: candidate.PairedUpperBound, RiskSatisfied: candidate.RiskSatisfied, Err: nil}
    }
    if candidate.PairedUpperBound <= threshold {
        return ComparisonResult{Status: "worse", LowerBound: candidate.PairedLowerBound, UpperBound: candidate.PairedUpperBound, RiskSatisfied: candidate.RiskSatisfied, Err: nil}
    }
    return ComparisonResult{Status: "inconclusive", LowerBound: candidate.PairedLowerBound, UpperBound: candidate.PairedUpperBound, RiskSatisfied: candidate.RiskSatisfied, Err: nil}
}

func resultError(msg string) ComparisonResult {
    return ComparisonResult{Status: "invalid", Err: errors.New(msg)}
}

func isFinite(f float64) bool {
    return !math.IsNaN(f) && !math.IsInf(f, 0)
}
