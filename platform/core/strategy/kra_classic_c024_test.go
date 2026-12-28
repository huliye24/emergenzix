package strategy

import (
	"math"
	"math/big"
	"math/rand"
	"reflect"
	"testing"
)

func TestT900x335OriginalCounterexample(t *testing.T) {
	if T900x335VerifyOBV(100, 100, 10) != T900x335UNKNOWN || T900x335VerifyOBV(0, 0, 0) != T900x335UNKNOWN {
		t.Fatal("price/volume scalar equality is not OBV evidence")
	}
}
func t900x335Fixture() (T900x335Plan, []T900x335Sample) {
	p := T900x335Plan{"BTC", "v1", "fixture", "USD/BTC", "BTC", "UTC-ms", 100, 10, 145, 5}
	a := []T900x335Sample{}
	for i, x := range []struct{ c, v float64 }{{10, 5}, {12, 6}, {12, 4}, {11, 7}, {13, 0}} {
		at := 100 + int64(i)*10
		a = append(a, T900x335Sample{"BTC", "v1", "fixture", "USD/BTC", "BTC", "UTC-ms", at, at + 1, true, true, x.c, x.v})
	}
	return p, a
}
func TestT900x335FrozenOBV(t *testing.T) {
	p, a := t900x335Fixture()
	before := append([]T900x335Sample(nil), a...)
	r, e := T900x335AuditOBV(p, a)
	if e != nil || r.Status != "OK" || r.ValidTransitions != 4 || r.ZeroTransitions != 2 || r.Up != 2 || r.Down != 1 || r.Flat != 1 || r.Empirical != "HOLD" || r.Execution != "NOT_EVALUATED" || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	for i, w := range []string{"0", "6", "6", "-1", "-1"} {
		if r.Points[i].CumulativeExact != w || r.Points[i].DecisionAt != a[i].Available {
			t.Fatal(i, r.Points[i])
		}
	}
}
func TestT900x335UnknownAndInvalid(t *testing.T) {
	p, a := t900x335Fixture()
	a[2].VolumeKnown = false
	a[2].Volume = 0
	r, e := T900x335AuditOBV(p, a)
	if e != nil || r.Status != "UNKNOWN" || r.UnknownTransitions != 1 || r.Points[3].StepStatus != "OK" || r.Points[3].CumulativeStatus != "UNKNOWN" {
		t.Fatal(r, e)
	}
	r, e = T900x335AuditOBV(p, []T900x335Sample{a[0], a[1], a[3], a[4]})
	if e != nil || r.UnknownTransitions != 2 || r.Points[4].CumulativeStatus != "UNKNOWN" {
		t.Fatal(r, e)
	}
	for _, f := range []func(*T900x335Sample){func(s *T900x335Sample) { s.PriceUnit = "ETH" }, func(s *T900x335Sample) { s.Available = s.At - 1 }, func(s *T900x335Sample) { s.Close = math.NaN() }, func(s *T900x335Sample) { s.Volume = -1 }, func(s *T900x335Sample) { s.At = 111 }} {
		bad := append([]T900x335Sample(nil), a...)
		f(&bad[1])
		r, e = T900x335AuditOBV(p, bad)
		if e == nil || r.Status != "INVALID" || r.Points != nil {
			t.Fatal(r, e)
		}
	}
}
func TestT900x335ExactVolumeReference(t *testing.T) {
	p, a := t900x335Fixture()
	a[0].Close = 1
	a[1].Close = 2
	a[2].Close = 3
	a[3].Close = 4
	a[4].Close = 5
	a[1].Volume = math.MaxFloat64
	a[2].Volume = math.MaxFloat64
	a[3].Volume = math.SmallestNonzeroFloat64
	a[4].Volume = 1
	r, e := T900x335AuditOBV(p, a)
	var want big.Rat
	for _, x := range a[1:] {
		want.Add(&want, new(big.Rat).SetFloat64(x.Volume))
	}
	if e != nil || r.Status != "OK" || r.Points[4].CumulativeExact != want.RatString() {
		t.Fatal(r, e)
	}
	rng := rand.New(rand.NewSource(335))
	for trial := 0; trial < 100; trial++ {
		p, a = t900x335Fixture()
		for i := range a {
			a[i].Close = float64(1 + rng.Intn(5))
			a[i].Volume = float64(rng.Intn(10))
		}
		r, e = T900x335AuditOBV(p, a)
		if e != nil {
			t.Fatal(e)
		}
		sum := 0
		for i := 1; i < len(a); i++ {
			if a[i].Close > a[i-1].Close {
				sum += int(a[i].Volume)
			} else if a[i].Close < a[i-1].Close {
				sum -= int(a[i].Volume)
			}
			if r.Points[i].CumulativeExact != big.NewRat(int64(sum), 1).RatString() {
				t.Fatal(r)
			}
		}
	}
}

