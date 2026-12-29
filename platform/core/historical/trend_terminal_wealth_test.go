package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func t324WPtr(v float64) *float64 { return &v }
func t324WFixture(rs ...float64) (T324WealthPlan, []T324WealthRow) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := T324WealthPlan{Schema: T324WealthSchema, ID: "ledger", MoneyUnit: "TEST", ReturnBasis: T324WealthGross, ExternalRiskContractID: "frozen.constraint.external", FrozenAt: start.Add(-time.Hour), Cutoff: start.Add(100 * time.Hour), InitialEquity: 100, TopK: 1}
	var rows []T324WealthRow
	for i, r := range rs {
		id := string(rune('a' + i))
		a := start.Add(time.Duration(i) * time.Hour)
		b := a.Add(time.Hour)
		p.Periods = append(p.Periods, T324WealthPeriod{ID: id, ContributionGroup: id, StartAt: a, EndAt: b})
		rows = append(rows, T324WealthRow{PlanID: p.ID, PeriodID: id, DecisionAt: a, EventAt: b, ObservedAt: b, AvailableAt: b, Return: t324WPtr(r), Fee: t324WPtr(0), Slippage: t324WPtr(0), Funding: t324WPtr(0), Borrow: t324WPtr(0)})
	}
	return p, rows
}
func TestT324WealthCompoundAndCostReference(t *testing.T) {
	p, x := t324WFixture(.25, .25, -.2)
	x[0].Fee = t324WPtr(.125)
	x[0].Slippage = t324WPtr(.0625)
	x[0].Funding = t324WPtr(-.0625)
	x[0].Borrow = t324WPtr(.125)
	// net 0, .25, -.2 => 100,100,125,100; simple +.05 vs compound 0.
	r, e := T324AuditTerminalWealth(p, x)
	if e != nil || r.Status != "COMPLETE_SYNTHETIC_LEDGER" || r.Applied != 3 || r.Concentration == nil {
		t.Fatal(r, e)
	}
	if !reflect.DeepEqual(r.EquityPath, []float64{100, 100, 125, 100}) {
		t.Fatal(r.EquityPath)
	}
	t324EpClose(t, r.TerminalWealth, 100)
	t324EpClose(t, r.NetProfit, 0)
	t324EpClose(t, r.CompoundGrowth, 0)
	t324EpClose(t, r.SimpleSum, .05)
	t324EpClose(t, r.ObservedMaxDrawdown, .2)
	if r.Concentration.Rows != 3 || r.Concentration.PosCount != 1 || r.Concentration.NegCount != 1 || r.Concentration.TopKPosShare != 1 || r.Concentration.TotalPos != 25 || r.Concentration.TotalNegAbs != 25 {
		t.Fatal(r.Concentration)
	}
	p.ReturnBasis = T324WealthNet
	x[0].Return = t324WPtr(0)
	got, e := T324AuditTerminalWealth(p, x)
	if e != nil || !reflect.DeepEqual(got.EquityPath, r.EquityPath) {
		t.Fatal("double deduction", got, e)
	}
}
func TestT324WealthConcentrationAndLoss(t *testing.T) {
	p, x := t324WFixture(.5, .5, .0625, -.125)
	p.Periods[1].ContributionGroup = "a"
	r, e := T324AuditTerminalWealth(p, x)
	if e != nil || r.Concentration == nil || r.Concentration.Rows != 3 || r.ExpectedGroups != 3 || r.AppliedGroups != 3 {
		t.Fatal(r, e)
	}
	// First two marks 150,225 => group a +125; then +14.0625; then -29.8828125.
	if r.Contributions[0].Value != 125 || r.Contributions[1].Value != 14.0625 || r.Contributions[2].Value != -29.8828125 || math.Abs(r.Concentration.TopKPosShare-125/139.0625) > 1e-12 {
		t.Fatal(r)
	}
	p, x = t324WFixture(-.25, -.5)
	r, e = T324AuditTerminalWealth(p, x)
	if e != nil || r.Concentration == nil || r.Concentration.PosCount != 0 || !math.IsNaN(r.Concentration.TopKPosShare) || r.Concentration.NegCount != 2 {
		t.Fatal(r, e)
	}
	t324EpClose(t, r.TerminalWealth, 37.5)
	t324EpClose(t, r.ObservedMaxDrawdown, .625)
}
func TestT324WealthInsolvencyStops(t *testing.T) {
	for _, loss := range []float64{-1, -1.5} {
		p, x := t324WFixture(.25, loss, 10)
		r, e := T324AuditTerminalWealth(p, x)
		if e != nil || r.Status != "INSOLVENT_STOP" || r.FailureAt == nil || r.Applied != 2 || r.AfterFailure != 1 || len(r.EquityPath) != 3 || r.Steps[2].EquityAfter.Known || r.Concentration != nil {
			t.Fatal(r, e)
		}
		t324EpClose(t, r.TerminalWealth, 125*(1+loss))
		t324EpClose(t, r.ObservedMaxDrawdown, -loss)
	}
	p, x := t324WFixture(0, 2)
	x[0].Fee = t324WPtr(1)
	r, e := T324AuditTerminalWealth(p, x)
	if e != nil || r.Status != "INSOLVENT_STOP" || !r.TerminalWealth.Known || r.TerminalWealth.Value != 0 {
		t.Fatal(r, e)
	}
}
func TestT324WealthMissingAndPIT(t *testing.T) {
	p, x := t324WFixture(.5, .25, -.25)
	x[1].Fee = nil
	r, e := T324AuditTerminalWealth(p, x)
	if e != nil || r.Missing != 1 || r.Applied != 1 || r.TerminalWealth.Known || r.Concentration != nil || r.Steps[2].Status != "UNKNOWN_PRIOR_GAP" || !r.ObservedMaxDrawdown.Known {
		t.Fatal(r, e)
	}
	p.Cutoff = x[0].AvailableAt
	want, e := T324AuditTerminalWealth(p, x[:1])
	if e != nil {
		t.Fatal(e)
	}
	future := x[0]
	future.AvailableAt = p.Cutoff.Add(time.Second)
	future.Return = t324WPtr(math.NaN())
	future.PeriodID = "future"
	for _, rows := range [][]T324WealthRow{x, {future, x[0], x[1], x[2]}} {
		got, e := T324AuditTerminalWealth(p, rows)
		if e != nil || !reflect.DeepEqual(want, got) {
			t.Fatal(got, e)
		}
	}
	p, x = t324WFixture()
	r, e = T324AuditTerminalWealth(p, x)
	if e != nil || r.TerminalWealth.Known || r.Concentration != nil || r.Expected != 0 {
		t.Fatal(r, e)
	}
}
func TestT324WealthInvalidAndExtreme(t *testing.T) {
	for _, mut := range []func(*T324WealthPlan, []T324WealthRow){
		func(p *T324WealthPlan, x []T324WealthRow) { x[1] = x[0] },
		func(p *T324WealthPlan, x []T324WealthRow) { x[0].Return = t324WPtr(math.Inf(1)) },
		func(p *T324WealthPlan, x []T324WealthRow) { x[0].Fee = t324WPtr(-1) },
		func(p *T324WealthPlan, x []T324WealthRow) { x[0].DecisionAt = x[0].EventAt },
		func(p *T324WealthPlan, x []T324WealthRow) { x[0].AvailableAt = x[0].DecisionAt },
		func(p *T324WealthPlan, x []T324WealthRow) {
			p.Periods[1].StartAt = p.Periods[1].StartAt.Add(time.Second)
		},
	} {
		p, x := t324WFixture(.5, .25)
		mut(&p, x)
		if r, e := T324AuditTerminalWealth(p, x); e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
	p, x := t324WFixture(1)
	p.InitialEquity = math.MaxFloat64
	r, e := T324AuditTerminalWealth(p, x)
	if e != nil || r.TerminalWealth.Known || r.FailureAt != nil || r.Steps[0].Status != "UNKNOWN_UNREPRESENTABLE" {
		t.Fatal(r, e)
	}
	p, x = t324WFixture(-.75)
	p.InitialEquity = math.SmallestNonzeroFloat64
	r, e = T324AuditTerminalWealth(p, x)
	if e != nil || r.TerminalWealth.Known || r.FailureAt != nil || r.Steps[0].Status != "UNKNOWN_UNREPRESENTABLE" {
		t.Fatal(r, e)
	}
}
