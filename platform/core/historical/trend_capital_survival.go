package historical

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"
)

// T324.6 is a read-only synthetic constraint audit, not account approval,
// position sizing, liquidation modeling or an execution policy. No risk kernel
// method is called: its tranche decision is a different contract. All limits,
// units and observations are supplied and frozen by the caller.
const T324CapitalSchema = "trend-capital-survival-v1"
const T324CapitalSurvivable = "SURVIVABLE"
const T324CapitalBreach = "BREACH"
const T324CapitalUnknown = "UNKNOWN"

type T324CapitalMetric string

const (
	T324CapitalEquity        T324CapitalMetric = "EQUITY"
	T324CapitalPeak          T324CapitalMetric = "PEAK_EQUITY"
	T324CapitalOpenRisk      T324CapitalMetric = "OPEN_RISK"
	T324CapitalMarginUse     T324CapitalMetric = "MARGIN_UTILIZATION"
	T324CapitalMarginBuffer  T324CapitalMetric = "MARGIN_BUFFER"
	T324CapitalLeverage      T324CapitalMetric = "LEVERAGE"
	T324CapitalLiquidityLoss T324CapitalMetric = "LIQUIDITY_LOSS"
	T324CapitalStressLoss    T324CapitalMetric = "STRESS_LOSS"
)

func t324CapitalMetrics() []T324CapitalMetric {
	return []T324CapitalMetric{T324CapitalEquity, T324CapitalPeak, T324CapitalOpenRisk, T324CapitalMarginUse, T324CapitalMarginBuffer, T324CapitalLeverage, T324CapitalLiquidityLoss, T324CapitalStressLoss}
}
func t324CapitalUnit(m T324CapitalMetric, money string) string {
	switch m {
	case T324CapitalMarginUse:
		return "fraction"
	case T324CapitalLeverage:
		return "multiple"
	default:
		return money
	}
}

// Money values are in the same declared money unit; utilization and drawdown
// are decimal fractions, leverage is a dimensionless multiple. Losses are
// nonnegative, separate hypothetical scenario losses from current net equity,
// not assumed additive or statistically independent. A nil limit is missing,
// not a chosen zero. Maxima and minimum margin buffer allow equality;
// the equity ruin floor is strict (equality breaches).
type T324CapitalLimits struct {
	MaxOpenRisk, MaxMarginUtilization, MinMarginBuffer, MaxLeverage,
	MaxLiquidityLoss, MaxStressLoss, MaxDrawdownFraction, RuinFloor *float64
}
type T324CapitalPlan struct {
	Schema, ID, EvidenceClass, MoneyUnit, WorldSHA256, RiskContractSHA256, PullbackPlanSHA256, SnapshotID string
	FrozenAt, SnapshotAt, DecisionAt                                                                      time.Time
	MaxAge                                                                                                time.Duration
	Limits                                                                                                T324CapitalLimits
}

// Each receipt attests a value for the same caller-declared valuation
// snapshot. Source event/observation/availability clocks may differ, but
// all must be visible by SnapshotAt and fresh at DecisionAt. This binds
// asynchronous source evidence without pretending its physical event times
// are identical or authenticating caller provenance.
type T324CapitalReceipt struct {
	PlanSHA256, SourceSHA256, Unit, SnapshotID   string
	SnapshotAt                                   time.Time
	Metric                                       T324CapitalMetric
	EventAt, ObservedAt, AvailableAt, ValidUntil time.Time
	Value                                        *float64
}

