package strategy

import "testing"

func TestKRAC156ClassicC156Decision_Trends(t *testing.T) {
	// Positive divergence – expect Bull trend and buy signal
	ctx1, err := NewGameMasterContext("BTCUSD", "Enter", 123, 0, "Phase1", 0.7, []string{"evt"}, "stage", 1, "inv", []string{}, []string{}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	dec1 := KRAC156NewClassicC156Decision(ctx1)
	if dec1.Trend != "Bull" {
		t.Fatalf("expected Bull trend, got %s", dec1.Trend)
	}
	if dec1.Signal != 1 {
		t.Fatalf("expected Signal 1, got %d", dec1.Signal)
	}
	if dec1.Position != 1.0 {
		t.Fatalf("expected Position 1.0, got %f", dec1.Position)
	}

	// Negative divergence – expect Bear trend and sell signal
	ctx2, err := NewGameMasterContext("ETHUSD", "Enter", 456, 0, "Phase2", -0.8, []string{"evt"}, "stage", 1, "inv", []string{}, []string{}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	dec2 := KRAC156NewClassicC156Decision(ctx2)
	if dec2.Trend != "Bear" {
		t.Fatalf("expected Bear trend, got %s", dec2.Trend)
	}
	if dec2.Signal != -1 {
		t.Fatalf("expected Signal -1, got %d", dec2.Signal)
	}
	if dec2.Position != 1.0 {
		t.Fatalf("expected Position 1.0, got %f", dec2.Position)
	}

	// Neutral – no signal
	ctx3, err := NewGameMasterContext("XRPUSD", "Enter", 789, 0, "Phase3", 0.0, []string{"evt"}, "stage", 1, "inv", []string{}, []string{}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	dec3 := KRAC156NewClassicC156Decision(ctx3)
	if dec3.Trend != "Neutral" {
		t.Fatalf("expected Neutral trend, got %s", dec3.Trend)
	}
	if dec3.Signal != 0 {
		t.Fatalf("expected Signal 0, got %d", dec3.Signal)
	}
	if dec3.Position != 0.0 {
		t.Fatalf("expected Position 0.0, got %f", dec3.Position)
	}
}
