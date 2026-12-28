package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func KILPV05digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func KILPV05fixture() (KILPV05Plan, []KILPV05Experience) {
	id := KILPV05Identity{"SYNTHETIC_TRAIN_ONLY", KILPV05digest("dataset"), KILPV05digest("split"), KILPV05digest("pool"), KILPV05digest("reward"), KILPV05digest("eval")}
	p := KILPV05Plan{id, 1, 100, 20, 90, 2, 3, 123, nil, 2, 1, 1, 1, 10, 30}
	r := []KILPV05Experience{}
	for j, s := range []string{"a", "b", "c", "d", "e", "f"} {
		at := int64(90)
		if j >= 3 {
			at = 50
		}
		e := KILPV05Experience{Identity: id, ID: s, TrajectorySHA: KILPV05digest(s + "tr"), StateSHA: KILPV05digest(s + "s"), VisitSHA: KILPV05digest(s + "v"), OutcomeSHA: KILPV05digest(s + "o"), Mechanism: "common", SeedFamily: "shared", Status: "VALID", Generation: 3, EventAt: at, StateAvailableAt: at - 2, VisitAvailableAt: at - 1, OutcomeAvailableAt: at, AvailableAt: at, SearchBudget: 10, RewardKnown: true, Reward: -.5}
		if j == 2 {
			e.Mechanism = "rare"
			e.SeedFamily = "rare"
		}
		if j == 3 {
			e.Mechanism = "historical"
			e.SeedFamily = "historical"
		}
		if j == 4 {
			e.Status = "FAILED"
			e.RewardKnown = false
			e.Reward = 0
			e.VisitSHA = ""
			e.VisitAvailableAt = 0
		}
		if j == 5 {
			e.Generation = 1
		}
		p.Expected = append(p.Expected, kILPV05descriptor(e))
		r = append(r, e)
	}
	for j := range r {
		r[j].PlanSHA = KILPV05PlanDigest(p)
		r[j].ReceiptSHA = KILPV05ExperienceDigest(r[j])
	}
	return p, r
}
func TestKILPV05DeterministicRareAndCaps(t *testing.T) {
	p, r := KILPV05fixture()
	before := append([]KILPV05Experience(nil), r...)
	q, e := KILPV05Sample(p, r)
	if e != nil || q.Expected != 6 || q.Failed != 1 || q.Stale != 1 || q.Eligible != 4 || q.RecentSelected != 2 || q.HistoricalSelected != 1 || q.SelectedBudget != 30 || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	rare := false
	for _, x := range q.Selected {
		if x.ID == "c" {
			rare = true
		}
		if x.Reward != -0.5 {
			t.Fatal(x)
		}
	}
	if !rare {
		t.Fatal(q)
	}
	for j, k := 0, len(r)-1; j < k; j, k = j+1, k-1 {
		r[j], r[k] = r[k], r[j]
	}
	z, e := KILPV05Sample(p, r)
	if e != nil || !reflect.DeepEqual(z, q) {
		t.Fatal(z, q, e)
	}
	r = before
	p.BatchSearchBudget = 10
	for j := range r {
		r[j].PlanSHA = KILPV05PlanDigest(p)
		r[j].ReceiptSHA = KILPV05ExperienceDigest(r[j])
	}
	z, e = KILPV05Sample(p, r)
	if e != nil || len(z.Selected) != 1 || z.BudgetExcluded == 0 {
		t.Fatal(z, e)
	}
}
func TestKILPV05MissingFailureAndFuture(t *testing.T) {
	p, r := KILPV05fixture()
	q, e := KILPV05Sample(p, r[4:5])
	if e != nil || q.Failed != 1 || q.Missing != 5 || len(q.Selected) != 0 || q.Status != "UNKNOWN_NO_ELIGIBLE_EXPERIENCES" {
		t.Fatal(q, e)
	}
	r[0].AvailableAt = 101
	r[0].Reward = 999
	q, e = KILPV05Sample(p, r)
	z, e2 := KILPV05Sample(p, r[1:])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, z) {
		t.Fatal(q, z, e, e2)
	}
}
func TestKILPV05RejectDuplicateAndRevision(t *testing.T) {
	for _, f := range []func(*KILPV05Plan, []KILPV05Experience){func(p *KILPV05Plan, r []KILPV05Experience) { r[1] = r[0] }, func(p *KILPV05Plan, r []KILPV05Experience) {
		r[1].TrajectorySHA = r[0].TrajectorySHA
		r[1].ReceiptSHA = KILPV05ExperienceDigest(r[1])
	}, func(p *KILPV05Plan, r []KILPV05Experience) {
		r[1].Identity.PoolSHA = KILPV05digest("other")
		r[1].ReceiptSHA = KILPV05ExperienceDigest(r[1])
	}, func(p *KILPV05Plan, r []KILPV05Experience) {
		r[1].Identity.Scope = "HELDOUT"
		r[1].ReceiptSHA = KILPV05ExperienceDigest(r[1])
	}, func(p *KILPV05Plan, r []KILPV05Experience) {
		r[0].SearchBudget = 100
		r[0].ReceiptSHA = KILPV05ExperienceDigest(r[0])
	}, func(p *KILPV05Plan, r []KILPV05Experience) { p.Seed++ }} {
		p, r := KILPV05fixture()
		f(&p, r)
		if q, e := KILPV05Sample(p, r); e == nil || len(q.Selected) != 0 {
			t.Fatal(q, e)
		}
	}
}

