package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestT900x337ADX_InsufficientData(t *testing.T) {
	bars := []domain.Bar{{High: 10, Low: 5, Close: 7}}
	if val := T900x337ADX(bars, 3); val != 0 {
		t.Fatalf("expected 0 for insufficient data, got %v", val)
	}
}

func TestT900x337ADX_FlatData(t *testing.T) {
	bars := []domain.Bar{{High: 10, Low: 10, Close: 10}, {High: 10, Low: 10, Close: 10}, {High: 10, Low: 10, Close: 10}, {High: 10, Low: 10, Close: 10}}
	if val := T900x337ADX(bars, 3); val != 0 {
		t.Fatalf("expected 0 for flat data, got %v", val)
	}
}

func TestT900x337ADX_TrendingData(t *testing.T) {
	bars := []domain.Bar{ // Period 3, 4 bars
		{High: 1, Low: 0, Close: 0.5},
		{High: 2, Low: 0, Close: 1.5},
		{High: 3, Low: 0, Close: 2.5},
		{High: 4, Low: 0, Close: 3.5},
	}
	val := T900x337ADX(bars, 3)
	if val <= 0 || val > 100 {
		t.Fatalf("ADX expected to be in (0,100], got %v", val)
	}
}

func TestT900x337TrendStrength(t *testing.T) {
	bars := []domain.Bar{ // Strong trend
		{High: 1, Low: 0, Close: 0.5},
		{High: 2, Low: 0, Close: 1.5},
		{High: 3, Low: 0, Close: 2.5},
		{High: 4, Low: 0, Close: 3.5},
	}
	if strength := T900x337TrendStrength(bars, 3); strength != "STRONG" {
		t.Fatalf("expected STRONG, got %s", strength)
	}
}
