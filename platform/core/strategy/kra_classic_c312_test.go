package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func c312TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func c312Fixture() (C312Plan, []C312Signal, []C312Pin, []C312Reference) {
	h := c312TestSHA
	p := C312Plan{"SYNTHETIC_DEFENSIVE_ONLY", h("data"), h("version"), "ANY_PINNED_FLAG_EXCLUDE_ELSE_MANUAL_REVIEW", h("ref"), 10, 100, nil, nil}
	for i := 0; i < 4; i++ {
		p.Assets = append(p.Assets, C312Asset{h(fmt.Sprint(i)), 50})
	}
	for _, k := range C312Kinds() {
		p.Signals = append(p.Signals, C312SignalSpec{k, h("source" + k), h("rule" + k)})
	}
	var sig []C312Signal
	var pins []C312Pin
	var refs []C312Reference
	for i, a := range p.Assets {
		for _, sp := range p.Signals {
			v := "NO_FLAG"
			if i < 2 && sp.Kind == p.Signals[0].Kind {
				v = "FLAG"
			}
			tag := fmt.Sprint(i) + sp.Kind
			x := C312Signal{h(tag), C312PlanSHA(p), a.ID, sp.Kind, sp.SourceSHA, sp.RuleSHA, h("artifact" + tag), v, "", 30, 35}
			x.ReceiptSHA = C312SignalSHA(x)
			sig = append(sig, x)
			pins = append(pins, C312Pin{a.ID, x.ID, x.ReceiptSHA, h("checker"), 40})
		}
		r := C312Reference{h("refID" + fmt.Sprint(i)), C312PlanSHA(p), a.ID, p.ReferenceSourceSHA, h("refArtifact" + fmt.Sprint(i)), "", 60, 61, true, i%2 == 0}
		r.ReceiptSHA = C312ReferenceSHA(r)
		refs = append(refs, r)
	}
	return p, sig, pins, refs
}
func TestC312ConfusionAndNoAdmission(t *testing.T) {
	p, s, pins, r := c312Fixture()
	g, e := C312Audit(p, s, pins, r)
	if e != nil || g.TP != 1 || g.FP != 1 || g.FN != 1 || g.TN != 1 || g.Excluded != 2 || g.ManualReview != 2 || g.ActualVerified || g.CandidatePoolMutated || g.IndependentAlpha || g.TradingPermitted {
		t.Fatal(g, e)
	}
	for _, a := range g.Assets {
		if a.Known != 11 || a.Unknown != 0 || a.Decision != "EXCLUDE_CANDIDATE" && a.Decision != "MANUAL_REVIEW" {
			t.Fatal(a)
		}
	}
}
func TestC312UnknownAndFuture(t *testing.T) {
	p, s, pins, r := c312Fixture()
	g, e := C312Audit(p, nil, nil, r)
	if e != nil || g.Excluded != 0 || g.ManualReview != 4 || g.Assets[0].Unknown != 11 {
		t.Fatal(g, e)
	}
	s[0].AvailableAt = 51
	s[0].ArtifactSHA = "bad"
	pins[0].CheckedAt = 52
	z, e := C312Audit(p, s[:1], pins[:1], r)
	if e != nil || !reflect.DeepEqual(g, z) {
		t.Fatal(g, z, e)
	}
}
func TestC312PinAndDuplicate(t *testing.T) {
	p, s, pins, r := c312Fixture()
	pins[0].CheckedAt = 51
	g, e := C312Audit(p, s[:1], pins[:1], r)
	if e != nil || g.Excluded != 0 {
		t.Fatal(g, e)
	}
	p, s, pins, r = c312Fixture()
	if q, e := C312Audit(p, append(s[:1], s[0]), pins[:1], r); e == nil || !reflect.DeepEqual(q, C312Report{}) {
		t.Fatal(q, e)
	}
}
