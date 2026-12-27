package strategy

import (
	"reflect"
	"testing"
)

func TestKRAC119LowFreqFilter_AllDismissed(t *testing.T) {
	filter := KRAC119NewLowFreqFilter(0.5)

	candidates := []KRAC119OrderCandidate{
		{Ticker: "BTCUSD", ActivityRate: 1.0},
		{Ticker: "ETHUSD", ActivityRate: 0.8},
	}

	kept, dismissed := filter.Filter(candidates)

	if len(kept) != 0 {
		t.Fatalf("expected kept to be empty, got %d", len(kept))
	}
	if len(dismissed) != 2 {
		t.Fatalf("expected dismissed 2, got %d", len(dismissed))
	}
	if !reflect.DeepEqual(dismissed, candidates) {
		t.Fatalf("dismissed slice not as expected: %+v", dismissed)
	}
}

func TestKRAC119LowFreqFilter_Mixed(t *testing.T) {
	filter := KRAC119NewLowFreqFilter(0.5)

	candidates := []KRAC119OrderCandidate{
		{Ticker: "BTCUSD", ActivityRate: 0.2},
		{Ticker: "ETHUSD", ActivityRate: 0.6},
		{Ticker: "LTCUSD", ActivityRate: 0.3},
	}

	kept, dismissed := filter.Filter(candidates)

	expectedKept := []KRAC119OrderCandidate{
		{Ticker: "BTCUSD", ActivityRate: 0.2},
		{Ticker: "LTCUSD", ActivityRate: 0.3},
	}
	expectedDismissed := []KRAC119OrderCandidate{{Ticker: "ETHUSD", ActivityRate: 0.6}}

	if !reflect.DeepEqual(kept, expectedKept) {
		t.Fatalf("kept mismatch: %+v, expected %+v", kept, expectedKept)
	}
	if !reflect.DeepEqual(dismissed, expectedDismissed) {
		t.Fatalf("dismissed mismatch: %+v, expected %+v", dismissed, expectedDismissed)
	}
}

func TestKRAC119LowFreqFilter_Empty(t *testing.T) {
	filter := KRAC119NewLowFreqFilter(0.5)

	var candidates []KRAC119OrderCandidate
	kept, dismissed := filter.Filter(candidates)

	if len(kept) != 0 || len(dismissed) != 0 {
		t.Fatalf("expected both slices to be empty, got kept %d dismissed %d", len(kept), len(dismissed))
	}
}

func TestKRAC119LowFreqFilter_EdgeCases(t *testing.T) {
	filter := KRAC119NewLowFreqFilter(0.5)

	candidates := []KRAC119OrderCandidate{
		{Ticker: "BTCUSD", ActivityRate: 0.5}, // equal threshold
		{Ticker: "ETHUSD", ActivityRate: 0.4}, // below threshold
		{Ticker: "LTCUSD", ActivityRate: 1.2}, // above threshold
	}

	kept, dismissed := filter.Filter(candidates)

	expectedKept := []KRAC119OrderCandidate{{Ticker: "ETHUSD", ActivityRate: 0.4}}
	expectedDismissed := []KRAC119OrderCandidate{
		{Ticker: "BTCUSD", ActivityRate: 0.5},
		{Ticker: "LTCUSD", ActivityRate: 1.2},
	}
	if !reflect.DeepEqual(kept, expectedKept) {
		t.Fatalf("kept edge mismatch: %+v, expected %+v", kept, expectedKept)
	}
	if !reflect.DeepEqual(dismissed, expectedDismissed) {
		t.Fatalf("dismissed edge mismatch: %+v, expected %+v", dismissed, expectedDismissed)
	}
}
