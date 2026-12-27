package paper

import (
	"math"
	"testing"
)

func TestEvaluateVantaChallenge_Pass(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 120},
		{Timestamp: 30000, Equity: 120},
		{Timestamp: 60000, Equity: 120},
		{Timestamp: 90000, Equity: 120},
		{Timestamp: 120000, Equity: 120},
		{Timestamp: 150000, Equity: 120},
		{Timestamp: 180000, Equity: 120},
		{Timestamp: 210000, Equity: 120},
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "passed" {
		t.Fatalf("expected passed, got %s", res.Status)
	}
	if res.EndTime != 180000 {
		t.Fatalf("expected end time 180000, got %d", res.EndTime)
	}
}

func TestEvaluateVantaChallenge_DailyLoss(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 86400000, Equity: 96}, // 4% loss from previous day
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "eliminated" || res.Reason != "daily loss threshold exceeded" {
		t.Fatalf("expected elimination due to daily loss, got status %s reason %s", res.Status, res.Reason)
	}
	if res.EndTime != 86400000 {
		t.Fatalf("expected end time 86400000, got %d", res.EndTime)
	}
}

func TestEvaluateVantaChallenge_InitialLoss(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 86400000, Equity: 94}, // 6% loss relative to initial
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "eliminated" || res.Reason != "initial loss threshold exceeded" {
		t.Fatalf("expected elimination due to initial loss, got status %s reason %s", res.Status, res.Reason)
	}
}

func TestEvaluateVantaChallenge_PassResetIncomplete(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 120},
		{Timestamp: 30000, Equity: 120},
		{Timestamp: 60000, Equity: 120},
		{Timestamp: 90000, Equity: 120},
		{Timestamp: 120000, Equity: 105}, // reset
		{Timestamp: 150000, Equity: 120},
		{Timestamp: 180000, Equity: 120},
		{Timestamp: 210000, Equity: 120},
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "incomplete" {
		t.Fatalf("expected incomplete, got %s", res.Status)
	}
}

func TestEvaluateVantaChallenge_179Seconds(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 120},
		{Timestamp: 100000, Equity: 120},
		{Timestamp: 179000, Equity: 120},
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "incomplete" {
		t.Fatalf("expected incomplete due to 179s, got %s", res.Status)
	}
}

func TestEvaluateVantaChallenge_OutOfOrder(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 50000, Equity: 110},
		{Timestamp: 40000, Equity: 120}, // out of order
	}
	_, err := EvaluateVantaChallenge(initial, snaps)
	if err == nil {
		t.Fatalf("expected error for out of order snapshots")
	}
}

func TestEvaluateVantaChallenge_NonFiniteEquity(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 50000, Equity: math.NaN()},
	}
	_, err := EvaluateVantaChallenge(initial, snaps)
	if err == nil {
		t.Fatalf("expected error for non‑finite equity")
	}
}

func TestEvaluateVantaChallenge_DuplicateTimestamp(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 50000, Equity: 110},
		{Timestamp: 50000, Equity: 120}, // duplicate timestamp
	}
	_, err := EvaluateVantaChallenge(initial, snaps)
	if err == nil {
		t.Fatalf("expected error for duplicate timestamp")
	}
}
