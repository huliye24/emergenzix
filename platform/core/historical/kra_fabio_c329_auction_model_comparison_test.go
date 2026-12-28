package historical

import (
	"reflect"
	"strings"
	"testing"
)

func TestKRAFABIOC329LegacyUnknown(t *testing.T) {
	r := KRAFABIOC329CompareModels(nil)
	if len(r) != 5 {
		t.Fatal(r)
	}
	for _, x := range r {
		if x.Status != "UNKNOWN" {
			t.Fatal(r)
		}
	}
}
func KRAFABIOC329Fixture() (KRAFABIOC329Plan, []KRAFABIOC329Row, []KRAFABIOC329EquityPath) {
	p := KRAFABIOC329Plan{DatasetSHA: strings.Repeat("a", 64), WorldSHA: strings.Repeat("b", 64), Partition: "SYNTHETIC", MoneyUnit: "USD_MICRO", DataMode: "PRICE_ONLY", MissingPolicy: "NO_IMPUTATION", Start: 100, End: 200, Cutoff: 220, RiskBudget: 100, InitialEquity: 1000, FundingConvention: "FILL_OPEN_EXIT_CLOSED", MarkVersion: "synthetic-marks-v1", Scenarios: []string{"STRESS", "BASE"}, ModelVersions: [5]string{"i1", "l1", "f1", "p1", "n1"}, Opportunities: []KRAFABIOC329Opportunity{{"trend", "TREND", 110, 109, true}, {"range", "RANGE", 150, 149, true}}, FundingTimes: []int64{130}, EquityTimes: []int64{100, 140, 200}}
	var rows []KRAFABIOC329Row
	for _, s := range p.Scenarios {
		for mi, m := range KRAFABIOC329Models() {
			for _, o := range p.Opportunities {
				r := KRAFABIOC329Row{DatasetSHA: p.DatasetSHA, WorldSHA: p.WorldSHA, MoneyUnit: p.MoneyUnit, DataMode: p.DataMode, MissingPolicy: p.MissingPolicy, Scenario: s, Model: m, ModelVersion: p.ModelVersions[mi], OpportunityID: o.ID, DecisionAt: o.DecisionAt, ReceiptAt: o.DecisionAt, RiskBudget: p.RiskBudget, Intent: "ABSTAIN", Fill: "NONE"}
				if mi != 4 && o.ID == "trend" {
					r.Intent = "CANDIDATE"
					r.Fill = "FULL"
					r.RequestedQty = 10
					r.FilledQty = 10
					r.RiskUsed = 50
					r.FillAt = 111
					r.ExitAt = 140
					r.ReceiptAt = 141
					r.GrossKnown = true
					r.CostKnown = true
					r.TurnoverKnown = true
					r.Gross = int64(20 - mi*5)
					r.Fee = 2
					r.Spread = 1
					r.Slippage = 1
					r.FundingExpected = 1
					r.FundingObserved = 1
					r.Funding = 1
					r.Turnover = 100
					r.FundingCharges = []KRAFABIOC329Funding{{130, 131, 1}}
					if s == "STRESS" {
						if mi == 1 {
							r.Fill = "PARTIAL"
							r.FilledQty = 3
							r.FillAt = 125
							r.RiskUsed = 20
						}
						r.Spread = 30
					}
				}
				if mi == 2 && o.ID == "range" {
					r.Intent = "CANDIDATE"
					r.RequestedQty = 10
				}
				rows = append(rows, r)
			}
		}
	}
	paths := []KRAFABIOC329EquityPath{{WorldSHA: p.WorldSHA, Scenario: "BASE", Model: "IVB", DatasetSHA: p.DatasetSHA, MoneyUnit: p.MoneyUnit, ModelVersion: p.ModelVersions[0], MarkVersion: p.MarkVersion, MarkReceiptSHA: strings.Repeat("c", 64), MarkVerified: true, Complete: true, Points: []KRAFABIOC329EquityPoint{{100, 100, 1000}, {140, 141, 990}, {200, 200, 1015}}}}
	return p, rows, paths
}
func TestKRAFABIOC329MatchedCostsAndFailure(t *testing.T) {
	p, a, paths := KRAFABIOC329Fixture()
	r, e := KRAFABIOC329Audit(p, a, paths)
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || r.ExpectedRows != 20 || r.ObservedRows != 20 || len(r.Groups) != 10 || len(r.Paired) != 12 || len(r.Stress) != 5 || r.ExecutableLiquidity != "HOLD" {
		t.Fatal(r, e)
	}
	for _, g := range r.Groups {
		if g.Scenario == "BASE" && g.Model == "IVB" {
			x := g.Result
			if x.NetMicros != 15 || x.NetKnown != 2 || x.Full != 1 || x.Unfilled != 1 || x.DrawdownFraction != "1/100" || x.FundingMicros != 1 || x.DelayKnown != 1 || x.TotalHoldMillis != 29 || x.ProfitLossRatio != "" {
				t.Fatal(x)
			}
		}
		if g.Scenario == "STRESS" && g.Model == "IVB" && g.Result.NetMicros != -14 {
			t.Fatal(g)
		}
	}
	for _, d := range r.Stress {
		if d.Model == "IVB" && (d.Paired != 2 || d.DifferenceMicros != -29) {
			t.Fatal(d)
		}
	}
	reversed := append([]KRAFABIOC329Row(nil), a...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	r2, e := KRAFABIOC329Audit(p, reversed, paths)
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatal(r2, e)
	}
}
func TestKRAFABIOC329MissingAndUnknownCosts(t *testing.T) {
	p, a, _ := KRAFABIOC329Fixture()
	r, e := KRAFABIOC329Audit(p, a[:len(a)-1], nil)
	if e != nil || r.Status != "UNKNOWN" || r.MissingRows != 1 || r.Groups != nil {
		t.Fatal(r, e)
	}
	for i := range a {
		if a[i].Scenario == "BASE" && a[i].Model == "IVB" && a[i].Fill == "FULL" {
			a[i].CostKnown = false
			a[i].Fee = 0
			a[i].Spread = 0
			a[i].Slippage = 0
			a[i].Funding = 0
			a[i].FundingObserved = 0
			a[i].FundingCharges = nil
		}
	}
	r, e = KRAFABIOC329Audit(p, a, nil)
	if e != nil || r.Status != "UNKNOWN" {
		t.Fatal(r, e)
	}
	for _, g := range r.Groups {
		if g.Scenario == "BASE" && g.Model == "IVB" && (g.Result.NetKnown != 1 || g.Result.Status != "UNKNOWN" || g.Result.DrawdownFraction != "") {
			t.Fatal(g)
		}
	}
}
func TestKRAFABIOC329InvalidAndFunding(t *testing.T) {
	p, a, paths := KRAFABIOC329Fixture()
	for _, f := range []func([]KRAFABIOC329Row){func(x []KRAFABIOC329Row) { x[0].MoneyUnit = "BTC" }, func(x []KRAFABIOC329Row) { x[0].WorldSHA = "bad" }, func(x []KRAFABIOC329Row) { x[0].RiskBudget++ }, func(x []KRAFABIOC329Row) { x[0].FundingExpected = 0 }, func(x []KRAFABIOC329Row) { x[0].FundingCharges = []KRAFABIOC329Funding{{131, 132, 1}} }, func(x []KRAFABIOC329Row) { x[0].ReceiptAt = 110 }, func(x []KRAFABIOC329Row) { x[1] = x[0] }} {
		b := append([]KRAFABIOC329Row(nil), a...)
		f(b)
		r, e := KRAFABIOC329Audit(p, b, nil)
		if e == nil || r.Status != "INVALID" || r.Groups != nil {
			t.Fatal(r, e)
		}
	}
	paths[0].Points[2].Equity++
	r, e := KRAFABIOC329Audit(p, a, paths)
	if e == nil || r.Groups != nil {
		t.Fatal(r, e)
	}
}

