package strategy

import "testing"

func TestKRAC166KRAClassicC166DecisionFrame_Freeze(t *testing.T) {
	ctx, err := NewGameMasterContext("ETHUSD", "Enter", 987654, 0x1, "phaseX", 0.7, []string{"event1"}, "stageA", 1622600000, "ver1", []string{"ord1"}, []string{"res1"}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	frame := KRAC166NewKRAClassicC166DecisionFrame(ctx)
	originalHash := ctx.Hash()

	// Mutate the original context after snapshot creation.
	ctx.LanguageEvents = append(ctx.LanguageEvents, "event2")
	ctx.PendingOrders = append(ctx.PendingOrders, "ord2")
	ctx.Reservations = append(ctx.Reservations, "res2")

	// The snapshot must remain unchanged.
	if frame.DivergenceScore != ctx.DivergenceScore {
		t.Fatalf("snapshot DivergenceScore mutated: %f vs %f", frame.DivergenceScore, ctx.DivergenceScore)
	}
	if frame.Symbol != ctx.Symbol {
		t.Fatalf("snapshot Symbol mutated: %s vs %s", frame.Symbol, ctx.Symbol)
	}
	if frame.Inventory != ctx.Inventory {
		t.Fatalf("snapshot Inventory mutated: %s vs %s", frame.Inventory, ctx.Inventory)
	}

	// Hash should match the original context's hash.
	if frame.Hash != originalHash {
		t.Fatalf("hash mismatch: %s expected %s", frame.Hash, originalHash)
	}
}
