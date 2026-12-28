package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func c310TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func c310Fixture() (C310Plan, []C310Receipt, []C310Pin) {
	h := c310TestSHA
	p := C310Plan{"SYNTHETIC_EVIDENCE_ONLY", h("data"), h("version"), h("ledger"), h("rule"), "SYNTHETIC_CASH_ATOM", 10, 100, nil}
	types := []string{"REALIZED_TRADE", "UNREALIZED_MARK", "TOKEN_GIFT", "MARKETING_REVENUE"}
	kinds := []string{"SYNTHETIC_SETTLEMENT", "SYNTHETIC_MARK", "SYNTHETIC_GIFT_RECEIPT", "SYNTHETIC_MARKETING_RECEIPT"}
	for i, k := range types {
		p.Slots = append(p.Slots, C310Slot{h(fmt.Sprint(i)), k, 20})
	}
	r := []C310Receipt{}
	pins := []C310Pin{}
	for i, v := range p.Slots {
		x := C310Receipt{h("receipt" + fmt.Sprint(i)), C310PlanSHA(p), v.ID, v.Category, h("source"), h("artifact" + fmt.Sprint(i)), kinds[i], p.CashUnit, "", 30, 31, true, false, int64(100 + 100*i), 0, 0, 0}
		if i == 0 {
			x.CostsKnown = true
			x.FeeAtoms = 5
			x.FundingDebitAtoms = -2
			x.SlipAtoms = 3
		}
		x.ReceiptSHA = C310ReceiptSHA(x)
		r = append(r, x)
		pins = append(pins, C310Pin{x.ID, x.ReceiptSHA, h("checker"), 32})
	}
	return p, r, pins
}
func TestC310SeparatedAmounts(t *testing.T) {
	p, r, pins := c310Fixture()
	g, e := C310Audit(p, r, pins)
	if e != nil || g.KnownRealizedNet != 94 || g.KnownUnrealized != 200 || g.KnownGift != 300 || g.KnownMarketing != 400 || !g.RealizedComplete || g.ActualVerified || g.PerformanceVerified || g.IndependentAlpha || g.TradingPermitted {
		t.Fatal(g, e)
	}
	r[0].AmountAtoms = -100
	r[0].ReceiptSHA = C310ReceiptSHA(r[0])
	pins[0].ReceiptSHA = r[0].ReceiptSHA
	g, e = C310Audit(p, r, pins)
	if e != nil || g.KnownRealizedNet != -106 {
		t.Fatal(g, e)
	}
}
func TestC310ScreenshotMissingCostsAndLate(t *testing.T) {
	p, r, pins := c310Fixture()
	r[0].Kind = "SCREENSHOT_ONLY"
	r[0].ReceiptSHA = C310ReceiptSHA(r[0])
	pins[0].ReceiptSHA = r[0].ReceiptSHA
	g, e := C310Audit(p, r, pins)
	if e != nil || g.RealizedKnown != 0 || g.KnownRealizedNet != 0 || g.RealizedComplete || g.Unsupported != 1 {
		t.Fatal(g, e)
	}
	p, r, pins = c310Fixture()
	r[0].CostsKnown = false
	r[0].FeeAtoms = 0
	r[0].FundingDebitAtoms = 0
	r[0].SlipAtoms = 0
	r[0].ReceiptSHA = C310ReceiptSHA(r[0])
	pins[0].ReceiptSHA = r[0].ReceiptSHA
	g, e = C310Audit(p, r, pins)
	if e != nil || g.RealizedKnown != 0 || g.RealizedComplete {
		t.Fatal(g, e)
	}
	a, e := C310Audit(p, r[1:], pins[1:])
	r[0].AvailableAt = 101
	r[0].ArtifactSHA = "bad"
	pins[0].CheckedAt = 102
	pins[0].ReceiptSHA = "bad"
	g, e = C310Audit(p, r, pins)
	if e != nil || !reflect.DeepEqual(a, g) || g.Missing != 1 {
		t.Fatal(a, g, e)
	}
}
func TestC310DuplicateAndWrongUnit(t *testing.T) {
	p, r, pins := c310Fixture()
	if q, e := C310Audit(p, append(r, r[0]), pins); e == nil || !reflect.DeepEqual(q, C310Report{}) {
		t.Fatal(q, e)
	}
	r[0].CashUnit = "SECONDS"
	if q, e := C310Audit(p, r, pins); e == nil || !reflect.DeepEqual(q, C310Report{}) {
		t.Fatal(q, e)
	}
}