func TestKRAFABIOC329NoTradeEquityAndMarks(t *testing.T) {
	p, a, paths := KRAFABIOC329Fixture()
	x := paths[0]
	x.Model = "NO_TRADE"
	x.ModelVersion = p.ModelVersions[4]
	x.Points = []KRAFABIOC329EquityPoint{{100, 100, 1000}, {140, 140, 0}, {200, 200, 1000}}
	if r, e := KRAFABIOC329Audit(p, a, []KRAFABIOC329EquityPath{x}); e == nil {
		t.Fatal("invented no-trade drawdown", r)
	}
	paths[0].MarkVerified = false
	paths[0].MarkReceiptSHA = ""
	r, e := KRAFABIOC329Audit(p, a, paths)
	if e != nil {
		t.Fatal(e)
	}
	for _, g := range r.Groups {
		if g.Scenario == "BASE" && g.Model == "IVB" && g.Result.DrawdownFraction != "" {
			t.Fatal("unverified marks", g)
		}
	}
}

func TestKRAFABIOC329FundingBoundaryAndMarkIdentity(t *testing.T) {
	p, a, paths := KRAFABIOC329Fixture()
	p.FundingTimes = []int64{111, 130, 140}
	for i := range a {
		r := &a[i]
		if r.Fill != "NONE" {
			r.FundingExpected = 2
			r.FundingObserved = 2
			r.FundingCharges = append(r.FundingCharges, KRAFABIOC329Funding{140, 141, 0})
		}
	}
	if _, e := KRAFABIOC329Audit(p, a, paths); e != nil {
		t.Fatal("fill excluded and exit included", e)
	}
	p.FundingConvention = "UNKNOWN"
	if _, e := KRAFABIOC329Audit(p, a, nil); e == nil {
		t.Fatal("ambiguous settlement convention accepted")
	}
	p.FundingConvention = "FILL_OPEN_EXIT_CLOSED"
	paths[0].DatasetSHA = strings.Repeat("d", 64)
	if _, e := KRAFABIOC329Audit(p, a, paths); e == nil {
		t.Fatal("mismatched equity mark identity")
	}
}

