package historical

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"
)

func t324CapitalFixture(t *testing.T) (T324CapitalPlan, []T324CapitalReceipt, *T324CapitalTrendEvidence) {
	t.Helper()
	prior, ds, rs := pullbackFixture(t)
	priorHash, e := prior.Digest()
	if e != nil {
		t.Fatal(e)
	}
	p := T324CapitalPlan{Schema: T324CapitalSchema, ID: "capital.fixture", SnapshotID: "fixture.valuation", SnapshotAt: prior.Proposition.DecisionAt.Add(-500 * time.Millisecond), EvidenceClass: "SYNTHETIC", MoneyUnit: "TEST_MONEY", WorldSHA256: prior.WorldSHA256, RiskContractSHA256: fmt.Sprintf("%064x", 987), PullbackPlanSHA256: priorHash, FrozenAt: prior.PreregisteredAt, DecisionAt: prior.Proposition.DecisionAt, MaxAge: 10 * time.Minute,
		Limits: T324CapitalLimits{MaxOpenRisk: t324WPtr(10), MaxMarginUtilization: t324WPtr(.75), MinMarginBuffer: t324WPtr(8), MaxLeverage: t324WPtr(3), MaxLiquidityLoss: t324WPtr(20), MaxStressLoss: t324WPtr(30), MaxDrawdownFraction: t324WPtr(.25), RuinFloor: t324WPtr(50)}}
	vals := []float64{96, 128, 10, .75, 8, 3, 20, 30}
	var rows []T324CapitalReceipt
	for i, m := range t324CapitalMetrics() {
		rows = append(rows, T324CapitalReceipt{SourceSHA256: fmt.Sprintf("%064x", 500+i), Metric: m, Unit: t324CapitalUnit(m, p.MoneyUnit), EventAt: p.DecisionAt.Add(-2 * time.Minute), ObservedAt: p.DecisionAt.Add(-time.Minute), AvailableAt: p.DecisionAt.Add(-time.Second), ValidUntil: p.DecisionAt.Add(time.Minute), Value: t324WPtr(vals[i])})
	}
	t324CapitalBind(t, p, rows)
	return p, rows, &T324CapitalTrendEvidence{Plan: prior, Drivers: ds, ContextAndRisk: rs}
}
func t324CapitalBind(t *testing.T, p T324CapitalPlan, x []T324CapitalReceipt) {
	t.Helper()
	h, e := p.Digest()
	if e != nil {
		t.Fatal(e)
	}
	for i := range x {
		x[i].PlanSHA256 = h
		x[i].SnapshotID = p.SnapshotID
		x[i].SnapshotAt = p.SnapshotAt
	}
}
func t324CapitalCheck(t *testing.T, r T324CapitalReport, id string) T324CapitalCheck {
	t.Helper()
	for _, v := range r.Checks {
		if v.ID == id {
			return v
		}
	}
	t.Fatal("missing check", id)
	return T324CapitalCheck{}
}
func t324CapitalEval(t *testing.T, p T324CapitalPlan, x []T324CapitalReceipt, prior *T324CapitalTrendEvidence) T324CapitalReport {
	t.Helper()
	r, e := T324AuditCapitalSurvival(p, x, prior)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestT324CapitalEqualityAndIndependentTrend(t *testing.T) {
	p, x, prior := t324CapitalFixture(t)
	r := t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalSurvivable || r.TrendState != TrendContinuation || r.Expected != 8 || r.Known != 8 || r.ExpectedChecks != 12 || r.KnownChecks != 12 || r.Breaches != 0 || r.UnknownChecks != 0 {
		t.Fatal(r)
	}
	for _, id := range []string{"OPEN_RISK_BUDGET", "MARGIN_UTILIZATION_CAP", "MARGIN_BUFFER_FLOOR", "LEVERAGE_CAP", "LIQUIDITY_LOSS_BUDGET", "STRESS_LOSS_BUDGET", "DRAWDOWN_BUDGET"} {
		c := t324CapitalCheck(t, r, id)
		if c.Status != T324CapitalSurvivable || !c.Slack.Known || c.Slack.Value != 0 {
			t.Fatal(c)
		}
	}
	if c := t324CapitalCheck(t, r, "STRESS_RUIN_FLOOR"); !c.Observed.Known || c.Observed.Value != 66 || !c.Slack.Known || c.Slack.Value != 16 {
		t.Fatal(c)
	}
	if again := t324CapitalEval(t, p, x, prior); !reflect.DeepEqual(r, again) {
		t.Fatal("non-deterministic audit")
	}
	prior.Drivers[0].Observation.Status = TrendEvidenceOpposes
	r = t324CapitalEval(t, p, x, prior)
	if r.TrendState != TrendThesisInvalidated || r.Status != T324CapitalSurvivable {
		t.Fatal("invalidated thesis misused as insolvency", r)
	}
}
func TestT324CapitalBreachOverridesTrendNotUnknown(t *testing.T) {
	p, x, prior := t324CapitalFixture(t)
	x[2].Value = t324WPtr(11)
	x[5].Value = nil
	r := t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalBreach || r.TrendState != TrendContinuation || r.Known != 7 || r.Unknown != 1 || r.Breaches != 1 || r.UnknownChecks != 1 {
		t.Fatal(r)
	}
	if c := t324CapitalCheck(t, r, "OPEN_RISK_BUDGET"); c.Status != T324CapitalBreach || !c.Slack.Known || c.Slack.Value != -1 {
		t.Fatal(c)
	}
	// Prior independent margin breach remains a veto even if every numeric check clears.
	p, x, prior = t324CapitalFixture(t)
	pullbackTestFind(t, prior.ContextAndRisk, "margin").Value = TrendPullbackBreach
	r = t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalBreach || r.TrendState != TrendContinuation || r.PriorSurvival != TrendPullbackBreach || r.PriorRiskCoverage.Known != 3 || len(r.PriorRiskReasons) != 1 || r.Breaches != 1 {
		t.Fatal(r)
	}
}
func TestT324CapitalLiquidityMarginAndRuin(t *testing.T) {
	p, x, prior := t324CapitalFixture(t)
	x[3].Value = t324WPtr(.875)
	x[4].Value = t324WPtr(7)
	x[6].Value = t324WPtr(46)
	x[7].Value = t324WPtr(47)
	p.Limits.MaxLiquidityLoss = t324WPtr(50)
	p.Limits.MaxStressLoss = t324WPtr(50)
	t324CapitalBind(t, p, x)
	r := t324CapitalEval(t, p, x, prior)
	for _, id := range []string{"MARGIN_UTILIZATION_CAP", "MARGIN_BUFFER_FLOOR", "LIQUIDITY_RUIN_FLOOR", "STRESS_RUIN_FLOOR"} {
		if c := t324CapitalCheck(t, r, id); c.Status != T324CapitalBreach {
			t.Fatal(c)
		}
	}
	if c := t324CapitalCheck(t, r, "LIQUIDITY_RUIN_FLOOR"); c.Observed.Value != 50 || c.Slack.Value != 0 {
		t.Fatal("ruin equality not strict", c)
	}
	if r.Breaches != 4 || r.Status != T324CapitalBreach {
		t.Fatal(r)
	}
	p, x, prior = t324CapitalFixture(t)
	x[0].Value = t324WPtr(-2)
	r = t324CapitalEval(t, p, x[:1], prior)
	if r.Status != T324CapitalBreach || r.Missing != 7 || r.Breaches != 1 {
		t.Fatal(r)
	}
}
func TestT324CapitalMissingStaleMalformedAndPIT(t *testing.T) {
	for _, mut := range []func(*T324CapitalReceipt){
		func(x *T324CapitalReceipt) { x.Value = nil },
		func(x *T324CapitalReceipt) { x.Value = t324WPtr(math.NaN()) },
		func(x *T324CapitalReceipt) { x.Value = t324WPtr(math.Inf(1)) },
		func(x *T324CapitalReceipt) { x.Value = t324WPtr(-1) },
		func(x *T324CapitalReceipt) { x.Unit = "percent" },
		func(x *T324CapitalReceipt) { x.PlanSHA256 = "bad" },
		func(x *T324CapitalReceipt) { x.EventAt = x.AvailableAt.Add(time.Second) },
		func(x *T324CapitalReceipt) { x.ValidUntil = x.AvailableAt.Add(time.Nanosecond) },
	} {
		p, x, prior := t324CapitalFixture(t)
		mut(&x[3])
		r := t324CapitalEval(t, p, x, prior)
		if r.Status != T324CapitalUnknown || r.Unknown != 1 || r.Known != 7 || r.UnknownChecks != 1 {
			t.Fatal(r)
		}
	}
	p, x, prior := t324CapitalFixture(t)
	want := t324CapitalEval(t, p, x[:7], prior)
	future := x[7]
	future.AvailableAt = p.DecisionAt.Add(time.Second)
	future.PlanSHA256 = "bad"
	future.Value = t324WPtr(math.NaN())
	extra := future
	extra.Metric = "unregistered"
	got := t324CapitalEval(t, p, append(append([]T324CapitalReceipt{future}, x[:7]...), extra), prior)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("future evidence leaked", got, want)
	}
	x[1].Value = t324WPtr(95)
	r := t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalUnknown || t324CapitalCheck(t, r, "DRAWDOWN_BUDGET").Status != T324CapitalUnknown {
		t.Fatal("peak/equity contradiction passed", r)
	}
}
func TestT324CapitalFrozenBindingAndPriorRequired(t *testing.T) {
	p, x, prior := t324CapitalFixture(t)
	p.Limits.MaxOpenRisk = t324WPtr(20)
	r := t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalUnknown || r.Known != 0 || r.Unknown != 8 {
		t.Fatal("changed frozen cap accepted old observations", r)
	}
	p, x, prior = t324CapitalFixture(t)
	r = t324CapitalEval(t, p, x, nil)
	if r.Status != T324CapitalUnknown || r.PriorSurvival != TrendPullbackUnknownValue || r.Known != 8 || r.UnknownChecks != 1 {
		t.Fatal(r)
	}
	prior.Plan.PreregistrationID = "other"
	r = t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalUnknown || r.TrendState != TrendPullbackUnknown {
		t.Fatal("unbound trend/risk accepted", r)
	}
	p, x, prior = t324CapitalFixture(t)
	p.Limits.MaxLeverage = nil
	if r, e := T324AuditCapitalSurvival(p, x, prior); e == nil || r.Status != T324CapitalUnknown {
		t.Fatal("missing budget treated as zero", r, e)
	}
	p, x, prior = t324CapitalFixture(t)
	r = t324CapitalEval(t, p, append(x, x[3]), prior)
	if r.Status != T324CapitalUnknown || r.Unknown != 1 {
		t.Fatal("duplicate admitted", r)
	}
}
func TestT324CapitalExactExtremeSlack(t *testing.T) {
	p, x, prior := t324CapitalFixture(t)
	x[0].Value = t324WPtr(math.MaxFloat64)
	x[1].Value = t324WPtr(math.MaxFloat64)
	p.Limits.RuinFloor = t324WPtr(math.MaxFloat64)
	t324CapitalBind(t, p, x)
	r := t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalBreach || t324CapitalCheck(t, r, "EQUITY_RUIN_FLOOR").Status != T324CapitalBreach || t324CapitalCheck(t, r, "STRESS_RUIN_FLOOR").Status != T324CapitalBreach {
		t.Fatal(r)
	}
	// The separate stress residual rounds to MaxFloat64, but exact slack -30
	// remains known; the verdict does not depend on rounded displayed equity.
	if c := t324CapitalCheck(t, r, "STRESS_RUIN_FLOOR"); !c.Slack.Known || c.Slack.Value != -30 {
		t.Fatal(c)
	}
}

