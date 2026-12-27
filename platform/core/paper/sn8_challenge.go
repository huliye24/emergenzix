package paper

import (
	"errors"
	"math"
)

// Snapshot represents a historical equity point with UTC millisecond timestamp.
type Snapshot struct {
	Timestamp int64
	Equity    float64
}

// ChallengeResult describes the outcome of a Vanta Standard Challenge evaluation.
// Status can be "passed", "eliminated", or "incomplete".
// Reason provides a brief explanation, and EndTime is the millisecond timestamp
// when the challenge terminated or when it was evaluated to be incomplete.
type ChallengeResult struct {
	Status  string // "passed", "eliminated", "incomplete"
	Reason  string
	EndTime int64
}

// EvaluateVantaChallenge evaluates a Vanta Standard Challenge run.
// It accepts an initial equity value and a time‑ordered slice of snapshots.
// The function returns a ChallengeResult describing the outcome and
// an error if the input data violates basic integrity constraints.
func EvaluateVantaChallenge(initial float64, snapshots []Snapshot) (ChallengeResult, error) {
	if math.IsNaN(initial) || math.IsInf(initial, 0) || initial <= 0 {
		return ChallengeResult{}, errors.New("invalid initial equity")
	}
	if len(snapshots) == 0 {
		return ChallengeResult{}, errors.New("no snapshots provided")
	}

	const passThreshold = 1.10
	const dailyLossThreshold = 0.97
	const initialLossThreshold = 0.95
	const passDuration = int64(180000) // 180 seconds in ms
	const dayMillis = int64(86400000)

	prevTimestamp := int64(0)
	prevEquity := initial
	passStart := int64(-1)

	for i, snap := range snapshots {
		// Order check
		if i > 0 && snap.Timestamp <= prevTimestamp {
			return ChallengeResult{}, errors.New("snapshots out of order")
		}
		if snap.Equity <= 0 || math.IsNaN(snap.Equity) || math.IsInf(snap.Equity, 0) {
			return ChallengeResult{}, errors.New("non‑positive or infinite equity")
		}

		// Initial loss relative to starting equity
		if snap.Equity <= initial*initialLossThreshold {
			return ChallengeResult{Status: "eliminated", Reason: "initial loss threshold exceeded", EndTime: snap.Timestamp}, nil
		}
		// Daily loss relative to previous snapshot only when crossing a day boundary
		if snap.Timestamp >= prevTimestamp+dayMillis {
			if snap.Equity <= prevEquity*dailyLossThreshold {
				return ChallengeResult{Status: "eliminated", Reason: "daily loss threshold exceeded", EndTime: snap.Timestamp}, nil
			}
		}

		// Pass threshold logic
		if snap.Equity >= initial*passThreshold {
			if passStart < 0 {
				passStart = snap.Timestamp
			}
		} else {
			passStart = -1
		}

		// Check if continuous 180s after passStart
		if passStart >= 0 && snap.Timestamp-passStart >= passDuration {
			return ChallengeResult{Status: "passed", Reason: "threshold reached for 180 seconds", EndTime: passStart + passDuration}, nil
		}

		prevTimestamp = snap.Timestamp
		prevEquity = snap.Equity
	}

	// No termination condition met – incomplete
	last := snapshots[len(snapshots)-1]
	return ChallengeResult{Status: "incomplete", Reason: "challenge not resolved", EndTime: last.Timestamp}, nil
}
