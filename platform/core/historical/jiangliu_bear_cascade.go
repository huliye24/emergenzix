package historical

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// JLM03 is a bounded, preregistered synthetic Bear-side measurement profile.
// It accepts independent observable proxies; no price, order-book or
// liquidation formula is calculated and no Bull score is read or negated.
// Provenance-group separation is structural, not proven statistical independence.
const JLM03Schema = "jiangliu-bear-cascade-v1"
const JLM03MaxRows = 128

const (
	JLM03Velocity      = "DOWNSIDE_VELOCITY"
	JLM03Acceleration  = "DOWNSIDE_ACCELERATION"
	JLM03PriorVelocity = "PRIOR_DOWNSIDE_VELOCITY"
	JLM03Volume        = "VOLUME_EXPANSION"
	JLM03Sell          = "SELL_PRESSURE_EXPANSION"
	JLM03Spread        = "SPREAD_WIDENING"
	JLM03Depth         = "DEPTH_RETREAT"
	JLM03OI            = "OPEN_INTEREST_CHANGE"
	JLM03Liquidation   = "LIQUIDATION_FLOW"
)

type JLM03MetricSpec struct {
	Metric            string
	Unit              string
	SourceID          string // observed stream identity, not just venue name
	SourceVersion     string
	DefinitionID      string
	IndependenceGroup string
	Required          bool
	Comparison        string // GE or LE with explicitly registered trigger
	Trigger           float64
}

type JLM03Plan struct {
	Schema      string
	ID          string
	Identity    JLM01Identity
	FrozenAt    time.Time
	WindowStart time.Time
	WindowEnd   time.Time
	DecisionAt  time.Time
	MaxAge      time.Duration
	// Caller preregistered exhaustion observation cutoffs. Prior qualifying
	// downside, weakening/rebound, negative acceleration and absent joint
	// liquidity/sell pressure are needed; this is not a reversal forecast.
	ExhaustionVelocityMax     float64
	ExhaustionAccelerationMax float64
	Metrics                   []JLM03MetricSpec
}

type JLM03Observation struct {
	PlanID            string
	Identity          JLM01Identity
	WindowStart       time.Time
	WindowEnd         time.Time
	Metric            string
	Unit              string
	SourceID          string
	SourceVersion     string
	DefinitionID      string
	IndependenceGroup string
	EvidenceSHA256    string
	EventAt           time.Time
	ObservedAt        time.Time
	AvailableAt       time.Time
	Status            string // KNOWN or MISSING/UNKNOWN/INVALID/STALE
	Value             *float64
}

type JLM03Evidence struct {
	Spec      JLM03MetricSpec
	Status    string
	Reason    string
	Observed  *JLM03Observation
	Triggered *bool // nil for absent, stale or unknown evidence
}

type JLM03Axes struct {
	Downside       bool
	Acceleration   bool
	SellFlow       bool
	JointLiquidity bool
	// Optional corroboration remains in the separate evidence rows rather
	// than acting as substitutes for any necessary pressure dimension.
}

type JLM03Report struct {
	PlanSHA256       string
	Plan             JLM03Plan
	Status           string
	Stage            string
	Reason           string
	Coverage         JLM01Coverage
	RequiredCoverage JLM01Coverage
	Evidence         []JLM03Evidence
	Axes             *JLM03Axes
}

