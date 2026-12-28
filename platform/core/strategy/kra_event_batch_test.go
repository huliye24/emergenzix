package strategy

import (
	"math/rand"
	"testing"
)

// helper to generate unique seq events
func initEvents(count int, startSeq uint64, startTime int64, inc int64) []KRAEvent {
	evts := make([]KRAEvent, count)
	for i := 0; i < count; i++ {
		evts[i] = KRAEvent{Seq: startSeq + uint64(i), Time: startTime + inc*int64(i), State: ""}
	}
	return evts
}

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

func TestDuplicateSequenceOrderPreserved(t *testing.T) {
	// events with duplicate Seq but different timestamps
	evts := []KRAEvent{{Seq: 1, Time: 1000, State: "A"}, {Seq: 2, Time: 2000, State: "B"}, {Seq: 2, Time: 1500, State: "C"}, {Seq: 3, Time: 3000, State: "D"}}
	batch := NewKRAEventBatch(evts)
	expected := []KRAEvent{{Seq: 1, Time: 1000, State: "A"}, {Seq: 2, Time: 2000, State: "B"}, {Seq: 2, Time: 1500, State: "C"}, {Seq: 3, Time: 3000, State: "D"}}
	got := batch.events
	if len(got) != len(expected) {
		t.Fatalf("expected %d events, got %d", len(expected), len(got))
	}
	for i := range expected {
		if got[i] != expected[i] {
			t.Fatalf("event %d differs: expected %+v got %+v", i, expected[i], got[i])
		}
	}
}

func TestEmptyBatch(t *testing.T) {
	batch := NewKRAEventBatch(nil)
	if len(batch.events) != 0 {
		t.Fatalf("expected empty batch, got %d events", len(batch.events))
	}
}

func TestMaxUint64Sequence(t *testing.T) {
	const max = ^uint64(0)
	evts := []KRAEvent{{Seq: max - 1, Time: 1000, State: "A"}, {Seq: max, Time: 2000, State: "B"}}
	batch := NewKRAEventBatch(evts)
	if batch.events[0].Seq != max-1 || batch.events[1].Seq != max {
		t.Fatalf("expected sorted by seq with max uint64, got %v", batch.events)
	}
}

// Benchmarks
func benchmarkNewKRAEventBatch(b *testing.B, evts []KRAEvent) {
	for i := 0; i < b.N; i++ {
		NewKRAEventBatch(evts)
	}
}

func benchmarkOldKRAEventBatch(b *testing.B, evts []KRAEvent) {
	for i := 0; i < b.N; i++ {
		oldNewKRAEventBatch(evts)
	}
}

func benchmarkShuffleEvents(b *testing.B, evts []KRAEvent) {
	rand.Seed(12345)
	for i := 0; i < b.N; i++ {
		shuffled := make([]KRAEvent, len(evts))
		copy(shuffled, evts)
		rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		NewKRAEventBatch(shuffled)
	}
}

func BenchmarkNewKRAEventBatchUnique32(b *testing.B) {
	evts := initEvents(32, 1, 1000, 1000)
	benchmarkNewKRAEventBatch(b, evts)
}

func BenchmarkNewKRAEventBatchUnique1000(b *testing.B) {
	evts := initEvents(1000, 1, 1000, 1000)
	benchmarkNewKRAEventBatch(b, evts)
}

func BenchmarkNewKRAEventBatchUnique5000(b *testing.B) {
	evts := initEvents(5000, 1, 1000, 1000)
	benchmarkNewKRAEventBatch(b, evts)
}

func BenchmarkOldKRAEventBatchUnique32(b *testing.B) {
	evts := initEvents(32, 1, 1000, 1000)
	benchmarkOldKRAEventBatch(b, evts)
}

func BenchmarkOldKRAEventBatchUnique1000(b *testing.B) {
	evts := initEvents(1000, 1, 1000, 1000)
	benchmarkOldKRAEventBatch(b, evts)
}

