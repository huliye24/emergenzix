package strategy

import "testing"

func TestKRAC114KRAClassicC114_New(t *testing.T) {
	k := KRAC114NewKRAClassicC114()
	if k.ID != "C114" {
		t.Fatalf("expected ID C114, got %s", k.ID)
	}
	if k.Version != 1 {
		t.Fatalf("expected Version 1, got %d", k.Version)
	}
}

func TestKRAC114KRAClassicC114_Run(t *testing.T) {
	ctx, err := NewGameMasterContext("BTCUSD", "Enter", 123456, 0x1, "phase1", 0.5, []string{"conv1"}, "stage1", 1622520000, "v1", []string{"order1"}, []string{"res1"}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error creating context: %v", err)
	}
	k := KRAC114NewKRAClassicC114()
	if err := k.Run(ctx); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
}
