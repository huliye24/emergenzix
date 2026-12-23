package ktb

import (
	"os"
	"testing"
)

func TestKILCycleCheckpoint(t *testing.T) {
	c := NewCheckpoint()
	// Scenario: discovery, intent, confirm
	c.AddDiscovery("src1", 1)
	if st, ok := c.GetState("src1"); !ok || st.Watermark != 1 {
		t.Fatalf("expected watermark 1, got %v", st)
	}
	if err := c.AddIntent("src1", "int1"); err != nil {
		t.Fatalf("add intent error: %v", err)
	}
	if st, _ := c.GetState("src1"); !st.Intents["int1"] {
		t.Fatalf("intent not pending after add")
	}
	if err := c.ConfirmIntent("src1", "int1"); err != nil {
		t.Fatalf("confirm error: %v", err)
	}
	if st, _ := c.GetState("src1"); st.Intents["int1"] || !st.Confirmed["int1"] {
		t.Fatalf("intent not moved to confirmed")
	}
	// Confirm without pending intent should error
	if err := c.ConfirmIntent("src1", "int2"); err == nil {
		t.Fatalf("expected error when confirming unsubmitted intent")
	}
	// Persistence test
	tmp, err := os.MkdirTemp("", "ktbchk-")
	if err != nil {
		t.Fatalf("tmp dir error: %v", err)
	}
	defer os.RemoveAll(tmp)
	if err := c.Save(tmp); err != nil {
		t.Fatalf("save error: %v", err)
	}
	// Load into new checkpoint
	c2 := NewCheckpoint()
	if err := c2.Load(tmp); err != nil {
		t.Fatalf("load error: %v", err)
	}
	if st, ok := c2.GetState("src1"); !ok || !st.Confirmed["int1"] {
		t.Fatalf("state not persisted correctly, got %v, ok=%v", st, ok)
	}
}