func BenchmarkOldKRAEventBatchUnique5000(b *testing.B) {
	evts := initEvents(5000, 1, 1000, 1000)
	benchmarkOldKRAEventBatch(b, evts)
}

func BenchmarkNewKRAEventBatchReverse32(b *testing.B) {
	evts := initEvents(32, 1, 1000, 1000)
	for i, j := 0, len(evts)-1; i < j; i, j = i+1, j-1 {
		evts[i], evts[j] = evts[j], evts[i]
	}
	benchmarkNewKRAEventBatch(b, evts)
}

func BenchmarkOldKRAEventBatchReverse32(b *testing.B) {
	evts := initEvents(32, 1, 1000, 1000)
	for i, j := 0, len(evts)-1; i < j; i, j = i+1, j-1 {
		evts[i], evts[j] = evts[j], evts[i]
	}
	benchmarkOldKRAEventBatch(b, evts)
}

func BenchmarkNewKRAEventBatchShuffle1000(b *testing.B) {
	evts := initEvents(1000, 1, 1000, 1000)
	benchmarkShuffleEvents(b, evts)
}

func BenchmarkOldKRAEventBatchShuffle1000(b *testing.B) {
	evts := initEvents(1000, 1, 1000, 1000)
	for i := 0; i < b.N; i++ {
		shuffled := make([]KRAEvent, len(evts))
		copy(shuffled, evts)
		rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		oldNewKRAEventBatch(shuffled)
	}
}

func BenchmarkDuplicateHeavy(b *testing.B) {
	evts := make([]KRAEvent, 0, 1000)
	for i := 0; i < 10; i++ {
		seq := uint64(i)
		for j := 0; j < 100; j++ {
			evts = append(evts, KRAEvent{Seq: seq, Time: int64(j), State: ""})
		}
	}
	benchmarkNewKRAEventBatch(b, evts)
}

func BenchmarkOldDuplicateHeavy(b *testing.B) {
	evts := make([]KRAEvent, 0, 1000)
	for i := 0; i < 10; i++ {
		seq := uint64(i)
		for j := 0; j < 100; j++ {
			evts = append(evts, KRAEvent{Seq: seq, Time: int64(j), State: ""})
		}
	}
	for i := 0; i < b.N; i++ {
		shuffled := make([]KRAEvent, len(evts))
		copy(shuffled, evts)
		rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		oldNewKRAEventBatch(shuffled)
	}
}

func TestRepeatedTimestamps(t *testing.T) {
	evts := []KRAEvent{{Seq: 1, Time: 1000, State: "A"}, {Seq: 2, Time: 1000, State: "B"}, {Seq: 3, Time: 2000, State: "C"}}
	batch := NewKRAEventBatch(evts)
	expected := []KRAEvent{{Seq: 1, Time: 1000, State: "A"}, {Seq: 2, Time: 1000, State: "B"}, {Seq: 3, Time: 2000, State: "C"}}
	got := batch.events
	if len(got) != len(expected) {
		t.Fatalf("expected %d events, got %d", len(expected), len(got))
	}
	for i := range expected {
		if got[i] != expected[i] {
			t.Fatalf("event %d differs: expected %+v got %+v", i, expected[i], got[i])
		}
	}
}

func TestTimestampBoundarySplit(t *testing.T) {
	evts := []KRAEvent{{Seq: 1, Time: 1000, State: "A"}, {Seq: 2, Time: 1000, State: "B"}, {Seq: 3, Time: 2000, State: "C"}}
	batch := NewKRAEventBatch(evts)
	splits := batch.SplitByMsBoundary()
	if len(splits) != 2 {
		t.Fatalf("expected 2 splits, got %d", len(splits))
	}
	if len(splits[0]) != 2 || splits[0][0].Seq != 1 || splits[0][1].Seq != 2 {
		t.Fatalf("first split incorrect: %+v", splits[0])
	}
	if len(splits[1]) != 1 || splits[1][0].Seq != 3 {
		t.Fatalf("second split incorrect: %+v", splits[1])
	}
}
