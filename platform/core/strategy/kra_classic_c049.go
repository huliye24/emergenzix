package strategy

import (
	"errors"
	"math"
	"math/big"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// C049Snapshot is a quote, never an execution. Time is source event time;
// AvailableAt is actual availability. Market and QuoteUnit are caller metadata.
type C049Snapshot struct {
	Time, AvailableAt               time.Time
	Market, QuoteUnit               string
	Dataset, Version, Source, Scope string
	Bid, Ask                        float64
}

func (s C049Snapshot) Spread() float64 {
	if !c049Finite(s.Bid) || !c049Finite(s.Ask) || s.Bid <= 0 || s.Ask < s.Bid {
		return math.NaN()
	}
	return s.Ask - s.Bid
}

const C049MaxSamples = 100000

// C049Config must be frozen before inspecting outcomes. Start/Cutoff are
// inclusive; Threshold is an absolute difference in QuoteUnit, not bps.
// Confirmation requires consecutive observed low quotes spanning the duration;
// a gap above MaxGap breaks continuity. RecoveryWindow bounds source-time followup.
type C049Config struct {
	Dataset, Version, Market, QuoteUnit, Source, Scope string
	FrozenAt                                           time.Time
	Start, Cutoff                                      time.Time
	Threshold                                          float64
	ExpectedSamples                                    int
	Confirmation, RecoveryWindow, MaxGap, DecisionLag  time.Duration
}
type C049Event struct {
	WidenedAt, FirstLowAt, RecoveryAt, ConfirmedAt, FollowupAt, EarliestDecision time.Time
	NextQuoteEventAt, NextQuoteAvailableAt                                       time.Time
	RecoveryDuration, FollowupDuration                                           time.Duration
	Censored                                                                     bool
	Reason, ExecutionStatus                                                      string
}

// C049Analysis is only a quote diagnostic, with explicit denominator and
// censoring. InputSamples, DeferredSamples and LateSamples are transport-only
// audit counters, never determinants of as-of completeness.
// Use Events for pairing; legacy parallel arrays are display only.
// No fill, position, trading cost or performance is inferred from quotes.
type C049Analysis struct {
	Status, Reason                                                                                                      string
	InputSamples, ExpectedSamples, ValidSamples, DeferredSamples, MissingSamples                                        int
	Gaps, BoundaryGaps, LateSamples, LeftCensored, Started, Recovered, RightCensored, ImmediateLow, MissingAvailability int
	MaximumSpread                                                                                                       float64
	WidenTimes, RecoveryTimes                                                                                           []time.Time
	Events                                                                                                              []C049Event
	ExecutionStatus, CostStatus, PerformanceStatus                                                                      string
}

func c049Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func c049ID(s string) bool      { return s != "" && utf8.ValidString(s) && strings.TrimSpace(s) == s }
func c049UTC(t time.Time) bool {
	if t.IsZero() || t.Location() != time.UTC {
		return false
	}
	s := t.Unix()
	return time.Unix(s, int64(t.Nanosecond())).UTC().Equal(t) && (t.Before(time.Unix(0, 0).UTC()) == (s < 0))
}
func c049Delta(a, b time.Time) (time.Duration, bool) {
	d := b.Sub(a)
	return d, d >= 0 && a.Add(d).Equal(b)
}
func c049Add(t time.Time, d time.Duration) (time.Time, bool) {
	x := t.Add(d)
	return x, c049UTC(x) && x.Sub(t) == d && ((d == 0 && x.Equal(t)) || (d > 0 && x.After(t)))
}
func c049ConfigOK(c C049Config) bool {
	_, ok := c049Delta(c.Start, c.Cutoff)
	return c.Scope == "SYNTHETIC_ENGINEERING" && c049ID(c.Source) && c049UTC(c.FrozenAt) && c.FrozenAt.Before(c.Start) && c049ID(c.Dataset) && c049ID(c.Version) && c049ID(c.Market) && (c.QuoteUnit == "USD" || c.QuoteUnit == "USDT" || c.QuoteUnit == "USDC") &&
		c049UTC(c.Start) && c049UTC(c.Cutoff) && c.Start.Before(c.Cutoff) && ok &&
		c049Finite(c.Threshold) && c.Threshold >= 0 && c.ExpectedSamples > 0 && c.ExpectedSamples <= C049MaxSamples &&
		c.Confirmation >= 0 && c.RecoveryWindow > 0 && c.Confirmation <= c.RecoveryWindow && c.MaxGap > 0 && c.DecisionLag >= 0
}
func c049Unknown(reason string) C049Analysis {
	return C049Analysis{Status: "UNKNOWN", Reason: reason, ExecutionStatus: "NO_EXECUTION_QUOTE_ONLY", CostStatus: "NOT_EVALUATED_NO_FILLS", PerformanceStatus: "UNKNOWN_NO_EXECUTION"}
}

// AnalyzeC049 is an offline diagnostic; no market/account/runtime access.
// Actual fills require independent execution receipts/size/depth and latency;
// buy-at-ask/sell-at-bid is not assured. Even a fresh quote after the declared
// lag cannot prove a fill. Fees, slippage, funding and P&L are not evaluated.
func AnalyzeC049(snaps []C049Snapshot, c C049Config) (C049Analysis, error) {
	out := c049Unknown("incomplete_quote_evidence")
	out.ExpectedSamples = c.ExpectedSamples
	out.InputSamples = len(snaps)
	if !c049ConfigOK(c) || len(snaps) > C049MaxSamples {
		return C049Analysis{}, errors.New("invalid or unbounded C049 input/config")
	}
	var previous C049Snapshot
	var lastInput, lastAvailable time.Time
	baseline, abovePrev := false, false
	active := -1
	var candidate, deadline time.Time
	var eligible []C049Snapshot
	censor := func(reason string, last time.Time) {
		e := &out.Events[active]
		e.Censored = true
		e.Reason = reason
		e.ExecutionStatus = "NO_EXECUTION_RIGHT_CENSORED"
		e.FollowupAt = last
		e.FollowupDuration, _ = c049Delta(e.WidenedAt, last)
		out.RightCensored++
		active = -1
		candidate = time.Time{}
	}
	for _, q := range snaps {
		// These transport-only counters never feed visible chronology or price logic.
		if q.AvailableAt.After(c.Cutoff) {
			out.LateSamples++
			out.DeferredSamples++
			continue
		}
		if q.Time.After(c.Cutoff) && q.AvailableAt.IsZero() {
			out.DeferredSamples++
			continue
		}
		if !c049UTC(q.Time) || q.Time.Before(c.Start) || (!lastInput.IsZero() && !q.Time.After(lastInput)) {
			return C049Analysis{}, errors.New("invalid or non-increasing quote event time")
		}
		lastInput = q.Time
		if q.AvailableAt.IsZero() {
			out.MissingAvailability++
			if active >= 0 {
				censor("MISSING_AVAILABILITY", previous.Time)
			}
			baseline = false
			previous = C049Snapshot{}
			continue
		}
		if !c049UTC(q.AvailableAt) || q.AvailableAt.Before(q.Time) || (!lastAvailable.IsZero() && q.AvailableAt.Before(lastAvailable)) {
			return C049Analysis{}, errors.New("invalid or decreasing quote availability")
		}
		lastAvailable = q.AvailableAt
		if q.Market != c.Market || q.QuoteUnit != c.QuoteUnit || q.Dataset != c.Dataset || q.Version != c.Version || q.Source != c.Source || q.Scope != c.Scope || !c049Finite(q.Spread()) {
			return C049Analysis{}, errors.New("invalid, crossed, or mismatched quote")
		}
		sp := q.Spread()
		out.ValidSamples++
		eligible = append(eligible, q)
		out.MaximumSpread = math.Max(out.MaximumSpread, sp)
		if !previous.Time.IsZero() {
			gap, ok := c049Delta(previous.Time, q.Time)
			if !ok {
				return C049Analysis{}, errors.New("unrepresentable quote interval")
			}
			if gap > c.MaxGap {
				out.Gaps++
				if active >= 0 {
					censor("OBSERVATION_GAP", previous.Time)
				}
				baseline = false
			}
		}
		if active >= 0 && q.Time.After(deadline) {
			censor("RECOVERY_WINDOW_EXPIRED", previous.Time)
		}
		above := sp > c.Threshold
		if active >= 0 {
			e := &out.Events[active]
			if above {
				candidate = time.Time{}
			} else {
				if e.FirstLowAt.IsZero() {
					e.FirstLowAt = q.Time
					out.ImmediateLow++
				}
				if candidate.IsZero() {
					candidate = q.Time
				}
				lowFor, ok := c049Delta(candidate, q.Time)
				if !ok {
					return C049Analysis{}, errors.New("unrepresentable confirmation interval")
				}
				if lowFor >= c.Confirmation {
					e.RecoveryAt = candidate
					e.ConfirmedAt = q.AvailableAt
					e.FollowupAt = q.Time
					e.RecoveryDuration, _ = c049Delta(e.WidenedAt, candidate)
					e.FollowupDuration, _ = c049Delta(e.WidenedAt, q.Time)
					var valid bool
					e.EarliestDecision, valid = c049Add(q.AvailableAt, c.DecisionLag)
					if !valid {
						return C049Analysis{}, errors.New("unrepresentable decision latency")
					}
					e.Reason = "CONFIRMED"
					e.ExecutionStatus = "NO_EXECUTION_QUOTE_ONLY"
					if e.EarliestDecision.After(c.Cutoff) {
						e.ExecutionStatus = "NO_EXECUTION_DECISION_AFTER_CUTOFF"
					}
					out.Recovered++
					out.RecoveryTimes = append(out.RecoveryTimes, candidate)
					active = -1
					candidate = time.Time{}
				}
			}
		}
		if above && active < 0 {
			if !baseline {
				out.LeftCensored++
			} else if !abovePrev {
				var valid bool
				deadline, valid = c049Add(q.Time, c.RecoveryWindow)
				if !valid {
					return C049Analysis{}, errors.New("unrepresentable recovery horizon")
				}
				out.Events = append(out.Events, C049Event{WidenedAt: q.Time})
				out.WidenTimes = append(out.WidenTimes, q.Time)
				out.Started++
				active = len(out.Events) - 1
				candidate = time.Time{}
			}
		}
		previous = q
		baseline = true
		abovePrev = above
	}
	if active >= 0 {
		censor("END_OF_OBSERVATIONS", previous.Time)
	}
	for i := range out.Events {
		e := &out.Events[i]
		if e.Censored || e.EarliestDecision.After(c.Cutoff) {
			continue
		}
		j := sort.Search(len(eligible), func(j int) bool { return !eligible[j].Time.Before(e.EarliestDecision) })
		if j == len(eligible) {
			e.ExecutionStatus = "NO_EXECUTION_NO_FRESH_QUOTE_AFTER_LAG"
			continue
		}
		e.NextQuoteEventAt = eligible[j].Time
		e.NextQuoteAvailableAt = eligible[j].AvailableAt
	}
	if len(eligible) == 0 {
		out.BoundaryGaps = 2
	} else {
		first, ok := c049Delta(c.Start, eligible[0].Time)
		last, ok2 := c049Delta(eligible[len(eligible)-1].Time, c.Cutoff)
		if !ok || !ok2 {
			return C049Analysis{}, errors.New("unrepresentable boundary interval")
		}
		if first > c.MaxGap {
			out.BoundaryGaps++
		}
		if last > c.MaxGap {
			out.BoundaryGaps++
		}
	}
	out.MissingSamples = c.ExpectedSamples - out.ValidSamples
	if out.MissingSamples < 0 {
		return C049Analysis{}, errors.New("eligible quotes exceed frozen expected count")
	}
	if out.ValidSamples == c.ExpectedSamples && out.Gaps == 0 && out.BoundaryGaps == 0 && out.MissingAvailability == 0 && out.LeftCensored == 0 && out.RightCensored == 0 {
		out.Status = "COMPLETE_QUOTE_DIAGNOSTIC"
		out.Reason = "observed_window_complete_no_execution"
	}
	return out, nil
}

// DetectWidenAndRecover is a legacy unverified event-time first-low diagnostic.
// No availability, unit, frozen horizon or execution is inferred. Its status
// is always UNKNOWN (or INVALID); migrate to AnalyzeC049 for strict evidence.
func DetectWidenAndRecover(snaps []C049Snapshot, threshold float64) C049Analysis {
	out := c049Unknown("legacy_unverified_use_AnalyzeC049")
	out.InputSamples = len(snaps)
	invalid := func() C049Analysis { a := c049Unknown("invalid_legacy_quote"); a.Status = "INVALID"; return a }
	if len(snaps) > C049MaxSamples || !c049Finite(threshold) || threshold < 0 {
		return invalid()
	}
	var prev time.Time
	active := -1
	for _, q := range snaps {
		if !c049UTC(q.Time) || (!prev.IsZero() && !q.Time.After(prev)) || !c049Finite(q.Spread()) {
			return invalid()
		}
		if q.Spread() > threshold && active < 0 {
			out.WidenTimes = append(out.WidenTimes, q.Time)
			out.Events = append(out.Events, C049Event{WidenedAt: q.Time})
			active = len(out.Events) - 1
			out.Started++
		} else if q.Spread() <= threshold && active >= 0 {
			e := &out.Events[active]
			dur, ok := c049Delta(e.WidenedAt, q.Time)
			if !ok {
				return invalid()
			}
			e.RecoveryAt = q.Time
			e.RecoveryDuration = dur
			e.Reason = "LEGACY_UNVERIFIED_FIRST_LOW"
			e.ExecutionStatus = "NO_EXECUTION_QUOTE_ONLY"
			out.RecoveryTimes = append(out.RecoveryTimes, q.Time)
			out.Recovered++
			active = -1
		}
		prev = q.Time
	}
	if active >= 0 {
		e := &out.Events[active]
		e.Censored = true
		e.FollowupAt = prev
		e.FollowupDuration, _ = c049Delta(e.WidenedAt, prev)
		e.Reason = "END_OF_OBSERVATIONS"
		e.ExecutionStatus = "NO_EXECUTION_RIGHT_CENSORED"
		out.RightCensored++
	}
	return out
}

// RecoveryDurations excludes right-censored followups and uses event pairing.
func RecoveryDurations(a C049Analysis) []time.Duration {
	var out []time.Duration
	if len(a.Events) > 0 {
		for _, e := range a.Events {
			if !e.Censored && !e.RecoveryAt.IsZero() {
				if d, ok := c049Delta(e.WidenedAt, e.RecoveryAt); ok {
					out = append(out, d)
				}
			}
		}
		return out
	}
	if len(a.RecoveryTimes) > len(a.WidenTimes) {
		return nil
	}
	for i, t := range a.RecoveryTimes {
		d, ok := c049Delta(a.WidenTimes[i], t)
		if !ok || (i+1 < len(a.WidenTimes) && !t.Before(a.WidenTimes[i+1])) {
			return nil
		}
		out = append(out, d)
	}
	return out
}

// Zero maximum with no recovered events is not a zero recovery: use count.
func MaxRecoveryDuration(a C049Analysis) time.Duration {
	var m time.Duration
	for _, d := range RecoveryDurations(a) {
		if d > m {
			m = d
		}
	}
	return m
}

// Invalid or empty observation is NaN rather than a fabricated zero spread.
func MaxSpread(snaps []C049Snapshot) float64 {
	if len(snaps) == 0 || len(snaps) > C049MaxSamples {
		return math.NaN()
	}
	var m float64
	for _, q := range snaps {
		sp := q.Spread()
		if !c049Finite(sp) {
			return math.NaN()
		}
		m = math.Max(m, sp)
	}
	return m
}

// Exact binary64 bucket quotient avoids float-to-int overflow. Distinct bins
// that cannot be represented as distinct float map keys reject.
func SpreadHistogram(snaps []C049Snapshot, bucketSize float64) map[float64]int {
	if !c049Finite(bucketSize) || bucketSize <= 0 || len(snaps) > C049MaxSamples {
		return nil
	}
	h := make(map[float64]int)
	keys := make(map[float64]string)
	step := new(big.Rat).SetFloat64(bucketSize)
	for _, q := range snaps {
		sp := q.Spread()
		if !c049Finite(sp) {
			return nil
		}
		r := new(big.Rat).Quo(new(big.Rat).SetFloat64(sp), step)
		bin := new(big.Int).Quo(r.Num(), r.Denom())
		key, _ := new(big.Rat).Mul(new(big.Rat).SetInt(bin), step).Float64()
		if !c049Finite(key) {
			return nil
		}
		if old, ok := keys[key]; ok && old != bin.String() {
			return nil
		}
		keys[key] = bin.String()
		h[key]++
	}
	return h
}
