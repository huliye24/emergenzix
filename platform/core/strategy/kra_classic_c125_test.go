package strategy

import (
	"reflect"
	"testing"
)

func TestKRAC125C125TransformPlan(t *testing.T) {
	orig := KRAC125C125TrainWorld{
		MarketPath:        "market1",
		OpponentState:     "oppA",
		SeatBudget:        5,
		Candidate:         "cand1",
		RandomStream:      "stream1",
		Cost:              10.5,
		Engine:            "engineX",
		ObservationPeriod: 20,
		PublicAlias:       "alias1",
		MatchingPriority:  "high",
	}

	plan := KRAC125C125TransformPlan(orig)
	if len(plan) != 11 {
		t.Fatalf("expected 11 worlds, got %d", len(plan))
	}

	if !reflect.DeepEqual(plan[0], orig) {
		t.Fatalf("first world should be identical to original")
	}

	fields := []string{"MarketPath", "OpponentState", "SeatBudget", "Candidate", "RandomStream", "Cost", "Engine", "ObservationPeriod", "PublicAlias", "MatchingPriority"}

	for i := 1; i < len(plan); i++ {
		diffCount := 0
		// Use reflection to check field differences
		for _, f := range fields {
			var a, b interface{}
			switch f {
			case "MarketPath":
				a = orig.MarketPath
				b = plan[i].MarketPath
			case "OpponentState":
				a = orig.OpponentState
				b = plan[i].OpponentState
			case "SeatBudget":
				a = orig.SeatBudget
				b = plan[i].SeatBudget
			case "Candidate":
				a = orig.Candidate
				b = plan[i].Candidate
			case "RandomStream":
				a = orig.RandomStream
				b = plan[i].RandomStream
			case "Cost":
				a = orig.Cost
				b = plan[i].Cost
			case "Engine":
				a = orig.Engine
				b = plan[i].Engine
			case "ObservationPeriod":
				a = orig.ObservationPeriod
				b = plan[i].ObservationPeriod
			case "PublicAlias":
				a = orig.PublicAlias
				b = plan[i].PublicAlias
			case "MatchingPriority":
				a = orig.MatchingPriority
				b = plan[i].MatchingPriority
			}
			if !reflect.DeepEqual(a, b) {
				diffCount++
			}
		}

		if diffCount != 1 {
			t.Fatalf("world %d differs in %d fields, expected 1", i, diffCount)
		}
	}
}

func TestKRAC125C125VariantGroup(t *testing.T) {
	orig := KRAC125C125TrainWorld{Candidate: "cand1"}
	same := KRAC125C125TrainWorld{Candidate: "cand1"}
	pri := KRAC125C125TrainWorld{Candidate: "cand2"}
	non := KRAC125C125TrainWorld{MarketPath: "different"}

	if KRAC125C125VariantGroup(orig, same) != KRAC125C125Equivalent {
		t.Errorf("expected C125Equivalent for identical worlds")
	}
	if KRAC125C125VariantGroup(orig, pri) != KRAC125C125Priority {
		t.Errorf("expected C125Priority when only Candidate differs")
	}
	if KRAC125C125VariantGroup(orig, non) != KRAC125C125Mechanism {
		t.Errorf("expected C125Mechanism when other fields differ")
	}
}

func TestKRAC125C125OneControlledSeat(t *testing.T) {
	orig := KRAC125C125TrainWorld{SeatBudget: 5}
	diff := KRAC125C125TrainWorld{SeatBudget: 6}

	if !KRAC125C125OneControlledSeat(orig, diff) {
		t.Errorf("expected true for seat budget difference")
	}
	if KRAC125C125OneControlledSeat(orig, orig) {
		t.Errorf("expected false when seat budget unchanged")
	}
}
