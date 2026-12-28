package strategy

import (
	"reflect"
	"testing"
)

func c180Fixture() (C180Plan, []C180Observation) {
	id := C180Identity{"SYNTHETIC_HOLDOUT", "fixture", "v1", "BTC", "venue", "source", "PRICE_TICKS", "FIXED_NOTIONAL_BP", "cost-v1", "strategy-v1", "benchmark-v1"}
	p := C180Plan{id, 0, 10, 10, 10, 71, 500, 6, 3}
	rows := []C180Observation{}
	profits := []int64{100, -20, -10, -50, -40, -20}
	for i, g := range profits {
		start := int64(i+1) * 10
		prices := []int64{100, 110, 99, 99, 110, 99, 99}
		s := C180Outcome{start + 10, "FILLED", true, g + 5, 2, 1, 2}
		b := C180Outcome{start + 10, "FILLED", true, 10, 1, 0, 1}
		rows = append(rows, C180Observation{id, start, start - 10, start, start, prices[i], prices[i+1], s, b})
	}
	return p, rows
}
func TestC180PairedRegimePhases(t *testing.T) {
	p, r := c180Fixture()
	before := append([]C180Observation(nil), r...)
	q, e := EvaluateC180(p, r)
	if e != nil || q.ActualVerified || q.RegimeKnown != 6 || q.Paired != 6 || q.EarlyOnlyBull != "SUPPORTED_DESCRIPTIVE_ONLY" || q.Groups[0].Strategy.NetSumBP != 100 || q.Groups[0].Benchmark.NetSumBP != 8 || *q.Groups[0].PairedExcessSumBP != 92 || q.Groups[1].Strategy.NetSumBP != -20 || q.Groups[1].Strategy.MaxDrawdownBP != 20 || q.Groups[4].Strategy.NetSumBP != -50 || q.Groups[4].Strategy.WorstPeriodBP != -50 || q.Decay[0].Status != "LOWER_LATE_SYNTHETIC" || *q.Decay[0].StrategyMeanDeltaBP != -150 || *q.Decay[0].ExcessMeanDeltaBP != -150 || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	r[0], r[5] = r[5], r[0]
	q2, e := EvaluateC180(p, r)
	if e != nil || !reflect.DeepEqual(q, q2) {
		t.Fatal(q2, e)
	}
}
func TestC180UnknownRegimeAndOutcome(t *testing.T) {
	p, r := c180Fixture()
	r[1].RegimeAvailableAt = 21
	r[1].PastPrice = -1
	r[2].Strategy.AvailableAt = 72
	r[2].Strategy.GrossBP = 1 << 62
	q, e := EvaluateC180(p, r)
	if e != nil || q.RegimeLate != 1 || q.StrategyMissing != 1 || q.EarlyOnlyBull != "UNKNOWN" || q.Groups[0].Strategy != nil || q.Groups[2].Strategy != nil {
		t.Fatal(q, e)
	}
	p, r = c180Fixture()
	r[0].Strategy = C180Outcome{AvailableAt: 20, Status: "FAILED"}
	q, e = EvaluateC180(p, r)
	if e != nil || q.Groups[0].StrategyFailures != 1 || q.Groups[0].Strategy != nil || q.EarlyOnlyBull != "UNKNOWN" {
		t.Fatal(q, e)
	}
	p, r = c180Fixture()
	r[0].Strategy = C180Outcome{AvailableAt: 20, Status: "NO_FILL", Known: true}
	q, e = EvaluateC180(p, r)
	if e != nil || q.Groups[0].StrategyNoFill != 1 || q.Groups[0].Strategy.NetSumBP != 0 {
		t.Fatal(q, e)
	}
}
func TestC180ReferenceThresholdAndCutoff(t *testing.T) {
	for v := int64(90); v <= 110; v++ {
		p, r := c180Fixture()
		r[0].CurrentPrice = v
		r[1].PastPrice = v
		q, e := EvaluateC180(p, r)
		want := "RANGE"
		if v >= 105 {
			want = "BULL"
		} else if v <= 95 {
			want = "BEAR"
		}
		if e != nil || q.Rows[0].Regime != want {
			t.Fatal(v, q, e)
		}
	}
	p, r := c180Fixture()
	r[0].Strategy.AvailableAt = 72
	q, e := EvaluateC180(p, r)
	r[0].Strategy = C180Outcome{}
	other, e2 := EvaluateC180(p, r)
	if e != nil || e2 != nil || !reflect.DeepEqual(q, other) {
		t.Fatal(q, e, e2)
	}
}
func TestC180InvalidBindings(t *testing.T) {
	for _, mut := range []func(*C180Plan, []C180Observation){
		func(p *C180Plan, r []C180Observation) { p.FrozenAt = 11 },
		func(p *C180Plan, r []C180Observation) { r[0].Identity.CostPolicy = "other" },
		func(p *C180Plan, r []C180Observation) { r[0].RegimeFrom = 1 },
		func(p *C180Plan, r []C180Observation) { r[0].RegimeAvailableAt = 9 },
		func(p *C180Plan, r []C180Observation) { r[0].CurrentPrice = 0 },
		func(p *C180Plan, r []C180Observation) { r[0].Strategy.AvailableAt = 19 },
		func(p *C180Plan, r []C180Observation) { r[0].Strategy.FeeBP = -1 },
		func(p *C180Plan, r []C180Observation) { r[0].Strategy.Status = "FLAT" },
		func(p *C180Plan, r []C180Observation) { r[1] = r[0] },
	} {
		p, r := c180Fixture()
		mut(&p, r)
		q, e := EvaluateC180(p, r)
		if e == nil || len(q.Rows) > 0 {
			t.Fatal(q, e)
		}
	}
}

func TestC180SharedEndpointIdentity(t *testing.T) {
	p, r := c180Fixture()
	// Each preceding end is the same market datum as the next start.
	r[1].PastPrice = r[0].CurrentPrice
	r[2].PastPrice = r[1].CurrentPrice
	r[3].PastPrice = r[2].CurrentPrice
	r[4].PastPrice = r[3].CurrentPrice
	r[5].PastPrice = r[4].CurrentPrice
	r[1].PastPrice++ // contradictory timely known endpoint
	if q, e := EvaluateC180(p, r); e == nil || len(q.Rows) != 0 {
		t.Errorf("contradictory endpoint accepted")
	}
	r[1].RegimeAvailableAt = r[1].Start + 1 // visible after decision, not used
	q, e := EvaluateC180(p, r)
	if e != nil || q.RegimeLate != 1 || q.Rows[1].Regime != "UNKNOWN" {
		t.Fatal(q, e)
	}
	r[1].PastPrice = -1
	r[1].CurrentPrice = -2
	other, e := EvaluateC180(p, r)
	if e != nil || !reflect.DeepEqual(q, other) {
		t.Fatal(other, e)
	}
	r[1].RegimeAvailableAt = p.Cutoff + 1
	q, e = EvaluateC180(p, r)
	r[1].RegimeAvailableAt = 0
	other, e2 := EvaluateC180(p, r)
	if e != nil || e2 != nil || !reflect.DeepEqual(q, other) || q.RegimeMissing != 1 {
		t.Fatal(q, other, e, e2)
	}
}
