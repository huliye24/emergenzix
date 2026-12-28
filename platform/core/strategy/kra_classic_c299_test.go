package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func c299TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func c299Fixture() (C299Plan, []C299Market, []C299Assessment) {
	h := c299TestSHA
	p := C299Plan{"SYNTHETIC_MATCHED_MODELS_ONLY", h("data"), h("version"), h("world"), h("signal"), h("market cost"), h("assessment"), "SYNTHETIC_CASH_ATOM", 10, 100, nil}
	for i := 0; i < 2; i++ {
		p.Slots = append(p.Slots, C299Slot{h(fmt.Sprint(i)), h("signal" + fmt.Sprint(i)), int64(20 + 20*i), int64(30 + 20*i)})
	}
	var m []C299Market
	var a []C299Assessment
	for i, v := range p.Slots {
		x := C299Market{h("m" + fmt.Sprint(i)), C299PlanSHA(p), v.ID, v.SignalSHA, p.WorldSHA, p.MarketCostSHA, "CLOSED", "", v.EndAt, v.EndAt + 1, -5, 1, -1, 1, 0}
		x.ReceiptSHA = C299MarketSHA(x)
		m = append(m, x)
		y := C299Assessment{h("a" + fmt.Sprint(i)), C299PlanSHA(p), v.ID, x.ReceiptSHA, p.AssessmentRuleSHA, "SYNTHETIC_PASS", "", v.EndAt, v.EndAt + 2, 10, 1}
		y.ReceiptSHA = C299AssessmentSHA(y)
		a = append(a, y)
	}
	return p, m, a
}
func TestC299MatchedDecomposition(t *testing.T) {
	p, m, a := c299Fixture()
	g, e := C299Audit(p, m, a)
	if e != nil || g.Matched != 2 || g.MatchedMarketSum != -12 || g.MatchedInstitutionalDelta != 18 || g.MatchedAssessmentSum != 6 || g.Ordinary.FullDrawdown != 12 || g.Ordinary.FullLeftTail != -6 || g.Diagnostic != "POSITIVE_INSTITUTIONAL_COMPONENT_ONLY" || g.ActualVerified || g.TradingPermitted || g.IndependentAlpha {
		t.Fatal(g, e)
	}
}
func TestC299MissingAndPIT(t *testing.T) {
	p, m, a := c299Fixture()
	g, e := C299Audit(p, m, a[:1])
	if e != nil || g.Matched != 1 || g.Assessment.Complete || g.Unknown != 1 || g.Diagnostic != "" {
		t.Fatal(g, e)
	}
	a[1].AvailableAt = 101
	a[1].RuleSHA = "bad"
	q, e := C299Audit(p, m, a)
	if e != nil || !reflect.DeepEqual(g, q) {
		t.Fatal(q, e)
	}
}
func TestC299StaleAndFailure(t *testing.T) {
	p, m, a := c299Fixture()
	m[0].GrossAtoms++
	m[0].ReceiptSHA = C299MarketSHA(m[0])
	if q, e := C299Audit(p, m, a); e == nil || !reflect.DeepEqual(q, C299Report{}) {
		t.Fatal(q, e)
	}
	p, m, a = c299Fixture()
	m[0].Status = "FAILED"
	m[0].GrossAtoms = 0
	m[0].FundingDebitAtoms = 0
	m[0].SlipAtoms = 0
	m[0].FailureCostAtoms = 2
	m[0].ReceiptSHA = C299MarketSHA(m[0])
	a[0].MarketReceiptSHA = m[0].ReceiptSHA
	a[0].Status = "SYNTHETIC_FAIL"
	a[0].InstitutionalAdjustmentAtoms = 0
	a[0].ReceiptSHA = C299AssessmentSHA(a[0])
	q, e := C299Audit(p, m, a)
	if e != nil || q.Ordinary.Failed != 1 || q.Assessment.Failed != 1 {
		t.Fatal(q, e)
	}
}

func TestC299ReviewerReportCutoff(t *testing.T) {
	p, m, a := c299Fixture()
	g, e := C299Audit(p, m, a)
	if e != nil {
		t.Fatal(e)
	}
	p.Cutoff++
	q, e := C299Audit(p, m, a)
	if e != nil || q.PlanSHA != g.PlanSHA {
		t.Fatal(q, e)
	}
	x, y := reflect.ValueOf(g).FieldByName("Cutoff"), reflect.ValueOf(q).FieldByName("Cutoff")
	if !x.IsValid() || !y.IsValid() || x.Int() != p.Cutoff-1 || y.Int() != p.Cutoff || reflect.DeepEqual(g, q) {
		t.Errorf("as-of report cutoff missing: %+v %+v", g, q)
	}
}
