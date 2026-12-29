package paper

import (
	"errors"
	"math"
	"sort"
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

// EvaluateVantaChallenge evaluates the legacy Vanta Standard Challenge run.
// Legacy behavior is retained for compatibility; use V2 for UTC day-open
// binding and bounded sampling evidence. Legacy output is not V2 evidence.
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

// VantaChallengeV2Input freezes the net-equity sampling contract. DayOpen
// keys are UTC midnight Unix milliseconds for each observed day. A caller
// must provide actual day-open equity; no previous-snapshot substitution.
// MaxSampleIntervalMillis is the caller's preregistered discrete tolerance,
// not proof of continuous observations between samples.
type VantaChallengeV2Input struct {
	InitialEquity           float64
	Snapshots               []Snapshot
	DayOpen                 map[int64]float64
	MaxSampleIntervalMillis int64
	NetOfFees               bool
}

// Version from original #1129's pinned Vanta docs/miner.md; independent Go
// implementation, no upstream code copied. Discrete sampling is local policy.
const VantaChallengeUpstreamRevision = "afe9855430a86f01e4eebd644aa5e943bba1e67a"

// EvaluateVantaChallengeV2 is a conservative offline diagnostic. It never
// infers a terminus after an unobserved gap; pass time is the first observed
// qualifying confirmation, not a backdated instant between samples.
func EvaluateVantaChallengeV2(in VantaChallengeV2Input) (ChallengeResult, error) {
	const day = int64(86400000)
	const duration = int64(180000)
	const lastUTC = int64(253402300799999)
	positive := func(x float64) bool { return x > 0 && !math.IsNaN(x) && !math.IsInf(x, 0) }
	if !in.NetOfFees || !positive(in.InitialEquity) || len(in.Snapshots) == 0 || len(in.Snapshots) > 1000000 ||
		in.MaxSampleIntervalMillis <= 0 || in.MaxSampleIntervalMillis > duration || len(in.DayOpen) > 1000000 {
		return ChallengeResult{}, errors.New("invalid net-equity sampling contract")
	}
	for i, s := range in.Snapshots {
		if s.Timestamp < 0 || s.Timestamp > lastUTC || !positive(s.Equity) || (i > 0 && s.Timestamp <= in.Snapshots[i-1].Timestamp) {
			return ChallengeResult{}, errors.New("invalid snapshot or non-increasing UTC timestamp")
		}
	}
	for d, e := range in.DayOpen {
		if d < 0 || d > lastUTC || d%day != 0 || !positive(e) {
			return ChallengeResult{}, errors.New("invalid UTC day-open equity")
		}
	}
	// A supplied day-open strictly inside the observed interval is itself a
	// known timestamped equity point. Never insert pre-window day-open
	// evidence; it remains a denominator only. Existing midnight snapshots
	// are evaluated once, with exact agreement required below.
	opens := make([]int64, 0, len(in.DayOpen))
	first, last := in.Snapshots[0].Timestamp, in.Snapshots[len(in.Snapshots)-1].Timestamp
	for d := range in.DayOpen {
		if d > first && d < last {
			opens = append(opens, d)
		}
	}
	sort.Slice(opens, func(i, j int) bool { return opens[i] < opens[j] })
	points := make([]Snapshot, 0, len(in.Snapshots)+len(opens))
	j := 0
	for _, s := range in.Snapshots {
		for j < len(opens) && opens[j] < s.Timestamp {
			points = append(points, Snapshot{Timestamp: opens[j], Equity: in.DayOpen[opens[j]]})
			j++
		}
		if j < len(opens) && opens[j] == s.Timestamp {
			j++
		}
		points = append(points, s)
	}
	start := int64(-1)
	for i, s := range points {
		d := s.Timestamp - s.Timestamp%day
		open, ok := in.DayOpen[d]
		if !ok {
			return ChallengeResult{Status: "incomplete", Reason: "UNKNOWN: UTC day-open equity missing", EndTime: s.Timestamp}, errors.New("UTC day-open equity missing")
		}
		if s.Timestamp == d && open != s.Equity {
			return ChallengeResult{}, errors.New("midnight snapshot disagrees with supplied day-open")
		}
		if i > 0 && s.Timestamp-points[i-1].Timestamp > in.MaxSampleIntervalMillis {
			reason := "sample gap; first termination unknown"
			if s.Equity/in.InitialEquity <= 0.95 || s.Equity/open <= 0.97 {
				reason += "; observed loss threshold breached"
			}
			return ChallengeResult{Status: "incomplete", Reason: reason, EndTime: s.Timestamp}, nil
		}
		if s.Equity/in.InitialEquity <= 0.95 {
			return ChallengeResult{Status: "eliminated", Reason: "initial loss threshold exceeded", EndTime: s.Timestamp}, nil
		}
		if s.Equity/open <= 0.97 {
			return ChallengeResult{Status: "eliminated", Reason: "daily loss threshold exceeded", EndTime: s.Timestamp}, nil
		}
		if s.Equity/in.InitialEquity >= 1.10 {
			if start < 0 {
				start = s.Timestamp
			}
			if s.Timestamp-start >= duration {
				return ChallengeResult{Status: "passed", Reason: "180-second bounded discrete sample evidence", EndTime: s.Timestamp}, nil
			}
		} else {
			start = -1
		}
	}
	return ChallengeResult{Status: "incomplete", Reason: "challenge not resolved", EndTime: in.Snapshots[len(in.Snapshots)-1].Timestamp}, nil
}
