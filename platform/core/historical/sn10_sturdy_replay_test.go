package historical

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func sn10AlmostEqual(a, b, eps float64) bool { return math.Abs(a-b) <= eps }
func sn10Check(t *testing.T, v, w float64) {
	t.Helper()
	if !sn10AlmostEqual(v, w, 1e-12*math.Max(1, math.Abs(w))) {
		t.Fatalf("got %.17g want %.17g", v, w)
	}
}
func TestSN10RedCost(t *testing.T) {
	r, e := ReplaySturdyAllocation(map[string]float64{"A": 1}, 1000, [][]float64{{0.10}}, []string{"A"}, 100)
	if e != nil || math.Abs(r.CandidateCumReturn-0.089) > 1e-12 {
		t.Fatalf("cost result=%+v err=%v", r, e)
	}
}
func sn10Fixture() SN10ReplayConfig {
	return SN10ReplayConfig{
		LogicalExperimentKey: strings.Repeat("a", 64), Assets: []string{"B", "A"}, InitialEquity: 1000, SideCostBps: 100, EvaluationCutoffUTC: 31,
		Periods: []SN10ReplayPeriod{
			{StartUTC: 1, EndUTC: 11, ReturnAvailableAtUTC: 11, Returns: map[string]float64{"A": 1, "B": 0}, CashReturnKnown: true, CashReturn: 0, Rebalance: true, TargetAvailableAtUTC: 1, TargetWeights: map[string]float64{"A": 0.5, "B": 0}, TargetCashWeight: 0.5},
			{StartUTC: 11, EndUTC: 21, ReturnAvailableAtUTC: 21, Returns: map[string]float64{"A": 0, "B": 0}, CashReturnKnown: true, CashReturn: 0},
			{StartUTC: 21, EndUTC: 31, ReturnAvailableAtUTC: 31, Returns: map[string]float64{"A": 0, "B": 0}, CashReturnKnown: true, CashReturn: 0, Rebalance: true, TargetAvailableAtUTC: 21, TargetWeights: map[string]float64{"A": 0, "B": 0}, TargetCashWeight: 1},
		}}
}
func TestSN10DriftTurnoverCash(t *testing.T) {
	p := sn10Fixture()
	r, e := ReplaySturdyAllocationV2(p)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(r.Assets, []string{"A", "B"}) || r.PeriodCount != 3 {
		t.Fatal("identity")
	}
	s := r.Candidate.Steps
	// Starting cash -> 50% A is half-L1 turnover .5; post-cost 995,
	// then A doubles while cash unchanged: weights drift to 2/3 and 1/3.
	sn10Check(t, s[0].Turnover, .5)
	sn10Check(t, s[0].Cost, 5)
	sn10Check(t, s[0].GrossReturn, .5)
	sn10Check(t, s[0].EquityAfter, 1492.5)
	sn10Check(t, s[0].NetReturn, .4925)
	sn10Check(t, s[0].AfterWeights[0], 2.0/3)
	sn10Check(t, s[0].AfterWeights[2], 1.0/3)
	// No rebalance, drift not mistaken for target or a trade.
	if s[1].TargetWeights != nil || s[1].Rebalanced {
		t.Fatal("phantom target")
	}
	sn10Check(t, s[1].Turnover, 0)
	sn10Check(t, s[1].Cost, 0)
	sn10Check(t, s[1].BeforeWeights[0], 2.0/3)
	// Cash-inclusive exit from drifted holdings, not from prior target.
	sn10Check(t, s[2].Turnover, 2.0/3)
	sn10Check(t, s[2].Cost, 9.95)
	sn10Check(t, s[2].EquityAfter, 1482.55)
	sn10Check(t, r.Candidate.EquityPath[0], 1000)
	sn10Check(t, r.Candidate.CumulativeReturn, .48255)
	sn10Check(t, r.Cash.CumulativeReturn, 0)
	// Equal comparison same rebalance times, capital, data and costs.
	sn10Check(t, r.Equal.Steps[0].Turnover, 1)
	sn10Check(t, r.Equal.Steps[0].Cost, 10)
	sn10Check(t, r.Equal.Steps[1].Turnover, 0)
	sn10Check(t, r.Equal.Steps[2].Turnover, 1.0/6)
	sn10Check(t, r.BaselineDiff, r.Candidate.CumulativeReturn-r.Equal.CumulativeReturn)
	if r.Candidate.Steps[2].AfterWeights[2] != 1 {
		t.Fatal("not cash")
	}
}
func TestSN10CostReversesGrossAdvantage(t *testing.T) {
	p := sn10Fixture()
	p.Periods = p.Periods[:1]
	p.Periods[0].Returns = map[string]float64{"A": .005, "B": 0}
	p.Periods[0].TargetWeights = map[string]float64{"A": 1, "B": 0}
	p.Periods[0].TargetCashWeight = 0
	// Compare cash baseline. With no cost, positive gross; 100bp cost
	// on full initial funding reverses that gain, not just a display field.
	p.SideCostBps = 0
	a, e := ReplaySturdyAllocationV2(p)
	if e != nil {
		t.Fatal(e)
	}
	p.SideCostBps = 100
	b, e := ReplaySturdyAllocationV2(p)
	if e != nil {
		t.Fatal(e)
	}
	if !(a.Candidate.CumulativeReturn > a.Cash.CumulativeReturn && b.Candidate.CumulativeReturn < b.Cash.CumulativeReturn) {
		t.Fatal("cost ignored")
	}
	sn10Check(t, b.Candidate.Steps[0].GrossReturn, .005)
	sn10Check(t, b.Candidate.Steps[0].Cost, 10)
}
func TestSN10CashExplicitAndFullSwitch(t *testing.T) {
	p := sn10Fixture()
	p.SideCostBps = 50
	p.Periods[0].TargetWeights = map[string]float64{"A": 1, "B": 0}
	p.Periods[0].TargetCashWeight = 0
	p.Periods[1].Rebalance = true
	p.Periods[1].TargetAvailableAtUTC = 11
	p.Periods[1].TargetWeights = map[string]float64{"A": 0, "B": 1}
	p.Periods[1].CashReturn = .02
	r, e := ReplaySturdyAllocationV2(p)
	if e != nil {
		t.Fatal(e)
	}
	sn10Check(t, r.Candidate.Steps[1].Turnover, 1)
	sn10Check(t, r.Cash.Steps[1].GrossReturn, .02)
	sn10Check(t, r.Cash.CumulativeReturn, .02)
	sn10Check(t, MinusHalfCost([]float64{0, 0, 1}, []float64{.5, 0, .5}, 1000, 100), 5)
	if !math.IsNaN(MinusHalfCost([]float64{1}, []float64{1}, 100, 0)) {
		t.Fatal("incomplete vectors accepted")
	}
}
func TestSN10LegacyCashAndWeights(t *testing.T) {
	r, e := ReplaySturdyAllocation(map[string]float64{"A": .6, "B": .4}, 1000, [][]float64{{.1, .2}}, []string{"A", "B"}, 0)
	if e != nil {
		t.Fatal(e)
	}
	sn10Check(t, r.CandidatePeriodReturns[0], .14)
	sn10Check(t, r.EqualPeriodReturns[0], .15)
	sn10Check(t, r.Detailed.Candidate.EquityPath[1], 1140)
	r, e = ReplaySturdyAllocation(map[string]float64{"A": .5}, 1000, [][]float64{{1}}, []string{"A"}, 0)
	if e != nil {
		t.Fatal(e)
	}
	sn10Check(t, r.CandidateCumReturn, .5)
	r, e = ReplaySturdyAllocation(map[string]float64{"A": .5}, 2000, [][]float64{{1}}, []string{"A"}, 0)
	if e != nil {
		t.Fatal(e)
	}
	sn10Check(t, r.Detailed.Candidate.EquityPath[1], 3000)
	for _, w := range []float64{1.1, -1, math.NaN(), math.Inf(1)} {
		if _, e = ReplaySturdyAllocation(map[string]float64{"A": w}, 1000, [][]float64{{.1}}, []string{"A"}, 0); e == nil {
			t.Fatal("invalid weight accepted")
		}
	}
	if _, e = ReplaySturdyAllocation(map[string]float64{"A": 1}, 0, [][]float64{{.1}}, []string{"A"}, 0); e == nil {
		t.Fatal("zero equity")
	}
}
func TestSN10ReplayInvalid(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*SN10ReplayConfig)
	}{
		{"nonfinite", func(p *SN10ReplayConfig) { p.Periods[0].Returns["A"] = math.Inf(1) }},
		{"nan target", func(p *SN10ReplayConfig) { p.Periods[0].TargetWeights["A"] = math.NaN() }},
		{"missing pool", func(p *SN10ReplayConfig) { delete(p.Periods[0].Returns, "A") }},
		{"different pool", func(p *SN10ReplayConfig) { delete(p.Periods[0].Returns, "A"); p.Periods[0].Returns["X"] = 0 }},
		{"duplicate asset", func(p *SN10ReplayConfig) { p.Assets = []string{"A", "A"} }},
		{"duplicate period", func(p *SN10ReplayConfig) { p.Periods[1] = p.Periods[0] }},
		{"gap", func(p *SN10ReplayConfig) { p.Periods[1].StartUTC++ }},
		{"out of order", func(p *SN10ReplayConfig) { p.Periods[0], p.Periods[1] = p.Periods[1], p.Periods[0] }},
		{"past result", func(p *SN10ReplayConfig) { p.Periods[0].ReturnAvailableAtUTC = 10 }},
		{"late outcome", func(p *SN10ReplayConfig) { p.Periods[2].ReturnAvailableAtUTC = 32 }},
		{"late target", func(p *SN10ReplayConfig) { p.Periods[0].TargetAvailableAtUTC = 2 }},
		{"cash unknown", func(p *SN10ReplayConfig) { p.Periods[0].CashReturnKnown = false }},
		{"negative beyond total loss", func(p *SN10ReplayConfig) { p.Periods[0].Returns["A"] = -1.1 }},
		{"overweight", func(p *SN10ReplayConfig) { p.Periods[0].TargetWeights["A"] = .75 }},
		{"zero equity", func(p *SN10ReplayConfig) { p.InitialEquity = 0 }},
		{"negative equity", func(p *SN10ReplayConfig) { p.InitialEquity = -1 }},
		{"zero candidate growth", func(p *SN10ReplayConfig) {
			p.Periods[0].TargetWeights = map[string]float64{"A": 1, "B": 0}
			p.Periods[0].TargetCashWeight = 0
			p.Periods[0].Returns["A"] = -1
		}},
		{"cost exhausts equal", func(p *SN10ReplayConfig) { p.SideCostBps = 10000 }},
		{"phantom target", func(p *SN10ReplayConfig) { p.Periods[1].TargetCashWeight = 1 }},
		{"no experiment key", func(p *SN10ReplayConfig) { p.LogicalExperimentKey = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := sn10Fixture()
			tc.edit(&p)
			r, e := ReplaySturdyAllocationV2(p)
			if e == nil || !reflect.DeepEqual(r, SN10ReplayResult{}) {
				t.Fatalf("invalid accepted %+v %v", r, e)
			}
		})
	}
}
func TestSN10DeterminismOwnership(t *testing.T) {
	p := sn10Fixture()
	a, e := ReplaySturdyAllocationV2(p)
	if e != nil {
		t.Fatal(e)
	}
	p.Assets[0], p.Assets[1] = p.Assets[1], p.Assets[0]
	b, e := ReplaySturdyAllocationV2(p)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("order changes result")
	}
	p.Periods[0].TargetWeights["A"] = 0
	if a.Candidate.Steps[0].TargetWeights[0] != .5 {
		t.Fatal("caller alias")
	}
	a.Candidate.Steps[0].AfterWeights[0] = 99
	if b.Candidate.Steps[0].AfterWeights[0] == 99 || a.Candidate.Steps[1].BeforeWeights[0] == 99 {
		t.Fatal("result aliases state")
	}
}

