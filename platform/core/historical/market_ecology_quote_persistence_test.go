package historical

import "testing"

func TestME20QuotePersistenceSegmentation(t *testing.T) {
	qp := ME20NewQuotePersistence()
	events := []ME20QuoteEvent{
		{Asset: "BTCUSD", Venue: "API1", Side: "bid", Sequence: 1, Timestamp: 1000, Price: 20000, Volume: 5},
		{Asset: "BTCUSD", Venue: "API1", Side: "bid", Sequence: 2, Timestamp: 2000, Price: 20000, Volume: 3},
		{Asset: "BTCUSD", Venue: "API1", Side: "bid", Sequence: 3, Timestamp: 3000, Price: 21000, Volume: 3},
		{Asset: "BTCUSD", Venue: "API1", Side: "bid", Sequence: 5, Timestamp: 4000, Price: 21000, Volume: 4}, // sequence gap
		{Asset: "BTCUSD", Venue: "API1", Side: "bid", Sequence: 6, Timestamp: 5000, Price: 21000, Volume: 4},
		{Asset: "BTCUSD", Venue: "API1", Side: "bid", Sequence: 7, Timestamp: 6000, Price: 21000, Volume: 5},
	}

	for _, e := range events {
		if err := qp.AddEvent(e); err != nil {
			t.Fatalf("AddEvent error: %v", err)
		}
	}

	priceSegs, volSegs := qp.GetSegments("BTCUSD", "API1", "bid")

	if len(priceSegs) != 2 {
		t.Fatalf("expected 2 price segments, got %d", len(priceSegs))
	}
	if priceSegs[0].Price != 20000 || priceSegs[0].Start != 1000 || priceSegs[0].End != 3000 {
		t.Fatalf("first price segment incorrect: %+v", priceSegs[0])
	}
	if priceSegs[1].Price != 21000 || priceSegs[1].Start != 3000 || priceSegs[1].End != 0 {
		t.Fatalf("second price segment incorrect: %+v", priceSegs[1])
	}

	if len(volSegs) != 4 {
		t.Fatalf("expected 4 volume segments, got %d", len(volSegs))
	}
	expectedVols := []struct {
		start, end int64
		vol        float64
	}{
		{1000, 2000, 5},
		{2000, 4000, 3},
		{4000, 6000, 4},
		{6000, 0, 5},
	}
	for i, exp := range expectedVols {
		seg := volSegs[i]
		if seg.Start != exp.start || seg.End != exp.end || seg.Volume != exp.vol {
			t.Fatalf("volume segment %d mismatch: %+v", i, seg)
		}
	}
}
