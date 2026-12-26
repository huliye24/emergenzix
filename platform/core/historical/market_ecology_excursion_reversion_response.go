package historical

import (
	"errors"
	"math"
	"sort"
	"strings"
)

const (
	// MaxEcologyEvents/MaxEcologySamplesPerEvent bound work and memory for
	// caller-supplied event slices. Inputs above these limits fail closed.
	MaxEcologyEvents          = 4096
	MaxEcologySamplesPerEvent = 65536

	reversionStatusRecovered   = "recovered"
	reversionStatusRightCensor = "right_censored"
	reversionStatusUnknown     = "unknown"
	reversionStatusInvalid     = "invalid"
)

// Event represents a pre-registered market excursion event. The event is
// frozen by the caller: EventID/Asset identify it, StartTime is the reference
// instant (UTC epoch milliseconds), and Prices are the post-event observations.
// KnownAt on each sample is the time at which that observation became
// available to the analysis. DecisionTime is the frozen decision cutoff; zero
// means StartTime+MaxWindow (the maximum observation window).
type Event struct {
	EventID         string
	Asset           string
	StartTime       int64 // epoch ms
	InitialPrice    float64
	RefBand         float64 // half-width of the reference band around InitialPrice; >= 0
	MaxWindow       int64   // maximum post-event observation window in ms; > 0
	DecisionTime    int64   // availability/decision cutoff in epoch ms; 0 => StartTime+MaxWindow
	ExpectedSamples int     // expected denominator; 0 => number of samples in the observation window
	Prices          []PriceSample
}

// PriceSample is one frozen observation. KnownAt is when the sample became
// available (0 defaults to Time for compatibility with older callers).
// Missing marks an expected observation whose price is unavailable; missing
// observations are not treated as a recovery or as a zero price.
type PriceSample struct {
	Time    int64 // observation time, UTC epoch ms
	KnownAt int64 // availability time, UTC epoch ms; 0 => Time
	Price   float64
	Missing bool
}

// ReversionResult is the per-event descriptive result. It is not a trading
// signal or a claim that any price process is predictable. ReversionDelay is
// measured in milliseconds from StartTime. A nil delay means no recovery was
// observed; Status/RightCensored/MissingData distinguish why.
type ReversionResult struct {
	EventID           string
	Asset             string
	Status            string // recovered / right_censored / unknown / invalid
	Reason            string
	DeviationSign     string // positive / negative / unknown
	ExpectedSamples   int
	ValidSamples      int
	MissingSamples    int
	CompletedSamples  int
	ReversionDelay    *int64 // nil unless a recovery is observed
	ReversionOccurred bool
	RightCensored     bool
	MissingData       bool
	Independent       bool // false when this event overlaps another event on the same asset
	Overlap           bool
}

type ecologyPrepared struct {
	event     Event
	decision  int64
	windowEnd int64
	low       float64
	high      float64
	expected  int
	overlap   bool
}