func TestKILPV05GlobalProofOwnershipAndFrozenCensus(t *testing.T) {
	for name, mutate := range map[string]func([]KILPV05Experience){
		"cross-role":        func(r []KILPV05Experience) { r[1].VisitSHA = r[0].OutcomeSHA },
		"row-receipt-alias": func(r []KILPV05Experience) { r[1].VisitSHA = r[0].ReceiptSHA },
		"mechanism":         func(r []KILPV05Experience) { r[1].Mechanism = "mutated" },
		"family":            func(r []KILPV05Experience) { r[1].SeedFamily = "mutated" },
		"trajectory":        func(r []KILPV05Experience) { r[1].TrajectorySHA = KILPV05digest("replacement") },
		"event": func(r []KILPV05Experience) {
			r[1].EventAt = 50
			r[1].StateAvailableAt = 48
			r[1].VisitAvailableAt = 49
			r[1].OutcomeAvailableAt = 50
			r[1].AvailableAt = 50
		},
		"generation": func(r []KILPV05Experience) { r[1].Generation = 1 },
		"budget":     func(r []KILPV05Experience) { r[1].SearchBudget = 1 },
	} {
		t.Run(name, func(t *testing.T) {
			p, r := KILPV05fixture()
			mutate(r)
			r[1].ReceiptSHA = KILPV05ExperienceDigest(r[1])
			if q, e := KILPV05Sample(p, r); e == nil {
				t.Fatal("accepted mutable/cross-role proof", q.Status)
			}
		})
	}
}

func TestKILPV05FrozenOrderingAndSharedState(t *testing.T) {
	p, r := KILPV05fixture()
	p.Expected[1].StateSHA = p.Expected[0].StateSHA
	r[1].StateSHA = r[0].StateSHA
	for j := range r {
		r[j].PlanSHA = KILPV05PlanDigest(p)
		r[j].ReceiptSHA = KILPV05ExperienceDigest(r[j])
	}
	q, e := KILPV05Sample(p, r)
	if e != nil {
		t.Fatal(e)
	}
	// A shared state in the same state role is deliberately legal.
	p.Expected[0], p.Expected[5] = p.Expected[5], p.Expected[0]
	z, e := KILPV05Sample(p, r)
	if e != nil || !reflect.DeepEqual(q, z) {
		t.Fatal(q, z, e)
	}
	// Receipt/budget/generation and rank stay fixed under arbitrary reward changes.
	for j := range r {
		if r[j].RewardKnown {
			r[j].Reward = .75
			r[j].ReceiptSHA = KILPV05ExperienceDigest(r[j])
		}
	}
	z, e = KILPV05Sample(p, r)
	if e != nil || !reflect.DeepEqual(q.Decisions, z.Decisions) {
		t.Fatal(q, z, e)
	}
	// Frozen expected state/trajectory roles reserve proof ownership even absent.
	r[0].VisitSHA = p.Expected[0].TrajectorySHA
	r[0].ReceiptSHA = KILPV05ExperienceDigest(r[0])
	if _, e = KILPV05Sample(p, r[:1]); e == nil {
		t.Fatal("aliased missing trajectory")
	}
}
