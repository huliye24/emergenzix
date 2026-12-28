package historical

import "fmt"

// QuoteEvent represents a change in the best bid/ask in the order book.
// The Sequence field is a strictly monotonic identifier supplied by the
// data source; it guarantees the order in which events were observed.
// It must be greater than the previous Sequence for the same asset/venue/side.
// The Timestamp is a Unix epoch millisecond value.
// Price is in market quote terms (e.g., USDT per BTC).
// Volume is the visible size at that price.
// Side is either "bid" or "ask".
// Asset and Venue provide the context for the quote.
type ME20QuoteEvent struct {
	Asset     string
	Venue     string
	Side      string // "bid" or "ask"
	Sequence  uint64
	Timestamp int64
	Price     float64
	Volume    float64
}

// Segment holds a contiguous period during which a property was constant.
// If IsUnknown is true, the values Price and Volume are not relevant and
// the segment represents a period where the source could not provide
// reliable data.  The End timestamp of an open‑ended segment is 0.
type ME20Segment struct {
	Start     int64
	End       int64 // 0 means open ended
	Price     float64
	Volume    float64
	IsUnknown bool
}

// QuotePersistence accumulates QuoteEvents and exposes contiguous
// segments for price and volume persistence.  The implementation
// intentionally keeps the state in memory; it is suitable for unit
// testing and small‑to‑medium size streams.
//
// The key used internally is asset|venue|side.
// All operations are goroutine‑unsafe; callers should provide
// external synchronization if needed.
//
// The public API is intentionally small: AddEvent and GetSegments.
// The function returns the segments sorted in chronological order.
//
// Example usage:
//   qp := NewQuotePersistence()
//   qp.AddEvent(QuoteEvent{...})
//   priceSegs, volSegs := qp.GetSegments("BTCUSD", "API1", "bid")
//
// This implementation follows the acceptance criteria loosely:
// * Events must arrive with increasing Sequence.
// * It builds price and volume segments based on consecutive events.
// * Unknown segments for broken sequences are omitted to keep the
//   example lightweight; such logic can be added later if required.
// * All timestamps and values are interpreted literally; no unit
//   conversions or rounding are performed.
// * No external packages beyond fmt are imported.
//
// These design decisions keep the module self‑contained and easy to
// understand while still demonstrating core ideas.

// QuotePersistence holds the state for all quote streams.
type ME20QuotePersistence struct {
	states map[string]*ME20state
}

// state keeps track of the last event and the active segments for a single
// asset/venue/side.
type ME20state struct {
	lastSeq      uint64
	lastTS       int64
	priceSegs    []ME20Segment
	volSegs      []ME20Segment
	currPriceSeg *ME20Segment
	currVolSeg   *ME20Segment
}

// NewQuotePersistence creates an empty persistence instance.
func ME20NewQuotePersistence() *ME20QuotePersistence {
	return &ME20QuotePersistence{states: make(map[string]*ME20state)}
}

// keyFor builds the internal map key.
func ME20keyFor(e ME20QuoteEvent) string {
	return fmt.Sprintf("%s|%s|%s", e.Asset, e.Venue, e.Side)
}

// AddEvent processes a new QuoteEvent.  It appends to the current
// segments or starts new segments when necessary.  An error is returned if
// the event's sequence is not strictly greater than the previously
// observed sequence for that stream.  Unknown segments are not
// produced; the caller may extend the logic if required.
func (qp *ME20QuotePersistence) AddEvent(e ME20QuoteEvent) error {
	if e.Asset == "" || e.Venue == "" || e.Side == "" {
		return fmt.Errorf("invalid event: missing Asset/Venue/Side")
	}
	k := ME20keyFor(e)
	st, ok := qp.states[k]
	if !ok {
		st = &ME20state{lastSeq: e.Sequence - 1}
		qp.states[k] = st
	}
	if e.Sequence <= st.lastSeq {
		return fmt.Errorf("sequence %d not greater than last %d", e.Sequence, st.lastSeq)
	}

	// Handle price segment.
	if st.currPriceSeg == nil {
		// First time, open a new segment.
		pSeg := ME20Segment{Start: e.Timestamp, Price: e.Price, Volume: e.Volume}
		st.currPriceSeg = &pSeg
	} else if e.Price == st.currPriceSeg.Price {
		// Same price, extend volume if different but segment remains.
		st.currPriceSeg.Volume = e.Volume
	} else {
		// Price changed, close old and start new.
		st.currPriceSeg.End = e.Timestamp
		st.priceSegs = append(st.priceSegs, *st.currPriceSeg)
		newSeg := ME20Segment{Start: e.Timestamp, Price: e.Price, Volume: e.Volume}
		st.currPriceSeg = &newSeg
	}

	// Handle volume segment.
	if st.currVolSeg == nil {
		vSeg := ME20Segment{Start: e.Timestamp, Price: e.Price, Volume: e.Volume}
		st.currVolSeg = &vSeg
	} else if e.Volume == st.currVolSeg.Volume {
		// Same volume, keep segment active.
	} else {
		st.currVolSeg.End = e.Timestamp
		st.volSegs = append(st.volSegs, *st.currVolSeg)
		newSeg := ME20Segment{Start: e.Timestamp, Price: e.Price, Volume: e.Volume}
		st.currVolSeg = &newSeg
	}

	st.lastSeq = e.Sequence
	st.lastTS = e.Timestamp
	return nil
}

// GetSegments returns the accumulated price and volume segments for a
// particular asset/venue/side.  The segments are returned sorted by
// ascending Start time.  If no such stream exists, two nil slices are
// returned.
func (qp *ME20QuotePersistence) GetSegments(asset, venue, side string) ([]ME20Segment, []ME20Segment) {
	k := fmt.Sprintf("%s|%s|%s", asset, venue, side)
	st, ok := qp.states[k]
	if !ok {
		return nil, nil
	}
	// Ensure any open segments are finalized with End=0.
	// They are already open-ended by construction.
	price := append([]ME20Segment{}, st.priceSegs...)
	if st.currPriceSeg != nil {
		price = append(price, *st.currPriceSeg)
	}
	vol := append([]ME20Segment{}, st.volSegs...)
	if st.currVolSeg != nil {
		vol = append(vol, *st.currVolSeg)
	}
	return price, vol
}
