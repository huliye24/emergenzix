package historical

import (
	"math"
	"reflect"
	"strings"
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
	t324WBindFixture(p, rows)
	return p, rows
}
func t324WBindFixture(p T324WealthPlan, rows []T324WealthRow) {
	sha, e := T324WealthDesignSHA256(p)
	if e != nil {
		panic(e)
	}
	for i := range rows {
		rows[i].PlanSHA256 = sha
	}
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
	netPlan, netRows := t324WFixture(0, .25, -.2)
	netPlan.ReturnBasis = T324WealthNet
	netRows[0].Fee, netRows[0].Slippage, netRows[0].Funding, netRows[0].Borrow = x[0].Fee, x[0].Slippage, x[0].Funding, x[0].Borrow
	t324WBindFixture(netPlan, netRows)
	got, e := T324AuditTerminalWealth(netPlan, netRows)
	if e != nil || !reflect.DeepEqual(got.EquityPath, r.EquityPath) {
		t.Fatal("double deduction", got, e)
	}
}
func TestT324WealthConcentrationAndLoss(t *testing.T) {
	p, x := t324WFixture(.5, .5, .0625, -.125)
	p.Periods[1].ContributionGroup = "a"
	t324WBindFixture(p, x)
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
	future.PlanSHA256 = "invalid future receipt"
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
	t324WBindFixture(p, x)
	r, e := T324AuditTerminalWealth(p, x)
	if e != nil || r.TerminalWealth.Known || r.FailureAt != nil || r.Steps[0].Status != "UNKNOWN_UNREPRESENTABLE" {
		t.Fatal(r, e)
	}
	p, x = t324WFixture(-.75)
	p.InitialEquity = math.SmallestNonzeroFloat64
	t324WBindFixture(p, x)
	r, e = T324AuditTerminalWealth(p, x)
	if e != nil || r.TerminalWealth.Known || r.FailureAt != nil || r.Steps[0].Status != "UNKNOWN_UNREPRESENTABLE" {
		t.Fatal(r, e)
	}
}

func TestT324WealthFrozenDesignCrossBinding(t *testing.T) {
	p, x := t324WFixture(.25, .25, -.2)
	sha, e := T324WealthDesignSHA256(p)
	if e != nil || len(sha) != 64 || sha != x[0].PlanSHA256 {
		t.Fatal(sha, e)
	}
	cutoff := p
	cutoff.Cutoff = p.Cutoff.Add(time.Hour)
	otherSHA, e := T324WealthDesignSHA256(cutoff)
	if e != nil || otherSHA != sha {
		t.Fatal("as-of cutoff altered frozen design", otherSHA, e)
	}
	r, e := T324AuditTerminalWealth(p, x)
	if e != nil || r.PlanSHA256 != sha {
		t.Fatal(r, e)
	}
	for _, digest := range []string{"", "not-a-digest"} {
		bad := append([]T324WealthRow(nil), x...)
		bad[0].PlanSHA256 = digest
		if r, e := T324AuditTerminalWealth(p, bad); e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
	x[0].Fee = t324WPtr(.125)
	for _, mutate := range []struct {
		name string
		fn   func(*T324WealthPlan)
	}{
		{"basis", func(p *T324WealthPlan) { p.ReturnBasis = T324WealthNet }},
		{"capital", func(p *T324WealthPlan) { p.InitialEquity = 200 }},
		{"money", func(p *T324WealthPlan) { p.MoneyUnit = "OTHER" }},
		{"risk", func(p *T324WealthPlan) { p.ExternalRiskContractID = "other.constraints" }},
		{"group", func(p *T324WealthPlan) { p.Periods[1].ContributionGroup = "a" }},
		{"k", func(p *T324WealthPlan) { p.TopK = 2 }},
		{"freeze", func(p *T324WealthPlan) { p.FrozenAt = p.FrozenAt.Add(-time.Second) }},
		{"roster", func(p *T324WealthPlan) {
			p.Periods = append(p.Periods, T324WealthPeriod{ID: "d", ContributionGroup: "d", StartAt: p.Periods[2].EndAt, EndAt: p.Periods[2].EndAt.Add(time.Hour)})
		}},
	} {
		t.Run(mutate.name, func(t *testing.T) {
			other := p
			other.Periods = append([]T324WealthPeriod(nil), p.Periods...)
			mutate.fn(&other)
			if r, e := T324AuditTerminalWealth(other, x); e == nil || r.Status != "INVALID" {
				t.Fatal("same ID old receipt admitted under changed frozen design", r, e)
			}
		})
	}
}

func TestT324WealthNearRuinRoundedNetUnknown(t *testing.T) {
	for _, funding := range []float64{-math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat64} {
		p, x := t324WFixture(-1, .5)
		x[0].Funding = t324WPtr(funding)
		r, e := T324AuditTerminalWealth(p, x)
		if e != nil || r.TerminalWealth.Known || r.FailureAt != nil || r.Applied != 0 || r.Steps[0].NetReturn.Known || r.Steps[0].Status != "UNKNOWN_UNREPRESENTABLE" || !r.Steps[0].Funding.Known || r.Steps[1].Status != "UNKNOWN_PRIOR_GAP" {
			t.Fatal("rounded rate contradicts exact survival", r, e)
		}
	}
}

func TestT324WealthDesignHashRejectsMalformedAndOversize(t *testing.T) {
	p, _ := t324WFixture(.1, .2)
	huge := strings.Repeat("x", 129)
	for _, test := range []struct {
		name   string
		mutate func(*T324WealthPlan)
	}{
		{"schema", func(p *T324WealthPlan) { p.Schema = huge }},
		{"id", func(p *T324WealthPlan) { p.ID = huge }},
		{"basis", func(p *T324WealthPlan) { p.ReturnBasis = "unsupported" }},
		{"currency", func(p *T324WealthPlan) { p.MoneyUnit = "bad\x00unit" }},
		{"risk", func(p *T324WealthPlan) { p.ExternalRiskContractID = huge }},
		{"period_id", func(p *T324WealthPlan) { p.Periods[0].ID = huge }},
		{"group", func(p *T324WealthPlan) { p.Periods[0].ContributionGroup = huge }},
		{"duplicate", func(p *T324WealthPlan) { p.Periods[1].ID = p.Periods[0].ID }},
		{"gap", func(p *T324WealthPlan) { p.Periods[1].StartAt = p.Periods[1].StartAt.Add(time.Second) }},
		{"top_k", func(p *T324WealthPlan) { p.TopK = 3 }},
		{"oversize_roster", func(p *T324WealthPlan) { p.Periods = make([]T324WealthPeriod, T324WealthMaxPeriods+1) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			other := p
			other.Periods = append([]T324WealthPeriod(nil), p.Periods...)
			test.mutate(&other)
			if sha, err := T324WealthDesignSHA256(other); err == nil || sha != "" {
				t.Fatal("malformed frozen design hashed", sha, err)
			}
			if r, e := T324AuditTerminalWealth(other, nil); e == nil || r.Status != "INVALID" {
				t.Fatal("audit disagrees", r, e)
			}
		})
	}
	sha, e := T324WealthDesignSHA256(p)
	if e != nil || len(sha) != 64 {
		t.Fatal(sha, e)
	}
	p.Cutoff = time.Time{} // no evaluation boundary is required to hash a frozen design
	got, e := T324WealthDesignSHA256(p)
	if e != nil || got != sha {
		t.Fatal("as-of leaked into canonical design", got, e)
	}
	if r, e := T324AuditTerminalWealth(p, nil); e == nil || r.Status != "INVALID" {
		t.Fatal("audit needs actual as-of", r, e)
	}
}
