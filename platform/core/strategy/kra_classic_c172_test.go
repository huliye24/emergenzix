package strategy

import (
	"reflect"
	"testing"
)

func c172Fixture(prices, vol []int64) (C172Plan, []C172Bar) {
	id := C172Identity{"SYNTHETIC", "fixture", "1", "src", "ASSET", "venue", "INTEGER_PRICE_TICKS", "INTEGER_TRANSACTION_LOTS"}
	p := C172Plan{Identity: id, FrozenAt: 1, FirstEnd: 10, Step: 10, DecisionLag: 1, Cutoff: int64(len(prices))*10 + 1, Count: len(prices), ActivityWindow: 2, ActivityBP: 15000, PullbackBP: 500, InvalidationBP: 1000}
	x := []C172Bar{}
	for i, v := range prices {
		end := int64(i+1) * 10
		x = append(x, C172Bar{id, end - 10, end, end, true, v, vol[i]})
	}
	return p, x
}
func TestC172CausalActivityAndContinuation(t *testing.T) {
	p, x := c172Fixture([]int64{90, 95, 100, 110, 104, 110, 111}, []int64{100, 100, 150, 100, 100, 100, 100})
	q, e := EvaluateC172(p, x)
	if e != nil || q.Armed != 1 || q.Pullbacks != 1 || q.Continued != 1 || q.Invalidated != 0 || q.Rows[2].Status != "ACTIVITY_ARMED" || q.Rows[4].Momentum != "SHORT" || q.Rows[5].Status != "PULLBACK_CONTINUATION" || q.Expected != 7 || q.Observed != 7 || q.MomentumKnown != 6 {
		t.Fatal(q, e)
	}
	before := append([]C172Bar(nil), x...)
	again, e := EvaluateC172(p, x)
	if e != nil || !reflect.DeepEqual(q, again) || !reflect.DeepEqual(before, x) {
		t.Fatal(again, e)
	}
	prefix, e := EvaluateC172(p, x[:5])
	if e != nil || !reflect.DeepEqual(prefix.Rows[:5], q.Rows[:5]) || prefix.Continued != 0 || prefix.Interrupted != 1 {
		t.Fatal(prefix, e)
	}
}
func TestC172SymmetricInvalidationAndNoActivity(t *testing.T) {
	p, x := c172Fixture([]int64{120, 110, 100, 90, 95, 99}, []int64{100, 100, 150, 100, 100, 100})
	q, e := EvaluateC172(p, x)
	if e != nil || q.Armed != 1 || q.Pullbacks != 1 || q.Invalidated != 1 || q.Continued != 0 || q.Rows[5].EpisodeDirection != "SHORT" {
		t.Fatal(q, e)
	}
	p, x = c172Fixture([]int64{90, 95, 100, 90, 100}, []int64{100, 100, 149, 100, 100})
	q, e = EvaluateC172(p, x)
	if e != nil || q.Armed != 0 || q.ActivityElevated != 0 || q.Rows[2].Status != "NO_ACTIVITY" {
		t.Fatal(q, e)
	}
	p, x = c172Fixture([]int64{90, 95, 100, 110, 105}, []int64{0, 0, 100, 100, 100})
	q, e = EvaluateC172(p, x)
	if e != nil || q.Rows[2].ActivityKnown || q.Rows[2].Status != "UNKNOWN_ACTIVITY_BASELINE" {
		t.Fatal(q, e)
	}
}
func TestC172MissingAndArrival(t *testing.T) {
	p, x := c172Fixture([]int64{90, 95, 100, 110, 104, 110}, []int64{100, 100, 150, 100, 100, 100})
	x[3].AvailableAt = 42
	x[3].Close = -1
	q, e := EvaluateC172(p, x)
	if e != nil || q.Unknown != 1 || q.Interrupted != 1 || q.Continued != 0 || q.Rows[3].Status != "LATE" || q.Rows[4].Momentum != "UNKNOWN" {
		t.Fatal(q, e)
	}
	p, x = c172Fixture([]int64{90, 95, 100, 110, 104, 110}, []int64{100, 100, 150, 100, 100, 100})
	for _, change := range []func([]C172Bar){func(x []C172Bar) { x[2].Identity.Version = "other" }, func(x []C172Bar) { x[2].End++ }, func(x []C172Bar) { x[2].AvailableAt = 29 }, func(x []C172Bar) { x[2].Volume = -1 }, func(x []C172Bar) { x[2].Close = 0 }, func(x []C172Bar) { x[2] = x[1] }} {
		v := append([]C172Bar(nil), x...)
		change(v)
		if q, e = EvaluateC172(p, v); e == nil {
			t.Fatal(q)
		}
	}
}
