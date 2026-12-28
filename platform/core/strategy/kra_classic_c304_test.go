package strategy

import (
	"fmt"
	"reflect"
	"testing"
)

func c304fixture() (C304Plan, []C304Observation) {
	p := C304Plan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "d", Version: "v", Source: "s", Instrument: "synthetic", Venue: "fixture", Unit: "UTC_UNIX_MS", Split: "SYNTHETIC_DEV", FrozenAt: 1, Cutoff: 20, AlphaNum: 1, AlphaDen: 20}
	for i := 0; i < 6; i++ {
		g := "TEST"
		if i >= 3 {
			g = "NORMAL_CONTROL"
		}
		p.Windows = append(p.Windows, C304Window{fmt.Sprint(i), g, int64(i + 2)})
	}
	v := []C304Observation{}
	for i, w := range p.Windows {
		x := C304Observation{w.ID, C304PlanSHA(p), p.Source, "", w.At, w.At, true, i < 3}
		x.ReceiptSHA = C304ReceiptSHA(x)
		v = append(v, x)
	}
	return p, v
}
func TestC304ExactAndControls(t *testing.T) {
	p, v := c304fixture()
	r, e := C304Audit(p, v)
	if e != nil || r.ExactP != "1/20" || !r.StatisticallySignificant || r.ActualVerified || r.TradingPermitted {
		t.Fatal(r, e)
	}
	v[3].Synchronous = true
	v[3].ReceiptSHA = C304ReceiptSHA(v[3])
	r, e = C304Audit(p, v)
	if e != nil || r.ExactP != "1/5" || r.StatisticallySignificant || r.NormalPositiveRate != "1/3" || !reflect.DeepEqual(r.NormalPositiveIDs, []string{"3"}) {
		t.Fatal(r, e)
	}
	for i := range v {
		v[i].Synchronous = false
		v[i].ReceiptSHA = C304ReceiptSHA(v[i])
	}
	r, e = C304Audit(p, v)
	if e != nil || r.ExactP != "1" || r.StatisticallySignificant {
		t.Fatal(r, e)
	}
}
func TestC304PITAndMissing(t *testing.T) {
	p, v := c304fixture()
	p.Cutoff = 5
	r, e := C304Audit(p, v[:4])
	if e != nil || r.NotDue != 2 || r.Known != 4 || r.ExactP != "" || r.StatisticallySignificant {
		t.Fatal(r, e)
	}
	got, e := C304Audit(p, append(v, C304Observation{At: 99, ID: "bad", Synchronous: true}))
	if e != nil || !reflect.DeepEqual(r, got) {
		t.Fatal(r, got, e)
	}
	p.Cutoff = 20
	v[5].AvailableAt = 21
	r, e = C304Audit(p, v)
	if e != nil || r.Missing != 1 || r.ExactP != "" {
		t.Fatal(r, e)
	}
}
func TestC304RejectAndImmutable(t *testing.T) {
	p, v := c304fixture()
	before := append([]C304Observation(nil), v...)
	r, e := C304Audit(p, v)
	q, e2 := C304Audit(p, v)
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) || !reflect.DeepEqual(v, before) {
		t.Fatal(r, q, e, e2)
	}
	for _, mut := range []func(*C304Observation){func(x *C304Observation) { x.Source = "foreign" }, func(x *C304Observation) { x.ReceiptSHA = v[1].ReceiptSHA }, func(x *C304Observation) { x.AvailableAt = x.At - 1 }, func(x *C304Observation) { x.PlanSHA = "bad" }} {
		_, w := c304fixture()
		mut(&w[0])
		if _, e := C304Audit(p, w); e == nil {
			t.Fatal("accepted invalid")
		}
	}
}

func TestC304StaleReceipt(t *testing.T) {
	p, v := c304fixture()
	v[0].Synchronous = !v[0].Synchronous
	if _, e := C304Audit(p, v); e == nil {
		t.Fatal("stale outcome receipt accepted")
	}
	p, v = c304fixture()
	v[0].AvailableAt++
	if _, e := C304Audit(p, v); e == nil {
		t.Fatal("stale arrival receipt accepted")
	}
}

func TestC304IntentionalReceiptRebind(t *testing.T) {
	p, v := c304fixture()
	old := v[0].ReceiptSHA
	v[0].Synchronous = false
	v[0].ReceiptSHA = C304ReceiptSHA(v[0])
	if old == v[0].ReceiptSHA {
		t.Fatal("digest reused")
	}
	r, e := C304Audit(p, v)
	if e != nil || r.TestPositive != 2 {
		t.Fatal(r, e)
	}
}
