package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x331ComputeVWAPExactTarget(t *testing.T) {
	v, e := T900x331ComputeVWAP([]T900x331Trade{{10, 100}, {12, 200}}, 150)
	if e != nil || math.Abs(v-1600.0/150) > 1e-9 {
		t.Fatal(v, e)
	}
}
func TestT900x331ComputeVWAPTargetGreaterThanTrades(t *testing.T) {
	if v, e := T900x331ComputeVWAP([]T900x331Trade{{10, 1}}, 10); e == nil {
		t.Fatal("partial reported as complete", v)
	}
}
func TestT900x331ComputeVWAPReject(t *testing.T) {
	for _, v := range []float64{-1, 0, math.NaN(), math.Inf(1)} {
		if _, e := T900x331ComputeVWAP([]T900x331Trade{{10, 1}}, v); e == nil {
			t.Fatal(v)
		}
	}
	for _, q := range [][]T900x331Trade{nil, {{10, 0}}, {{math.NaN(), 1}}, {{10, -1}}, {{10, math.Inf(1)}}} {
		if _, e := T900x331ComputeVWAP(q, 1); e == nil {
			t.Fatal(q)
		}
	}
}
func c019Fixture() (C019Plan, []C019Receipt) {
	p := C019Plan{"SYNTHETIC_HOLDOUT", "data", "v1", "caller", "BTC", "venue", "PRICE_TICKS_QUANTITY_ATOMS", "BUY", 1, 1, 10, 10, 50, 10, 100, 1, []int64{1, 3}}
	h := C019PlanSHA(p)
	return p, []C019Receipt{{h, "EQUAL_TIME", 0, 10, 10, 101, 5}, {h, "EQUAL_TIME", 1, 24, 25, 105, 2}, {h, "VOLUME_WEIGHTED", 0, 10, 10, 101, 2}, {h, "VOLUME_WEIGHTED", 1, 20, 20, 105, 8}}
}
func TestC019MatchedSchedulesFeesDelayAndIncomplete(t *testing.T) {
	p, q := c019Fixture()
	orig := append([]C019Receipt(nil), q...)
	r, e := C019Compare(p, q)
	a, b := r.EqualTime, r.VolumeWeighted
	if e != nil || r.ActualVerified || !reflect.DeepEqual(orig, q) || a.ExpectedSlots != 2 || a.KnownSlots != 2 || a.Target != 10 || a.Filled != 7 || a.KnownUnfilled != 3 || a.UnfilledOrUnknown != 3 || a.Status != "PARTIAL" || a.DelayedSlots != 1 || a.MaxDelay != 4 || a.FeeTicks != 7 || a.KnownShortfallTicks != 22 || math.Abs(a.PartialVWAP-715.0/7) > 1e-9 || b.Filled != 10 || b.Status != "COMPLETE" || b.Slots[0].Target != 2 || b.Slots[1].Target != 8 || b.KnownShortfallTicks != 52 || math.Abs(b.PartialVWAP-104.2) > 1e-9 {
		t.Fatal(r, e)
	}
	p.Side = "SELL"
	h := C019PlanSHA(p)
	for i := range q {
		q[i].PlanSHA = h
	}
	r, e = C019Compare(p, q)
	if e != nil || r.EqualTime.KnownShortfallTicks != -8 || r.VolumeWeighted.KnownShortfallTicks != -32 {
		t.Fatal(r, e)
	}
}
func TestC019PITGapsAndRejections(t *testing.T) {
	p, q := c019Fixture()
	p.Cutoff = 20
	r, e := C019Compare(p, q)
	if e != nil || r.EqualTime.MissingSlots != 1 || r.EqualTime.Status != "UNKNOWN" || r.EqualTime.KnownUnfilled != 0 || r.EqualTime.UnfilledOrUnknown != 5 {
		t.Fatal(r, e)
	}
	future := q[1]
	future.PlanSHA = "foreign"
	future.Slot = -1
	got, e := C019Compare(p, []C019Receipt{q[0], future, q[2], q[3]})
	if e != nil || !reflect.DeepEqual(r, got) {
		t.Fatal(got, e)
	}
	p.Cutoff = 15
	r, e = C019Compare(p, q)
	if e != nil || r.EqualTime.PendingSlots != 1 || r.EqualTime.Status != "PENDING" {
		t.Fatal(r, e)
	}
	p.Cutoff = 50
	empty := q[1]
	empty.Filled = 0
	empty.PriceTicks = 0
	r, e = C019Compare(p, []C019Receipt{q[0], empty, q[2], q[3]})
	if e != nil || r.EqualTime.NoFillSlots != 1 || r.EqualTime.KnownUnfilled != 5 {
		t.Fatal(r, e)
	}
	for _, bad := range []C019Receipt{{q[0].PlanSHA, "EQUAL_TIME", 0, 9, 9, 101, 1}, {q[0].PlanSHA, "EQUAL_TIME", 0, 10, 9, 101, 1}, {q[0].PlanSHA, "EQUAL_TIME", 0, 10, 10, 101, 6}, {q[0].PlanSHA, "EQUAL_TIME", -1, 10, 10, 101, 1}, q[0]} {
		if _, e := C019Compare(p, append(append([]C019Receipt(nil), q[:1]...), bad)); e == nil {
			t.Fatal(bad)
		}
	}
	p.ForecastAvailableAt = 2
	if _, e := C019Compare(p, q); e == nil {
		t.Fatal("future forecast")
	}
}
func TestC019IntegerAllocationReference(t *testing.T) {
	for target := int64(1); target <= 50; target++ {
		p, _ := c019Fixture()
		p.Target = target
		r, e := C019Compare(p, nil)
		if e != nil {
			t.Fatal(e)
		}
		if r.EqualTime.Slots[0].Target != target/2 || r.EqualTime.Slots[1].Target != target-target/2 || r.VolumeWeighted.Slots[0].Target != target/4 || r.VolumeWeighted.Slots[1].Target != target-target/4 || r.EqualTime.Filled != 0 || r.EqualTime.PartialVWAPKnown || r.VolumeWeighted.UnfilledOrUnknown != target {
			t.Fatal(target, r)
		}
	}
}

func TestC019LegacySubnormalProductAndExactVolume(t *testing.T) {
	v, e := T900x331ComputeVWAP([]T900x331Trade{{1e-300, 1e-100}}, 1e-100)
	if e != nil || v != 1e-300 {
		t.Fatal("weighted product underflow", v, e)
	}
	// The rounded float sum reaches 1; exact binary64 amounts do not.
	if _, e := T900x331ComputeVWAP([]T900x331Trade{{1, math.Nextafter(1, 0)}, {1, math.Ldexp(1, -54)}}, 1); e == nil {
		t.Fatal("rounded incomplete volume accepted")
	}
}
func TestC019PlanRejectsInvalidUTF8BeforeBinding(t *testing.T) {
	p, q := c019Fixture()
	p.Dataset = string([]byte{0xff})
	h := C019PlanSHA(p)
	if h != "" {
		t.Errorf("invalid UTF8 accepted: %s", h)
	}
	p.Dataset = string([]byte{0xfe})
	if C019PlanSHA(p) != "" {
		t.Error("second invalid UTF8 accepted")
	}
	for i := range q {
		q[i].PlanSHA = h
	}
	if _, e := C019Compare(p, q); e == nil {
		t.Error("invalid plan accepted matching aliased receipt")
	}
}
