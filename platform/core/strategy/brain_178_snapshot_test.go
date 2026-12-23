package strategy

import "testing"

func TestBrain178C1DecisionFrame_Freeze(t *testing.T) {
	ctx, err := NewGameMasterContext("BTCUSD", "Enter", 123456, 0x1, "phase1", 0.5, []string{"conv1"}, "stage1", 1622520000, "v1", []string{"order1"}, []string{"res1"}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	df := NewBrain178C1DecisionFrame(ctx)
	originalHash := ctx.Hash()

	// Mutate original slices
	ctx.LanguageEvents = append(ctx.LanguageEvents, "conv2")
	ctx.PendingOrders = append(ctx.PendingOrders, "order2")
	ctx.Reservations = append(ctx.Reservations, "res2")

	// The snapshot must remain unchanged
	if len(df.LanguageEvents) != 1 {
		t.Fatalf("snapshot LanguageEvents mutated: len=%d", len(df.LanguageEvents))
	}
	if len(df.PendingOrders) != 1 {
		t.Fatalf("snapshot PendingOrders mutated: len=%d", len(df.PendingOrders))
	}
	if len(df.Reservations) != 1 {
		t.Fatalf("snapshot Reservations mutated: len=%d", len(df.Reservations))
	}

	// Hash should match the original context's hash
	if df.Hash != originalHash {
		t.Fatalf("hash mismatch: snapshot=%s expected=%s", df.Hash, ctx.Hash())
	}
}

func TestBrain178C1ResearchBrief_Freeze(t *testing.T) {
	ctx, err := NewGameMasterContext("BTCUSD", "Enter", 123456, 0x1, "phase1", 0.5, []string{"conv1"}, "stage1", 1622520000, "v1", []string{"order1"}, []string{"res1"}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reb := NewBrain178C1ResearchBrief(ctx)
	originalHash := ctx.Hash()

	// Mutate original context's language events
	ctx.LanguageEvents = append(ctx.LanguageEvents, "conv2")

	if len(reb.LanguageEvents) != 1 {
		t.Fatalf("research brief LanguageEvents mutated: len=%d", len(reb.LanguageEvents))
	}

	// Hash should match original context's hash
	if reb.Hash != originalHash {
		t.Fatalf("hash mismatch: research=%s expected=%s", reb.Hash, ctx.Hash())
	}
}
