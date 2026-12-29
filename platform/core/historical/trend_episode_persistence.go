package historical

import (
	"fmt"
	"math"
	"time"
)

// T324.4 measures caller-frozen synthetic trend episodes. It does not infer
// a trend, choose terminal conditions, fit a holding period or emit actions.
// JLM04 supplies observed directional close-path drawdown/recovery; MAEMFE
// supplies exact price-ratio arithmetic. Close-only excursions below are
// explicitly observed lower bounds, not full OHLC MAE/MFE or executions.
const T324EpisodeSchema = "trend-episode-persistence-v1"
const T324EpisodeMaxEpisodes = 512
const T324EpisodeMaxPoints = 65536

type T324EpisodeSpec struct {
	ID, Symbol, Timeframe, DataID, DefinitionID string
	Direction                                   JLM04Direction
	StartAt                                     time.Time // first planned observation, not inferred confirmation
	Step                                        time.Duration
	ExpectedPoints                              int
	LeftCensored                                bool
}
type T324EpisodePlan struct {
	Schema, ID       string
	FrozenAt, Cutoff time.Time
	TerminalReasons  []string // opaque caller-preregistered reason identifiers
	Episodes         []T324EpisodeSpec
}
type T324EpisodePoint struct {
	PlanID, EpisodeID, DataID        string
	EventAt, ObservedAt, AvailableAt time.Time
	Price                            *float64 // nil is missing; known values must be positive finite
	Confirmed                        bool     // actual witnessed confirmation at first slot only
	TerminalReason                   string   // nonempty only for witnessed terminal event
}
type T324Duration struct {
	Known bool
	Value time.Duration
}
type T324EpisodeResult struct {
	Spec                                                                                                                                                                                      T324EpisodeSpec
	Status                                                                                                                                                                                    string
	LeftCensored, RightCensored, EndObserved                                                                                                                                                  bool
	ConfirmedAt, ConfirmationObservedAt, ConfirmationAvailableAt, TerminalAt, TerminalObservedAt, TerminalAvailableAt, ObservedThrough, ObservedThroughObservedAt, ObservedThroughAvailableAt *time.Time
	TerminalReason                                                                                                                                                                            string
	ExpectedPoints, DuePoints, NotDuePoints, AfterEndPoints, ObservedPoints, MissingRows, MissingPrices                                                                                       int
	DueBars, ObservedBars                                                                                                                                                                     int          // intervals, rather than count of price points
	Elapsed                                                                                                                                                                                   T324Duration // full confirmed-to-terminal duration only
	ObservedSpan                                                                                                                                                                              T324Duration // first-to-last visible event span, not a terminal estimate
	PathComplete                                                                                                                                                                              bool
	ObservedCloseMFE, ObservedCloseMAE                                                                                                                                                        JLM04Value // decimal fractions relative to witnessed confirmation
	MaxAdverseLog                                                                                                                                                                             JLM04Value // directional close drawdown magnitude
	TimeUnderWater                                                                                                                                                                            T324Duration
	RecoveryFromWorstSeconds                                                                                                                                                                  JLM04Value // JLM04 observed trough-to-recovery seconds
	RecoveryCensored                                                                                                                                                                          bool
}
type T324EpisodeReport struct {
	Schema, PlanID                                                                                        string
	FrozenAt, Cutoff                                                                                      time.Time
	Status                                                                                                string
	Expected, ObservedEnds, CompleteEnds, LeftCensored, RightCensored, MissingConfirmation, CompletePaths int
	Episodes                                                                                              []T324EpisodeResult
	// Full-duration distribution denominator includes all expected episodes;
	// censored and missing-duration cases are never treated as terminated.
	// ObservedSpanSeconds and ObservedBars describe raw observation coverage
	// including unconfirmed episodes; all excursion and recovery distributions
	// use only eligible trend paths.
	DurationSeconds, ObservedSpanSeconds, ObservedBars, ObservedCloseMFE, ObservedCloseMAE, MaxAdverseLog, UnderWaterSeconds, RecoverySeconds JLM04Distribution
	CensoredRecoveries                                                                                                                        int
}

func t324EpEnd(e T324EpisodeSpec) time.Time {
	return e.StartAt.Add(time.Duration(e.ExpectedPoints-1) * e.Step)
}
func t324EpTime(t time.Time) *time.Time           { return &t }
func t324EpDuration(t time.Duration) T324Duration { return T324Duration{true, t} }