// ComputeReversionResponse computes descriptive excursion-reversion responses
// for the caller's frozen events. For each event it only examines observations
// after the event start that were known at DecisionTime and are inside the
// maximum window. The first available observation determines the deviation
// sign; the first available observation strictly inside the reference band
// (or equal to InitialPrice when RefBand is zero) determines recovery.
//
// A no-recovery result at the end of a complete window is right-censored, while
// absent/incomplete support is UNKNOWN. Overlapping same-asset events are
// marked Independent=false so they cannot be counted as independent evidence.
// Invalid inputs are returned as per-event Status="invalid" with no recovery;
// the function does not panic or mutate the input.
func ComputeReversionResponse(events []Event) []ReversionResult {
	results := make([]ReversionResult, len(events))
	for i, e := range events {
		results[i] = ReversionResult{
			EventID:       e.EventID,
			Asset:         e.Asset,
			Status:        reversionStatusUnknown,
			DeviationSign: "unknown",
			Independent:   true,
		}
	}
	if len(events) > MaxEcologyEvents {
		for i := range results {
			markEcologyInvalid(&results[i], "too many events")
		}
		return results
	}

	idCounts := make(map[string]int, len(events))
	for _, e := range events {
		if key := strings.TrimSpace(e.EventID); key != "" {
			idCounts[key]++
		}
	}

	prepared := make([]*ecologyPrepared, len(events))
	for i, e := range events {
		if len(e.Prices) > MaxEcologySamplesPerEvent {
			markEcologyInvalid(&results[i], "too many samples")
			continue
		}
		decision, windowEnd, low, high, expected, err := validateEcologyEvent(e)
		if err != nil {
			markEcologyInvalid(&results[i], err.Error())
			continue
		}
		key := strings.TrimSpace(e.EventID)
		if idCounts[key] > 1 {
			markEcologyInvalid(&results[i], "duplicate event id")
			continue
		}
		prepared[i] = &ecologyPrepared{
			event: e, decision: decision, windowEnd: windowEnd,
			low: low, high: high, expected: expected,
		}
	}

	// Same-asset events whose maximum windows overlap cannot both be used as
	// independent evidence. Mark both sides rather than silently dropping one.
	byAsset := make(map[string][]int)
	for i, p := range prepared {
		if p == nil {
			continue
		}
		key := strings.ToUpper(strings.TrimSpace(p.event.Asset))
		byAsset[key] = append(byAsset[key], i)
	}
	for _, ids := range byAsset {
		if len(ids) < 2 {
			continue
		}
		sort.Slice(ids, func(a, b int) bool {
			pa, pb := prepared[ids[a]], prepared[ids[b]]
			if pa.event.StartTime != pb.event.StartTime {
				return pa.event.StartTime < pb.event.StartTime
			}
			return pa.windowEnd < pb.windowEnd
		})
		for a := 0; a < len(ids); a++ {
			pa := prepared[ids[a]]
			for b := a + 1; b < len(ids); b++ {
				pb := prepared[ids[b]]
				if pb.event.StartTime >= pa.windowEnd {
					break // windows sorted by start; no later event can overlap pa
				}
				if pa.event.StartTime < pb.windowEnd && pb.event.StartTime < pa.windowEnd {
					pa.overlap = true
					pb.overlap = true
				}
			}
		}
	}

	for i, p := range prepared {
		if p == nil {
			continue
		}
		results[i] = ecologyResult(p)
	}
	return results
}

func markEcologyInvalid(r *ReversionResult, reason string) {
	r.Status = reversionStatusInvalid
	r.Reason = reason
	r.DeviationSign = "unknown"
	r.ReversionOccurred = false
	r.ReversionDelay = nil
	r.Independent = false
	r.RightCensored = false
	r.MissingData = false
}

func finitePositive(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0
}

