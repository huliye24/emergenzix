package strategy

import (
	"reflect"
	"testing"
)

func TestT900x360LegacyInvalid(t *testing.T) {
	if T900x360RecoverCount([]int{10, 9}, 5) != -1 || T900x360RecoverCount([]int{1, 2}, -1) != -1 {
		t.Fatal("invalid timestamp cluster not rejected")
	}
}
func c047fixture() (C047Plan, []C047Mark, []C047LiquidationReceipt) {
	id := C047Identity{"SYNTHETIC_OFFLINE", "BTCUSD", "fixture", "quote", "liquidation", "v1", "TICK", "ATOM"}
	p := C047Plan{id, 1, 10, 20, 30, 40, 50, 5}
	return p, []C047Mark{{id, 10, 11, 100}, {id, 20, 21, 80}, {id, 30, 31, 92}}, []C047LiquidationReceipt{{id, 10, 20, 22, 100, 0, "r1"}}
}
func TestC047Paths(t *testing.T) {
	p, m, v := c047fixture()
	before := append([]C047Mark(nil), m...)
	r, e := C047Audit(p, m, v)
	if e != nil || r.Outcome != "PARTIAL_PRICE_RECOVERY" || r.Impulse != "ALIGNED_PRICE_IMPULSE" || r.ActualVerified || r.EconomicOutcomeKnown || !reflect.DeepEqual(m, before) {
		t.Fatal(r, e)
	}
	for _, tc := range []struct {
		post int64
		want string
	}{{100, "FULL_PRICE_RECOVERY"}, {75, "IMPULSE_CONTINUED"}, {82, "NO_MATERIAL_FOLLOWUP"}} {
		m[2].PriceTicks = tc.post
		r, e = C047Audit(p, m, v)
		if e != nil || r.Outcome != tc.want {
			t.Fatal(r, e)
		}
	}
	m[1].PriceTicks = 120
	m[2].PriceTicks = 100
	v[0].LongLiquidatedAtoms = 0
	v[0].ShortLiquidatedAtoms = 100
	r, e = C047Audit(p, m, v)
	if e != nil || r.Outcome != "FULL_PRICE_RECOVERY" || r.LiquidationStatus != "SHORT_LIQUIDATION_DOMINANT" {
		t.Fatal(r, e)
	}
	v[0].LongLiquidatedAtoms = 100
	r, e = C047Audit(p, m, v)
	if e != nil || r.Outcome != "NO_IMPULSE_HYPOTHESIS" || r.LiquidationStatus != "NO_MATERIAL_NET_LIQUIDATION" {
		t.Fatal(r, e)
	}
}
func TestC047PIT(t *testing.T) {
	p, m, v := c047fixture()
	r, e := C047Audit(p, m, nil)
	if e != nil || r.LiquidationStatus != "UNKNOWN" || r.Outcome != "UNKNOWN" || r.ObservedReceipts != 0 {
		t.Fatal(r, e)
	}
	p.Cutoff = 25
	r, e = C047Audit(p, m, v)
	if e != nil || r.Outcome != "UNKNOWN" || r.ObservedMarks != 2 || r.Impulse != "ALIGNED_PRICE_IMPULSE" {
		t.Fatal(r, e)
	}
	m[2].PriceTicks = -1
	q, e := C047Audit(p, m, v)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	v[0].AvailableAt = 26
	v[0].LongLiquidatedAtoms = -1
	r, e = C047Audit(p, m, v)
	if e != nil || r.LiquidationStatus != "UNKNOWN" || r.Outcome != "UNKNOWN" {
		t.Fatal(r, e)
	}
}
func TestC047Invalid(t *testing.T) {
	for _, f := range []func(*C047Plan, []C047Mark, []C047LiquidationReceipt){func(p *C047Plan, _ []C047Mark, _ []C047LiquidationReceipt) { p.FrozenAt = p.PreAt }, func(_ *C047Plan, m []C047Mark, _ []C047LiquidationReceipt) { m[1] = m[0] }, func(_ *C047Plan, m []C047Mark, _ []C047LiquidationReceipt) { m[0].AvailableAt = 9 }, func(_ *C047Plan, m []C047Mark, _ []C047LiquidationReceipt) { m[1].Identity.DatasetVersion = "other" }, func(_ *C047Plan, _ []C047Mark, v []C047LiquidationReceipt) { v[0].WindowStart = 9 }, func(_ *C047Plan, _ []C047Mark, v []C047LiquidationReceipt) { v[0].LongLiquidatedAtoms = -1 }} {
		p, m, v := c047fixture()
		f(&p, m, v)
		if r, e := C047Audit(p, m, v); e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
}

func TestC047LateImpulseCannotPredict(t *testing.T) {
	p, m, v := c047fixture()
	v[0].AvailableAt = p.PostAt
	r, e := C047Audit(p, m, v)
	if e != nil || r.Outcome != "UNKNOWN" || r.ImpulseKnownAt != p.PostAt || r.OutcomeKnownAt != 0 {
		t.Fatal(r, e)
	}
}

func TestT900x360RecoverCount_basic(t *testing.T) {
	// basic ascending timestamps
	ts := []int{1, 6, 10, 13, 20}
	// window 5: 6-1=5 <=5 count; 10-6=4 <=5; 13-10=3 <=5; 20-13=7 >5
	// expect 3 recoveries
	if got := T900x360RecoverCount(ts, 5); got != 3 {
		t.Fatalf("expected 3 recoveries, got %d", got)
	}
}

func TestT900x360RecoverCount_no_pairs(t *testing.T) {
	// single element, no pairs
	ts := []int{42}
	if got := T900x360RecoverCount(ts, 10); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}

func TestT900x360RecoverCount_no_recovery(t *testing.T) {
	// gap larger than window
	ts := []int{1, 10, 25, 50}
	if got := T900x360RecoverCount(ts, 5); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}

func TestC047ReviewerUnits(t *testing.T) {
	for _, mutate := range []func(*C047Identity){func(i *C047Identity) { i.PriceUnit = "SECONDS" }, func(i *C047Identity) { i.LiquidationUnit = "SECONDS" }} {
		p, m, v := c047fixture()
		mutate(&p.Identity)
		for j := range m {
			m[j].Identity = p.Identity
		}
		v[0].Identity = p.Identity
		if r, e := C047Audit(p, m, v); e == nil || r.Status != "INVALID" {
			t.Error("invalid dimension accepted", r, e)
		}
	}
}
func TestC047ReviewerIncompleteImpulseKnownTime(t *testing.T) {
	p, m, v := c047fixture()
	r, e := C047Audit(p, m[:1], v)
	if e != nil || r.Impulse != "UNKNOWN" || r.ImpulseKnownAt != 0 {
		t.Error("receipt time misreported as impulse time", r, e)
	}
}

func TestC047ReviewerMoveKnown(t *testing.T) {
	p, m, v := c047fixture()
	r, e := C047Audit(p, m[:1], v)
	if e != nil || r.ReceiptKnownAt != 22 || r.ImpulseKnownAt != 0 || r.InitialMoveKnown || r.FollowupMoveKnown {
		t.Fatal(r, e)
	}
	m[1].PriceTicks = m[0].PriceTicks
	r, e = C047Audit(p, m[:2], v)
	if e != nil || !r.InitialMoveKnown || r.InitialMoveTicks != 0 || r.FollowupMoveKnown || r.ImpulseKnownAt != 22 {
		t.Fatal(r, e)
	}
	m[2].PriceTicks = m[1].PriceTicks
	r, e = C047Audit(p, m, v)
	if e != nil || !r.InitialMoveKnown || !r.FollowupMoveKnown || r.FollowupMoveTicks != 0 || r.OutcomeKnownAt != 31 {
		t.Fatal(r, e)
	}
	r, e = C047Audit(p, m, nil)
	if e != nil || !r.InitialMoveKnown || !r.FollowupMoveKnown || r.ImpulseKnownAt != 0 || r.ReceiptKnownAt != 0 || r.Outcome != "UNKNOWN" {
		t.Fatal(r, e)
	}
}
