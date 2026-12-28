package strategy

import (
	"reflect"
	"testing"
)

// diffCount counts how many fields differ between two TrainWorlds.
func diffCount(a, b TrainWorld) int {
	cnt := 0
	if a.MarketPath != b.MarketPath {
		cnt++
	}
	if a.OpponentState != b.OpponentState {
		cnt++
	}
	if a.SeatBudget != b.SeatBudget {
		cnt++
	}
	if !reflect.DeepEqual(a.Candidate, b.Candidate) {
		cnt++
	}
	if a.RandomStream != b.RandomStream {
		cnt++
	}
	if a.Cost != b.Cost {
		cnt++
	}
	if a.Engine != b.Engine {
		cnt++
	}
	if a.ObservationPeriod != b.ObservationPeriod {
		cnt++
	}
	if a.PublicAlias != b.PublicAlias {
		cnt++
	}
	if a.MatchingPriority != b.MatchingPriority {
		cnt++
	}
	return cnt
}

func TestKRATransformPlanBasic(t *testing.T) {
	orig := TrainWorld{
		MarketPath:        "/foo",
		OpponentState:     "state1",
		SeatBudget:        5,
		Candidate:         []string{"c1", "c2"},
		RandomStream:      "seed123",
		Cost:              10,
		Engine:            "engineA",
		ObservationPeriod: 30,
		PublicAlias:       "alias1",
		MatchingPriority:  "priority1",
	}

	plan := KRATransformPlan(orig)
	// Expect 1 original + 10 unique variants
	if len(plan) != 11 {
		t.Fatalf("expected 11 worlds, got %d", len(plan))
	}

	// Variant 0 is original, skip it.
	for i := 1; i < len(plan); i++ {
		d := diffCount(orig, plan[i])
		if d != 1 {
			t.Fatalf("variant %d differs by %d fields, expected 1", i, d)
		}
	}
}

func TestVariantGroupClassification(t *testing.T) {
	orig := TrainWorld{MarketPath: "/foo", OpponentState: "state1", SeatBudget: 5, Candidate: []string{"c1"}, RandomStream: "seed", Cost: 10, Engine: "engineA", ObservationPeriod: 30, PublicAlias: "alias", MatchingPriority: "priority"}

	// PublicAlias change -> Equivalent
	aliasVar := orig
	aliasVar.PublicAlias = "alias2"
	if VariantGroup(orig, aliasVar) != Equivalent {
		t.Fatalf("alias variant classified wrong")
	}

	// MatchingPriority change -> Priority
	mpVar := orig
	mpVar.MatchingPriority = "prio2"
	if VariantGroup(orig, mpVar) != Priority {
		t.Fatalf("matching priority variant classified wrong")
	}

	// Engine change -> Mechanism
	engVar := orig
	engVar.Engine = "engineB"
	if VariantGroup(orig, engVar) != Mechanism {
		t.Fatalf("engine variant classified wrong")
	}
}

func TestOneControlledSeat(t *testing.T) {
	orig := TrainWorld{SeatBudget: 5}
	variad := orig
	variad.SeatBudget = 6 // variant with different seat budget
	if OneControlledSeat(orig, variad) {
		t.Fatalf("variant with seat budget change should not be controlled single seat")
	}
	// variant keeping same budget
	variad = orig
	if !OneControlledSeat(orig, variad) {
		t.Fatalf("variant equal to original should be controlled single seat")
	}
}

func TestNoDuplicateVariants(t *testing.T) {
	orig := TrainWorld{
		MarketPath:        "/foo",
		OpponentState:     "state1",
		SeatBudget:        5,
		Candidate:         []string{"c1", "c2"},
		RandomStream:      "seed123",
		Cost:              10,
		Engine:            "engineA",
		ObservationPeriod: 30,
		PublicAlias:       "alias1",
		MatchingPriority:  "priority1",
	}

	plan := KRATransformPlan(orig)
	for i := 0; i < len(plan); i++ {
		for j := i + 1; j < len(plan); j++ {
			if deepEqualWorld(plan[i], plan[j]) {
				t.Fatalf("duplicate variant found at indices %d and %d", i, j)
			}
		}
	}
}
