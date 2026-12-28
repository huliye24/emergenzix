package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"testing"
)

func TestT900x349NewKraClassicC035Valid(t *testing.T) {
	basket := []T900x349AssetWeight{{"BTCUSDT", 0.6}, {"ETHUSDT", 0.4}}
	s, err := T900x349NewKraClassicC035(basket)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.ID() != "C035" {
		t.Fatalf("expected ID C035, got %s", s.ID())
	}
	if s.Version() != 1 {
		t.Fatalf("expected version 1, got %d", s.Version())
	}
	got := s.Basket()
	if len(got) != len(basket) {
		t.Fatalf("basket length mismatch: %d vs %d", len(got), len(basket))
	}
	for i, aw := range got {
		if aw.Symbol != basket[i].Symbol || aw.Weight != basket[i].Weight {
			t.Fatalf("basket element %d mismatch: %+v vs %+v", i, aw, basket[i])
		}
	}
}

func TestT900x349NewKraClassicC035InvalidWeight(t *testing.T) {
	_, err := T900x349NewKraClassicC035([]T900x349AssetWeight{{"BTCUSDT", 0.0}, {"ETHUSDT", 1.0}})
	if err == nil {
		t.Fatalf("expected error for zero weight, got nil")
	}
	_, err = T900x349NewKraClassicC035([]T900x349AssetWeight{{"BTCUSDT", -0.1}, {"ETHUSDT", 1.1}})
	if err == nil {
		t.Fatalf("expected error for negative weight, got nil")
	}
}

func TestT900x349NewKraClassicC035InvalidSum(t *testing.T) {
	_, err := T900x349NewKraClassicC035([]T900x349AssetWeight{{"BTCUSDT", 0.5}, {"ETHUSDT", 0.3}})
	if err == nil {
		t.Fatalf("expected error for weight sum != 1.0, got nil")
	}
}

func TestT900x349OnBarReturnsNil(t *testing.T) {
	s, _ := T900x349NewKraClassicC035([]T900x349AssetWeight{{"BTCUSDT", .5}, {"ETHUSDT", .5}})
	bar := domain.Bar{Instrument: "BTCUSDT"}
	var ctx Context
	decisions := s.OnBar(ctx, bar)
	if decisions != nil {
		t.Fatalf("expected nil decisions, got %v", decisions)
	}
}

func TestT900x349BasketImmutable(t *testing.T) {
	basket := []T900x349AssetWeight{{"BTCUSDT", 0.7}, {"ETHUSDT", 0.3}}
	s, _ := T900x349NewKraClassicC035(basket)
	got := s.Basket()
	got[0].Weight = 0.9
	if s.Basket()[0].Weight != 0.7 {
		t.Fatalf("internal basket mutated after external modify")
	}
}

func TestC035LegacyInvalidBasket(t *testing.T) {
	for _, w := range [][]T900x349AssetWeight{{{"A", 1}}, {{"A", math.NaN()}, {"B", .5}}, {{"A", .5}, {"A", .5}}} {
		if s, e := T900x349NewKraClassicC035(w); e == nil {
			t.Errorf("invalid basket accepted: %v", s)
		}
	}
}

func TestC035ExactTrainingAndHeldout(t *testing.T) {
	p := C035Protocol{Scope: "SYNTHETIC", Version: "fixed-1", Assets: []string{"Y", "A", "B"}, FrozenAt: 1, FirstEvent: 10, Step: 10, LastTrainEvent: 40, TrainCutoff: 41, LastTestEvent: 60, Cutoff: 65, BreakAbsMicroLog: 5}
	// y=2+3a-b, exact, four independent training levels.
	x := []C035Frame{{10, 10, true, []int64{2, 0, 0}}, {20, 20, true, []int64{5, 1, 0}}, {30, 30, true, []int64{1, 0, 1}}, {40, 40, true, []int64{4, 1, 1}}, {50, 50, true, []int64{6, 2, 2}}, {60, 60, true, []int64{17, 2, 1}}}
	r, e := EvaluateC035(p, x)
	if e != nil || !r.WeightKnown || !r.BreakKnown || !r.BreakObserved || r.Intercept != 2 || r.Weights[0] != 3 || r.Weights[1] != -1 || r.NetResidualExposure != -1 || r.GrossCoefficientExposure != 5 || r.Train.MaxAbsolute != 0 || r.Test.Mean != 5 || r.Test.MaxAbsolute != 10 || r.Status != "HELDOUT_RESIDUAL_ALERT" {
		t.Fatal(r, e)
	}
	// Changing or omitting later outcomes must not refit.
	x[5].Levels[0] = 7
	q, e := EvaluateC035(p, x)
	if e != nil || q.BreakObserved || q.Weights[0] != 3 || q.Weights[1] != -1 || q.Status != "HELDOUT_NO_RESIDUAL_ALERT" {
		t.Fatal(q, e)
	}
	q, e = EvaluateC035(p, x[:5])
	if e != nil || q.Test.Unknown != 1 || q.BreakKnown || q.Weights[0] != 3 {
		t.Fatal(q, e)
	}
	x[1].AvailableAt = 42
	q, e = EvaluateC035(p, x)
	if e != nil || q.WeightKnown || q.Train.Unknown != 1 || q.Status != "UNKNOWN_INCOMPLETE_TRAIN" {
		t.Fatal(q, e)
	}
	x[1].AvailableAt = 20
	x[1].Levels = []int64{2, 0, 0}
	x[3].Levels = []int64{1, 0, 1}
	q, e = EvaluateC035(p, x)
	if e != nil || q.WeightKnown || q.Status != "UNKNOWN_SINGULAR_TRAIN" {
		t.Fatal(q, e)
	}
}
