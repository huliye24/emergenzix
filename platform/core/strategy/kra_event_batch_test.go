package strategy

import "testing"

func TestKRAEventBatchSplitsConsistent(t *testing.T) {
	evts := []KRAEvent{{Seq: 1, Time: 1000, State: "A"}, {Seq: 2, Time: 2000, State: "B"}, {Seq: 3, Time: 3000, State: "C"}, {Seq: 4, Time: 4000, State: "D"}, {Seq: 5, Time: 5000, State: "E"}}
	batch := NewKRAEventBatch(evts)

	splitOne := batch.SplitOneByOne()
	splitSize2 := batch.SplitByBatchSize(2)
	splitMs := batch.SplitByMsBoundary()

	if err := batch.CompareSplits(splitOne, splitSize2, splitMs); err != nil {
		t.Fatalf("splits inconsistent: %v", err)
	}
}

func TestKRAEventBatchSplitFailure(t *testing.T) {
	evts := []KRAEvent{{Seq: 1, Time: 1000, State: "A"}, {Seq: 2, Time: 2000, State: "B"}}
	batch := NewKRAEventBatch(evts)
	// intentionally reorder to simulate error
	badSplit := [][]KRAEvent{{{Seq: 2, Time: 2000, State: "B"}}, {{Seq: 1, Time: 1000, State: "A"}}}
	if err := batch.CompareSplits(badSplit); err == nil {
		t.Fatalf("expected failure for reordered split, got nil")
	}
}
