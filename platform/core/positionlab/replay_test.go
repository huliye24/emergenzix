package positionlab

import (
	"math"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestReplayDeterministicEventAndMarkSequence(t *testing.T) {
	entry := Event{
		ID: "entry-1", Kind: EventEntry, TimestampMS: 1000, DataCutoffMS: 900,
		Instrument: "BTCUSDT", Side: domain.Long, TrancheID: "t1",
		Quantity: 1, Price: 100, StopPrice: 95, Fee: 1, Reason: "fixture",
	}
	exit := Event{
		ID: "exit-1", Kind: EventExit, TimestampMS: 3000, DataCutoffMS: 2900,
		Instrument: "BTCUSDT", Quantity: 1, Price: 110, Fee: 1, Reason: "fixture exit",
	}
	steps := []ReplayStep{
		{TimestampMS: 1000, Event: &entry},
		{TimestampMS: 2000, MarkPrice: 105},
		{TimestampMS: 3000, Event: &exit},
	}
	first, err := Replay(10000, steps)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Replay(10000, steps)
	if err != nil {
		t.Fatal(err)
	}
	if first.LedgerDigest != second.LedgerDigest {
		t.Fatal("same frozen input must produce same ledger digest")
	}
	if math.Abs(first.Metrics.FinalEquity-10008) > 1e-9 {
		t.Fatalf("final equity %.8f want 10008", first.Metrics.FinalEquity)
	}
	if first.Snapshots[1].PositionQty != 1 || first.Snapshots[1].OpenRisk != 5 {
		t.Fatalf("unexpected intermediate snapshot: %+v", first.Snapshots[1])
	}
}

func TestReplayRejectsNonMonotonicTime(t *testing.T) {
	_, err := Replay(1000, []ReplayStep{
		{TimestampMS: 2000, MarkPrice: 100},
		{TimestampMS: 1000, MarkPrice: 101},
	})
	if err == nil {
		t.Fatal("expected non-monotonic replay rejection")
	}
}
