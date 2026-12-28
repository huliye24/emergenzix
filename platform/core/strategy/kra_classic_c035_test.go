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
	p := C035Protocol{Scope: "SYNTHETIC", Version: "fixed-1", Dataset: "fixture", Source: "src", Unit: "MICRO_NATURAL_LOG_PRICE", Assets: []string{"Y", "A", "B"}, FrozenAt: 1, FirstEvent: 10, Step: 10, LastTrainEvent: 40, TrainCutoff: 41, LastTestEvent: 60, Cutoff: 65, BreakAbsMicroLog: 5}
	// y=2+3a-b, exact, four independent training levels.
	x := c035Frames(p)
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
	x[1].LegAvailableAt[2] = 42
	q, e = EvaluateC035(p, x)
	if e != nil || q.WeightKnown || q.Train.Unknown != 1 || q.Status != "UNKNOWN_INCOMPLETE_TRAIN" {
		t.Fatal(q, e)
	}
	x[1].AvailableAt = 20
	x[1].LegAvailableAt[2] = 20
	x[1].Levels = []int64{2, 0, 0}
	x[3].Levels = []int64{1, 0, 1}
	q, e = EvaluateC035(p, x)
	if e != nil || q.WeightKnown || q.Status != "UNKNOWN_SINGULAR_TRAIN" {
		t.Fatal(q, e)
	}
}

func c035Frames(p C035Protocol) []C035Frame {
	vals := [][]int64{{2, 0, 0}, {5, 1, 0}, {1, 0, 1}, {4, 1, 1}, {6, 2, 2}, {17, 2, 1}}
	id := C035Identity{p.Scope, p.Dataset, p.Source, p.Version, p.Unit}
	x := []C035Frame{}
	for i, v := range vals {
		at := int64(i+1) * 10
		x = append(x, C035Frame{EventAt: at, AvailableAt: at, Known: true, Levels: v, Identity: id, AssetOrder: append([]string(nil), p.Assets...), LegAvailableAt: []int64{at, at, at}})
	}
	return x
}
func TestC035PlanRosterSwapRejects(t *testing.T) {
	p := C035Protocol{Scope: "SYNTHETIC", Version: "1", Dataset: "fixture", Source: "src", Unit: "MICRO_NATURAL_LOG_PRICE", Assets: []string{"Y", "A", "B"}, FrozenAt: 1, FirstEvent: 10, Step: 10, LastTrainEvent: 40, TrainCutoff: 41, LastTestEvent: 60, Cutoff: 65, BreakAbsMicroLog: 5}
	x := c035Frames(p)
	if q, e := EvaluateC035(p, x); e != nil || !q.WeightKnown {
		t.Fatal(q, e)
	}
	for _, change := range []func(*C035Protocol){func(p *C035Protocol) { p.Assets = []string{"Y", "B", "A"} }, func(p *C035Protocol) { p.Version = "2" }, func(p *C035Protocol) { p.Dataset = "other" }, func(p *C035Protocol) { p.Source = "other" }, func(p *C035Protocol) { p.Unit = "LOG_PRICE" }} {
		q := p
		change(&q)
		if r, e := EvaluateC035(q, x); e == nil {
			t.Fatal("changed plan accepted", r)
		}
	}
	for _, change := range []func([]C035Frame){func(x []C035Frame) { x[2].AssetOrder = []string{"Y", "B", "A"} }, func(x []C035Frame) { x[2].Identity.Source = "other" }, func(x []C035Frame) { x[2].LegAvailableAt[2] = 42 }, func(x []C035Frame) { x[2].LegAvailableAt = nil }, func(x []C035Frame) { x[2].LegAvailableAt[0] = 29 }} {
		y := c035Frames(p)
		change(y)
		if r, e := EvaluateC035(p, y); e == nil {
			t.Fatal("bad receipt accepted", r)
		}
	}
	y := c035Frames(p)
	y[2].LegAvailableAt[2] = 42
	y[2].AvailableAt = 42
	y[2].Levels = nil
	if r, e := EvaluateC035(p, y); e != nil || r.WeightKnown || r.Train.Unknown != 1 {
		t.Fatal("late constituent cannot train", r, e)
	}
	y = c035Frames(p)
	y[5].LegAvailableAt[0] = 66
	y[5].AvailableAt = 66
	y[5].Levels = nil
	if r, e := EvaluateC035(p, y); e != nil || !r.WeightKnown || r.BreakKnown || r.Test.Unknown != 1 {
		t.Fatal("late constituent cannot classify holdout", r, e)
	}
}
