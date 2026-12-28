package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x361PositionChange_Diverged(t *testing.T) {
	tests := []struct {
		name     string
		price    float64
		position float64
		expected bool
	}{
		{"both positive", 10.0, 5.0, false},
		{"both negative", -10.0, -5.0, false},
		{"price up position down", 10.0, -5.0, true},
		{"price down position up", -10.0, 5.0, true},
		{"zero price", 0.0, 5.0, false},
		{"zero position", 10.0, 0.0, false},
		{"both zero", 0.0, 0.0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pc := T900x361NewPositionChange(tc.price, tc.position)
			if got := pc.Diverged(); got != tc.expected {
				t.Fatalf("expected %v, got %v", tc.expected, got)
			}
		})
	}
}

func TestC046LegacyNonfinite(t *testing.T) {
	if T900x361NewPositionChange(math.Inf(1), -1).Diverged() {
		t.Fatal("infinite price change admitted as divergence")
	}
}

func c046Fixture(p0, p1, o0, o1 int64) (C046Plan, []C046Snapshot) {
	id := C046Identity{"SYNTHETIC_OFFLINE", "v1", "venue", "contract", "price", "published_oi", "QUOTE_ATOMS_PER_BASE_UNIT", "TOTAL_OPEN_CONTRACT_LOTS"}
	p := C046Plan{id, 90, 100, 10, 2, 120, 2}
	return p, []C046Snapshot{{id, 100, 100, 101, true, true, p0, o0}, {id, 110, 110, 111, true, true, p1, o1}}
}
func TestC046AllQuadrants(t *testing.T) {
	names := [][]string{{"PRICE_DOWN_OI_DOWN", "PRICE_DOWN_OI_FLAT", "PRICE_DOWN_OI_UP"}, {"PRICE_FLAT_OI_DOWN", "BOTH_FLAT", "PRICE_FLAT_OI_UP"}, {"PRICE_UP_OI_DOWN", "PRICE_UP_OI_FLAT", "PRICE_UP_OI_UP"}}
	for a := -1; a <= 1; a++ {
		for b := -1; b <= 1; b++ {
			p, x := c046Fixture(100, 100+int64(a), 100, 100+int64(b))
			before := append([]C046Snapshot(nil), x...)
			r, e := C046PublishedOI(p, x)
			if e != nil || r.KnownPairs != 1 || r.Pairs[0].Status != names[a+1][b+1] || r.ActualVerified || r.LongShortOwnershipInferred || !reflect.DeepEqual(before, x) {
				t.Fatal(r, e)
			}
		}
	}
}
func TestC046PublicationAndZero(t *testing.T) {
	p, x := c046Fixture(100, 110, 0, 10)
	r, e := C046PublishedOI(p, x)
	if e != nil || r.Pairs[0].Status != "PRICE_UP_OI_UP" || r.Pairs[0].OIRelativeKnown {
		t.Fatal(r, e)
	}
	x[1].OIAvailableAt = 113
	r, e = C046PublishedOI(p, x)
	if e != nil || r.KnownPairs != 0 || r.LatePairs != 1 || r.Pairs[0].Known {
		t.Fatal(r, e)
	}
	x[1].OIKnown = false
	x[1].OIAvailableAt = 0
	x[1].TotalOI = 0
	r, e = C046PublishedOI(p, x)
	if e != nil || r.MissingPairs != 1 || r.KnownPairs != 0 {
		t.Fatal(r, e)
	}
	r, e = C046PublishedOI(p, x[:1])
	if e != nil || r.ExpectedPairs != 1 || r.UnknownPairs != 1 {
		t.Fatal(r, e)
	}
}
func TestC046InvalidAndReference(t *testing.T) {
	for _, f := range []func(*C046Plan, []C046Snapshot){
		func(p *C046Plan, x []C046Snapshot) { x[0].Identity.OIUnit = "PERSONAL_NET_POSITION" },
		func(p *C046Plan, x []C046Snapshot) { p.Identity.OIUnit = "QUOTE_NOTIONAL" },
		func(p *C046Plan, x []C046Snapshot) { x[0].TotalOI = -1 },
		func(p *C046Plan, x []C046Snapshot) { x[0].Price = 0 },
		func(p *C046Plan, x []C046Snapshot) { x[0].OIAvailableAt = 99 },
		func(p *C046Plan, x []C046Snapshot) { x[1] = x[0] },
		func(p *C046Plan, x []C046Snapshot) { p.DecisionLagMS = p.StepMS },
		func(p *C046Plan, x []C046Snapshot) { p.ExpectedSlots = c046MaxSlots + 1 },
	} {
		p, x := c046Fixture(100, 110, 10, 20)
		f(&p, x)
		if r, e := C046PublishedOI(p, x); e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
	for k := 0; k < 128; k++ {
		p, x := c046Fixture(100, 1+int64(k), 100, 130-int64(k))
		r, e := C046PublishedOI(p, x)
		if e != nil || r.Pairs[0].PriceDelta != int64(k)-99 || r.Pairs[0].OIDelta != 30-int64(k) || r.Pairs[0].PriceRelativeDenominator != 100 || r.Pairs[0].OIRelativeDenominator != 100 {
			t.Fatal(r, e)
		}
	}
}

func TestC046FreezeAndAsOfPrefix(t *testing.T) {
	p, x := c046Fixture(100, 110, 10, 20)
	p.FrozenAt = p.Start
	if r, e := C046PublishedOI(p, x); e == nil || r.Status != "INVALID" {
		t.Errorf("freeze at first event admitted: %+v %v", r, e)
	}
	p, x = c046Fixture(100, 110, 10, 20)
	p.Cutoff = 112
	x[1].OIAvailableAt = 113
	late, e := C046PublishedOI(p, x)
	if e != nil {
		t.Fatal(e)
	}
	x[1].OIKnown = false
	x[1].OIAvailableAt = 0
	x[1].TotalOI = 0
	absent, e := C046PublishedOI(p, x)
	if e != nil || !reflect.DeepEqual(late, absent) {
		t.Errorf("unseen OI changes as-of report: %+v vs %+v %v", late, absent, e)
	}
	x[1].OIKnown = true
	x[1].OIAvailableAt = 113
	x[1].TotalOI = 20
	x[1].PriceAvailableAt = 113
	late, e = C046PublishedOI(p, x)
	if e != nil {
		t.Fatal(e)
	}
	absent, e = C046PublishedOI(p, x[:1])
	if e != nil || !reflect.DeepEqual(late, absent) || late.ReceivedSlots != 1 {
		t.Errorf("future row changes visible census: %+v vs %+v %v", late, absent, e)
	}
}

func TestC046NotDueIsNotLate(t *testing.T) {
	p, x := c046Fixture(100, 110, 10, 20)
	p.Cutoff = 105
	r, e := C046PublishedOI(p, x)
	absent, ae := C046PublishedOI(p, x[:1])
	if e != nil || ae != nil || !reflect.DeepEqual(r, absent) || r.UnknownPairs != 1 || r.LatePairs != 0 || r.MissingPairs != 0 || r.ExpectedPairs != 1 {
		t.Fatalf("not-yet-due counted as failure: %+v %v", r, e)
	}
	n := reflect.ValueOf(r).FieldByName("NotDuePairs")
	if !n.IsValid() || n.Int() != 1 {
		t.Fatalf("missing not-due count: %+v", r)
	}
	p.Cutoff = 112
	x[1].OIAvailableAt = 113
	r, e = C046PublishedOI(p, x)
	if e != nil || r.MissingPairs != 1 || r.LatePairs != 0 {
		t.Fatal(r, e)
	}
	p.Cutoff = 113
	r, e = C046PublishedOI(p, x)
	if e != nil || r.LatePairs != 1 || r.MissingPairs != 0 {
		t.Fatal(r, e)
	}
}
