package strategy

import "testing"

func TestGameMasterContext_Hash(t *testing.T) {
    // Create two identical contexts
    ctx1, err := NewGameMasterContext("BTCUSD", "Enter", 12345678, 0x1, "phase1", 0.5, []string{"eventA"}, "stage1", 1622520000, "inv1", []string{"order1"}, []string{"res1"}, "safe", false, true)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    ctx2, err := NewGameMasterContext("BTCUSD", "Enter", 12345678, 0x1, "phase1", 0.5, []string{"eventA"}, "stage1", 1622520000, "inv1", []string{"order1"}, []string{"res1"}, "safe", false, true)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if ctx1.Hash() != ctx2.Hash() {
        t.Fatalf("hash differs for identical contexts: %s vs %s", ctx1.Hash(), ctx2.Hash())
    }

    // Same fields but different symbol
    ctx3, err := NewGameMasterContext("ETHUSD", "Enter", 12345678, 0x1, "phase1", 0.5, []string{"eventA"}, "stage1", 1622520000, "inv1", []string{"order1"}, []string{"res1"}, "safe", false, true)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if ctx1.Hash() == ctx3.Hash() {
        t.Fatalf("hash identical for different symbols: %s", ctx1.Hash())
    }

    // Ensure hash length 64 hex
    if len(ctx1.Hash()) != 64 {
        t.Fatalf("hash length wrong, expected 64 got %d", len(ctx1.Hash()))
    }
}

func TestGameMasterContext_Validation(t *testing.T) {
    if _, err := NewGameMasterContext("", "Enter", 0, 0, "", 0, nil, "", 0, "", nil, nil, "", false, false); err == nil {
        t.Fatalf("expected error for empty symbol, got nil")
    }
    if _, err := NewGameMasterContext("BTCUSD", "", 0, 0, "", 0, nil, "", 0, "", nil, nil, "", false, false); err == nil {
        t.Fatalf("expected error for empty decision, got nil")
    }
}
