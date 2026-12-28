package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func c309TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func c309Fixture() (C309Plan, []C309Receipt, []C309Pin) {
	h := c309TestSHA
	c := C309Case{h("case"), h("content"), h("authority"), 20}
	p := C309Plan{"SYNTHETIC_EVIDENCE_ONLY", h("data"), h("version"), h("rule"), 10, 100, []C309Case{c}}
	r := []C309Receipt{}
	pins := []C309Pin{}
	for i, k := range []string{"OFFICIAL_CONFIRMATION", "DELETION", "RUMOR", "MARKETING", "IMPERSONATION_EVIDENCE"} {
		src := h("authority")
		if i >= 2 {
			src = h("other")
		}
		x := C309Receipt{h(fmt.Sprint(i)), C309PlanSHA(p), c.ID, c.ContentSHA, h("artifact" + fmt.Sprint(i)), src, k, "", int64(25 + i), int64(30 + i)}
		x.ReceiptSHA = C309ReceiptSHA(x)
		r = append(r, x)
		pins = append(pins, C309Pin{x.ID, x.ReceiptSHA, h("checker"), x.AvailableAt + 1})
	}
	return p, r, pins
}
func TestC309DistinctEvidence(t *testing.T) {
	p, r, pins := c309Fixture()
	for i, w := range []string{"SYNTHETIC_OFFICIAL_CONFIRMATION", "SYNTHETIC_DELETION_ONLY", "RUMOR_ONLY", "UNVERIFIED_MARKETING", "SYNTHETIC_IMPERSONATION_EVIDENCE"} {
		g, e := C309Audit(p, r[i:i+1], pins[i:i+1])
		if e != nil || g.Cases[0].Classification != w || g.ActualVerified || g.IndependentAlpha || g.TradingPermitted {
			t.Fatal(i, g, e)
		}
	}
	g, e := C309Audit(p, r[:2], pins[:2])
	if e != nil || g.Cases[0].Classification != "SYNTHETIC_CONFIRMED_THEN_DELETED" {
		t.Fatal(g, e)
	}
	g, e = C309Audit(p, r, pins)
	if e != nil || g.Cases[0].Classification != "CONFLICTING_SYNTHETIC_ASSERTIONS" {
		t.Fatal(g, e)
	}
}
func TestC309UnverifiedAndCutoff(t *testing.T) {
	p, r, pins := c309Fixture()
	g, e := C309Audit(p, r[:1], nil)
	if e != nil || g.Cases[0].Confirmed || g.Cases[0].Classification != "UNSUPPORTED_OR_UNVERIFIED" {
		t.Fatal(g, e)
	}
	before, e := C309Audit(p, nil, nil)
	r[0].AvailableAt = 101
	r[0].SourceSHA = "bad"
	pins[0].CheckedAt = 102
	pins[0].CheckerSHA = "bad"
	g, e = C309Audit(p, r[:1], pins[:1])
	if e != nil || !reflect.DeepEqual(g, before) || g.MissingCases != 1 {
		t.Fatal(g, e)
	}
}
func TestC309DuplicateAndIssuer(t *testing.T) {
	p, r, pins := c309Fixture()
	pins[0].CheckerSHA = r[0].SourceSHA
	if g, e := C309Audit(p, r[:1], pins[:1]); e == nil || !reflect.DeepEqual(g, C309Report{}) {
		t.Fatal(g, e)
	}
	p, r, pins = c309Fixture()
	if _, e := C309Audit(p, append(r[:1], r[0]), pins[:1]); e == nil {
		t.Fatal("duplicate")
	}
}
