package strategy

import (
	"testing"
	"time"
)

func KILFS08mkEvent(ts time.Time, factor string, status KILFS08Status) KILFS08FactorFailure {
	return KILFS08FactorFailure{Timestamp: ts, Factor: factor, KILFS08Status: status}
}

func KILFS08baseTime() time.Time { return time.Now().Add(-time.Minute) }

func TestKILFS08SingleFailureCluster(t *testing.T) {
	ts := KILFS08baseTime()
	evts := []KILFS08FactorFailure{KILFS08mkEvent(ts, "A", KILFS08StatusFailure)}
	cnt, err := KILFS08CountKFailureClusters(evts, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cnt != 1 {
		t.Fatalf("expected 1 cluster, got %d", cnt)
	}
	clusters, _ := KILFS08GenerateClusterStats(evts, 1)
	if len(clusters) != 1 {
		t.Fatalf("expected 1 cluster struct, got %d", len(clusters))
	}
	c := clusters[0]
	if c.Length != 1 || c.Lower != 1 || c.Upper != 1 {
		t.Fatalf("cluster stats wrong: %+v", c)
	}
}

func TestKILFS08AllFailMultipleTimestamps(t *testing.T) {
	ts0 := KILFS08baseTime()
	ts1 := ts0.Add(time.Second)
	evts := []KILFS08FactorFailure{
		KILFS08mkEvent(ts0, "A", KILFS08StatusFailure), KILFS08mkEvent(ts0, "B", KILFS08StatusFailure), KILFS08mkEvent(ts0, "C", KILFS08StatusFailure),
		KILFS08mkEvent(ts1, "A", KILFS08StatusFailure), KILFS08mkEvent(ts1, "B", KILFS08StatusFailure), KILFS08mkEvent(ts1, "C", KILFS08StatusFailure),
	}
	cnt, err := KILFS08CountKFailureClusters(evts, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cnt != 1 {
		t.Fatalf("expected 1 cluster, got %d", cnt)
	}
	clusters, _ := KILFS08GenerateClusterStats(evts, 3)
	if len(clusters) != 1 {
		t.Fatalf("expected 1 cluster, got %d", len(clusters))
	}
	c := clusters[0]
	if c.Length != 2 {
		t.Fatalf("expected cluster length 2, got %d", c.Length)
	}
}

func TestKILFS08OppositeRegimes(t *testing.T) {
	ts0 := KILFS08baseTime()
	ts1 := ts0.Add(time.Second)
	evts := []KILFS08FactorFailure{
		KILFS08mkEvent(ts0, "A", KILFS08StatusFailure), KILFS08mkEvent(ts0, "B", KILFS08StatusSuccess), KILFS08mkEvent(ts0, "C", KILFS08StatusSuccess),
		KILFS08mkEvent(ts1, "A", KILFS08StatusSuccess), KILFS08mkEvent(ts1, "B", KILFS08StatusSuccess), KILFS08mkEvent(ts1, "C", KILFS08StatusSuccess),
	}
	cnt, err := KILFS08CountKFailureClusters(evts, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cnt != 1 {
		t.Fatalf("expected 1 cluster, got %d", cnt)
	}
}

func TestKILFS08UnknownCrossK(t *testing.T) {
	ts := KILFS08baseTime()
	evts := []KILFS08FactorFailure{
		KILFS08mkEvent(ts, "A", KILFS08StatusFailure), KILFS08mkEvent(ts, "B", KILFS08StatusFailure),
		KILFS08mkEvent(KILFS08baseTime().Add(time.Minute), "C", KILFS08StatusSuccess), // ensures factor C in set
	}
	cnt, err := KILFS08CountKFailureClusters(evts, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cnt != 1 {
		t.Fatalf("expected 1 cluster, got %d", cnt)
	}
	clusters, _ := KILFS08GenerateClusterStats(evts, 2)
	c := clusters[0]
	if c.Lower != 2 || c.Upper != 3 {
		t.Fatalf("expected bounds 2-3, got %d-%d", c.Lower, c.Upper)
	}
}

func TestKILFS08ConsecutiveVsGap(t *testing.T) {
	ts0 := KILFS08baseTime()
	ts1 := ts0.Add(time.Second)
	ts2 := ts1.Add(time.Second)
	ts3 := ts2.Add(time.Second)
	evts := []KILFS08FactorFailure{
		KILFS08mkEvent(ts0, "A", KILFS08StatusFailure),
		KILFS08mkEvent(ts1, "A", KILFS08StatusFailure),
		KILFS08mkEvent(ts2, "A", KILFS08StatusSuccess),
		KILFS08mkEvent(ts3, "A", KILFS08StatusFailure),
	}
	clusters, err := KILFS08GenerateClusterStats(evts, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(clusters) != 2 {
		t.Fatalf("expected 2 clusters, got %d", len(clusters))
	}
	if clusters[0].Length != 2 || clusters[1].Length != 1 {
		t.Fatalf("cluster lengths wrong: %v", clusters)
	}
}

func TestKILFS08DuplicateEventError(t *testing.T) {
	ts := KILFS08baseTime()
	evts := []KILFS08FactorFailure{KILFS08mkEvent(ts, "A", KILFS08StatusFailure), KILFS08mkEvent(ts, "A", KILFS08StatusSuccess)}
	_, err := KILFS08CountKFailureClusters(evts, 1)
	if err == nil {
		t.Fatalf("expected error for duplicate event, got nil")
	}
}

func TestKILFS08FutureEventError(t *testing.T) {
	ts := time.Now().Add(5 * time.Minute)
	evts := []KILFS08FactorFailure{KILFS08mkEvent(ts, "A", KILFS08StatusFailure)}
	_, err := KILFS08CountKFailureClusters(evts, 1)
	if err == nil {
		t.Fatalf("expected future event error, got nil")
	}
}

// New Tests
func TestKILFS08ZeroEvents(t *testing.T) {
	evts := []KILFS08FactorFailure{}
	cnt, err := KILFS08CountKFailureClusters(evts, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cnt != 0 {
		t.Fatalf("expected 0 cluster, got %d", cnt)
	}
}

func TestKILFS08ThresholdGreaterThanFactorsError(t *testing.T) {
	ts := KILFS08baseTime()
	evts := []KILFS08FactorFailure{KILFS08mkEvent(ts, "A", KILFS08StatusFailure)}
	_, err := KILFS08CountKFailureClusters(evts, 2)
	if err == nil {
		t.Fatalf("expected error for threshold > factors, got nil")
	}
}
