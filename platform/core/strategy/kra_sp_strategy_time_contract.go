package strategy

import (
	"errors"
	"time"
)

// KRASP02TimeContract represents basic temporal contract for a strategy.
// All durations expressed in UTC.
// Zero values are invalid and Fail Validate.

type KRASP02TimeContract struct {
	Cadence          time.Duration // observation cadence
	Warmup           time.Duration // warmup period before first observation
	EvaluationWindow time.Duration // window in which evidence is evaluated
	TargetInterval   time.Duration // period over which the target is computed
	DecisionCadence  time.Duration // cadence for decisions
	ForecastHorizon  time.Duration // horizon for forecasting target
}

// KRASP02Validate checks temporal relationships between contract fields.
func KRASP02Validate(tc KRASP02TimeContract) error {
	if tc.Cadence <= 0 {
		return errors.New("cadence must be > 0")
	}
	if tc.EvaluationWindow < tc.Cadence {
		return errors.New("evaluation window must be >= cadence")
	}
	if tc.TargetInterval < tc.Cadence {
		return errors.New("target interval must be >= cadence")
	}
	if tc.ForecastHorizon <= 0 {
		return errors.New("forecast horizon must be > 0")
	}
	if tc.DecisionCadence < tc.Cadence {
		return errors.New("decision cadence must be >= cadence")
	}
	if tc.DecisionCadence < tc.TargetInterval {
		return errors.New("decision cadence must be >= target interval to avoid decision before target period ends")
	}
	if willOverflow(tc.Warmup, tc.EvaluationWindow, tc.DecisionCadence) {
		return errors.New("combined warmup, evaluation and decision durations overflow 64-bit")
	}
	return nil
}

// KRASP02Default provides a contract that passes Validate.
func KRASP02Default() KRASP02TimeContract {
	return KRASP02TimeContract{
		Cadence:          time.Minute * 15,
		Warmup:           time.Minute,
		EvaluationWindow: time.Minute * 30,
		TargetInterval:   time.Hour,
		DecisionCadence:  time.Hour,
		ForecastHorizon:  time.Hour * 2,
	}
}

// willOverflow checks addition overflow.
func willOverflow(a, b, c time.Duration) bool {
	sum := a + b
	if sum < a {
		return true
	}
	sum += c
	if sum < a+b {
		return true
	}
	return false
}

// KRASP02TestResult returns true if Validate passes.
func KRASP02TestResult(tc KRASP02TimeContract) bool {
	return KRASP02Validate(tc) == nil
}
