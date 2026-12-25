package historical

import (
    "math"
    "testing"
    "time"
)

func baseInput() ComparisonInput {
    now := time.Now().Add(-24 * time.Hour)
    start := time.Now().Add(-48 * time.Hour)
    end := time.Now().Add(-24 * time.Hour)
    return ComparisonInput{
        ID:          "strategy1",
        Version:     "v1",
        PreRegTime:  now,
        HoldoutStart: start,
        HoldoutEnd:   end,
        CohortID:    "cohortA",
        CostModelID: "costA",
        SampleSize:  50,
        RiskSatisfied: true,
    }
}

func TestCompareStrategyRepair(t *testing.T) {
    base := baseInput()
    threshold := 0.15

    base.LowerBound = 0.1
    base.UpperBound = 0.2

    t.Run("improvement", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.LowerBound = 0.2
        cand.UpperBound = 0.25
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "improvement" {
            t.Fatalf("expected improvement, got %s", result.Status)
        }
    })

    t.Run("zero_equal", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.LowerBound = 0.15
        cand.UpperBound = 0.2
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "inconclusive" {
            t.Fatalf("expected inconclusive, got %s", result.Status)
        }
    })

    t.Run("interval_crossing", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.LowerBound = 0.14
        cand.UpperBound = 0.16
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "inconclusive" {
            t.Fatalf("expected inconclusive, got %s", result.Status)
        }
    })

    t.Run("risk_regression", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.LowerBound = 0.25
        cand.UpperBound = 0.3
        cand.RiskSatisfied = false
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "risk_regression" {
            t.Fatalf("expected risk_regression, got %s", result.Status)
        }
    })

    t.Run("insufficient_support", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.LowerBound = 0.2
        cand.SampleSize = 10
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "invalid" {
            t.Fatalf("expected invalid, got %s", result.Status)
        }
    })

    t.Run("different_cohort", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.CohortID = "cohortB"
        cand.LowerBound = 0.2
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "invalid" {
            t.Fatalf("expected invalid, got %s", result.Status)
        }
    })

    t.Run("same_version", func(t *testing.T) {
        cand := base
        cand.Version = "v1"
        cand.LowerBound = 0.2
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "invalid" {
            t.Fatalf("expected invalid, got %s", result.Status)
        }
    })

    t.Run("late_preregistration", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.PreRegTime = time.Now().Add(1 * time.Hour) // after holdout start
        cand.LowerBound = 0.2
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "invalid" {
            t.Fatalf("expected invalid, got %s", result.Status)
        }
    })

    t.Run("nonfinite_input", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.LowerBound = math.NaN()
        result := CompareStrategyRepair(base, cand, threshold)
        if result.Status != "invalid" {
            t.Fatalf("expected invalid, got %s", result.Status)
        }
    })

    t.Run("deterministic", func(t *testing.T) {
        cand := base
        cand.Version = "v2"
        cand.LowerBound = 0.2
        first := CompareStrategyRepair(base, cand, threshold)
        second := CompareStrategyRepair(base, cand, threshold)
        if first.Status != second.Status || first.LowerBound != second.LowerBound || first.UpperBound != second.UpperBound {
            t.Fatalf("non‑deterministic result: first=%+v second=%+v", first, second)
        }
    })
}
