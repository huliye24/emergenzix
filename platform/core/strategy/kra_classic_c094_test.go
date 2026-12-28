package strategy

import "testing"

func TestKRAC094PartialAndFullExecution(t *testing.T) {
	sim := KRAC094NewSimulation()

	if err := sim.PlaceOrder("A", "buy", 10, 100.0); err != nil {
		t.Fatalf("place order failed: %v", err)
	}

	// First partial fill of 6.
	fills, err := sim.Execute("A", 6)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	if len(fills) != 1 || fills[0].Quantity != 6 {
		t.Fatalf("expected single fill of 6, got %v", fills)
	}
	if sim.orders["A"].Remaining != 4 {
		t.Fatalf("expected remaining 4, got %d", sim.orders["A"].Remaining)
	}
	if sim.orders["A"].Status != KRAC094StatusPartial {
		t.Fatalf("expected status partial, got %s", sim.orders["A"].Status)
	}
	if pos := sim.Position(); pos != 6 {
		t.Fatalf("expected position 6, got %d", pos)
	}

	// Second partial that exhausts the order.
	fills, err = sim.Execute("A", 5)
	if err != nil {
		t.Fatalf("second execute failed: %v", err)
	}
	if len(fills) != 1 || fills[0].Quantity != 4 {
		t.Fatalf("expected final fill of 4, got %v", fills)
	}
	if sim.orders["A"].Remaining != 0 {
		t.Fatalf("expected remaining 0, got %d", sim.orders["A"].Remaining)
	}
	if sim.orders["A"].Status != KRAC094StatusFilled {
		t.Fatalf("expected status filled, got %s", sim.orders["A"].Status)
	}
	if pos := sim.Position(); pos != 10 {
		t.Fatalf("expected position 10, got %d", pos)
	}

	// Executing again should error.
	if _, err := sim.Execute("A", 1); err == nil {
		t.Fatalf("expected error on re‑executing filled order")
	}
}

func TestKRAC094CancelBehaviour(t *testing.T) {
	sim := KRAC094NewSimulation()
	if err := sim.PlaceOrder("B", "sell", 8, 200.0); err != nil {
		t.Fatalf("place order failed: %v", err)
	}

	// Partial match.
	fills, err := sim.Execute("B", 3)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	if pos := sim.Position(); pos != -3 {
		t.Fatalf("expected position -3 after partial sell, got %d", pos)
	}
	if len(fills) != 1 || fills[0].Quantity != 3 {
		t.Fatalf("expected fill of 3, got %v", fills)
	}

	// Cancel remaining.
	if err := sim.Cancel("B"); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	if sim.orders["B"].Status != KRAC094StatusCancelled {
		t.Fatalf("expected status cancelled, got %s", sim.orders["B"].Status)
	}
	if pos := sim.Position(); pos != -3 {
		t.Fatalf("position should remain -3 after cancel, got %d", pos)
	}

	// Execute after cancel should error.
	if _, err := sim.Execute("B", 1); err == nil {
		t.Fatalf("expected error executing cancelled order")
	}
}

func TestKRAC094RejectOnZeroMarketVolume(t *testing.T) {
	sim := KRAC094NewSimulation()
	if err := sim.PlaceOrder("C", "buy", 5, 150.0); err != nil {
		t.Fatalf("place order failed: %v", err)
	}
	fills, err := sim.Execute("C", 0)
	if err != nil {
		t.Fatalf("execute returned error on zero volume: %v", err)
	}
	if len(fills) != 0 {
		t.Fatalf("expected no fills, got %d", len(fills))
	}
	if sim.orders["C"].Status != KRAC094StatusRejected {
		t.Fatalf("expected status rejected, got %s", sim.orders["C"].Status)
	}
	if pos := sim.Position(); pos != 0 {
		t.Fatalf("expected position 0, got %d", pos)
	}
}

func TestKRAC094DuplicateOrderID(t *testing.T) {
	sim := KRAC094NewSimulation()
	if err := sim.PlaceOrder("D", "buy", 5, 120.0); err != nil {
		t.Fatalf("first place failed: %v", err)
	}
	if err := sim.PlaceOrder("D", "sell", 5, 110.0); err == nil {
		t.Fatalf("expected duplicate ID error, but succeeded")
	}
}
