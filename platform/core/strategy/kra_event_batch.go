package strategy

import (
	"fmt"
	"sort"
)

// KRAEvent represents a single KRA event with a sequence number, a millisecond timestamp and a state.
// In the simulator the sequence number uniquely identifies the chronological order of the event.
// The timestamp is used when chopping a batch into pieces that honour millisecond boundaries.
// The state field is opaque to the comparator – it is only used in tests to verify that the
// downstream logic receives the correct payload.
//
// In the real system the struct will be enriched with more fields but for unit testing we
// keep it minimal.
//
// The type is exported so test files can construct values.
//
// Note: all timestamps are in milliseconds since epoch.

type KRAEvent struct {
	Seq   uint64 // monotonically increasing, uniquely identifies the event order
	Time  int64  // millisecond timestamp
	State string // arbitrary state payload
}

// KRAEventBatch holds a sequence of events.
// The batch is immutable once created.
// The constructor ensures the events are sorted by Seq – if not sorted the slice is sorted.
// The caller is responsible for ensuring the sequence is contiguous.
//
// The methods on KRAEventBatch are pure – they do not modify the underlying data.
// They aid in comparing different slicing strategies of the same event stream.
//
// The public API is intentionally small as the implementation is used only by tests.

type KRAEventBatch struct {
	events []KRAEvent
}

// NewKRAEventBatch creates a new batch from the provided events.
func NewKRAEventBatch(events []KRAEvent) *KRAEventBatch {
	// Make a copy to keep the batch immutable and sorted.
	evts := make([]KRAEvent, len(events))
	copy(evts, events)
	// Ensure events are sorted by Seq. Use stable sort to preserve original order for equal Seq.
	sort.SliceStable(evts, func(i, j int) bool { return evts[i].Seq < evts[j].Seq })
	return &KRAEventBatch{events: evts}
}

// oldNewKRAEventBatch is the legacy nested comparison implementation used for baseline benchmarks.
func oldNewKRAEventBatch(events []KRAEvent) *KRAEventBatch {
	evts := make([]KRAEvent, len(events))
	copy(evts, events)
	for i := 0; i < len(evts); i++ {
		for j := i + 1; j < len(evts); j++ {
			if evts[j].Seq < evts[i].Seq {
				evts[i], evts[j] = evts[j], evts[i]
			}
		}
	}
	return &KRAEventBatch{events: evts}
}

// SeqSequence returns the sequence numbers in order.
func (b *KRAEventBatch) SeqSequence() []uint64 {
	seqs := make([]uint64, len(b.events))
	for i, ev := range b.events {
		seqs[i] = ev.Seq
	}
	return seqs
}

// SplitOneByOne splits the batch into individual events.
func (b *KRAEventBatch) SplitOneByOne() [][]KRAEvent {
	batches := make([][]KRAEvent, len(b.events))
	for i, ev := range b.events {
		batches[i] = []KRAEvent{ev}
	}
	return batches
}

// SplitByBatchSize splits the batch into chunks of at most size.
func (b *KRAEventBatch) SplitByBatchSize(size int) [][]KRAEvent {
	if size <= 0 {
		return [][]KRAEvent{b.events}
	}
	var batches [][]KRAEvent
	for i := 0; i < len(b.events); i += size {
		end := i + size
		if end > len(b.events) {
			end = len(b.events)
		}
		batches = append(batches, b.events[i:end])
	}
	return batches
}

// SplitByMsBoundary splits the batch at integer millisecond boundaries – meaning that a split cannot
// cut a group of events that share the same timestamp.  It returns the minimal number of batches
// respecting this rule.
func (b *KRAEventBatch) SplitByMsBoundary() [][]KRAEvent {
	if len(b.events) == 0 {
		return [][]KRAEvent{}
	}
	var batches [][]KRAEvent
	start := 0
	currentTs := b.events[0].Time
	for i, ev := range b.events {
		if ev.Time != currentTs {
			if i > start {
				batches = append(batches, b.events[start:i])
			}
			start = i
			currentTs = ev.Time
		}
	}
	// last batch
	batches = append(batches, b.events[start:])
	return batches
}

// CompareSplits verifies that all provided split strategies produce the same global event order.
// It returns an error describing the first discrepancy found.
// The intention is to enforce that slicing does not reorder events.
func (b *KRAEventBatch) CompareSplits(splits ...[][]KRAEvent) error {
	baseline := b.SeqSequence()
	for _, split := range splits {
		var seqs []uint64
		for _, batch := range split {
			for _, ev := range batch {
				seqs = append(seqs, ev.Seq)
			}
		}
		if len(seqs) != len(baseline) {
			return fmt.Errorf("split length mismatch: expected %d got %d", len(baseline), len(seqs))
		}
		for i := range baseline {
			if seqs[i] != baseline[i] {
				return fmt.Errorf("order mismatch at position %d: expected %d got %d", i, baseline[i], seqs[i])
			}
		}
	}
	return nil
}
