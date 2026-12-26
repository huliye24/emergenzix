package strategy

import "testing"

func TestKraClassicC194_EnterAndEvaluateUp(t *testing.T) {
	k := NewKraClassicC194()
	if err := k.Enter(100.0, 1, "UP"); err != nil {
		t.Fatalf("enter error: %v", err)
	}
	// price moves up – assumption holds
	if exit, _ := k.EvaluateSignal(110.0, 2); exit {
		t.Fatalf("unexpected exit when price rises")
	}
	// price drops – assumption fails
	if exit, _ := k.EvaluateSignal(90.0, 3); !exit {
		t.Fatalf("expected exit when price falls")
	}
	if !k.Exited() {
		t.Fatalf("strategy state not exited")
	}
}

func TestKraClassicC194_EnterAndEvaluateDown(t *testing.T) {
	k := NewKraClassicC194()
	if err := k.Enter(100.0, 1, "DOWN"); err != nil {
		t.Fatalf("enter error: %v", err)
	}
	// price goes down – assumption holds
	if exit, _ := k.EvaluateSignal(90.0, 2); exit {
		t.Fatalf("unexpected exit when price declines")
	}
	// price goes up – assumption fails
	if exit, _ := k.EvaluateSignal(110.0, 3); !exit {
		t.Fatalf("expected exit when price rises")
	}
}

func TestKraClassicC194_NoEntry(t *testing.T) {
	k := NewKraClassicC194()
	if exit, _ := k.EvaluateSignal(100.0, 1); exit {
		t.Fatalf("unexpected exit with no entry")
	}
}

func TestKraClassicC194_InvalidAssumption(t *testing.T) {
	k := NewKraClassicC194()
	if err := k.Enter(100.0, 1, "SIDEWAYS"); err == nil {
		t.Fatalf("expected error for unsupported assumption")
	}
}
