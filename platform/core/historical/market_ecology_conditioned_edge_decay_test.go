package historical

import "testing"

func TestME16ClassifyHealthy(t *testing.T) {
	inp := ME16EdgeDecayInput{
		Asset:   "BTC",
		Frozen:  false,
		Windows: []ME16EdgeWindow{{NetDiff: 10.0, Cost: 0}, {NetDiff: 5.0, Cost: 0}},
	}
	status, reason := ME16Classify(inp)
	if status != "healthy" {
		t.Fatalf("expected healthy, got %s: %s", status, reason)
	}
}

func TestME16ClassifyDecay(t *testing.T) {
	inp := ME16EdgeDecayInput{
		Asset:   "BTC",
		Frozen:  false,
		Windows: []ME16EdgeWindow{{NetDiff: 5.0, Cost: 0}, {NetDiff: -1.0, Cost: 2}},
	}
	status, reason := ME16Classify(inp)
	if status != "decay" {
		t.Fatalf("expected decay, got %s: %s", status, reason)
	}
}

func TestME16ClassifyInsufficient(t *testing.T) {
	inp := ME16EdgeDecayInput{Asset: "BTC", Frozen: false, Windows: []ME16EdgeWindow{{NetDiff: 5.0, Cost: 0}}}
	status, reason := ME16Classify(inp)
	if status != "insufficient" {
		t.Fatalf("expected insufficient, got %s: %s", status, reason)
	}
}

func TestME16ClassifyConflict(t *testing.T) {
	inp := ME16EdgeDecayInput{
		Asset:   "BTC",
		Frozen:  true,
		Windows: []ME16EdgeWindow{{NetDiff: 5.0, Cost: 0}, {NetDiff: -2.0, Cost: 0}},
	}
	status, reason := ME16Classify(inp)
	if status != "conflict" {
		t.Fatalf("expected conflict, got %s: %s", status, reason)
	}
}
