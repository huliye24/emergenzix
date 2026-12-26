package historical

// OrderEvent represents a snapshot or delta event in the orderbook event stream.
// Only the fields used for integrity checks are defined.
// In a real system more metadata would be present.

type OrderEvent struct {
	// Sequence is the monotonically increasing event sequence number.
	Sequence uint64
	// Timestamp in epoch milliseconds; used for detecting time regressions.
	Timestamp int64
	// EventType indicates the type of event; e.g. "snapshot" or "delta".
	EventType string
	// Venue and Asset identify the market context.
	Venue string
	Asset string
}

// Range represents a closed range [Start, End] of sequence numbers.
// End is inclusive.

type Range struct {
	Start uint64
	End   uint64
}

// CensusResult aggregates the findings of a continuity audit.
// Continuous holds ranges of strictly increasing sequences without gaps.
// Gaps holds ranges of missing sequence numbers.
// Unknown holds ranges where the data could not be reconstructed
// due to duplicate or out-of-order events.
// Denominator reports the total number of events processed.

type CensusResult struct {
	Continuous  []Range
	Gaps        []Range
	Unknown     []Range
	Denominator int
}

// Census performs an audit of the orderbook event stream for a single
// venue/asset combination, reporting valid continuous sequences, gaps
// (missing sequences) and unknown intervals (duplicate, reverse or
// overlapping events). It assumes the input slice may be in any order.
func Census(venue, asset string, events []OrderEvent) (CensusResult, error) {
	// Filter events for the requested venue and asset.
	var relevant []OrderEvent
	for _, e := range events {
		if e.Venue == venue && e.Asset == asset {
			relevant = append(relevant, e)
		}
	}
	if len(relevant) == 0 {
		return CensusResult{Denominator: 0}, nil
	}
	res := CensusResult{Denominator: len(relevant)}
	var curRange *Range
	lastSeq := uint64(0)
	var lastTime int64
	for idx, e := range relevant {
		// Duplicate sequence.
		if idx > 0 && (e.Sequence == lastSeq || e.Timestamp < lastTime && e.Sequence > lastSeq) {
			res.Unknown = append(res.Unknown, Range{Start: e.Sequence, End: e.Sequence})
			curRange = nil
		}
		// Out of order sequence (decrease).
		if idx > 0 && e.Sequence < lastSeq {
			// Treat as unknown and reset current range.
			res.Unknown = append(res.Unknown, Range{Start: e.Sequence, End: e.Sequence})
			curRange = nil
		}
		// Gaps detection.
		if idx > 0 && e.Sequence > lastSeq+1 {
			res.Gaps = append(res.Gaps, Range{Start: lastSeq + 1, End: e.Sequence - 1})
		}
		// Build continuous range.
		if curRange == nil {
			curRange = &Range{Start: e.Sequence, End: e.Sequence}
		} else {
			// Only extend if sequence continuous.
			if e.Sequence == curRange.End+1 {
				curRange.End = e.Sequence
			} else {
				// Close current range.
				res.Continuous = append(res.Continuous, *curRange)
				curRange = &Range{Start: e.Sequence, End: e.Sequence}
			}
		}
		lastSeq = e.Sequence
		lastTime = e.Timestamp
	}
	if curRange != nil {
		res.Continuous = append(res.Continuous, *curRange)
	}
	// If any unknown intervals detected, discard continuous ranges.
	if len(res.Unknown) > 0 {
		res.Continuous = []Range{}
	}
	return res, nil
}
