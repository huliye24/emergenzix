package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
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
	s, _ := T900x349NewKraClassicC035([]T900x349AssetWeight{{"BTCUSDT", 1.0}})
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