func finiteNonNegative(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

func effectiveKnownAt(s PriceSample) int64 {
	if s.KnownAt == 0 {
		return s.Time
	}
	return s.KnownAt
}

func validateEcologyEvent(e Event) (decision, windowEnd int64, low, high float64, expected int, err error) {
	if strings.TrimSpace(e.EventID) == "" {
		return 0, 0, 0, 0, 0, errors.New("missing event id")
	}
	if strings.TrimSpace(e.Asset) == "" {
		return 0, 0, 0, 0, 0, errors.New("missing asset")
	}
	if e.StartTime < 0 {
		return 0, 0, 0, 0, 0, errors.New("start time must be non-negative")
	}
	if e.MaxWindow <= 0 {
		return 0, 0, 0, 0, 0, errors.New("max window must be positive")
	}
	if !finitePositive(e.InitialPrice) {
		return 0, 0, 0, 0, 0, errors.New("initial price must be finite and positive")
	}
	if !finiteNonNegative(e.RefBand) {
		return 0, 0, 0, 0, 0, errors.New("reference band must be finite and non-negative")
	}
	if e.ExpectedSamples < 0 {
		return 0, 0, 0, 0, 0, errors.New("expected samples must be non-negative")
	}
	if e.MaxWindow > math.MaxInt64-e.StartTime {
		return 0, 0, 0, 0, 0, errors.New("window overflows time range")
	}
	windowEnd = e.StartTime + e.MaxWindow
	decision = e.DecisionTime
	if decision == 0 {
		decision = windowEnd
	}
	if decision < e.StartTime {
		return 0, 0, 0, 0, 0, errors.New("decision time precedes event start")
	}
	low = e.InitialPrice - e.RefBand
	high = e.InitialPrice + e.RefBand
	if math.IsNaN(low) || math.IsInf(low, 0) || math.IsNaN(high) || math.IsInf(high, 0) {
		return 0, 0, 0, 0, 0, errors.New("reference band overflows numeric range")
	}

	var previous int64
	samplesInWindow := 0
	for i, s := range e.Prices {
		if s.Time < 0 {
			return 0, 0, 0, 0, 0, errors.New("sample time must be non-negative")
		}
		if i > 0 && s.Time <= previous {
			return 0, 0, 0, 0, 0, errors.New("sample times must be strictly increasing")
		}
		previous = s.Time
		known := effectiveKnownAt(s)
		if known < s.Time {
			return 0, 0, 0, 0, 0, errors.New("sample availability precedes observation")
		}
		if math.IsNaN(s.Price) || math.IsInf(s.Price, 0) {
			return 0, 0, 0, 0, 0, errors.New("sample price must be finite")
		}
		if !s.Missing && s.Price <= 0 {
			return 0, 0, 0, 0, 0, errors.New("sample price must be positive")
		}
		if s.Time >= e.StartTime && s.Time <= windowEnd {
			samplesInWindow++
		}
	}
	expected = e.ExpectedSamples
	if expected == 0 {
		expected = samplesInWindow
	}
	if expected < samplesInWindow {
		return 0, 0, 0, 0, 0, errors.New("expected samples smaller than samples in window")
	}
	return decision, windowEnd, low, high, expected, nil
}

func ecologyResult(p *ecologyPrepared) ReversionResult {
	e := p.event
	res := ReversionResult{
		EventID: e.EventID, Asset: e.Asset, Status: reversionStatusUnknown,
		DeviationSign: "unknown", ExpectedSamples: p.expected,
		Independent: !p.overlap, Overlap: p.overlap,
	}
	var firstSignSet, recovered bool
	var firstRecoveryDelay int64
	missingRows := 0
	validInWindow := 0
	for _, s := range e.Prices {
		if s.Time < e.StartTime || s.Time > p.windowEnd {
			continue // left/right truncation outside the declared window
		}
		if s.Missing {
			missingRows++
			continue
		}
		if effectiveKnownAt(s) > p.decision {
			missingRows++ // not yet available at the frozen decision time
			continue
		}
		validInWindow++
		if !firstSignSet {
			switch {
			case s.Price > e.InitialPrice:
				res.DeviationSign = "positive"
			case s.Price < e.InitialPrice:
				res.DeviationSign = "negative"
			}
			firstSignSet = true
		}
		if !recovered {
			res.CompletedSamples++
			inBand := s.Price == e.InitialPrice
			if e.RefBand > 0 {
				inBand = s.Price > p.low && s.Price < p.high
			}
			if inBand {
				recovered = true
				res.ReversionOccurred = true
				firstRecoveryDelay = s.Time - e.StartTime
			}
		}
	}
	res.ValidSamples = validInWindow
	res.MissingSamples = p.expected - validInWindow
	if res.MissingSamples < 0 {
		res.MissingSamples = 0
	}
	res.MissingData = missingRows > 0 || p.expected > validInWindow || validInWindow == 0
	if recovered {
		d := firstRecoveryDelay
		res.ReversionDelay = &d
		res.Status = reversionStatusRecovered
		res.Reason = "first available sample inside reference band"
		return res
	}
	if res.MissingData {
		res.Status = reversionStatusUnknown
		res.Reason = "no recovery with missing/incomplete support"
		return res
	}
	res.Status = reversionStatusRightCensor
	res.RightCensored = true
	if p.decision < p.windowEnd {
		res.Reason = "no recovery before decision cutoff"
	} else {
		res.Reason = "no recovery within maximum window"
	}
	return res
}