func jlm03Axis(metric string) string {
	switch metric {
	case JLM03Velocity, JLM03Acceleration, JLM03PriorVelocity:
		return "PRICE"
	case JLM03Volume, JLM03Sell:
		return "FLOW"
	case JLM03Spread, JLM03Depth:
		return "LIQUIDITY"
	case JLM03OI, JLM03Liquidation:
		return "DERIVATIVES"
	default:
		return ""
	}
}
func jlm03Core(metric string) bool {
	switch metric {
	case JLM03Velocity, JLM03Acceleration, JLM03Sell, JLM03Spread, JLM03Depth:
		return true
	default:
		return false
	}
}
func jlm03Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func jlm03Canonical(p JLM03Plan) (JLM03Plan, error) {
	bad := fmt.Errorf("INVALID_BEAR_PROFILE_PLAN")
	if p.Schema != JLM03Schema || !jlm01Identifier(p.ID) || !jlm01ValidIdentity(p.Identity) ||
		!jlm1501Ordered(p.FrozenAt, p.WindowStart, p.WindowEnd, p.DecisionAt) || !p.WindowEnd.After(p.WindowStart) ||
		!p.Identity.BarCloseAt.Equal(p.WindowEnd) || p.MaxAge <= 0 || len(p.Metrics) != 9 ||
		!jlm03Finite(p.ExhaustionVelocityMax) || !jlm03Finite(p.ExhaustionAccelerationMax) || p.ExhaustionAccelerationMax >= 0 {
		return JLM03Plan{}, bad
	}
	if _, ok := jlm07Elapsed(p.WindowStart, p.WindowEnd); !ok {
		return JLM03Plan{}, bad
	}
	seen := map[string]JLM03MetricSpec{}
	defs := map[string]string{}
	groups := map[string]string{}
	sources := map[string]string{}
	for _, s := range p.Metrics {
		axis := jlm03Axis(s.Metric)
		if axis == "" || !jlm01Identifier(s.Unit) || !jlm01Identifier(s.SourceID) || !jlm01Identifier(s.SourceVersion) ||
			!jlm01Identifier(s.DefinitionID) || !jlm01Identifier(s.IndependenceGroup) ||
			(jlm03Core(s.Metric) && !s.Required) || !jlm03Finite(s.Trigger) {
			return JLM03Plan{}, bad
		}
		if _, exists := seen[s.Metric]; exists {
			return JLM03Plan{}, bad
		}
		// The same velocity definition may be observed at two times. No
		// unrelated metric may alias that definition or any other definition.
		if previous, exists := defs[s.DefinitionID]; exists &&
			!((previous == JLM03PriorVelocity && s.Metric == JLM03Velocity) || (previous == JLM03Velocity && s.Metric == JLM03PriorVelocity)) {
			return JLM03Plan{}, bad
		}
		// Positive magnitudes denote downside, expansion or withdrawal.
		// Thresholds are caller supplied; positive trigger prevents zero
		// evidence being declared pressure. OI can be signed either way.
		if s.Metric == JLM03OI {
			if !(s.Comparison == "GE" && s.Trigger > 0 || s.Comparison == "LE" && s.Trigger < 0) {
				return JLM03Plan{}, bad
			}
		} else if s.Comparison != "GE" || s.Trigger <= 0 {
			return JLM03Plan{}, bad
		}
		if a, exists := groups[s.IndependenceGroup]; exists && a != axis {
			return JLM03Plan{}, bad
		}
		if a, exists := sources[s.SourceID]; exists && a != axis {
			return JLM03Plan{}, bad
		}
		groups[s.IndependenceGroup] = axis
		sources[s.SourceID] = axis
		seen[s.Metric] = s
		defs[s.DefinitionID] = s.Metric
	}
	priorSpec, currentSpec := seen[JLM03PriorVelocity], seen[JLM03Velocity]
	if priorSpec.Unit != currentSpec.Unit || priorSpec.DefinitionID != currentSpec.DefinitionID ||
		priorSpec.SourceID != currentSpec.SourceID || priorSpec.SourceVersion != currentSpec.SourceVersion ||
		priorSpec.IndependenceGroup != currentSpec.IndependenceGroup || p.ExhaustionVelocityMax >= currentSpec.Trigger {
		return JLM03Plan{}, bad
	}
	p.Metrics = append([]JLM03MetricSpec{}, p.Metrics...)
	sort.Slice(p.Metrics, func(i, j int) bool { return p.Metrics[i].Metric < p.Metrics[j].Metric })
	return p, nil
}

func JLM03PlanSHA(p JLM03Plan) (string, error) {
	p, err := jlm03Canonical(p)
	if err != nil {
		return "", err
	}
	return jlm07Hash("JLM03/profile/v1", p)
}

func jlm03Match(p JLM03Plan, s JLM03MetricSpec, r JLM03Observation) bool {
	return r.PlanID == p.ID && jlm01ValidIdentity(r.Identity) && jlm01IdentityEqual(r.Identity, p.Identity) &&
		jlm01UTC(r.WindowStart) && jlm01UTC(r.WindowEnd) && r.WindowStart.Equal(p.WindowStart) && r.WindowEnd.Equal(p.WindowEnd) &&
		r.Metric == s.Metric && r.Unit == s.Unit && r.SourceID == s.SourceID && r.SourceVersion == s.SourceVersion && r.DefinitionID == s.DefinitionID && r.IndependenceGroup == s.IndependenceGroup
}

