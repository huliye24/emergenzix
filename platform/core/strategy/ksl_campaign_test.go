package strategy

import (
	"strings"
	"testing"
	"time"
)

func TestKSLCampaignString(t *testing.T) {
	camp := NewCampaign("sess-001")
	camp.Symbol = "BTC"
	camp.Strategy = map[string]any{"rule": "simple"}
	camp.Cycle = 2
	camp.TrainWindow = 10 * time.Minute
	camp.ValidWindow = 5 * time.Minute
	camp.Experiment = "exp-x"
	camp.ComputeLimit = 100
	camp.Counterexamples = []string{"ex1"}
	camp.NegativeControls = []string{"ctrl1"}
	camp.Freeze()

	s := camp.String()
	if !strings.Contains(s, "sess-001") {
		t.Fatalf("session ID missing in string: %s", s)
	}
	if !strings.Contains(s, "BTC") {
		t.Fatalf("symbol missing in string: %s", s)
	}
	if !strings.Contains(s, "simple") {
		t.Fatalf("strategy key not reflected: %s", s)
	}
	if !strings.Contains(s, "exp-x") {
		t.Fatalf("experiment missing: %s", s)
	}
	if !strings.Contains(s, "100") {
		t.Fatalf("compute limit missing: %s", s)
	}
	if !strings.Contains(s, "ex1") || !strings.Contains(s, "ctrl1") {
		t.Fatalf("examples or controls missing: %s", s)
	}
}
