package strategy

import "testing"

func TestKRAC122FirstPullback_UpTrend(t *testing.T) {
	prices := []float64{100, 102, 103, 101, 105}
	idx, kind := KRAC122FirstPullback(prices)
	if idx != 3 || kind != "FIRST" {
		t.Fatalf("expected pullback at 3, got %d %s", idx, kind)
	}
}

func TestKRAC122FirstPullback_DownTrend(t *testing.T) {
	prices := []float64{105, 103, 102, 104, 101}
	idx, kind := KRAC122FirstPullback(prices)
	if idx != 3 || kind != "FIRST" {
		t.Fatalf("expected pullback at 3, got %d %s", idx, kind)
	}
}

func TestKRAC122FirstPullback_NoPullback(t *testing.T) {
	prices := []float64{100, 101, 102, 103}
	idx, kind := KRAC122FirstPullback(prices)
	if kind != "NONE" {
		t.Fatalf("expected NONE, got %s", kind)
	}
	if idx != -1 {
		t.Fatalf("expected idx -1, got %d", idx)
	}
}