func TestKRAFABIOC329DrawdownStatus(t *testing.T) {
	p, a, paths := KRAFABIOC329Fixture()
	for _, unverified := range []bool{false, true} {
		ps := []KRAFABIOC329EquityPath(nil)
		if unverified {
			x := paths[0]
			x.MarkVerified = false
			x.MarkReceiptSHA = ""
			ps = []KRAFABIOC329EquityPath{x}
		}
		r, e := KRAFABIOC329Audit(p, a, ps)
		if e != nil {
			t.Fatal(e)
		}
		for _, g := range r.Groups {
			if g.Result.NetKnown != g.Result.Expected || g.Result.Status == "OK" || g.Result.DrawdownStatus != "UNKNOWN" || g.Result.MaxDrawdown != -1 || g.Result.DrawdownFraction != "" {
				t.Fatal("unknown drawdown masquerades as zero", g)
			}
		}
	}
	r, e := KRAFABIOC329Audit(p, a, paths)
	if e != nil {
		t.Fatal(e)
	}
	for _, g := range r.Groups {
		if g.Scenario == "BASE" && g.Model == "IVB" && (g.Result.DrawdownStatus != "SYNTHETIC_MARKS_ATTESTED" || g.Result.MaxDrawdown != 0.01 || g.Result.DrawdownFraction != "1/100" || g.Result.Status != "OK") {
			t.Fatal(g)
		}
	}
	x := paths[0]
	x.Model = "NO_TRADE"
	x.ModelVersion = p.ModelVersions[4]
	x.Points = []KRAFABIOC329EquityPoint{{100, 100, 1000}, {140, 141, 1000}, {200, 200, 1000}}
	r, e = KRAFABIOC329Audit(p, a, []KRAFABIOC329EquityPath{x})
	if e != nil {
		t.Fatal(e)
	}
	for _, g := range r.Groups {
		if g.Scenario == "BASE" && g.Model == "NO_TRADE" && (g.Result.DrawdownStatus != "SYNTHETIC_MARKS_ATTESTED" || g.Result.MaxDrawdown != 0 || g.Result.DrawdownFraction != "0" || g.Result.Status != "OK") {
			t.Fatal(g)
		}
	}
	for _, g := range KRAFABIOC329CompareModels(nil) {
		if g.DrawdownStatus != "UNKNOWN" || g.MaxDrawdown != -1 {
			t.Fatal(g)
		}
	}
}
