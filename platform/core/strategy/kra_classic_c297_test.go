package strategy

import (
	"math/rand"
	"reflect"
	"testing"
)

func c297Fixture() (C297Config, []C297Row) {
	c := C297Config{"frozen-v1", "SYNTHETIC", "USD-cent", 100}
	o := func(at int64, a, b, d int64, failed bool) C297Outcome {
		return C297Outcome{true, true, failed, C297Amounts{a, b, d}, "USD-cent", at}
	}
	return c, []C297Row{{"a", 9, 10, o(9, 100, 10, 0, false), o(12, 0, 10, 30, true)}, {"b", 19, 20, o(19, 200, 20, 0, false), o(22, 100, 20, 0, false)}, {"c", 29, 30, o(29, 300, 20, 0, false), C297Outcome{}}, {"d", 39, 40, C297Outcome{}, C297Outcome{Known: true, Unit: "USD-cent", AvailableAt: 40}}}
}
func TestC297PairedAndMissing(t *testing.T) {
	c, r := c297Fixture()
	old := append([]C297Row(nil), r...)
	a, e := C297AssessmentLedger(c, r)
	if e != nil || a.Assumptions.Net != 550 || a.Evidence.Net != 40 || a.Evidence.Failed != 1 || a.Evidence.Losses != 1 || a.Evidence.LeftTail != -40 || a.Evidence.MaxDrawdown != 40 || a.Evidence.Inactive != 1 || a.Evidence.Valid != 3 || a.Evidence.Unknown != 1 || a.PairedValid != 2 || a.PairedUnknown != 2 || a.PairedNetDifference != -230 || !a.DifferenceKnown || a.DifferenceComplete || a.PairedAssumptions.Net != 270 || a.PairedEvidence.Net != 40 {
		t.Fatalf("wrong ledger %+v %v", a, e)
	}
	if a.Evidence.TotalPay != 100 || a.Evidence.AssessmentFee != 30 || a.Evidence.FailureCost != 30 || !reflect.DeepEqual(r, old) {
		t.Fatalf("cash components or mutation %+v", a)
	}
	b, e := C297AssessmentLedger(c, r)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("nondeterministic")
	}
	for i := range r {
		r[i].Assumption = C297Outcome{}
		r[i].Evidence = C297Outcome{}
	}
	a, e = C297AssessmentLedger(c, r)
	if e != nil || a.DifferenceKnown || a.Evidence.Known || a.Evidence.Unknown != 4 || a.Evidence.Complete {
		t.Fatalf("missing treated as value %+v %v", a, e)
	}
}
func TestC297Invalid(t *testing.T) {
	for name, alter := range map[string]func(*C297Config, []C297Row){
		"duplicate":                 func(c *C297Config, r []C297Row) { r[1].ID = r[0].ID },
		"blank":                     func(c *C297Config, r []C297Row) { r[0].ID = " " },
		"order":                     func(c *C297Config, r []C297Row) { r[1].ClosedAt = r[0].ClosedAt },
		"future":                    func(c *C297Config, r []C297Row) { r[0].Evidence.AvailableAt = 101 },
		"before":                    func(c *C297Config, r []C297Row) { r[0].Evidence.AvailableAt = 9 },
		"assumption after decision": func(c *C297Config, r []C297Row) { r[0].Assumption.AvailableAt = 10 },
		"unit mismatch":             func(c *C297Config, r []C297Row) { r[0].Evidence.Unit = "BTC-sat" },
		"missing payload":           func(c *C297Config, r []C297Row) { r[2].Evidence.Amounts.TotalPay = 1 },
		"inactive cost":             func(c *C297Config, r []C297Row) { r[3].Evidence.Amounts.AssessmentFee = 1 },
		"negative":                  func(c *C297Config, r []C297Row) { r[0].Evidence.Amounts.FailureCost = -1 },
		"bound":                     func(c *C297Config, r []C297Row) { r[0].Evidence.Amounts.TotalPay = c297MaxMinor + 1 },
		"sealed":                    func(c *C297Config, r []C297Row) { c.Partition = "SEALED_TEST" },
		"unit":                      func(c *C297Config, r []C297Row) { c.Unit = "" }} {
		t.Run(name, func(t *testing.T) {
			c, r := c297Fixture()
			alter(&c, r)
			v, e := C297AssessmentLedger(c, r)
			if e == nil || v != (C297Report{}) {
				t.Fatalf("accepted invalid %+v %v", v, e)
			}
		})
	}
	c, _ := c297Fixture()
	if _, e := C297AssessmentLedger(c, make([]C297Row, c297MaxRows+1)); e == nil {
		t.Fatal("budget ignored")
	}
}
func TestC297ReferenceAndExtreme(t *testing.T) {
	c, _ := c297Fixture()
	c.Cutoff = 1000
	// Independent direct cash sum and peak-to-trough scan.
	rng := rand.New(rand.NewSource(297))
	rows := make([]C297Row, 100)
	var want int64
	var path []int64
	for i := range rows {
		v := C297Amounts{int64(rng.Intn(200)), int64(rng.Intn(100)), int64(rng.Intn(100))}
		if i == 0 {
			v = C297Amounts{0, c297MaxMinor, c297MaxMinor}
		}
		o := C297Outcome{true, true, v.FailureCost > 0, v, "USD-cent", int64(i + 1)}
		rows[i] = C297Row{ID: fmtC297(i), DecisionAt: int64(i + 1), ClosedAt: int64(i + 1), Assumption: o, Evidence: o}
		want += v.TotalPay - v.AssessmentFee - v.FailureCost
		path = append(path, want)
	}
	var dd int64
	for j, v := range path {
		if -v > dd {
			dd = -v
		}
		for _, p := range path[:j] {
			if p-v > dd {
				dd = p - v
			}
		}
	}
	got, e := C297AssessmentLedger(c, rows)
	if e != nil || got.Evidence.Net != want || got.Evidence.MaxDrawdown != dd || got.PairedNetDifference != 0 || !got.DifferenceComplete {
		t.Fatal(got, e, want, dd)
	}
}
func fmtC297(i int) string { return string(rune('A'+i/10)) + string(rune('0'+i%10)) }

// The frozen opportunity sequence must be nonoverlapping; a nonfailed row
// cannot carry a cost explicitly classified as failure-only.
func TestC297NoOverlapAndFailureCostConsistency(t *testing.T) {
	c, rows := c297Fixture()
	rows[1].DecisionAt = rows[0].DecisionAt - 1
	rows[1].Assumption.AvailableAt = rows[1].DecisionAt
	if v, e := C297AssessmentLedger(c, rows); e == nil || v != (C297Report{}) {
		t.Errorf("overlap accepted: %+v %v", v, e)
	}
	c, rows = c297Fixture()
	rows[0].Evidence.Failed = false
	if v, e := C297AssessmentLedger(c, rows); e == nil || v != (C297Report{}) {
		t.Errorf("non-failure cost accepted: %+v %v", v, e)
	}
	// Boundary: touching at previous close is legal; failure may cost zero.
	c, rows = c297Fixture()
	rows[1].DecisionAt = rows[0].ClosedAt
	rows[1].Assumption.AvailableAt = rows[1].DecisionAt
	rows[0].Evidence.Amounts.FailureCost = 0
	if _, e := C297AssessmentLedger(c, rows); e != nil {
		t.Fatalf("valid boundary rejected: %v", e)
	}
}