func TestSN10NoPhantomTrade(t *testing.T) {
	names := []string{"a", "b", "c", "d", "e", "f", "g"}
	m := map[string]float64{}
	for _, id := range names {
		m[id] = 1.0 / 7
	}
	r, e := ReplaySturdyAllocation(m, 1000, [][]float64{{0, 0, 0, 0, 0, 0, 0}, {.01, .01, .01, .01, .01, .01, .01}, {0, 0, 0, 0, 0, 0, 0}}, names, 100)
	if e != nil {
		t.Fatal(e)
	}
	for i := 1; i < 3; i++ {
		if r.Detailed.Candidate.Steps[i].Turnover != 0 || r.Detailed.Equal.Steps[i].Turnover != 0 {
			t.Fatalf("phantom turnover at %d", i)
		}
	}
}

func TestSN10NonrepresentablePositiveFrictionOrDrift(t *testing.T) {
	s := math.SmallestNonzeroFloat64
	for _, tc := range []struct {
		name string
		edit func(*SN10ReplayConfig)
	}{
		{"positive holding growth underflow", func(p *SN10ReplayConfig) {
			p.SideCostBps = 0
			p.Periods[0].TargetWeights = map[string]float64{"A": 2 * s, "B": 0}
			p.Periods[0].TargetCashWeight = 1
			p.Periods[0].Returns = map[string]float64{"A": -.75, "B": 0}
		}},
		{"positive normalized drift underflow", func(p *SN10ReplayConfig) {
			p.SideCostBps = 0
			p.Periods[0].TargetWeights = map[string]float64{"A": 2 * s, "B": .5}
			p.Periods[0].TargetCashWeight = .5
			p.Periods[0].Returns = map[string]float64{"A": -.5, "B": 15}
		}},
		{"positive half turnover underflow", func(p *SN10ReplayConfig) {
			p.SideCostBps = 100
			p.Periods[0].TargetWeights = map[string]float64{"A": s, "B": 0}
			p.Periods[0].TargetCashWeight = 1
			p.Periods[0].Returns = map[string]float64{"A": 0, "B": 0}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := sn10Fixture()
			p.Periods = p.Periods[:1]
			tc.edit(&p)
			r, e := ReplaySturdyAllocationV2(p)
			if e == nil || !reflect.DeepEqual(r, SN10ReplayResult{}) {
				t.Fatal("nonrepresentable positive result silently accepted")
			}
		})
	}
	if !math.IsNaN(MinusHalfCost([]float64{1, 0}, []float64{0, 1}, s, 1)) {
		t.Fatal("helper silently rounded positive fee to zero")
	}
}

