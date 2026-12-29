package historical

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// JLM04 describes caller-frozen synthetic directional episodes; it does not
// detect episodes, calibrate a model, or estimate ME271 semivariance/tails.
// Jump flags are frozen caller-classifier metadata, not thresholded returns
// computed by this module. No empirical or trading claim follows.
const JLM04Schema = "jiangliu-path-asymmetry-v1"
const JLM04MaxEpisodes = 512
const JLM04MaxPoints = 65536

type JLM04Direction string

const (
	JLM04Up   JLM04Direction = "UP"
	JLM04Down JLM04Direction = "DOWN"
)

type JLM04EpisodeSpec struct {
	ID, Symbol, Timeframe, DataID, VolatilityBand, MatchStratum, MatchGroup string
	Direction                                                               JLM04Direction
	StartAt                                                                 time.Time
	Step                                                                    time.Duration
	ExpectedPoints                                                          int
}
type JLM04Plan struct {
	Schema, ID, JumpClassifierID string
	FrozenAt, Cutoff             time.Time
	Episodes                     []JLM04EpisodeSpec
}
type JLM04Point struct {
	PlanID, EpisodeID, DataID string
	EventAt, AvailableAt      time.Time
	Known                     bool
	Price                     float64
	JumpKnown, Jump           bool // classifies preceding interval; first slot cannot carry a flag
}
type JLM04Value struct {
	Known bool
	Value float64
}
type JLM04Metrics struct {
	DurationSeconds, NetLogDisplacement, LogSpeedPerSecond, AccelerationProxy JLM04Value
	MaxAdverseLog, AdversePeakToTroughSeconds, RecoverySeconds                JLM04Value
	RecoveryCensored                                                          bool
	JumpCount, JumpKnownIntervals, JumpExpectedIntervals                      int
	JumpFrequency                                                             JLM04Value
}
type JLM04EpisodeResult struct {
	Spec                                                     JLM04EpisodeSpec
	Status                                                   string
	ExpectedPoints, KnownPoints, MissingPoints, NotDuePoints int
	Metrics                                                  JLM04Metrics
}
type JLM04Distribution struct {
	Expected, Known        int
	Mean, Median, P25, P75 JLM04Value
}
type JLM04Summary struct {
	Episodes, Complete, Unknown                                               int
	DurationSeconds, NetLogDisplacement, LogSpeedPerSecond, AccelerationProxy JLM04Distribution
	MaxAdverseLog, AdversePeakToTroughSeconds, RecoverySeconds, JumpFrequency JLM04Distribution
	CensoredRecoveries                                                        int
}
type JLM04Match struct {
	Group, UpID, DownID, Status string
}
type JLM04Report struct {
	Schema, PlanID, JumpClassifierID                                      string
	FrozenAt, Cutoff                                                      time.Time
	Status                                                                string
	Expected, Complete, Unknown, MatchedPairs, UnmatchedUp, UnmatchedDown int
	Episodes                                                              []JLM04EpisodeResult
	Matches                                                               []JLM04Match
	Up, Down, MatchedUp, MatchedDown                                      JLM04Summary
}

func jlm04Value(v float64) JLM04Value { return JLM04Value{true, v} }
func jlm04UTC(t time.Time) bool       { return jlm01UTC(t) && time.Unix(0, t.UnixNano()).UTC().Equal(t) }
func jlm04LogRatio(a, b float64) float64 {
	q := a / b
	if q >= 0.5 && q <= 2 {
		return math.Log1p((a - b) / b)
	}
	ma, ea := math.Frexp(a)
	mb, eb := math.Frexp(b)
	return math.Log(ma) - math.Log(mb) + float64(ea-eb)*math.Ln2
}
func jlm04End(e JLM04EpisodeSpec) time.Time {
	return e.StartAt.Add(time.Duration(e.ExpectedPoints-1) * e.Step)
}
func jlm04MatchOK(a, b JLM04EpisodeSpec) bool {
	// Duration and sample count remain outcomes; matching is predeclared on
	// instrument, cadence, volatility and a named external design stratum.
	return a.Symbol == b.Symbol && a.Timeframe == b.Timeframe && a.Step == b.Step && a.VolatilityBand == b.VolatilityBand && a.MatchStratum == b.MatchStratum
}

