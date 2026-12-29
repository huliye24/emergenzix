package historical

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"time"
)

// JLM10 is a synthetic, caller-frozen Bear episode timing audit. Reuses
// JLM07 clock/roster, JLM04 log-ratio math and JLM03 stage classifier. It
// does not detect episodes, infer liquidity from prices or generate trades.
const (
	JLM10Schema           = "jiangliu-bear-time-compression-v1"
	JLM10MaxPoints        = 256
	JLM10VelocityUnit     = "log_per_second"
	JLM10AccelerationUnit = "log_per_second_squared"
	JLM10JerkUnit         = "log_per_second_cubed"
	JLM10OnsetObserved    = "ONSET_OBSERVED"
	JLM10LeftCensored     = "LEFT_CENSORED"
	JLM10EndObserved      = "END_OBSERVED"
	JLM10RightCensored    = "RIGHT_CENSORED"
)

type JLM10PhaseSpec struct {
	Plan       JLM03Plan
	PlanSHA256 string
}
type JLM10Plan struct {
	Schema, ID, EvidenceClass, Timeframe, Onset string
	FrozenAt                                    time.Time
	Window                                      JLM07WindowPlan // independently frozen price-sample roster
	WindowSHA256                                string
	MaxGap                                      time.Duration // caller-frozen maximum adjacent event interval
	ComputeJerk                                 bool
	// Exactly one JLM03 profile for each price point from index 2 onward.
	// Same evidence definitions/thresholds across the episode, no fitting.
	Phases []JLM10PhaseSpec
}
type JLM10Price struct {
	PlanSHA256, SourceSHA256 string
	Timing                   JLM07Observation
	Status                   string // KNOWN, UNKNOWN, MISSING, INVALID, STALE
	Price                    *float64
}

// Caller-observed episode closure/censor receipt, not a detected boundary.
// EndObserved may precede the roster end, leaving a recovery observation
// window. RightCensored must refer to the final roster point.
type JLM10End struct {
	PlanSHA256, SourceSHA256, SampleID, Status string
	Clocks                                     JLM07Clocks
}
type JLM10Point struct {
	Expected       JLM07ExpectedSample
	Status, Reason string
	Observation    *JLM10Price
}
type JLM10Interval struct {
	FromID, ToID                 string
	ElapsedSeconds               float64 // wall-clock seconds rounded for rates, not bar count
	Gap                          bool
	Velocity, Acceleration, Jerk JLM04Value
	Elapsed                      time.Duration // exact nanosecond span
}
type JLM10Phase struct {
	SampleID, PlanSHA256, Status, Stage, Reason string
	EventAt, DecisionAt                         time.Time
	Coverage, RequiredCoverage                  JLM01Coverage
	Evidence                                    []JLM03Evidence
	// A known joint liquidity condition is independent of price kinematics.
	LiquidityKnown, JointLiquidity bool
	// A reused caller-claimed raw source lineage does not create an
	// independent observation. Contradictions are quarantined across owners.
	ReusedEvidenceSHA256, ConflictingEvidenceSHA256 []string
}
type JLM10Transition struct {
	FromID, ToID, FromStage, ToStage string
	// The change is observed within this sample interval, not asserted at an
	// exact time between measurements. A contiguous same-stage segment may
	// contain unseen intrainterval changes.
	ElapsedSeconds                     float64
	Known, Changed                     bool
	SincePreviousObservedChangeSeconds JLM04Value
	Elapsed                            time.Duration // exact nanosecond span
}
type JLM10Coverage struct {
	Expected, Known int
}
type JLM10Report struct {
	PlanSHA256, Status                                                                                                        string
	VelocityUnit, AccelerationUnit, JerkUnit                                                                                  string
	TimingVisibleSHA                                                                                                          string
	PointCoverage, VelocityCoverage, AccelerationCoverage, JerkCoverage, PhaseCoverage, LiquidityCoverage, TransitionCoverage JLM10Coverage
	Points                                                                                                                    []JLM10Point
	Intervals                                                                                                                 []JLM10Interval
	Phases                                                                                                                    []JLM10Phase
	Transitions                                                                                                               []JLM10Transition
	Onset, EndStatus, EndReason, RecoveryStatus                                                                               string
	End                                                                                                                       *JLM10End
	// A declared decline duration is only known for observed onset/end with
	// complete contiguous prefix. Observed span up to the marker is separate,
	// and is a lower bound whenever either end is censored.
	DownsideDurationSeconds, ObservedDownsideSpanSeconds JLM04Value
	// Recovery is first observed price >= onset reference after the observed
	// end. Not a reversal call; no estimate through missing/gapped samples.
	RecoverySeconds, RecoveryObservedLowerBoundSeconds JLM04Value
	// Generic observed prefix span and signed net log displacement do
	// not imply a downside episode. Net direction is only an endpoint
	// description, never a claim about all intermediate prices.
	ObservedEpisodeSpanSeconds, ObservedNetDownsideLog JLM04Value
	DirectionStatus                                    string
}