func TestSN10ModeledCostDrawdown(t *testing.T) {
	p := sn10Fixture()
	p.Periods = p.Periods[:1]
	p.SideCostBps = 1000
	p.Periods[0].TargetWeights = map[string]float64{"A": 1, "B": 0}
	p.Periods[0].TargetCashWeight = 0
	p.Periods[0].Returns = map[string]float64{"A": .20, "B": 0}
	r, e := ReplaySturdyAllocationV2(p)
	if e != nil {
		t.Fatal(e)
	}
	sn10Check(t, r.Candidate.Steps[0].EquityAfterCost, 900)
	sn10Check(t, r.Candidate.Steps[0].EquityAfter, 1080)
	sn10Check(t, r.Candidate.MaxDrawdown, .10)
}
func TestSN10RebalanceUsesAvailableMarksOnly(t *testing.T) {
	p := sn10Fixture()
	p.Periods[0].ReturnAvailableAtUTC = 22
	r, e := ReplaySturdyAllocationV2(p)
	if e == nil || !reflect.DeepEqual(r, SN10ReplayResult{}) {
		t.Fatal("later rebalance used an unavailable prior mark")
	}
	p = sn10Fixture()
	p.Periods[0].ReturnAvailableAtUTC = 20
	// First return is late at the no-trade interval, but known at next decision.
	// Retrospective no-trade drift can be computed; no rebalance used that mark.
	if _, e := ReplaySturdyAllocationV2(p); e != nil {
		t.Fatalf("no-trade interval rejected: %v", e)
	}
}
