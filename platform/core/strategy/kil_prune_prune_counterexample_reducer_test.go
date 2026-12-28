package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"reflect"
	"testing"
)

func KILPRN06Hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func KILPRN06Fixture() (KILPRN06Plan, KILPRN06Program, KILPRN06Receipt, KILPRN06Callback, KILPRN06Callback) {
	p := KILPRN06Plan{"SYNTHETIC", KILPRN06Hash("snapshot"), KILPRN06Hash("context"), "GUARDED_DIV", "V1", "TERMINAL", "V1", 10, 20, 100}
	v := KILPRN06Program{[]KILPRN06Instruction{{"DEAD", "ADD", []string{"HIGH", "HIGH"}}, {"A", "COPY", []string{"CLOSE"}}, {"B", "DIV_GUARDED", []string{"A", "A"}}}, "B"}
	oracle := func(p KILPRN06Plan, v KILPRN06Program) (KILPRN06Receipt, error) {
		return KILPRN06Receipt{p.Snapshot, p.Context, KILPRN06ProgramSHA(v), "VALID", "TERMINAL", "V1", KILPRN06Hash("valid"), 15}, nil
	}
	prune := func(p KILPRN06Plan, v KILPRN06Program) (KILPRN06Receipt, error) {
		decision := "ADMIT"
		for _, x := range v.Instructions {
			if x.Op == "DIV_GUARDED" {
				decision = "HARD_REJECT"
			}
		}
		return KILPRN06Receipt{p.Snapshot, p.Context, KILPRN06ProgramSHA(v), decision, p.Rule, p.Version, KILPRN06Hash("prune"), 15}, nil
	}
	h, _ := prune(p, v)
	return p, v, h, oracle, prune
}
func TestKILPRN06GuardedDivideAndRepeatedReferences(t *testing.T) {
	p, v, h, o, b := KILPRN06Fixture()
	before := kilPRN06Copy(v)
	r, e := KILPRN06Reduce(p, v, h, o, b)
	if e != nil || !r.LocalMinimal || r.ActualVerified || len(r.Reduced.Instructions) != 1 || r.Reduced.Instructions[0].Op != "DIV_GUARDED" || !reflect.DeepEqual(r.Reduced.Instructions[0].Args, []string{"CLOSE", "CLOSE"}) || len(r.Transforms) != 2 || r.ReplaySHA == "" || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
	q, e := KILPRN06Reduce(p, v, h, o, b)
	if r.Work != 4*len(r.Tested) || len(r.Tested) < 3 {
		t.Fatal(r)
	}
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
}
func TestKILPRN06RuleChangesAndUnknown(t *testing.T) {
	p, v, h, o, b := KILPRN06Fixture()
	changed := func(p KILPRN06Plan, v KILPRN06Program) (KILPRN06Receipt, error) {
		r, e := b(p, v)
		if len(v.Instructions) < 3 {
			r.Rule = "OTHER"
		}
		return r, e
	}
	r, e := KILPRN06Reduce(p, v, h, o, changed)
	if e != nil || !r.LocalMinimal || len(r.Transforms) != 0 || r.OriginalSHA != r.ReducedSHA {
		t.Fatal(r, e)
	}
	unknown := func(p KILPRN06Plan, v KILPRN06Program) (KILPRN06Receipt, error) {
		r, e := o(p, v)
		if len(v.Instructions) < 3 {
			r.Decision = "UNKNOWN"
		}
		return r, e
	}
	r, e = KILPRN06Reduce(p, v, h, unknown, b)
	if e != nil || r.Status != "HOLD_UNKNOWN" || r.LocalMinimal || r.ReducedSHA != "" || len(r.Transforms) != 0 {
		t.Fatal(r, e)
	}
	p.WorkCap = 4
	r, e = KILPRN06Reduce(p, v, h, o, b)
	if e != nil || r.Status != "HOLD_BUDGET" || r.Work != 4 || r.LocalMinimal || r.ReducedSHA != "" {
		t.Fatal(r, e)
	}
}
func TestKILPRN06RejectErrorsAndBindings(t *testing.T) {
	p, v, h, o, b := KILPRN06Fixture()
	for _, f := range []KILPRN06Callback{
		func(p KILPRN06Plan, v KILPRN06Program) (KILPRN06Receipt, error) {
			return KILPRN06Receipt{}, errors.New("synthetic")
		},
		func(p KILPRN06Plan, v KILPRN06Program) (KILPRN06Receipt, error) {
			r, e := o(p, v)
			r.Context = p.Snapshot
			return r, e
		},
	} {
		q, e := KILPRN06Reduce(p, v, h, f, b)
		if e == nil || q.OriginalSHA != "" {
			t.Fatal(q, e)
		}
	}
	h.AvailableAt = p.Cutoff + 1
	q, e := KILPRN06Reduce(p, v, h, o, b)
	if e == nil || q.Status != "" {
		t.Fatal(q, e)
	}
}

func TestKILPRN06FrozenOracleAndNonmatchReceiptHash(t *testing.T) {
	p, v, h, o, b := KILPRN06Fixture()
	changed := func(p KILPRN06Plan, v KILPRN06Program) (KILPRN06Receipt, error) {
		r, e := o(p, v)
		if len(v.Instructions) < 3 {
			r.Version = "V2"
		}
		return r, e
	}
	if q, e := KILPRN06Reduce(p, v, h, changed, b); e == nil || q.LocalMinimal {
		t.Errorf("changed oracle version accepted")
	}
	reject := func(w string) KILPRN06Callback {
		return func(p KILPRN06Plan, v KILPRN06Program) (KILPRN06Receipt, error) {
			r, e := b(p, v)
			if len(v.Instructions) < 3 {
				r.Rule = "OTHER"
				r.Witness = KILPRN06Hash(w)
			}
			return r, e
		}
	}
	q, e := KILPRN06Reduce(p, v, h, o, reject("nonmatch1"))
	v2, e2 := KILPRN06Reduce(p, v, h, o, reject("nonmatch2"))
	if e != nil || e2 != nil || !q.LocalMinimal || !v2.LocalMinimal || q.ReducedSHA != v2.ReducedSHA || q.ReplaySHA == v2.ReplaySHA {
		t.Errorf("nonmatch evidence not bound into replay")
	}
}