func TestT324CapitalCommonSnapshotBindingAndAsync(t *testing.T) {
	p, x, prior := t324CapitalFixture(t)
	// Explicit same valuation; different source event/observation/availability clocks.
	x[6].EventAt = p.DecisionAt.Add(-4 * time.Minute)
	x[6].ObservedAt = p.DecisionAt.Add(-3 * time.Minute)
	x[6].AvailableAt = p.DecisionAt.Add(-2 * time.Minute)
	r := t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalSurvivable || r.SnapshotID != p.SnapshotID || !r.SnapshotAt.Equal(p.SnapshotAt) || r.Values[6].EventAt.Equal(r.Values[0].EventAt) {
		t.Fatal(r)
	}
	for _, mut := range []func(*T324CapitalReceipt){
		func(x *T324CapitalReceipt) { x.SnapshotID = "different.mark" },
		func(x *T324CapitalReceipt) { x.SnapshotAt = x.SnapshotAt.Add(-time.Second) },
		func(x *T324CapitalReceipt) { x.AvailableAt = p.SnapshotAt.Add(time.Nanosecond) },
	} {
		copyRows := append([]T324CapitalReceipt(nil), x...)
		mut(&copyRows[6])
		got := t324CapitalEval(t, p, copyRows, prior)
		if got.Status != T324CapitalUnknown || got.Known != 7 || got.Unknown != 1 || t324CapitalCheck(t, got, "LIQUIDITY_LOSS_BUDGET").Status != T324CapitalUnknown || t324CapitalCheck(t, got, "LIQUIDITY_RUIN_FLOOR").Status != T324CapitalUnknown {
			t.Fatal("different valuation or late-to-snapshot mark admitted", got)
		}
	}
	p.SnapshotID = "relabelled.mark"
	r = t324CapitalEval(t, p, x, prior)
	if r.Status != T324CapitalUnknown || r.Known != 0 {
		t.Fatal("same old rows relabelled to another snapshot", r)
	}
}
