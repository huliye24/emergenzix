package strategy

import (
	"errors"
	"math"
	"time"
)

type KRASP02Feature struct {
	Resolution, Lookback time.Duration
	Closed, Available    time.Time
	Gap                  bool
}

type KRASP02TimeContract struct {
	Cadence, Warmup, EvaluationWindow                time.Duration
	TargetInterval, DecisionCadence, ForecastHorizon time.Duration
	Hold, Exit, Rebalance                            time.Duration
	Anchor, Cutoff, Decision, TargetStart, TargetEnd time.Time
	DifferentHold, AbstainOnGap                      bool
	Features                                         []KRASP02Feature
}

var (
	KRASP02Unknown = errors.New("UNKNOWN: abstain, missing or late evidence")
	KRASP02Invalid = errors.New("INVALID: inconsistent time contract")
)

// KRASP02Intervals checks all duration declarations only. It cannot authorize use of a sample.
func KRASP02Intervals(tc KRASP02TimeContract) error {
	if tc.Cadence <= 0 || tc.Warmup <= 0 || tc.ForecastHorizon <= 0 ||
		tc.EvaluationWindow < tc.Cadence || tc.TargetInterval < tc.Cadence ||
		tc.DecisionCadence < tc.TargetInterval || tc.Warmup > math.MaxInt64-tc.EvaluationWindow ||
		tc.Warmup+tc.EvaluationWindow > math.MaxInt64-tc.DecisionCadence {
		return KRASP02Invalid
	}
	for _, d := range []time.Duration{tc.Warmup, tc.EvaluationWindow, tc.TargetInterval, tc.DecisionCadence, tc.ForecastHorizon, tc.Hold, tc.Exit, tc.Rebalance} {
		if d <= 0 || d%tc.Cadence != 0 {
			return KRASP02Invalid
		}
	}
	if tc.DecisionCadence%tc.TargetInterval != 0 || tc.ForecastHorizon%tc.TargetInterval != 0 ||
		tc.DifferentHold != (tc.ForecastHorizon != tc.Hold) || tc.Hold%tc.Exit != 0 || tc.Rebalance%tc.DecisionCadence != 0 {
		return KRASP02Invalid
	}
	return nil
}

func KRASP02Validate(tc KRASP02TimeContract) error {
	if err := KRASP02Intervals(tc); err != nil {
		return err
	}
	if len(tc.Features) > 256 {
		return KRASP02Invalid
	}
	if len(tc.Features) == 0 || !tc.AbstainOnGap {
		return KRASP02Unknown
	}
	for _, t := range []time.Time{tc.Anchor, tc.Cutoff, tc.Decision, tc.TargetStart, tc.TargetEnd} {
		if t.IsZero() {
			return KRASP02Unknown
		}
		if t.Location() != time.UTC {
			return KRASP02Invalid
		}
	}
	aligned := func(t time.Time, step time.Duration) bool {
		delta := t.Sub(tc.Anchor)
		return delta >= 0 && delta%step == 0 && tc.Anchor.Add(delta).Equal(t)
	}
	if !aligned(tc.Decision, tc.DecisionCadence) || !aligned(tc.Cutoff, tc.Cadence) || tc.Cutoff.After(tc.Decision) ||
		tc.Cutoff.Sub(tc.Anchor) < tc.Warmup+tc.EvaluationWindow ||
		!aligned(tc.TargetStart, tc.TargetInterval) || !aligned(tc.TargetEnd, tc.TargetInterval) ||
		!tc.TargetStart.Equal(tc.Decision) || !tc.TargetEnd.After(tc.Decision) ||
		tc.TargetEnd.Sub(tc.Decision) != tc.ForecastHorizon || !tc.TargetEnd.Equal(tc.Decision.Add(tc.ForecastHorizon)) {
		return KRASP02Invalid
	}
	for _, f := range tc.Features {
		if f.Resolution <= 0 || f.Resolution%tc.Cadence != 0 || f.Lookback <= 0 || f.Lookback%f.Resolution != 0 || f.Lookback > tc.Warmup {
			return KRASP02Invalid
		}
		if f.Gap || f.Closed.IsZero() || f.Available.IsZero() {
			return KRASP02Unknown
		}
		if f.Closed.Location() != time.UTC || f.Available.Location() != time.UTC || !aligned(f.Closed, f.Resolution) || f.Available.Before(f.Closed) {
			return KRASP02Invalid
		}
		if f.Closed.After(tc.Cutoff) || f.Available.After(tc.Cutoff) || tc.Cutoff.Sub(f.Closed) >= f.Resolution || f.Closed.Sub(tc.Anchor) < f.Lookback {
			return KRASP02Unknown
		}
	}
	return nil
}
