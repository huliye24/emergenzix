package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

func KILPRN04Fixture() KILPRN04Plan {
	h := sha256.Sum256([]byte("tiny"))
	return KILPRN04Plan{"SYNTHETIC_V1", hex.EncodeToString(h[:]), "BTC", "USD", "V", 90, 110, 100, 101, 102, 103, 104, 3, 2000}
}
func KILPRN04Contains(v []string, x string) bool {
	for _, y := range v {
		if x == y {
			return true
		}
	}
	return false
}
func TestKILPRN04FullEnumeration(t *testing.T) {
	p := KILPRN04Fixture()
	c := KILPRN04Candidate{KILPRN04PlanSHA(p), true, []string{"LOAD_CLOSE,SUB_OPEN,ADD_HIGH", "LOAD_CLOSE,ADD_VOLUME", "LOAD_CLOSE,DIV_OPEN_UNGUARDED"}}
	before := append([]string(nil), c.IDs...)
	r, e := KILPRN04Evaluate(p, c)
	if e != nil || !r.Complete || r.Enumerated != 399 || r.Work != 1134 || len(r.Valid)+len(r.Invalid)+len(r.Unknown) != 399 || r.ExhaustiveEquality || r.ActualVerified || !reflect.DeepEqual(before, c.IDs) {
		t.Fatal(r, e)
	}
	if !KILPRN04Contains(r.Valid, "LOAD_CLOSE,SUB_OPEN,ADD_HIGH") || !KILPRN04Contains(r.Valid, "LOAD_CLOSE,DIV_OPEN_GUARDED") || !KILPRN04Contains(r.Invalid, "LOAD_CLOSE") || !KILPRN04Contains(r.FalseAdmissions, "LOAD_CLOSE,ADD_VOLUME") || !KILPRN04Contains(r.UnknownAdmissions, "LOAD_CLOSE,DIV_OPEN_UNGUARDED") || r.ShortestAdmission != "LOAD_CLOSE,ADD_VOLUME" {
		t.Fatal(r, e)
	}
	c.IDs[0], c.IDs[2] = c.IDs[2], c.IDs[0]
	q, e := KILPRN04Evaluate(p, c)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	c.IDs = append([]string(nil), r.Valid...)
	q, e = KILPRN04Evaluate(p, c)
	if e != nil || len(q.FalseOmissions) != 0 || len(q.FalseAdmissions) != 0 || q.ExhaustiveEquality {
		t.Fatal(q, e)
	} // unknown universe prevents exhaustive equality claim
}
func TestKILPRN04IndependentCountsAndUnknown(t *testing.T) {
	p := KILPRN04Fixture()
	p.MaxLength = 2
	r, e := KILPRN04Evaluate(p, KILPRN04Candidate{KILPRN04PlanSHA(p), true, nil})
	want := []string{"LOAD_CLOSE,ADD_HIGH", "LOAD_CLOSE,DIV_OPEN_GUARDED", "LOAD_CLOSE,SUB_OPEN", "LOAD_VOLUME,ADD_VOLUME"}
	if e != nil || r.Enumerated != 56 || !reflect.DeepEqual(r.Valid, want) || !reflect.DeepEqual(r.Unknown, []string{"LOAD_CLOSE,DIV_OPEN_UNGUARDED"}) {
		t.Fatal(r, e)
	}
	p.HighAt = 111
	r, e = KILPRN04Evaluate(p, KILPRN04Candidate{KILPRN04PlanSHA(p), true, nil})
	if e != nil || !KILPRN04Contains(r.Unknown, "LOAD_CLOSE,ADD_HIGH") {
		t.Fatal(r, e)
	}
	p.WorkCap = 1
	q, e := KILPRN04Evaluate(p, KILPRN04Candidate{KILPRN04PlanSHA(p), true, nil})
	if e != nil || q.Complete || q.Enumerated != 0 || q.ExhaustiveEquality || q.Status != "HOLD_WORK_CAP" {
		t.Fatal(q, e)
	}
}
func TestKILPRN04InvalidAndPartial(t *testing.T) {
	p := KILPRN04Fixture()
	for _, ids := range [][]string{{"LOAD_CLOSE", "LOAD_CLOSE"}, {"BAD"}, {"LOAD_CLOSE,ADD_HIGH,ADD_HIGH,ADD_HIGH"}} {
		q, e := KILPRN04Evaluate(p, KILPRN04Candidate{KILPRN04PlanSHA(p), true, ids})
		if e == nil || q.Complete {
			t.Fatal(q, e)
		}
	}
	q, e := KILPRN04Evaluate(p, KILPRN04Candidate{KILPRN04PlanSHA(p), false, nil})
	if e != nil || !q.Complete || len(q.FalseOmissions) != 0 || q.ExhaustiveEquality {
		t.Fatal(q, e)
	}
}