func jlm10Finite(v float64) bool        { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func jlm10Coverage(n int) JLM10Coverage { return JLM10Coverage{Expected: n} }
func jlm10Value(v float64) JLM04Value {
	if !jlm10Finite(v) {
		return JLM04Value{}
	}
	return jlm04Value(v)
}

func jlm10Canonical(p JLM10Plan) (JLM10Plan, error) {
	bad := func() (JLM10Plan, error) { return JLM10Plan{}, fmt.Errorf("invalid JLM10 frozen episode/phase plan") }
	n := len(p.Window.Expected)
	if p.Schema != JLM10Schema || p.EvidenceClass != "SYNTHETIC" || !jlm01Identifier(p.ID) || !jlm01Identifier(p.Timeframe) || !jlm01UTC(p.FrozenAt) || p.MaxGap <= 0 ||
		(p.Onset != JLM10OnsetObserved && p.Onset != JLM10LeftCensored) || n < 3 || n > JLM10MaxPoints || len(p.Phases) != n-2 {
		return bad()
	}
	wh, e := JLM07PlanSHA(p.Window)
	if e != nil || wh != p.WindowSHA256 || p.FrozenAt.After(p.Window.Expected[0].EventTime) {
		return bad()
	}
	p.Window.Expected = append([]JLM07ExpectedSample(nil), p.Window.Expected...)
	for i := 1; i < n; i++ {
		d, ok := jlm07Elapsed(p.Window.Expected[i-1].EventTime, p.Window.Expected[i].EventTime)
		if !ok || d <= 0 {
			return bad()
		}
	}
	p.Phases = append([]JLM10PhaseSpec(nil), p.Phases...)
	ids := map[string]bool{}
	var first JLM03Plan
	var previousDecision time.Time
	for i, s := range p.Phases {
		q, e := jlm03Canonical(s.Plan)
		if e != nil {
			return bad()
		}
		h, e := JLM03PlanSHA(q)
		if e != nil || h != s.PlanSHA256 || ids[q.ID] || !q.FrozenAt.Equal(p.FrozenAt) ||
			!q.WindowStart.Equal(p.Window.Expected[i+1].EventTime) || !q.WindowEnd.Equal(p.Window.Expected[i+2].EventTime) ||
			q.DecisionAt.After(p.Window.DecisionAt) || q.DecisionAt.Before(previousDecision) || q.Identity.Symbol != p.Window.Symbol || q.Identity.DataID != p.Window.DataID || q.Identity.Timeframe != p.Timeframe {
			return bad()
		}
		ids[q.ID] = true
		previousDecision = q.DecisionAt
		for _, m := range q.Metrics {
			if (m.Metric == JLM03Velocity || m.Metric == JLM03PriorVelocity) && m.Unit != JLM10VelocityUnit || m.Metric == JLM03Acceleration && m.Unit != JLM10AccelerationUnit {
				return bad()
			}
		}
		if i == 0 {
			first = q
		} else if q.MaxAge != first.MaxAge || q.ExhaustionVelocityMax != first.ExhaustionVelocityMax || q.ExhaustionAccelerationMax != first.ExhaustionAccelerationMax ||
			q.Identity.FeatureSetID != first.Identity.FeatureSetID || q.Identity.FeatureVersion != first.Identity.FeatureVersion || !reflect.DeepEqual(q.Metrics, first.Metrics) {
			return bad()
		}
		p.Phases[i].Plan = q
	}
	return p, nil
}
func JLM10PlanSHA(p JLM10Plan) (string, error) {
	q, e := jlm10Canonical(p)
	if e != nil {
		return "", e
	}
	return jlm07Hash("JLM10/synthetic-episode/v1", q)
}
func jlm10Future(c JLM07Clocks, cutoff time.Time) bool {
	return c.Unit == JLM07UTCInstant && jlm01UTC(c.AvailableAt) && c.AvailableAt.After(cutoff)
}

// Velocity is signed downside log movement: log(Pprev/Pnow)/elapsed seconds.
// Positive means down, negative means up. Acceleration uses adjacent velocity
// midpoint spacing (dtPrev+dt)/2. Jerk uses adjacent acceleration-center
// spacing (dtPrevPrev+2*dtPrev+dt)/4. Reuse stable JLM04 log-ratio, no price
// difference, no interpolation over gaps, no thresholding of these values.
func jlm10Intervals(p JLM10Plan, points []JLM10Point, out *JLM10Report) {
	n := len(points)
	out.VelocityCoverage = jlm10Coverage(n - 1)
	out.AccelerationCoverage = jlm10Coverage(n - 2)
	if p.ComputeJerk {
		out.JerkCoverage = jlm10Coverage(n - 3)
	}
	for i := 1; i < n; i++ {
		a, b := points[i-1], points[i]
		d, _ := jlm07Elapsed(a.Expected.EventTime, b.Expected.EventTime)
		r := JLM10Interval{FromID: a.Expected.ID, ToID: b.Expected.ID, ElapsedSeconds: d.Seconds(), Elapsed: d, Gap: d > p.MaxGap}
		if !r.Gap && a.Observation != nil && b.Observation != nil {
			r.Velocity = jlm10Value(jlm04LogRatio(*a.Observation.Price, *b.Observation.Price) / r.ElapsedSeconds)
		}
		if r.Velocity.Known {
			out.VelocityCoverage.Known++
		}
		if i >= 2 {
			prev := out.Intervals[i-2]
			if r.Velocity.Known && prev.Velocity.Known {
				r.Acceleration = jlm10Value((r.Velocity.Value - prev.Velocity.Value) / (prev.ElapsedSeconds/2 + r.ElapsedSeconds/2))
			}
			if r.Acceleration.Known {
				out.AccelerationCoverage.Known++
			}
			if p.ComputeJerk && i >= 3 && r.Acceleration.Known && prev.Acceleration.Known {
				earlier := out.Intervals[i-3]
				r.Jerk = jlm10Value((r.Acceleration.Value - prev.Acceleration.Value) / (earlier.ElapsedSeconds/4 + prev.ElapsedSeconds/2 + r.ElapsedSeconds/4))
				if r.Jerk.Known {
					out.JerkCoverage.Known++
				}
			}
		}
		out.Intervals = append(out.Intervals, r)
	}
}
func jlm10PriceAtDecision(points []JLM10Point, start, end int, decision time.Time) bool {
	for i := start; i <= end; i++ {
		if points[i].Observation == nil || points[i].Observation.Timing.Clocks.AvailableAt.After(decision) {
			return false
		}
	}
	return true
}
func jlm10KnownProfileMetric(r JLM03Report, name string) (*float64, *bool) {
	for _, e := range r.Evidence {
		if e.Spec.Metric == name && e.Status == "KNOWN" && e.Observed != nil {
			return e.Observed.Value, e.Triggered
		}
	}
	return nil, nil
}
func jlm10ProfilePriceClock(r JLM03Report, name string, points []JLM10Point, first, last int) bool {
	for _, e := range r.Evidence {
		if e.Spec.Metric != name || e.Status != "KNOWN" || e.Observed == nil {
			continue
		}
		o := e.Observed
		if !o.EventAt.Equal(points[last].Expected.EventTime) {
			return false
		}
		for i := first; i <= last; i++ {
			if points[i].Observation == nil || o.ObservedAt.Before(points[i].Observation.Timing.Clocks.AvailableAt) {
				return false
			}
		}
		return true
	}
	return false
}

type jlm10LineageClaim struct {
	phase  int
	record JLM03Observation
}

// JLM03 EvidenceSHA256 is a caller-claimed source/measurement lineage.
// Within one axis multiple derived metrics may share a raw observation.
// Across phases the same hash must retain source identity, axis and every
// physical clock. The same normalized metric must also retain value, unit
// and definition. Prior/current velocity may lawfully reuse an exact
// physical measurement. These claims are never counted as independent.
func jlm10LineageMetric(m string) string {
	if m == JLM03PriorVelocity {
		return JLM03Velocity
	}
	return m
}
func jlm10SameLineage(a, b JLM03Observation) bool {
	if jlm03Axis(a.Metric) != jlm03Axis(b.Metric) || a.SourceID != b.SourceID || a.SourceVersion != b.SourceVersion || a.IndependenceGroup != b.IndependenceGroup ||
		!a.EventAt.Equal(b.EventAt) || !a.ObservedAt.Equal(b.ObservedAt) || !a.AvailableAt.Equal(b.AvailableAt) {
		return false
	}
	if jlm10LineageMetric(a.Metric) == jlm10LineageMetric(b.Metric) {
		return a.DefinitionID == b.DefinitionID && a.Unit == b.Unit && a.Value != nil && b.Value != nil && *a.Value == *b.Value
	}
	return true
}
func jlm10Lineages(reports []JLM03Report, valid []bool) ([]map[string]bool, []map[string]bool) {
	owners := map[string][]jlm10LineageClaim{}
	for i, r := range reports {
		if !valid[i] {
			continue
		}
		for _, e := range r.Evidence {
			if e.Status == "KNOWN" && e.Observed != nil && e.Observed.Value != nil {
				d := e.Observed.EvidenceSHA256
				owners[d] = append(owners[d], jlm10LineageClaim{i, *e.Observed})
			}
		}
	}
	repeated, conflicting := make([]map[string]bool, len(reports)), make([]map[string]bool, len(reports))
	for i := range reports {
		repeated[i] = map[string]bool{}
		conflicting[i] = map[string]bool{}
	}
	for hash, claims := range owners {
		cross, bad := false, false
		for i, a := range claims {
			for _, b := range claims[:i] {
				if a.phase != b.phase {
					cross = true
					if !jlm10SameLineage(a.record, b.record) {
						bad = true
					}
				}
			}
		}
		if !cross {
			continue
		}
		for _, c := range claims {
			if bad {
				conflicting[c.phase][hash] = true
			} else {
				repeated[c.phase][hash] = true
			}
		}
	}
	return repeated, conflicting
}
func jlm10SortedHashes(m map[string]bool) []string {
	var out []string
	for h := range m {
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}
func jlm10Phases(p JLM10Plan, rows []JLM03Observation, out *JLM10Report) {
	by := map[string]int{}
	for i, s := range p.Phases {
		by[s.Plan.ID] = i
	}
	groups := make([][]JLM03Observation, len(p.Phases))
	unexpected := false
	for _, o := range rows {
		// A valid future receipt is absent as of the global decision, including
		// its identity. The JLM03 engine additionally excludes local future rows.
		if jlm01UTC(o.AvailableAt) && o.AvailableAt.After(p.Window.DecisionAt) {
			continue
		}
		i, ok := by[o.PlanID]
		if !ok {
			unexpected = true
			continue
		}
		if jlm01UTC(o.AvailableAt) && o.AvailableAt.After(p.Phases[i].Plan.DecisionAt) {
			continue
		}
		groups[i] = append(groups[i], o)
	}
	reports := make([]JLM03Report, len(p.Phases))
	valid := make([]bool, len(p.Phases))
	for i, q := range p.Phases {
		r, e := JLM03Audit(q.Plan, q.PlanSHA256, groups[i])
		reports[i] = r
		valid[i] = e == nil
	}
	reused, conflicts := jlm10Lineages(reports, valid)
	out.PhaseCoverage = jlm10Coverage(len(p.Phases))
	out.LiquidityCoverage = jlm10Coverage(len(p.Phases))
	for i, s := range p.Phases {
		k := i + 2
		sample := p.Window.Expected[k]
		r := JLM10Phase{SampleID: sample.ID, PlanSHA256: s.PlanSHA256, Status: "UNKNOWN", Stage: "UNKNOWN", Reason: "profile_unavailable", EventAt: sample.EventTime, DecisionAt: s.Plan.DecisionAt}
		base := reports[i]
		r.ReusedEvidenceSHA256 = jlm10SortedHashes(reused[i])
		r.ConflictingEvidenceSHA256 = jlm10SortedHashes(conflicts[i])
		// Preserve the declared JLM03 evidence denominator even on malformed rows.
		r.Coverage, r.RequiredCoverage = base.Coverage, base.RequiredCoverage
		if !valid[i] {
			r.Reason = base.Reason
			r.Coverage.Expected = uint32(len(s.Plan.Metrics))
			for _, m := range s.Plan.Metrics {
				if m.Required {
					r.RequiredCoverage.Expected++
				}
			}
		} else {
			r.Evidence = append([]JLM03Evidence(nil), base.Evidence...)
			liquidityConflict := false
			for j, a := range r.Evidence {
				if a.Status == "KNOWN" && a.Observed != nil && conflicts[i][a.Observed.EvidenceSHA256] {
					// Keep the visible raw observation for audit, but quarantine its
					// eligibility/trigger and remove it from admitted known coverage.
					r.Evidence[j].Status = "INVALID"
					r.Evidence[j].Reason = "CROSS_PHASE_EVIDENCE_CONFLICT"
					r.Evidence[j].Triggered = nil
					r.Coverage.Observed--
					if a.Spec.Required {
						r.RequiredCoverage.Observed--
					}
					if a.Spec.Metric == JLM03Spread || a.Spec.Metric == JLM03Depth {
						liquidityConflict = true
					}
				}
			}
			_, spread := jlm10KnownProfileMetric(base, JLM03Spread)
			_, depth := jlm10KnownProfileMetric(base, JLM03Depth)
			if spread != nil && depth != nil && !unexpected && !liquidityConflict {
				r.LiquidityKnown = true
				r.JointLiquidity = *spread && *depth
				out.LiquidityCoverage.Known++
			}
			current, prior := out.Intervals[k-1], out.Intervals[k-2]
			v, _ := jlm10KnownProfileMetric(base, JLM03Velocity)
			a, _ := jlm10KnownProfileMetric(base, JLM03Acceleration)
			pv, _ := jlm10KnownProfileMetric(base, JLM03PriorVelocity)
			switch {
			case unexpected:
				r.Reason = "unexpected_visible_profile"
			case len(conflicts[i]) > 0:
				r.Reason = "cross_phase_evidence_conflict"
			case !current.Velocity.Known || !current.Acceleration.Known || !prior.Velocity.Known || !jlm10PriceAtDecision(out.Points, k-2, k, s.Plan.DecisionAt):
				r.Reason = "price_kinematics_unavailable_at_phase_cutoff"
			case v == nil || a == nil || *v != current.Velocity.Value || *a != current.Acceleration.Value || pv != nil && *pv != prior.Velocity.Value || !jlm10ProfilePriceClock(base, JLM03Velocity, out.Points, k-1, k) || !jlm10ProfilePriceClock(base, JLM03Acceleration, out.Points, k-2, k) || pv != nil && !jlm10ProfilePriceClock(base, JLM03PriorVelocity, out.Points, k-2, k-1):
				r.Reason = "profile_price_kinematics_unbound"
			case base.Status != "DESCRIPTIVE":
				r.Reason = base.Reason
			default:
				r.Status = "DESCRIPTIVE"
				r.Stage = base.Stage
				r.Reason = base.Reason
				out.PhaseCoverage.Known++
			}
		}
		out.Phases = append(out.Phases, r)
	}
	out.TransitionCoverage = jlm10Coverage(len(out.Phases) - 1)
	var previousChange time.Time
	for i := 1; i < len(out.Phases); i++ {
		a, b := out.Phases[i-1], out.Phases[i]
		dt, _ := jlm07Elapsed(a.EventAt, b.EventAt)
		x := JLM10Transition{FromID: a.SampleID, ToID: b.SampleID, FromStage: a.Stage, ToStage: b.Stage, ElapsedSeconds: dt.Seconds(), Elapsed: dt}
		x.Known = a.Status == "DESCRIPTIVE" && b.Status == "DESCRIPTIVE" && dt <= p.MaxGap
		if !x.Known {
			previousChange = time.Time{}
		} else {
			out.TransitionCoverage.Known++
			x.Changed = a.Stage != b.Stage
			if x.Changed {
				if !previousChange.IsZero() {
					span, _ := jlm07Elapsed(previousChange, b.EventAt)
					x.SincePreviousObservedChangeSeconds = jlm10Value(span.Seconds())
				}
				previousChange = b.EventAt
			}
		}
		out.Transitions = append(out.Transitions, x)
	}
}
func jlm10Boundary(p JLM10Plan, key string, ends []JLM10End, out *JLM10Report) {
	out.Onset = p.Onset
	out.EndStatus = "UNKNOWN"
	out.EndReason = "missing_end_receipt"
	out.RecoveryStatus = "UNKNOWN"
	out.DirectionStatus = "UNKNOWN"
	var visible []JLM10End
	for _, e := range ends {
		if !jlm10Future(e.Clocks, p.Window.DecisionAt) {
			visible = append(visible, e)
		}
	}
	if len(visible) == 0 {
		return
	}
	if len(visible) != 1 {
		out.EndReason = "duplicate_visible_end"
		return
	}
	e := visible[0]
	index := -1
	for i, v := range p.Window.Expected {
		if v.ID == e.SampleID {
			index = i
			break
		}
	}
	if index < 1 || e.PlanSHA256 != key || !KILDA13SHA(e.SourceSHA256) || !e.Clocks.EventTime.Equal(p.Window.Expected[index].EventTime) || !e.Clocks.DecisionAt.Equal(p.Window.DecisionAt) ||
		JLM07ClockStatus(e.Clocks) != JLM07Visible ||
		(e.Status != JLM10EndObserved && e.Status != JLM10RightCensored) || e.Status == JLM10RightCensored && index != len(p.Window.Expected)-1 {
		out.EndReason = "invalid_end_binding"
		return
	}
	age, ok := jlm07Elapsed(e.Clocks.EventTime, p.Window.DecisionAt)
	if !ok || age > p.Window.MaxAge {
		out.EndReason = "stale_end_receipt"
		return
	}
	out.EndStatus = e.Status
	out.EndReason = "caller_observed_boundary"
	copy := e
	out.End = &copy
	// Require complete prefix with no gap before a duration/observed bound.
	if out.Points[0].Observation == nil {
		return
	}
	for i := 1; i <= index; i++ {
		if !out.Intervals[i-1].Velocity.Known {
			return
		}
	}
	span, _ := jlm07Elapsed(p.Window.Expected[0].EventTime, e.Clocks.EventTime)
	out.ObservedEpisodeSpanSeconds = jlm10Value(span.Seconds())
	out.ObservedNetDownsideLog = jlm10Value(jlm04LogRatio(*out.Points[0].Observation.Price, *out.Points[index].Observation.Price))
	if !out.ObservedNetDownsideLog.Known {
		return
	}
	if out.ObservedNetDownsideLog.Value <= 0 {
		out.DirectionStatus = "NO_OBSERVED_NET_DOWNSIDE"
		out.RecoveryStatus = "NOT_APPLICABLE_NO_OBSERVED_NET_DOWNSIDE"
		return
	}
	out.DirectionStatus = "OBSERVED_NET_DOWNSIDE"
	out.ObservedDownsideSpanSeconds = jlm10Value(span.Seconds())
	if p.Onset != JLM10OnsetObserved || e.Status != JLM10EndObserved {
		return
	}
	out.DownsideDurationSeconds = jlm10Value(span.Seconds())
	reference := *out.Points[0].Observation.Price
	for i := index; i < len(out.Points); i++ {
		if out.Points[i].Observation == nil || i > index && out.Intervals[i-1].Gap {
			return
		}
		t := out.Points[i].Expected.EventTime
		elapsed, _ := jlm07Elapsed(e.Clocks.EventTime, t)
		if *out.Points[i].Observation.Price >= reference {
			out.RecoverySeconds = jlm10Value(elapsed.Seconds())
			out.RecoveryStatus = "OBSERVED_REFERENCE_REGAINED"
			return
		}
	}
	lower, _ := jlm07Elapsed(e.Clocks.EventTime, out.Points[len(out.Points)-1].Expected.EventTime)
	out.RecoveryStatus = "RIGHT_CENSORED"
	out.RecoveryObservedLowerBoundSeconds = jlm10Value(lower.Seconds())
}

// JLM10Audit preserves the sample, rate, stage, transition and boundary
// denominators independently. It intentionally does not duplicate JLM04
// general directional episode metrics or T324 path/wealth/survival research.
func JLM10Audit(plan JLM10Plan, expectedPlanSHA string, prices []JLM10Price, profiles []JLM03Observation, ends []JLM10End) (JLM10Report, error) {
	p, e := jlm10Canonical(plan)
	if e != nil {
		return JLM10Report{}, e
	}
	key, e := JLM10PlanSHA(p)
	if e != nil || key != expectedPlanSHA || len(prices) > JLM07MaxRows || len(profiles) > JLM10MaxPoints*JLM03MaxRows || len(ends) > JLM07MaxRows {
		return JLM10Report{}, fmt.Errorf("invalid JLM10 frozen binding or transport bound")
	}
	out := JLM10Report{PlanSHA256: key, Status: "UNKNOWN", VelocityUnit: JLM10VelocityUnit, AccelerationUnit: JLM10AccelerationUnit}
	if p.ComputeJerk {
		out.JerkUnit = JLM10JerkUnit
	}
	seen := map[string][]JLM10Price{}
	timings := []JLM07Observation{}
	want := map[string]bool{}
	unexpected := false
	for _, x := range p.Window.Expected {
		want[x.ID] = true
	}
	for _, v := range prices {
		if jlm10Future(v.Timing.Clocks, p.Window.DecisionAt) {
			continue
		}
		id := v.Timing.SampleID
		if !want[id] {
			unexpected = true
			continue
		}
		seen[id] = append(seen[id], v)
		timings = append(timings, v.Timing)
	}
	timing, e := JLM07AuditWindow(p.Window, p.WindowSHA256, timings)
	if e != nil {
		return JLM10Report{}, e
	}
	out.TimingVisibleSHA = timing.VisibleSHA
	out.PointCoverage = jlm10Coverage(len(timing.Slots))
	for _, s := range timing.Slots {
		v := JLM10Point{Expected: s.Expected, Status: "UNKNOWN", Reason: s.Status}
		if unexpected {
			v.Reason = "unexpected_visible_price"
		} else if s.Status == JLM07Visible && len(seen[s.Expected.ID]) == 1 {
			price := seen[s.Expected.ID][0]
			switch {
			case price.PlanSHA256 != key || !KILDA13SHA(price.SourceSHA256):
				v.Reason = "invalid_price_binding"
			case price.Status != "KNOWN":
				v.Reason = "unavailable_price"
				if price.Price != nil {
					v.Reason = "value_on_unavailable_price"
				}
			case price.Price == nil || !jlm10Finite(*price.Price) || *price.Price <= 0:
				v.Reason = "invalid_price"
			default:
				a := *price.Price
				price.Price = &a
				v.Observation = &price
				v.Status = "KNOWN"
				v.Reason = "visible"
				out.PointCoverage.Known++
			}
		}
		out.Points = append(out.Points, v)
	}
	jlm10Intervals(p, out.Points, &out)
	jlm10Phases(p, profiles, &out)
	jlm10Boundary(p, key, ends, &out)
	if out.PointCoverage.Known == out.PointCoverage.Expected && out.VelocityCoverage.Known == out.VelocityCoverage.Expected && out.AccelerationCoverage.Known == out.AccelerationCoverage.Expected && out.JerkCoverage.Known == out.JerkCoverage.Expected && out.PhaseCoverage.Known == out.PhaseCoverage.Expected && out.TransitionCoverage.Known == out.TransitionCoverage.Expected && out.ObservedEpisodeSpanSeconds.Known {
		censored := out.Onset == JLM10LeftCensored || out.EndStatus == JLM10RightCensored
		if out.DirectionStatus == "NO_OBSERVED_NET_DOWNSIDE" {
			if censored {
				out.Status = "CENSORED_NO_OBSERVED_NET_DOWNSIDE"
			} else {
				out.Status = "NO_NET_DOWNSIDE_SYNTHETIC_EPISODE"
			}
		} else if censored && out.ObservedDownsideSpanSeconds.Known {
			out.Status = "CENSORED_SYNTHETIC_EPISODE"
		} else if out.DownsideDurationSeconds.Known {
			out.Status = "COMPLETE_SYNTHETIC_EPISODE"
		}
	}
	return out, nil
}