type t324EpWork struct {
	spec    T324EpisodeSpec
	points  []T324EpisodePoint
	present []bool
	last    int
	end     int
}

func T324AuditEpisodePersistence(p T324EpisodePlan, rows []T324EpisodePoint) (T324EpisodeReport, error) {
	bad := func() (T324EpisodeReport, error) {
		return T324EpisodeReport{Status: "INVALID"}, fmt.Errorf("invalid frozen T324.4 episode evidence")
	}
	if p.Schema != T324EpisodeSchema || !jlm01Identifier(p.ID) || !jlm04UTC(p.FrozenAt) || !jlm04UTC(p.Cutoff) || p.Cutoff.Before(p.FrozenAt) || len(p.Episodes) > T324EpisodeMaxEpisodes || len(rows) > 2*T324EpisodeMaxPoints || len(p.TerminalReasons) == 0 || len(p.TerminalReasons) > 256 {
		return bad()
	}
	reasons := map[string]bool{}
	for _, r := range p.TerminalReasons {
		if !jlm01Identifier(r) || reasons[r] {
			return bad()
		}
		reasons[r] = true
	}
	indexes := map[string]int{}
	type footprint struct {
		data, symbol     string
		start, end, step int64
	}
	// Exact aliases cannot multiply denominators; partially overlapping
	// windows remain descriptive observations, not statistically independent.
	seen := map[footprint]bool{}
	work := make([]t324EpWork, len(p.Episodes))
	total := 0
	for i, e := range p.Episodes {
		if !jlm01Identifier(e.ID) || !jlm01Identifier(e.Symbol) || !jlm01Identifier(e.Timeframe) || !jlm01Identifier(e.DataID) || !jlm01Identifier(e.DefinitionID) || !jlm04UTC(e.StartAt) || !e.StartAt.After(p.FrozenAt) || (i > 0 && e.StartAt.Before(p.Episodes[i-1].StartAt)) || e.Step <= 0 || e.ExpectedPoints < 2 || e.ExpectedPoints > T324EpisodeMaxPoints-total || int64(e.ExpectedPoints-1) > math.MaxInt64/int64(e.Step) || (e.Direction != JLM04Up && e.Direction != JLM04Down) {
			return bad()
		}
		if _, ok := indexes[e.ID]; ok {
			return bad()
		}
		end := t324EpEnd(e)
		if !jlm04UTC(end) || !end.After(e.StartAt) || end.Sub(e.StartAt) != time.Duration(e.ExpectedPoints-1)*e.Step {
			return bad()
		}
		fp := footprint{e.DataID, e.Symbol, e.StartAt.UnixNano(), end.UnixNano(), int64(e.Step)}
		if seen[fp] {
			return bad()
		}
		seen[fp] = true
		indexes[e.ID] = i
		total += e.ExpectedPoints
		work[i] = t324EpWork{spec: e, points: make([]T324EpisodePoint, e.ExpectedPoints), present: make([]bool, e.ExpectedPoints), last: -1, end: -1}
	}
	for _, x := range rows {
		// Trusted future availability must be excluded before identity, payload,
		// order, duplicate and terminal checks. No hindsight counters are exposed.
		if jlm04UTC(x.AvailableAt) && x.AvailableAt.After(p.Cutoff) {
			continue
		}
		i, ok := indexes[x.EpisodeID]
		if !ok || x.PlanID != p.ID {
			return bad()
		}
		w := &work[i]
		e := w.spec
		if x.DataID != e.DataID || !jlm04UTC(x.EventAt) || !jlm04UTC(x.ObservedAt) || !jlm04UTC(x.AvailableAt) || x.ObservedAt.Before(x.EventAt) || x.AvailableAt.Before(x.ObservedAt) || x.AvailableAt.After(p.Cutoff) || x.EventAt.Before(e.StartAt) || x.EventAt.After(t324EpEnd(e)) {
			return bad()
		}
		dt := x.EventAt.Sub(e.StartAt)
		if dt%e.Step != 0 {
			return bad()
		}
		idx := int(dt / e.Step)
		if idx <= w.last || w.present[idx] || (x.Confirmed && (idx != 0 || e.LeftCensored)) || (x.Price != nil && !maeMfePositive(*x.Price)) {
			return bad()
		}
		if x.TerminalReason != "" {
			if !reasons[x.TerminalReason] || w.end >= 0 {
				return bad()
			}
			w.end = idx
		}
		w.last = idx
		w.present[idx] = true
		w.points[idx] = x
	}
	out := T324EpisodeReport{Schema: p.Schema, PlanID: p.ID, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Status: "UNKNOWN_NO_EFFECTIVE_EPISODES", Expected: len(work), Episodes: make([]T324EpisodeResult, 0, len(work))}
	for _, w := range work {
		e := w.spec
		r := T324EpisodeResult{Spec: e, Status: "UNKNOWN_INCOMPLETE_OBSERVATION", ExpectedPoints: e.ExpectedPoints}
		if w.present[0] && w.points[0].Confirmed {
			r.ConfirmedAt = t324EpTime(w.points[0].EventAt)
			r.ConfirmationObservedAt = t324EpTime(w.points[0].ObservedAt)
			r.ConfirmationAvailableAt = t324EpTime(w.points[0].AvailableAt)
		}
		eligibleConfirmation := r.ConfirmedAt != nil
		if w.end >= 0 {
			x := w.points[w.end]
			out.ObservedEnds++
			r.EndObserved = true
			r.TerminalReason = x.TerminalReason
			r.TerminalAt = t324EpTime(x.EventAt)
			r.TerminalObservedAt = t324EpTime(x.ObservedAt)
			r.TerminalAvailableAt = t324EpTime(x.AvailableAt)
			eligibleConfirmation = eligibleConfirmation && !r.ConfirmationAvailableAt.After(x.EventAt)
			if eligibleConfirmation {
				r.Elapsed = t324EpDuration(x.EventAt.Sub(*r.ConfirmedAt))
				out.CompleteEnds++
			}
		}
		if !e.LeftCensored && !eligibleConfirmation {
			out.MissingConfirmation++
		}
		var first, last, lastObserved, lastAvailable time.Time
		var prices []JLM04Point
		prevPrice := false
		for k, x := range w.points {
			if w.end >= 0 && k > w.end {
				r.AfterEndPoints++
				continue
			}
			at := e.StartAt.Add(time.Duration(k) * e.Step)
			if at.After(p.Cutoff) {
				r.NotDuePoints++
				continue
			}
			r.DuePoints++
			if k > 0 {
				r.DueBars++
			}
			if !w.present[k] {
				r.MissingRows++
				r.MissingPrices++
				prevPrice = false
				continue
			}
			r.ObservedPoints++
			if first.IsZero() {
				first = at
			}
			last = at
			lastObserved, lastAvailable = x.ObservedAt, x.AvailableAt
			if x.Price == nil {
				r.MissingPrices++
				prevPrice = false
				continue
			}
			if k > 0 && prevPrice {
				r.ObservedBars++
			}
			prevPrice = true
			prices = append(prices, JLM04Point{Price: *x.Price})
		}
		if !first.IsZero() {
			r.ObservedThrough = t324EpTime(last)
			r.ObservedThroughObservedAt = t324EpTime(lastObserved)
			r.ObservedThroughAvailableAt = t324EpTime(lastAvailable)
			r.ObservedSpan = t324EpDuration(last.Sub(first))
		}
		r.LeftCensored = e.LeftCensored && r.ObservedPoints > 0
		r.RightCensored = w.end < 0 && (eligibleConfirmation || r.LeftCensored)
		if r.LeftCensored {
			out.LeftCensored++
		}
		if r.RightCensored {
			out.RightCensored++
		}
		// Complete raw prices alone cannot certify a trend path. A timely
		// witnessed confirmation or explicitly declared left-censor is required.
		r.PathComplete = (eligibleConfirmation || r.LeftCensored) && r.DuePoints >= 2 && r.MissingPrices == 0
		if r.PathComplete {
			out.CompletePaths++
			t324EpMeasure(&r, prices)
		}
		switch {
		case r.Elapsed.Known && r.PathComplete:
			r.Status = "COMPLETE_ENDED_SYNTHETIC"
		case r.LeftCensored || r.RightCensored:
			r.Status = "CENSORED_OBSERVATION"
		case r.Elapsed.Known:
			r.Status = "ENDED_INCOMPLETE_PRICE_PATH"
		case r.EndObserved && r.ConfirmedAt != nil:
			r.Status = "UNKNOWN_CONFIRMATION_AVAILABILITY"
		default:
			r.Status = "UNKNOWN_CONFIRMATION"
		}
		out.Episodes = append(out.Episodes, r)
	}
	if out.CompleteEnds > 0 || out.CompletePaths > 0 {
		out.Status = "SYNTHETIC_DESCRIPTIVE_ONLY"
	}
	var vals [8][]float64
	for _, r := range out.Episodes {
		if r.Elapsed.Known {
			vals[0] = append(vals[0], r.Elapsed.Value.Seconds())
		}
		if r.ObservedSpan.Known {
			vals[1] = append(vals[1], r.ObservedSpan.Value.Seconds())
		}
		if r.DueBars > 0 {
			vals[2] = append(vals[2], float64(r.ObservedBars))
		}
		for i, v := range []JLM04Value{r.ObservedCloseMFE, r.ObservedCloseMAE, r.MaxAdverseLog} {
			if v.Known {
				vals[i+3] = append(vals[i+3], v.Value)
			}
		}
		if r.TimeUnderWater.Known {
			vals[6] = append(vals[6], r.TimeUnderWater.Value.Seconds())
		}
		if r.RecoveryFromWorstSeconds.Known {
			vals[7] = append(vals[7], r.RecoveryFromWorstSeconds.Value)
		}
		if r.RecoveryCensored {
			out.CensoredRecoveries++
		}
	}
	ds := []*JLM04Distribution{&out.DurationSeconds, &out.ObservedSpanSeconds, &out.ObservedBars, &out.ObservedCloseMFE, &out.ObservedCloseMAE, &out.MaxAdverseLog, &out.UnderWaterSeconds, &out.RecoverySeconds}
	for i, d := range ds {
		*d = jlm04Distribution(vals[i], out.Expected)
	}
	return out, nil
}
func t324EpMeasure(r *T324EpisodeResult, x []JLM04Point) {
	e := r.Spec
	// JLM04 already computes the direction-specific observed deepest adverse
	// excursion and first recovery of its preceding favorable extreme. It
	// takes actual paths, not mirrored/synthetic prices; no match or endpoint
	// sign restriction is applied when composing this lower-level measure.
	m := jlm04Measure(JLM04EpisodeSpec{Direction: e.Direction, Step: e.Step}, x)
	r.MaxAdverseLog = m.MaxAdverseLog
	r.RecoveryCensored = m.RecoveryCensored
	r.RecoveryFromWorstSeconds = m.RecoverySeconds
	// Underwater count is the observed union of adverse intervals from
	// favorable extreme to observed regain/end, using raw price comparisons,
	// no inactivity filling. Recovery seconds retain JLM04's strict meaning.
	fav := 0
	underwater := false
	underIntervals := 0
	hi, lo := x[0].Price, x[0].Price
	for i := 1; i < len(x); i++ {
		price := x[i].Price
		if price > hi {
			hi = price
		}
		if price < lo {
			lo = price
		}
		newFav := (e.Direction == JLM04Up && price >= x[fav].Price) || (e.Direction == JLM04Down && price <= x[fav].Price)
		if newFav {
			if underwater {
				underIntervals++
			}
			underwater = false
			fav = i
		} else {
			underwater = true
			underIntervals++

		}
	}
	r.TimeUnderWater = t324EpDuration(time.Duration(underIntervals) * e.Step)

	if r.ConfirmedAt != nil {
		// Reuse MAEMFE exact binary64 ratio against witnessed reference price;
		// absent/unrepresentable quantities stay UNKNOWN, not silently zero.
		up, ue := maeMfeRatio(hi, x[0].Price, true)
		down, de := maeMfeRatio(lo, x[0].Price, false)
		if e.Direction == JLM04Up {
			if ue == nil {
				r.ObservedCloseMFE = jlm04Value(up)
			}
			if de == nil {
				r.ObservedCloseMAE = jlm04Value(down)
			}
		} else {
			if de == nil {
				r.ObservedCloseMFE = jlm04Value(down)
			}
			if ue == nil {
				r.ObservedCloseMAE = jlm04Value(up)
			}
		}
	}
}