func jlm03Triggered(s JLM03MetricSpec, v float64) bool {
	if s.Comparison == "LE" {
		return v <= s.Trigger
	}
	return v >= s.Trigger
}

// Audit uses the exact frozen threshold contract and caller arrival order.
// Only a trusted UTC availability after DecisionAt excludes a row before
// payload/identity access; as-of missingness is identical to omission.
// Visible malformed, contradictory, duplicated or regressing evidence
// invalidates the profile atomically. No post-cutoff counter is exposed.
func JLM03Audit(p JLM03Plan, expectedPlanSHA string, rows []JLM03Observation) (JLM03Report, error) {
	bad := func(reason string) (JLM03Report, error) {
		return JLM03Report{Status: "INVALID", Stage: "UNKNOWN", Reason: reason}, fmt.Errorf("%s", reason)
	}
	p, err := jlm03Canonical(p)
	if err != nil || len(rows) > JLM03MaxRows {
		return bad("INVALID_PLAN_OR_BUDGET")
	}
	sha, err := JLM03PlanSHA(p)
	if err != nil || !KILDA13SHA(expectedPlanSHA) || expectedPlanSHA != sha {
		return bad("INVALID_PLAN_BINDING")
	}
	out := JLM03Report{PlanSHA256: sha, Plan: p, Status: "UNKNOWN", Stage: "UNKNOWN", Reason: "REQUIRED_EVIDENCE_UNAVAILABLE", Evidence: []JLM03Evidence{}}
	by := map[string]int{}
	for i, s := range p.Metrics {
		by[s.Metric] = i
		out.Evidence = append(out.Evidence, JLM03Evidence{Spec: s, Status: "MISSING", Reason: "MISSING_AT_CUTOFF"})
		out.Coverage.Expected++
		if s.Required {
			out.RequiredCoverage.Expected++
		}
	}
	seen := map[string]bool{}
	receiptAxes := map[string]string{}
	var maxEvent, maxObserved, maxAvailable time.Time
	for _, r := range rows {
		if jlm01UTC(r.AvailableAt) && r.AvailableAt.After(p.DecisionAt) {
			continue
		}
		if !jlm01Identifier(r.Metric) {
			return bad("INVALID_VISIBLE_IDENTITY")
		}
		i, ok := by[r.Metric]
		if !ok || !jlm03Match(p, p.Metrics[i], r) || !KILDA13SHA(r.EvidenceSHA256) {
			return bad("INVALID_VISIBLE_IDENTITY")
		}
		if seen[r.Metric] {
			return bad("DUPLICATE_VISIBLE_METRIC")
		}
		seen[r.Metric] = true
		if JLM07ClockStatus(JLM07Clocks{Unit: JLM07UTCInstant, EventTime: r.EventAt, ObservedAt: r.ObservedAt, AvailableAt: r.AvailableAt, DecisionAt: p.DecisionAt}) != JLM07Visible ||
			r.EventAt.Before(p.WindowStart) || r.EventAt.After(p.WindowEnd) || r.EventAt.Before(maxEvent) || r.ObservedAt.Before(maxObserved) || r.AvailableAt.Before(maxAvailable) {
			return bad("INVALID_VISIBLE_CLOCK_OR_ORDER")
		}
		// A current-window summary can incorporate an earlier source event,
		// but it cannot be observed as a complete window before its close.
		// The expressly earlier prior velocity is a separate observation.
		if r.Metric != JLM03PriorVelocity && r.ObservedAt.Before(p.WindowEnd) {
			return bad("UNMATURE_WINDOW_EVIDENCE")
		}
		maxEvent, maxObserved, maxAvailable = r.EventAt, r.ObservedAt, r.AvailableAt
		if axis, exists := receiptAxes[r.EvidenceSHA256]; exists && axis != jlm03Axis(r.Metric) {
			return bad("CROSS_AXIS_EVIDENCE_ALIAS")
		}
		receiptAxes[r.EvidenceSHA256] = jlm03Axis(r.Metric)
		item := &out.Evidence[i]
		copyOfRow := r
		switch r.Status {
		case "KNOWN":
			if r.Value == nil || !jlm03Finite(*r.Value) || (r.Metric == JLM03Liquidation && *r.Value < 0) {
				return bad("INVALID_VISIBLE_VALUE")
			}
			v := *r.Value
			copyOfRow.Value = &v
			age, ok := jlm07Elapsed(r.EventAt, p.DecisionAt)
			if !ok {
				return bad("UNREPRESENTABLE_AGE")
			}
			if age > p.MaxAge {
				item.Status = "STALE"
				item.Reason = "EVENT_AGE_EXCEEDED"
				copyOfRow.Status = "STALE"
				copyOfRow.Value = nil
			} else {
				item.Status = "KNOWN"
				item.Reason = "VISIBLE"
				triggered := jlm03Triggered(item.Spec, v)
				item.Triggered = &triggered
				out.Coverage.Observed++
				if item.Spec.Required {
					out.RequiredCoverage.Observed++
				}
			}
		case "MISSING", "UNKNOWN", "INVALID", "STALE":
			if r.Value != nil {
				return bad("VALUE_ON_UNAVAILABLE_EVIDENCE")
			}
			item.Status = r.Status
			item.Reason = "DECLARED_" + r.Status
		default:
			return bad("INVALID_EVIDENCE_STATUS")
		}
		item.Observed = &copyOfRow
	}
	// The prior observation must precede the present downside measurement.
	prior, velocity := out.Evidence[by[JLM03PriorVelocity]], out.Evidence[by[JLM03Velocity]]
	if prior.Observed != nil && velocity.Observed != nil && prior.Status == "KNOWN" && velocity.Status == "KNOWN" && (!prior.Observed.EventAt.Before(velocity.Observed.EventAt) || prior.Observed.EvidenceSHA256 == velocity.Observed.EvidenceSHA256) {
		return bad("INVALID_PRIOR_VELOCITY_ORDER")
	}
	if out.RequiredCoverage.Observed != out.RequiredCoverage.Expected {
		return out, nil
	}
	triggered := func(metric string) bool { v := out.Evidence[by[metric]].Triggered; return v != nil && *v }
	axes := JLM03Axes{Downside: triggered(JLM03Velocity), Acceleration: triggered(JLM03Acceleration), SellFlow: triggered(JLM03Sell), JointLiquidity: triggered(JLM03Spread) && triggered(JLM03Depth)}
	out.Axes = &axes
	out.Status = "DESCRIPTIVE"
	accel := out.Evidence[by[JLM03Acceleration]]
	switch {
	case axes.Downside && axes.Acceleration && axes.SellFlow && axes.JointLiquidity:
		out.Stage = "CASCADE_PRESSURE"
		out.Reason = "PRICE_FLOW_LIQUIDITY_JOINT"
	case axes.JointLiquidity:
		out.Stage = "LIQUIDITY_PRESSURE"
		out.Reason = "JOINT_SPREAD_AND_DEPTH"
	case axes.Downside && axes.Acceleration && axes.SellFlow:
		out.Stage = "ACCELERATED_SELLING"
		out.Reason = "DOWNSIDE_ACCELERATION_AND_SELL_FLOW"
	case axes.Downside && axes.Acceleration:
		out.Stage = "ACCELERATED_DOWNSIDE"
		out.Reason = "DOWNSIDE_ACCELERATION_WITHOUT_SELL_CONFIRMATION"
	case axes.Downside:
		out.Stage = "ORDERED_DOWNSIDE"
		out.Reason = "DOWNSIDE_WITHOUT_CASCADE_CONFIRMATION"
	case prior.Status == "KNOWN" && triggered(JLM03PriorVelocity) && *velocity.Observed.Value < *prior.Observed.Value && *velocity.Observed.Value <= p.ExhaustionVelocityMax &&
		*accel.Observed.Value <= p.ExhaustionAccelerationMax && !axes.SellFlow && !triggered(JLM03Spread) && !triggered(JLM03Depth):
		out.Stage = "EXHAUSTION_OBSERVE"
		out.Reason = "PRIOR_DOWNSIDE_WEAKENING_WITHOUT_PRESSURE"
	default:
		out.Stage = "DOWNSIDE_NOT_CONFIRMED"
		out.Reason = "REGISTERED_DOWNSIDE_NOT_CONFIRMED"
	}
	return out, nil
}