type jlm04Group struct{ up, down int }
type jlm04Working struct {
	spec     JLM04EpisodeSpec
	points   []JLM04Point
	occupied []bool
	last     int
}

func JLM04Audit(p JLM04Plan, rows []JLM04Point) (JLM04Report, error) {
	bad := func() (JLM04Report, error) {
		return JLM04Report{Status: "INVALID"}, fmt.Errorf("invalid JLM04 frozen episode evidence")
	}
	if p.Schema != JLM04Schema || !jlm01Identifier(p.ID) || !jlm01Identifier(p.JumpClassifierID) || !jlm04UTC(p.FrozenAt) || !jlm04UTC(p.Cutoff) || p.Cutoff.Before(p.FrozenAt) || len(p.Episodes) > JLM04MaxEpisodes || len(rows) > 2*JLM04MaxPoints {
		return bad()
	}
	by := make(map[string]int, len(p.Episodes))
	groups := map[string]jlm04Group{}
	// Exact same source/cadence/window is one footprint regardless of alias,
	// direction or match group. Partly overlapping windows are descriptive
	// observations, not independent samples; this module performs no inference.
	type footprint struct {
		data, symbol     string
		start, end, step int64
	}
	seenFootprints := map[footprint]bool{}
	work := make([]jlm04Working, len(p.Episodes))
	total := 0
	for i, e := range p.Episodes {
		if !jlm01Identifier(e.ID) || !jlm01Identifier(e.Symbol) || !jlm01Identifier(e.Timeframe) || !jlm01Identifier(e.DataID) || !jlm01Identifier(e.VolatilityBand) || !jlm01Identifier(e.MatchStratum) || !jlm01Identifier(e.MatchGroup) || !jlm04UTC(e.StartAt) || !e.StartAt.After(p.FrozenAt) || e.Step <= 0 || e.ExpectedPoints < 2 || e.ExpectedPoints > JLM04MaxPoints-total || int64(e.ExpectedPoints-1) > math.MaxInt64/int64(e.Step) {
			return bad()
		}
		if _, ok := by[e.ID]; ok {
			return bad()
		}
		end := jlm04End(e)
		if !jlm04UTC(end) || !end.After(e.StartAt) || end.Sub(e.StartAt) != time.Duration(e.ExpectedPoints-1)*e.Step {
			return bad()
		}
		fp := footprint{e.DataID, e.Symbol, e.StartAt.UnixNano(), end.UnixNano(), int64(e.Step)}
		if seenFootprints[fp] {
			return bad()
		}
		seenFootprints[fp] = true
		by[e.ID] = i
		total += e.ExpectedPoints
		g := groups[e.MatchGroup]
		switch e.Direction {
		case JLM04Up:
			if g.up != 0 {
				return bad()
			}
			g.up = i + 1
		case JLM04Down:
			if g.down != 0 {
				return bad()
			}
			g.down = i + 1
		default:
			return bad()
		}
		groups[e.MatchGroup] = g
		work[i] = jlm04Working{spec: e, points: make([]JLM04Point, e.ExpectedPoints), occupied: make([]bool, e.ExpectedPoints), last: -1}
	}
	// The independent raw-input cap above bounds scanning, not eligibility.
	// A trusted UTC availability strictly after cutoff excludes the entire
	// row before identity, payload, order, or duplicate checks. No hindsight
	// counter is returned; as-of missingness is identical to omission.
	for _, x := range rows {
		if jlm04UTC(x.AvailableAt) && x.AvailableAt.After(p.Cutoff) {
			continue
		}
		i, ok := by[x.EpisodeID]
		if !ok || x.PlanID != p.ID || x.DataID != work[i].spec.DataID || !jlm04UTC(x.EventAt) {
			return bad()
		}
		w := &work[i]
		e := w.spec
		if x.EventAt.Before(e.StartAt) || x.EventAt.After(jlm04End(e)) {
			return bad()
		}
		dt := x.EventAt.Sub(e.StartAt)
		if dt%e.Step != 0 {
			return bad()
		}
		idx := int(dt / e.Step)
		if idx <= w.last || w.occupied[idx] {
			return bad()
		}
		w.last = idx
		if !x.Known {
			if !x.AvailableAt.IsZero() || x.Price != 0 || x.JumpKnown || x.Jump {
				return bad()
			}
		} else {
			if !jlm04UTC(x.AvailableAt) || x.AvailableAt.Before(x.EventAt) {
				return bad()
			}
			if x.AvailableAt.After(p.Cutoff) || x.EventAt.After(p.Cutoff) || x.Price <= 0 || math.IsNaN(x.Price) || math.IsInf(x.Price, 0) || (!x.JumpKnown && x.Jump) || (idx == 0 && (x.JumpKnown || x.Jump)) {
				return bad()
			}
		}
		w.occupied[idx] = true
		w.points[idx] = x
	}
	out := JLM04Report{Schema: p.Schema, PlanID: p.ID, JumpClassifierID: p.JumpClassifierID, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Status: "UNKNOWN_NO_MATCHED_EPISODES", Expected: len(work), Episodes: make([]JLM04EpisodeResult, len(work))}
	for i, w := range work {
		e := w.spec
		r := JLM04EpisodeResult{Spec: e, Status: "UNKNOWN_INCOMPLETE_WINDOW", ExpectedPoints: e.ExpectedPoints}
		for k, x := range w.points {
			if e.StartAt.Add(time.Duration(k) * e.Step).After(p.Cutoff) {
				r.NotDuePoints++
				continue
			}
			if !w.occupied[k] || !x.Known {
				r.MissingPoints++
				continue
			}
			r.KnownPoints++
		}
		if r.KnownPoints == e.ExpectedPoints {
			first, last := w.points[0].Price, w.points[len(w.points)-1].Price
			if (e.Direction == JLM04Up && last <= first) || (e.Direction == JLM04Down && last >= first) {
				r.Status = "UNKNOWN_DIRECTION_MISMATCH"
			} else {
				r.Status = "COMPLETE_SYNTHETIC_EPISODE"
				r.Metrics = jlm04Measure(e, w.points)
				out.Complete++
			}
		}
		out.Episodes[i] = r
	}
	out.Unknown = out.Expected - out.Complete
	var ups, downs, mu, md []JLM04EpisodeResult
	for _, r := range out.Episodes {
		if r.Spec.Direction == JLM04Up {
			ups = append(ups, r)
		} else {
			downs = append(downs, r)
		}
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		g := groups[k]
		m := JLM04Match{Group: k, Status: "UNMATCHED_MISSING_DIRECTION"}
		if g.up != 0 {
			m.UpID = work[g.up-1].spec.ID
		}
		if g.down != 0 {
			m.DownID = work[g.down-1].spec.ID
		}
		if g.up != 0 && g.down != 0 {
			a, b := out.Episodes[g.up-1], out.Episodes[g.down-1]
			if !jlm04MatchOK(a.Spec, b.Spec) {
				m.Status = "UNMATCHED_STRATUM"
			} else if a.Status != "COMPLETE_SYNTHETIC_EPISODE" || b.Status != "COMPLETE_SYNTHETIC_EPISODE" {
				m.Status = "UNMATCHED_UNKNOWN_WINDOW"
			} else {
				m.Status = "MATCHED_SYNTHETIC"
				out.MatchedPairs++
				mu = append(mu, a)
				md = append(md, b)
			}
		}
		out.Matches = append(out.Matches, m)
	}
	out.UnmatchedUp = len(ups) - out.MatchedPairs
	out.UnmatchedDown = len(downs) - out.MatchedPairs
	out.Up = jlm04Summarize(ups)
	out.Down = jlm04Summarize(downs)
	out.MatchedUp = jlm04Summarize(mu)
	out.MatchedDown = jlm04Summarize(md)
	if out.MatchedPairs > 0 {
		out.Status = "MATCHED_SYNTHETIC_DESCRIPTIVE"
		if out.UnmatchedUp+out.UnmatchedDown > 0 {
			out.Status = "PARTIAL_MATCHED_SYNTHETIC_DESCRIPTIVE"
		}
	}
	return out, nil
}
func jlm04Measure(e JLM04EpisodeSpec, x []JLM04Point) JLM04Metrics {
	n := len(x)
	step := e.Step.Seconds()
	dur := float64(n-1) * step
	net := jlm04LogRatio(x[n-1].Price, x[0].Price)
	m := JLM04Metrics{DurationSeconds: jlm04Value(dur), NetLogDisplacement: jlm04Value(net), LogSpeedPerSecond: jlm04Value(net / dur), JumpExpectedIntervals: n - 1}
	if n >= 3 {
		a := jlm04LogRatio(x[1].Price, x[0].Price) / step
		b := jlm04LogRatio(x[n-1].Price, x[n-2].Price) / step
		m.AccelerationProxy = jlm04Value((b - a) / (float64(n-2) * step))
	}
	// Direction-specific adverse movement against the running favorable extreme:
	// UP peak to later low, DOWN trough to later high, using actual prices.
	// The deepest observed excursion wins (first tie); duration is from its
	// preceding favorable extreme to its adverse extreme. Recovery is from the
	// adverse extreme to first regained favorable price, censored if unavailable.
	favorable, peak, trough := 0, 0, 0
	max := 0.0
	for i := 1; i < n; i++ {
		if x[i].JumpKnown {
			m.JumpKnownIntervals++
			if x[i].Jump {
				m.JumpCount++
			}
		}
		newFav := e.Direction == JLM04Up && x[i].Price >= x[favorable].Price || e.Direction == JLM04Down && x[i].Price <= x[favorable].Price
		if newFav {
			favorable = i
			continue
		}
		depth := math.Abs(jlm04LogRatio(x[i].Price, x[favorable].Price))
		if depth > max {
			max = depth
			peak = favorable
			trough = i
		}
	}
	m.MaxAdverseLog = jlm04Value(max)
	if max > 0 {
		m.AdversePeakToTroughSeconds = jlm04Value(float64(trough-peak) * step)
		m.RecoveryCensored = true
		for i := trough + 1; i < n; i++ {
			if (e.Direction == JLM04Up && x[i].Price >= x[peak].Price) || (e.Direction == JLM04Down && x[i].Price <= x[peak].Price) {
				m.RecoverySeconds = jlm04Value(float64(i-trough) * step)
				m.RecoveryCensored = false
				break
			}
		}
	}
	if m.JumpKnownIntervals == m.JumpExpectedIntervals {
		m.JumpFrequency = jlm04Value(float64(m.JumpCount) / float64(m.JumpExpectedIntervals))
	}
	return m
}
func jlm04Distribution(a []float64, expected int) JLM04Distribution {
	d := JLM04Distribution{Expected: expected, Known: len(a)}
	if len(a) == 0 {
		return d
	}
	sort.Float64s(a)
	mean := 0.0
	for _, x := range a {
		mean += x
	}
	mean /= float64(len(a))
	q := func(p float64) float64 {
		idx := p * float64(len(a)-1)
		l := int(idx)
		if l == len(a)-1 {
			return a[l]
		}
		return a[l] + (idx-float64(l))*(a[l+1]-a[l])
	}
	d.Mean = jlm04Value(mean)
	d.Median = jlm04Value(q(.5))
	d.P25 = jlm04Value(q(.25))
	d.P75 = jlm04Value(q(.75))
	return d
}
func jlm04Summarize(a []JLM04EpisodeResult) JLM04Summary {
	s := JLM04Summary{Episodes: len(a)}
	var v [8][]float64
	for _, r := range a {
		if r.Status != "COMPLETE_SYNTHETIC_EPISODE" {
			s.Unknown++
			continue
		}
		s.Complete++
		m := r.Metrics
		if m.RecoveryCensored {
			s.CensoredRecoveries++
		}
		w := []JLM04Value{m.DurationSeconds, m.NetLogDisplacement, m.LogSpeedPerSecond, m.AccelerationProxy, m.MaxAdverseLog, m.AdversePeakToTroughSeconds, m.RecoverySeconds, m.JumpFrequency}
		for i, x := range w {
			if x.Known {
				v[i] = append(v[i], x.Value)
			}
		}
	}
	d := []*JLM04Distribution{&s.DurationSeconds, &s.NetLogDisplacement, &s.LogSpeedPerSecond, &s.AccelerationProxy, &s.MaxAdverseLog, &s.AdversePeakToTroughSeconds, &s.RecoverySeconds, &s.JumpFrequency}
	for i := range d {
		*d[i] = jlm04Distribution(v[i], len(a))
	}
	return s
}
