package historical

import (
	"testing"
	"time"
)

func TestExecuteMissingDepthOrQueue(t *testing.T) {
	he := NewHorizonExecution()
	dec := Decision{Timestamp: time.Now(), Action: "BUY", Amount: 100}
	_, err := he.Execute(dec, 101.0, time.Minute, false, false, time.Now())
	if err != ErrMissingDepthQueue {
		t.Fatalf("expected ErrMissingDepthQueue, got %v", err)
	}
}

func TestExecuteStaleQuote(t *testing.T) {
	he := NewHorizonExecution()
	now := time.Now()
	dec := Decision{Timestamp: now, Action: "SELL", Amount: 50}
	// Market time 2 minutes after decision but horizon 1 minute.
	_, err := he.Execute(dec, 99.0, time.Minute, true, true, now.Add(2*time.Minute))
	if err != ErrStaleQuote {
		t.Fatalf("expected ErrStaleQuote, got %v", err)
	}
}

func TestCostDifferenceBetweenHorizon(t *testing.T) {
	he := NewHorizonExecution()
	now := time.Now()
	dec := Decision{Timestamp: now, Action: "BUY", Amount: 200}

	cost1m, err1 := he.Execute(dec, 100.0, time.Minute, true, true, now)
	if err1 != nil {
		t.Fatalf("unexpected error for 1m horizon: %v", err1)
	}
	cost15m, err15 := he.Execute(dec, 100.0, 15*time.Minute, true, true, now)
	if err15 != nil {
		t.Fatalf("unexpected error for 15m horizon: %v", err15)
	}
	if !(cost15m > cost1m) {
		t.Fatalf("expected 15m cost %v to exceed 1m cost %v", cost15m, cost1m)
	}
}

func TestPartialFillCost(t *testing.T) {
	he := NewHorizonExecution()
	now := time.Now()
	dec := Decision{Timestamp: now, Action: "BUY", Amount: 100}

	fullCost, _ := he.Execute(dec, 100.0, time.Minute, true, true, now)
	partialCost, err := he.PartialCost(dec, 50, 100.0, time.Minute, true, true, now)
	if err != nil {
		t.Fatalf("unexpected error on partial cost: %v", err)
	}
	// Since partial amount is half, cost should approximately be half.
	if partialCost < fullCost/2-1e-6 || partialCost > fullCost/2+1e-6 {
		t.Fatalf("partial cost %v not roughly half of full cost %v", partialCost, fullCost)
	}
}

func TestDuplicateFill(t *testing.T) {
	he := NewHorizonExecution()
	now := time.Now()
	dec := Decision{Timestamp: now, Action: "SELL", Amount: 30}
	_, err1 := he.Execute(dec, 105.0, time.Minute, true, true, now)
	if err1 != nil {
		t.Fatalf("unexpected error on first execute: %v", err1)
	}
	_, err2 := he.Execute(dec, 105.0, time.Minute, true, true, now)
	if err2 != ErrDuplicateFill {
		t.Fatalf("expected ErrDuplicateFill, got %v", err2)
	}
}