func TestT900x335WrongVolumeUnit(t *testing.T) {
	p, a := t900x335Fixture()
	p.VolumeUnit = "USD"
	for i := range a {
		a[i].VolumeUnit = "USD"
	}
	r, e := T900x335AuditOBV(p, a)
	if e == nil || r.Status != "INVALID" || r.Points != nil {
		t.Fatal(r, e)
	}
}

func TestT900x335CutoffAndTimeUnit(t *testing.T) {
	p, a := t900x335Fixture()
	omitted := append(append([]T900x335Sample(nil), a[:2]...), a[3:]...)
	want, e := T900x335AuditOBV(p, omitted)
	if e != nil {
		t.Fatal(e)
	}
	a[2].Available = 146
	a[2].Close = math.NaN()
	got, e := T900x335AuditOBV(p, a)
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("future receipt changed report")
	}
	p, a = t900x335Fixture()
	a[1].Available = 120
	a[1].Volume = -1
	got, e = T900x335AuditOBV(p, a)
	if e != nil || got.Status != "UNKNOWN" || got.UnknownTransitions != 2 || got.Points[3].StepStatus != "OK" {
		t.Errorf("visible late payload classified or rejected: %+v %v", got, e)
	}
	p, a = t900x335Fixture()
	p.TimeUnit = "seconds"
	if q, e := T900x335AuditOBV(p, a); e == nil || q.Status != "INVALID" {
		t.Error("incorrect time unit accepted")
	}
}
func TestT900x335ReceiptCensusAndRowUnits(t *testing.T) {
	p, a := t900x335Fixture()
	a[1].Available = 120
	a[1].Volume = math.NaN()
	q, e := T900x335AuditOBV(p, a)
	if e != nil || q.Observed != 5 || q.LateRows != 1 || q.MissingRows != 0 || q.Points[1].ReceiptStatus != "LATE" || q.Points[1].StepStatus != "UNKNOWN" || q.Points[2].StepStatus != "UNKNOWN" || q.Points[3].ReceiptStatus != "TIMELY" || q.Points[3].CumulativeStatus != "UNKNOWN" {
		t.Fatal(q, e)
	}
	a[1].Available = p.Cutoff + 1
	a[1].TimeUnit = "other"
	q, e = T900x335AuditOBV(p, a)
	if e != nil || q.Observed != 4 || q.LateRows != 0 || q.MissingRows != 1 || q.Points[1].ReceiptStatus != "MISSING" {
		t.Fatal(q, e)
	}
	p, a = t900x335Fixture()
	a[2].TimeUnit = "seconds"
	if q, e = T900x335AuditOBV(p, a); e == nil || q.Status != "INVALID" || q.Points != nil {
		t.Fatal(q, e)
	}
	p, a = t900x335Fixture()
	p.Expected = 6
	p.Cutoff = 150
	// At=150 is a legitimate frozen slot, but not received at cutoff.
	future := a[4]
	future.At = 150
	future.Available = 151
	q, e = T900x335AuditOBV(p, append(a, future))
	other, e2 := T900x335AuditOBV(p, a)
	if e != nil || e2 != nil || !reflect.DeepEqual(q, other) || q.MissingRows != 1 {
		t.Fatal(q, e, e2)
	}
}
