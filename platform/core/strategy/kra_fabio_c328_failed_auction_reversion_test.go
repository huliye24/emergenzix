package strategy

import "testing"

func TestKRAFABIOC328DetectReversionSequence_Full(t *testing.T) {
	events := []string{"PRE", "LEAVE", "MID", "FAIL", "BOGUS", "REENTER", "POST"}
	l, f, r, err := KRAFABIOC328DetectReversionSequence(events)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !l || !f || !r {
		t.Fatalf("expected all phases true, got L=%t F=%t R=%t", l, f, r)
	}
}

func TestKRAFABIOC328DetectReversionSequence_Incomplete(t *testing.T) {
	events := []string{"LEAVE", "MID", "FAIL"}
	l, f, r, err := KRAFABIOC328DetectReversionSequence(events)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !l || !f {
		t.Fatalf("expected leaving and failure true, got L=%t F=%t", l, f)
	}
	if r {
		t.Fatalf("expected reenter false, got true")
	}
}

func TestKRAFABIOC328DetectReversionSequence_Order(t *testing.T) {
	events := []string{"FAIL", "LEAVE", "REENTER"}
	l, f, r, _ := KRAFABIOC328DetectReversionSequence(events)
	if l || f || r {
		t.Fatalf("expected all false due to wrong order, got L=%t F=%t R=%t", l, f, r)
	}
}