// The existing pullback evaluator is called on its preregistered inputs;
// callers cannot assert a bare CLEAR/BREACH or trend state in this adapter.
type T324CapitalTrendEvidence struct {
	Plan           TrendPullbackPlan
	Drivers        []TrendPullbackDriverReceipt
	ContextAndRisk []TrendPullbackReceipt
}
type T324CapitalValue struct {
	Metric                                       T324CapitalMetric
	Unit, Reason, SourceSHA256                   string
	Value                                        JLM04Value
	EventAt, ObservedAt, AvailableAt, ValidUntil time.Time
}
type T324CapitalCheck struct {
	ID, Unit, Status, Reason string
	Observed, Limit, Slack   JLM04Value // nonnegative slack means within; strict ruin equality still breaches
}
type T324CapitalReport struct {
	PlanSHA256, RiskContractSHA256, PullbackPlanSHA256, MoneyUnit, SnapshotID string
	SnapshotAt, DecisionAt                                                    time.Time
	Status                                                                    string
	TrendState                                                                TrendPullbackState
	PriorSurvival, PriorReason                                                string
	PriorRiskCoverage                                                         TrendPullbackCoverage
	PriorRiskReasons                                                          []string
	Expected, Known, Missing, Unknown, Rejected                               int
	ExpectedChecks, KnownChecks, Breaches, UnknownChecks                      int
	Values                                                                    []T324CapitalValue
	Checks                                                                    []T324CapitalCheck
}

// Canonical plan identity binds every threshold, units, world, existing
// pullback plan, common valuation identity/time, decision/freshness and external contract. It is content
// binding only; external provenance and risk-contract approval are separate.
func (p T324CapitalPlan) Digest() (string, error) {
	if p.Schema != T324CapitalSchema || p.EvidenceClass != "SYNTHETIC" || !pullbackID(p.ID) || !pullbackID(p.MoneyUnit) || !pullbackID(p.SnapshotID) || !pullbackDigest(p.WorldSHA256) || !pullbackDigest(p.RiskContractSHA256) || !pullbackDigest(p.PullbackPlanSHA256) || !trendContractUTC(p.FrozenAt) || !trendContractUTC(p.DecisionAt) || !trendContractUTC(p.SnapshotAt) || !p.FrozenAt.Before(p.SnapshotAt) || p.SnapshotAt.After(p.DecisionAt) || p.MaxAge <= 0 {
		return "", errors.New("invalid frozen capital plan")
	}
	for _, v := range []*float64{p.Limits.MaxOpenRisk, p.Limits.MaxMarginUtilization, p.Limits.MinMarginBuffer, p.Limits.MaxLeverage, p.Limits.MaxLiquidityLoss, p.Limits.MaxStressLoss, p.Limits.MaxDrawdownFraction, p.Limits.RuinFloor} {
		if v == nil || !sn10Finite(*v) || *v < 0 {
			return "", errors.New("missing or invalid capital limit")
		}
	}
	raw, e := json.Marshal(p)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(append([]byte("T324.6/capital-synthetic.v1\x00"), raw...))), nil
}
func t324CapitalKnown(m T324CapitalMetric, v float64) bool {
	if !sn10Finite(v) {
		return false
	}
	switch m {
	case T324CapitalEquity, T324CapitalMarginBuffer:
		return true
	case T324CapitalPeak:
		return v > 0
	default:
		return v >= 0
	}
}
func t324CapitalLimit(id, unit string, value *big.Rat, lim float64, lower, strict bool) T324CapitalCheck {
	c := T324CapitalCheck{ID: id, Unit: unit, Status: T324CapitalUnknown, Reason: "missing_or_inconsistent_measurement", Limit: jlm04Value(lim)}
	if value == nil {
		return c
	}
	threshold := t324WRat(lim)
	slack := new(big.Rat)
	if lower {
		slack.Sub(value, threshold)
	} else {
		slack.Sub(threshold, value)
	}
	c.Observed = t324WFloat(value)
	c.Slack = t324WFloat(slack)
	// Comparison is exact even if displaying a value/slack is unrepresentable.
	// Keep the independent known failure rather than rounding it to equality.
	c.Status = T324CapitalSurvivable
	c.Reason = "within_frozen_limit"
	if slack.Sign() < 0 || (strict && slack.Sign() == 0) {
		c.Status = T324CapitalBreach
		c.Reason = "frozen_limit_breached"
	}
	return c
}

