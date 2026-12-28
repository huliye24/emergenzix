package historical

import "testing"

func TestME21CensusNoGaps(t *testing.T) {
	events := []ME21OrderEvent{
		{Sequence: 1, Timestamp: 1000, EventType: "snapshot", Venue: "X", Asset: "BTC"},
		{Sequence: 2, Timestamp: 1001, EventType: "delta", Venue: "X", Asset: "BTC"},
		{Sequence: 3, Timestamp: 1002, EventType: "delta", Venue: "X", Asset: "BTC"},
	}
	res, err := ME21Census("X", "BTC", events)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Continuous) != 1 || res.Continuous[0].Start != 1 || res.Continuous[0].End != 3 {
		t.Fatalf("expected continuous range 1-3, got %#v", res.Continuous)
	}
	if len(res.Gaps) != 0 || len(res.Unknown) != 0 {
		t.Fatalf("expected no gaps or unknown, got Gaps=%v, Unknown=%v", res.Gaps, res.Unknown)
	}
}

func TestME21CensusWithGap(t *testing.T) {
	events := []ME21OrderEvent{
		{Sequence: 1, Timestamp: 1000, EventType: "snapshot", Venue: "X", Asset: "BTC"},
		{Sequence: 2, Timestamp: 1001, EventType: "delta", Venue: "X", Asset: "BTC"},
		{Sequence: 4, Timestamp: 1003, EventType: "delta", Venue: "X", Asset: "BTC"}, // gap 3
	}
	res, err := ME21Census("X", "BTC", events)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Gaps) != 1 || res.Gaps[0].Start != 3 || res.Gaps[0].End != 3 {
		t.Fatalf("expected gap 3, got %#v", res.Gaps)
	}
}

func TestME21CensusDuplicateAndReverse(t *testing.T) {
	events := []ME21OrderEvent{
		{Sequence: 1, Timestamp: 1000, EventType: "snapshot", Venue: "X", Asset: "BTC"},
		{Sequence: 2, Timestamp: 1001, EventType: "delta", Venue: "X", Asset: "BTC"},
		{Sequence: 2, Timestamp: 1002, EventType: "delta", Venue: "X", Asset: "BTC"}, // duplicate
		{Sequence: 1, Timestamp: 1003, EventType: "delta", Venue: "X", Asset: "BTC"}, // reverse
	}
	res, _ := ME21Census("X", "BTC", events)
	if len(res.Unknown) != 2 {
		t.Fatalf("expected 2 unknown events, got %#v", res.Unknown)
	}
	if len(res.Continuous) != 0 {
		t.Fatalf("expected no continuous range, got %#v", res.Continuous)
	}
}
