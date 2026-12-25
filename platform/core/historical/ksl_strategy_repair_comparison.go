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
    ID            string
    Version       string
    PreRegTime    time.Time // preregistration time
    HoldoutStart  time.Time
    HoldoutEnd    time.Time
    CohortID      string
    CostModelID   string
    LowerBound    float64
    UpperBound    float64
    SampleSize    int
    RiskSatisfied bool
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
    // holdout window must be identical
    if !baseline.HoldoutStart.Equal(candidate.HoldoutStart) || !baseline.HoldoutEnd.Equal(candidate.HoldoutEnd) {
        return resultError("holdout windows differ")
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
    // Non‑finite values
    if !isFinite(baseline.LowerBound) || !isFinite(baseline.UpperBound) || !isFinite(candidate.LowerBound) || !isFinite(candidate.UpperBound) {
        return resultError("non‑finite bounds")
    }
    // prereg time before evaluation window end
    if baseline.PreRegTime.After(baseline.HoldoutEnd) || candidate.PreRegTime.After(candidate.HoldoutEnd) {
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

    // effect comparison
    if candidate.LowerBound > threshold && candidate.LowerBound > baseline.LowerBound {
        return ComparisonResult{Status: "improvement", LowerBound: candidate.LowerBound, UpperBound: candidate.UpperBound, RiskSatisfied: candidate.RiskSatisfied, Err: nil}
    }

    if candidate.LowerBound <= threshold {
        return ComparisonResult{Status: "inconclusive", LowerBound: candidate.LowerBound, UpperBound: candidate.UpperBound, RiskSatisfied: candidate.RiskSatisfied, Err: nil}
    }

    // if candidate lower <= baseline lower
    return ComparisonResult{Status: "worse", LowerBound: candidate.LowerBound, UpperBound: candidate.UpperBound, RiskSatisfied: candidate.RiskSatisfied, Err: nil}
}

func resultError(msg string) ComparisonResult {
    return ComparisonResult{Status: "invalid", Err: errors.New(msg)}
}

func isFinite(f float64) bool {
    return !math.IsNaN(f) && !math.IsInf(f, 0)
}