func T324AuditCapitalSurvival(p T324CapitalPlan, rows []T324CapitalReceipt, trend *T324CapitalTrendEvidence) (T324CapitalReport, error) {
	out := T324CapitalReport{Status: T324CapitalUnknown, TrendState: TrendPullbackUnknown, PriorSurvival: TrendPullbackUnknownValue, PriorReason: "missing_or_unbound_pullback"}
	hash, e := p.Digest()
	if e != nil || len(rows) > 64 {
		return out, errors.New("invalid or oversized frozen capital evidence")
	}
	out.PlanSHA256 = hash
	out.RiskContractSHA256 = p.RiskContractSHA256
	out.PullbackPlanSHA256 = p.PullbackPlanSHA256
	out.MoneyUnit = p.MoneyUnit
	out.DecisionAt = p.DecisionAt
	out.SnapshotID = p.SnapshotID
	out.SnapshotAt = p.SnapshotAt
	// Reuse the original accepted independent categorical risk evaluator on the
	// exact bound plan and world. A missing/unknown prior constraint is not clear.
	if trend != nil {
		d, err := trend.Plan.Digest()
		if err == nil && d == p.PullbackPlanSHA256 && trend.Plan.WorldSHA256 == p.WorldSHA256 && trend.Plan.Proposition.DecisionAt.Equal(p.DecisionAt) {
			r, err := EvaluateTrendPullbackIntegrity(trend.Plan, trend.Drivers, trend.ContextAndRisk)
			if err == nil {
				out.TrendState = r.State
				out.PriorSurvival = r.SurvivalStatus
				out.PriorReason = "bound_pullback_audit"
				out.PriorRiskCoverage = r.RiskCoverage
				out.PriorRiskReasons = append([]string(nil), r.SurvivalReasons...)
			}
		}
	}
	metrics := t324CapitalMetrics()
	out.Expected = len(metrics)
	expected := map[T324CapitalMetric]bool{}
	for _, m := range metrics {
		expected[m] = true
	}
	counts := map[T324CapitalMetric]int{}
	visible := map[T324CapitalMetric]T324CapitalReceipt{}
	for _, r := range rows {
		if pullbackFuture(r.AvailableAt, p.DecisionAt) {
			continue
		}
		if !expected[r.Metric] {
			out.Rejected++
			continue
		}
		counts[r.Metric]++
		visible[r.Metric] = r
	}
	values := map[T324CapitalMetric]*big.Rat{}
	for _, m := range metrics {
		v := T324CapitalValue{Metric: m, Unit: t324CapitalUnit(m, p.MoneyUnit), Reason: "missing"}
		if counts[m] > 1 {
			v.Reason = "duplicate_visible"
		} else if r, ok := visible[m]; ok {
			v.Reason = "binding"
			if r.PlanSHA256 == hash && pullbackDigest(r.SourceSHA256) && r.Unit == v.Unit {
				if r.SnapshotID != p.SnapshotID || !trendContractUTC(r.SnapshotAt) || !r.SnapshotAt.Equal(p.SnapshotAt) {
					v.Reason = "snapshot_binding"
				} else if reason := pullbackClock(r.EventAt, r.ObservedAt, r.AvailableAt, r.ValidUntil, p.DecisionAt, p.MaxAge); reason != "" {
					v.Reason = reason
				} else if r.AvailableAt.After(p.SnapshotAt) {
					v.Reason = "after_snapshot"
				} else if r.EventAt.Before(p.FrozenAt) {
					v.Reason = "before_freeze"
				} else {
					v.SourceSHA256 = r.SourceSHA256
					v.EventAt = r.EventAt
					v.ObservedAt = r.ObservedAt
					v.AvailableAt = r.AvailableAt
					v.ValidUntil = r.ValidUntil
					v.Reason = "missing_value"
					if r.Value != nil {
						v.Reason = "invalid_value"
						if t324CapitalKnown(m, *r.Value) {
							v.Value = jlm04Value(*r.Value)
							values[m] = t324WRat(*r.Value)
							v.Reason = "as_of"
						}
					}
				}
			}
		}
		switch {
		case v.Value.Known:
			out.Known++
		case v.Reason == "missing":
			out.Missing++
		default:
			out.Unknown++
		}
		out.Values = append(out.Values, v)
	}
	eq, peak := values[T324CapitalEquity], values[T324CapitalPeak]
	var dd *big.Rat
	if eq != nil && peak != nil && eq.Cmp(peak) <= 0 {
		dd = new(big.Rat).Quo(new(big.Rat).Sub(peak, eq), peak)
	}
	remaining := func(loss T324CapitalMetric) *big.Rat {
		if eq == nil || values[loss] == nil {
			return nil
		}
		return new(big.Rat).Sub(eq, values[loss])
	}
	l := p.Limits
	out.Checks = []T324CapitalCheck{
		t324CapitalLimit("EQUITY_RUIN_FLOOR", p.MoneyUnit, eq, *l.RuinFloor, true, true),
		t324CapitalLimit("OPEN_RISK_BUDGET", p.MoneyUnit, values[T324CapitalOpenRisk], *l.MaxOpenRisk, false, false),
		t324CapitalLimit("MARGIN_UTILIZATION_CAP", "fraction", values[T324CapitalMarginUse], *l.MaxMarginUtilization, false, false),
		t324CapitalLimit("MARGIN_BUFFER_FLOOR", p.MoneyUnit, values[T324CapitalMarginBuffer], *l.MinMarginBuffer, true, false),
		t324CapitalLimit("LEVERAGE_CAP", "multiple", values[T324CapitalLeverage], *l.MaxLeverage, false, false),
		t324CapitalLimit("LIQUIDITY_LOSS_BUDGET", p.MoneyUnit, values[T324CapitalLiquidityLoss], *l.MaxLiquidityLoss, false, false),
		t324CapitalLimit("STRESS_LOSS_BUDGET", p.MoneyUnit, values[T324CapitalStressLoss], *l.MaxStressLoss, false, false),
		t324CapitalLimit("DRAWDOWN_BUDGET", "fraction", dd, *l.MaxDrawdownFraction, false, false),
		t324CapitalLimit("OPEN_RISK_RUIN_FLOOR", p.MoneyUnit, remaining(T324CapitalOpenRisk), *l.RuinFloor, true, true),
		t324CapitalLimit("LIQUIDITY_RUIN_FLOOR", p.MoneyUnit, remaining(T324CapitalLiquidityLoss), *l.RuinFloor, true, true),
		t324CapitalLimit("STRESS_RUIN_FLOOR", p.MoneyUnit, remaining(T324CapitalStressLoss), *l.RuinFloor, true, true),
	}
	prior := T324CapitalCheck{ID: "BOUND_PRIOR_SURVIVAL", Status: T324CapitalUnknown, Reason: out.PriorReason}
	if out.PriorSurvival == TrendPullbackBreach {
		prior.Status = T324CapitalBreach
	} else if out.PriorSurvival == TrendPullbackClear {
		prior.Status = T324CapitalSurvivable
	}
	out.Checks = append(out.Checks, prior)
	out.ExpectedChecks = len(out.Checks)
	for _, c := range out.Checks {
		if c.Status == T324CapitalUnknown {
			out.UnknownChecks++
		} else {
			out.KnownChecks++
			if c.Status == T324CapitalBreach {
				out.Breaches++
			}
		}
	}
	if out.Breaches > 0 {
		out.Status = T324CapitalBreach
	} else if out.Known == out.Expected && out.UnknownChecks == 0 && out.Rejected == 0 {
		out.Status = T324CapitalSurvivable
	}
	return out, nil
}
