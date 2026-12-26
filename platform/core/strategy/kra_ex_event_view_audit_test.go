package strategy

import "testing"

func TestCompareEventPrefixes_SamePrefix(t *testing.T) {
	a := []EventSnapshot{{WorldID: "W1", Sequence: 1, MarketTimestamp: 100, Availability: true, PayloadDigest: "abc", SnapshotVersion: 1}, {WorldID: "W1", Sequence: 2, MarketTimestamp: 200, Availability: true, PayloadDigest: "def", SnapshotVersion: 1}}
	b := []EventSnapshot{{WorldID: "W1", Sequence: 1, MarketTimestamp: 100, Availability: true, PayloadDigest: "abc", SnapshotVersion: 1}, {WorldID: "W1", Sequence: 2, MarketTimestamp: 200, Availability: true, PayloadDigest: "def", SnapshotVersion: 1}}
	if !CompareEventPrefixes(a, b, 2) {
		t.Errorf("expected prefixes to match")
	}
}

func TestCompareEventPrefixes_DifferentTimestamp(t *testing.T) {
	a := []EventSnapshot{{WorldID: "W1", Sequence: 1, MarketTimestamp: 100, Availability: true, PayloadDigest: "abc", SnapshotVersion: 1}}
	b := []EventSnapshot{{WorldID: "W1", Sequence: 1, MarketTimestamp: 101, Availability: true, PayloadDigest: "abc", SnapshotVersion: 1}}
	if CompareEventPrefixes(a, b, 1) {
		t.Errorf("expected mismatch due to timestamp")
	}
}

func TestCompareEventPrefixes_ExtraFutureEvent(t *testing.T) {
	a := []EventSnapshot{{WorldID: "W1", Sequence: 1, MarketTimestamp: 100, Availability: true, PayloadDigest: "abc", SnapshotVersion: 1}}
	b := []EventSnapshot{{WorldID: "W1", Sequence: 1, MarketTimestamp: 100, Availability: true, PayloadDigest: "abc", SnapshotVersion: 1}, {WorldID: "W1", Sequence: 2, MarketTimestamp: 200, Availability: true, PayloadDigest: "def", SnapshotVersion: 1}}
	if !CompareEventPrefixes(a, b, 1) {
		t.Errorf("expected match as cutoff ignores extra events")
	}
}

func TestCompareEventPrefixes_MissingEvent(t *testing.T) {
	a := []EventSnapshot{{WorldID: "W1", Sequence: 1, MarketTimestamp: 100, Availability: true, PayloadDigest: "abc", SnapshotVersion: 1}}
	b := []EventSnapshot{}
	if CompareEventPrefixes(a, b, 1) {
		t.Errorf("expected false due to missing event in second slice")
	}
}

func TestVerifyArmRecords_Same(t *testing.T) {
	a := []ArmRecord{{ObservedSequence: 1, Decisions: []string{"buy"}}}
	b := []ArmRecord{{ObservedSequence: 1, Decisions: []string{"buy"}}}
	if !VerifyArmRecords(a, b) {
		t.Errorf("expected arm records to match")
	}
}

func TestVerifyArmRecords_DifferentDecision(t *testing.T) {
	a := []ArmRecord{{ObservedSequence: 1, Decisions: []string{"buy"}}}
	b := []ArmRecord{{ObservedSequence: 1, Decisions: []string{"sell"}}}
	if VerifyArmRecords(a, b) {
		t.Errorf("expected mismatch due to different decision")
	}
}
