package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

func KILSN09Hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func KILSN09Fixture() (KILSN09Plan, []KILSN09Receipt) {
	h := KILSN09Hash
	p := KILSN09Plan{"SYNTHETIC_DEVELOPMENT", h("protocol"), h("cohort"), "ABSTRACT_WORK_UNITS", "EXCLUSIVE_VERIFIED_TIMES_CONFIDENCE_PER_WORK", 20, 10, 30, []KILSN09Arm{{"GPT_OSS", 2, 8}, {"GP", 2, 8}, {"PPO", 2, 8}, {"MCTS", 2, 8}, {"NE", 2, 8}}}
	var r []KILSN09Receipt
	for _, a := range p.Arms {
		r = append(r, KILSN09Receipt{PlanSHA: KILSN09Digest(p), ArmID: a.ID, ReceiptID: h(a.ID), Status: "FAILED", CostUnit: p.Unit, AvailableAt: 20, Attempts: 1, Failed: 1, CostKnown: true, Cost: 1, UncertaintyKnown: true})
	}
	r[0].Status = "COMPLETE"
	r[0].Attempts = 8
	r[0].Failed = 0
	r[0].Duplicates = 7
	r[0].VerifiedIDs = []string{h("shared")}
	r[1].Status = "COMPLETE"
	r[1].Attempts = 3
	r[1].Failed = 0
	r[1].Cost = 3
	r[1].VerifiedIDs = []string{h("shared"), h("u1"), h("u2")}
	r[2].Status = "COMPLETE"
	r[2].Attempts = 1
	r[2].Failed = 0
	r[2].VerifiedIDs = []string{h("u3")}
	r[2].CostKnown = false
	r[2].CostUnit = ""
	r[2].Cost = 0
	return p, r
}
func TestKILSN09ExclusiveYieldAndFloors(t *testing.T) {
	p, v := KILSN09Fixture()
	r, e := KILSN09PlanBudget(p, v)
	if e != nil || r.Allocated != 16 || r.Unspent != 4 || r.ActualAllocationChanged || r.TrainingPermitted {
		t.Fatal(r, e)
	}
	by := map[string]KILSN09Allocation{}
	for _, x := range r.Arms {
		by[x.ArmID] = x
	}
	if by["GP"].Allocated != 8 || by["GP"].ExclusiveVerified != 2 || by["GP"].SharedVerified != 1 || by["GPT_OSS"].Allocated != 2 || by["GPT_OSS"].SharedVerified != 1 || by["GPT_OSS"].ReportedDuplicates != 7 || by["PPO"].Allocated != 2 || by["PPO"].Score != "" || by["NE"].Status != "FAILED_FLOOR_RETAINED" {
		t.Fatal(r)
	}
	for i := 0; i < len(v)/2; i++ {
		v[i], v[len(v)-1-i] = v[len(v)-1-i], v[i]
	}
	q, e := KILSN09PlanBudget(p, v)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
}
func TestKILSN09LargestRemainderAndUnknown(t *testing.T) {
	p, v := KILSN09Fixture()
	p.Budget = 15
	for i := range v {
		v[i].PlanSHA = KILSN09Digest(p)
	}
	v[0].VerifiedIDs = []string{KILSN09Hash("distinct")}
	v[0].Cost = 3
	r, e := KILSN09PlanBudget(p, v)
	if e != nil || r.Unspent != 0 || r.Allocated != 15 {
		t.Fatal(r, e)
	}
	by := map[string]int{}
	for _, a := range r.Arms {
		by[a.ArmID] = a.Allocated
	}
	if by["GP"] != 6 || by["GPT_OSS"] != 3 {
		t.Fatal(r)
	}
	v[1].UncertaintyKnown = false
	v[1].UncertaintyPPM = 0
	r, e = KILSN09PlanBudget(p, v)
	if e != nil || r.Arms[0].ArmID != "GP" || r.Arms[0].Allocated != 2 || r.Arms[0].Score != "" {
		t.Fatal(r, e)
	}
}
func TestKILSN09InvalidAndExhausted(t *testing.T) {
	p, v := KILSN09Fixture()
	p.Budget = 9
	if _, e := KILSN09PlanBudget(p, nil); e == nil {
		t.Fatal("infeasible minima")
	}
	p, v = KILSN09Fixture()
	v[1].ReceiptID = v[0].ReceiptID
	if _, e := KILSN09PlanBudget(p, v); e == nil {
		t.Fatal("duplicate receipt")
	}
	p, v = KILSN09Fixture()
	p.Budget = 0
	for i := range p.Arms {
		p.Arms[i].Floor = 0
		p.Arms[i].Cap = 0
	}
	r, e := KILSN09PlanBudget(p, nil)
	if e != nil || r.Status != "HOLD_EXHAUSTED_BUDGET" || r.Allocated != 0 || r.Unspent != 0 {
		t.Fatal(r, e)
	}
}

func TestKILSN09IncompleteIdentityCensus(t *testing.T) {
	p, v := KILSN09Fixture()
	for _, rows := range [][]KILSN09Receipt{v[:4], append([]KILSN09Receipt(nil), v...)} {
		if len(rows) == 5 {
			rows[4].Status = "PARTIAL"
			rows[4].Unknown = 1
			rows[4].Failed = 0
		}
		r, e := KILSN09PlanBudget(p, rows)
		if e != nil || r.Allocated != 10 || r.Unspent != 10 || r.Status != "HOLD_INCOMPLETE_IDENTITY_CENSUS" {
			t.Errorf("incomplete global ownership census allocated discretionary budget: %+v %v", r, e)
		}
		for _, a := range r.Arms {
			if a.ArmID == "GP" && a.ObservedExclusiveVerified != 2 {
				t.Errorf("conditional observed census not preserved: %+v", a)
			}
			if a.ExclusiveVerified != 0 || a.Score != "" || a.ExclusivityKnown {
				t.Errorf("unconfirmed exclusivity credited: %+v", a)
			}
		}
	}
	p, v = KILSN09Fixture()
	r, e := KILSN09PlanBudget(p, v)
	if e != nil || r.Allocated != 16 || r.Unspent != 4 || !r.IdentityCensusComplete {
		t.Errorf("complete candidate census with one unknown cost cannot suppress eligible known costs")
	}
}
