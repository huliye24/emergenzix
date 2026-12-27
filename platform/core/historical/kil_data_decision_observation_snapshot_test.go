package historical

import (
	"testing"
	"time"
)

func TestKILDA13BuildSnapshotSuccess(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	obs := KILDA13Observation{
		DecisionID:       "D1",
		Instrument:       "BTCUSD",
		Venue:            "NYSE",
		Contract:         "C1",
		SourceEvent:      "E1",
		Timestamp:        time.Now(),
		FeatureID:        "F1",
		EvaluatorVersion: "v1",
		StrategyVersion:  "s1",
		DatasetRevision:  "rev1",
	}
	snap, err := KILDA13BuildSnapshot([]KILDA13Observation{obs}, cutoff)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snap.CanonicalHash == "" {
		t.Fatalf("canonical hash should not be empty")
	}
}

func TestKILDA13BuildSnapshotDuplicateFeature(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	obs1 := KILDA13Observation{DecisionID: "D1", Instrument: "BTCUSD", Venue: "NYSE", Contract: "C1", SourceEvent: "E1", Timestamp: time.Now(), FeatureID: "F1", EvaluatorVersion: "v1", StrategyVersion: "s1", DatasetRevision: "rev1"}
	obs2 := KILDA13Observation{DecisionID: "D1", Instrument: "BTCUSD", Venue: "NYSE", Contract: "C1", SourceEvent: "E2", Timestamp: time.Now(), FeatureID: "F1", EvaluatorVersion: "v1", StrategyVersion: "s1", DatasetRevision: "rev1"}
	_, err := KILDA13BuildSnapshot([]KILDA13Observation{obs1, obs2}, cutoff)
	if err == nil || err.Error() != "duplicate feature ID observed" {
		t.Fatalf("expected duplicate feature error, got %v", err)
	}
}

func TestKILDA13BuildSnapshotInstrumentMismatch(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	obs1 := KILDA13Observation{DecisionID: "D1", Instrument: "BTCUSD", Venue: "NYSE", Contract: "C1", SourceEvent: "E1", Timestamp: time.Now(), FeatureID: "F1", EvaluatorVersion: "v1", StrategyVersion: "s1", DatasetRevision: "rev1"}
	obs2 := KILDA13Observation{DecisionID: "D1", Instrument: "ETHUSD", Venue: "NYSE", Contract: "C1", SourceEvent: "E2", Timestamp: time.Now(), FeatureID: "F2", EvaluatorVersion: "v1", StrategyVersion: "s1", DatasetRevision: "rev1"}
	_, err := KILDA13BuildSnapshot([]KILDA13Observation{obs1, obs2}, cutoff)
	if err == nil || err.Error() != "observation decision context mismatch" {
		t.Fatalf("expected decision context mismatch error, got %v", err)
	}
}

func TestKILDA13BuildSnapshotLateArrival(t *testing.T) {
	cutoff := time.Now().Add(1 * time.Hour)
	future := time.Now().Add(2 * time.Hour)
	obs := KILDA13Observation{DecisionID: "D1", Instrument: "BTCUSD", Venue: "NYSE", Contract: "C1", SourceEvent: "E1", Timestamp: future, FeatureID: "F1", EvaluatorVersion: "v1", StrategyVersion: "s1", DatasetRevision: "rev1"}
	_, err := KILDA13BuildSnapshot([]KILDA13Observation{obs}, cutoff)
	if err == nil || err.Error() != "observation timestamp after decision cutoff" {
		t.Fatalf("expected timestamp after cutoff error, got %v", err)
	}
}
