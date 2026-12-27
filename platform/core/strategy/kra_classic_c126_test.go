package strategy

import "testing"

// helper to initialize a context with provided language events
func KRAC126newTestContext(events []string) (*GameMasterContext, error) {
	return NewGameMasterContext("BTCUSD", "Enter", 123456, 0x1, "phase1", 0.5, events,
		"stage1", 1622520000, "v1", []string{"order1"}, []string{"res1"}, "safe", false, true)
}

func TestKRAC126Trigger_Present(t *testing.T) {
	ctx, err := KRAC126newTestContext([]string{"pivot_event", "other_event"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	kr := KRAC126Strategy{}
	if !kr.Trigger(ctx) {
		t.Fatalf("expected trigger to be true when pivot_event present")
	}
}

func TestKRAC126Trigger_Absent(t *testing.T) {
	ctx, err := KRAC126newTestContext([]string{"none_event"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	kr := KRAC126Strategy{}
	if kr.Trigger(ctx) {
		t.Fatalf("expected trigger to be false when pivot_event absent")
	}
}

func TestKRAC126Trigger_NilContext(t *testing.T) {
	kr := KRAC126Strategy{}
	if kr.Trigger(nil) {
		t.Fatalf("expected trigger to be false for nil context")
	}
}
