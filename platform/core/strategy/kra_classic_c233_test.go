package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestNetProfitPositive(t *testing.T) {
	bars := []domain.Bar{{Open: 100, Close: 100}, {Open: 100, Close: 110}}
	profit, ok := NetProfit(bars, 0)
	if !ok {
		t.Fatalf("expected ok for sufficient bars")
	}
	if profit <= 0 {
		t.Fatalf("expected positive profit but got %f", profit)
	}
}

func TestNetProfitNegative(t *testing.T) {
	bars := []domain.Bar{{Open: 100, Close: 100}, {Open: 100, Close: 90}}
	profit, ok := NetProfit(bars, 0)
	if !ok {
		t.Fatalf("expected ok for sufficient bars")
	}
	if profit >= 0 {
		t.Fatalf("expected negative profit but got %f", profit)
	}
}

func TestNetProfitWithCost(t *testing.T) {
	bars := []domain.Bar{{Open: 100, Close: 100}, {Open: 100, Close: 105}}
	profit, _ := NetProfit(bars, 10) // cost higher than price diff
	if profit > 0 {
		t.Fatalf("expected net loss after cost, got %f", profit)
	}
}

func TestFirstNetProfitExit(t *testing.T) {
	bars := []domain.Bar{{Open: 100, Close: 100}, {Open: 100, Close: 110}}
	if !FirstNetProfitExit(bars, 0) {
		t.Fatalf("expected true for positive profit")
	}
	bars = []domain.Bar{{Open: 100, Close: 100}, {Open: 100, Close: 90}}
	if FirstNetProfitExit(bars, 0) {
		t.Fatalf("expected false for negative profit")
	}
	bars = []domain.Bar{{Open: 100, Close: 100}, {Open: 100, Close: 105}}
	if FirstNetProfitExit(bars, 10) {
		t.Fatalf("expected false when cost outweighs profit")
	}
}

func TestFirstNetProfitExitInsufficientBars(t *testing.T) {
	bars := []domain.Bar{{Open: 100, Close: 100}}
	if FirstNetProfitExit(bars, 0) {
		t.Fatalf("expected false when less than two bars")
	}
}
