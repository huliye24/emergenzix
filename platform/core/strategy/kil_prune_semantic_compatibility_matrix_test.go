package strategy

import (
	"reflect"
	"strings"
	"testing"
)

func KILPRN03Fixture() []KILPRN03Observation {
	var v []KILPRN03Observation
	for _, c := range KILPRN03Cases() {
		v = append(v, KILPRN03Observation{c.ID, KILPRN03CaseSHA(c), c.Expected, c.Reason})
	}
	return v
}
func TestKILPRN03ReferenceMatrix(t *testing.T) {
	// Independent expected vector reflects the frozen listed operations.
	want := []string{"PROVEN_VALID", "PROVEN_INVALID", "PROVEN_INVALID", "PROVEN_INVALID", "PROVEN_INVALID", "PROVEN_INVALID", "PROVEN_VALID", "UNKNOWN", "PROVEN_VALID", "UNKNOWN", "PROVEN_INVALID", "PROVEN_INVALID", "PROVEN_VALID", "UNKNOWN"}
	c := KILPRN03Cases()
	if len(c) != len(want) {
		t.Fatal(c)
	}
	for i, v := range c {
		if v.Expected != want[i] {
			t.Fatal(i, v)
		}
	}
	o := KILPRN03Fixture()
	before := append([]KILPRN03Observation(nil), o...)
	r, e := KILPRN03Evaluate(o)
	if e != nil || r.Expected != 14 || r.Observed != 14 || r.Match != 14 || r.Unknown != 3 || r.FalseAdmission != 0 || r.FalsePrune != 0 || r.ActualVerified || !reflect.DeepEqual(o, before) {
		t.Fatal(r, e)
	}
	for i := 0; i < len(o)/2; i++ {
		o[i], o[len(o)-1-i] = o[len(o)-1-i], o[i]
	}
	q, e := KILPRN03Evaluate(o)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	c[0].Left.Asset = "MUTATED"
	q, e = KILPRN03Evaluate(o)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
}
func TestKILPRN03UnknownAndFalseDecisions(t *testing.T) {
	o := KILPRN03Fixture()
	o[0].Decision = "PROVEN_INVALID"
	o[1].Decision = "PROVEN_VALID"
	o[7].Decision = "PROVEN_INVALID"
	o[13].Decision = "PROVEN_VALID"
	q, e := KILPRN03Evaluate(o[:13])
	if e != nil || q.Expected != 14 || q.Observed != 13 || q.FalsePrune != 2 || q.FalseAdmission != 1 || q.Mismatch != 3 || q.Unknown != 2 || q.Rows[13].Observed || q.Rows[13].Reason != "MISSING_RECEIPT" {
		t.Fatal(q, e)
	}
	q, e = KILPRN03Evaluate(o)
	if e != nil || q.FalseAdmission != 2 || q.Mismatch != 4 {
		t.Fatal(q, e)
	}
	q, e = KILPRN03Evaluate(nil)
	if e != nil || q.Unknown != 14 || q.Match != 0 || q.Observed != 0 {
		t.Fatal(q, e)
	}
}
func TestKILPRN03RejectMalformed(t *testing.T) {
	for _, mut := range []func([]KILPRN03Observation) []KILPRN03Observation{
		func(o []KILPRN03Observation) []KILPRN03Observation { o[0].CaseSHA = o[1].CaseSHA; return o },
		func(o []KILPRN03Observation) []KILPRN03Observation { o[0].Reason = "bad raw text"; return o },
		func(o []KILPRN03Observation) []KILPRN03Observation { o[0].Decision = "DISCARD"; return o },
		func(o []KILPRN03Observation) []KILPRN03Observation { o[1] = o[0]; return o },
		func(o []KILPRN03Observation) []KILPRN03Observation { return append(o, o[0]) },
	} {
		q, e := KILPRN03Evaluate(mut(KILPRN03Fixture()))
		if e == nil || q.Expected != 0 || len(q.Rows) != 0 {
			t.Fatal(q, e)
		}
	}
}

func TestKILPRN03BoundedFixtureHash(t *testing.T) {
	cases := KILPRN03Cases()
	for _, mut := range []func(*KILPRN03Case){
		func(c *KILPRN03Case) { c.ID = strings.Repeat("x", 129) },
		func(c *KILPRN03Case) { c.Operation = strings.Repeat("x", 129) },
		func(c *KILPRN03Case) { c.Left.Asset = strings.Repeat("x", 129) },
		func(c *KILPRN03Case) { c.Right.Mark = strings.Repeat("x", 129) },
		func(c *KILPRN03Case) { c.Reason = "UNDECLARED" },
	} {
		c := cases[0]
		mut(&c)
		if KILPRN03CaseSHA(c) != "" {
			t.Errorf("nonfixture or oversized case hashed")
		}
	}
	o := KILPRN03Fixture()
	o[0].CaseID = strings.Repeat("x", 129)
	if q, e := KILPRN03Evaluate(o); e == nil || q.Expected != 0 {
		t.Fatal(q, e)
	}
	o = KILPRN03Fixture()
	o[0].CaseSHA = strings.Repeat("0", 129)
	if q, e := KILPRN03Evaluate(o); e == nil || q.Expected != 0 {
		t.Fatal(q, e)
	}
}
