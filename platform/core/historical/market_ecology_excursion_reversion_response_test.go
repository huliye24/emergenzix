package historical

import (
	"math"
	"reflect"
	"testing"
)

func me05Event(results []ReversionResult, id string) ReversionResult {
	for _, r := range results {
		if r.EventID == id {
			return r
		}
	}
	return ReversionResult{}
}

func TestComputeReversionResponseLegacyCases(t *testing.T) {
	baseTime := int64(1000000)
	events := []Event{
		{EventID: "e1", Asset: "BTC", StartTime: baseTime, InitialPrice: 100, RefBand: 5, MaxWindow: 1000,
			Prices: []PriceSample{{Time: baseTime + 10, Price: 102}}},
		{EventID: "e2", Asset: "ETH", StartTime: baseTime, InitialPrice: 200, RefBand: 10, MaxWindow: 2000,
			Prices: []PriceSample{{Time: baseTime + 20, Price: 190}, {Time: baseTime + 30, Price: 195}}},
		{EventID: "e3", Asset: "BNB", StartTime: baseTime, InitialPrice: 50, RefBand: 2, MaxWindow: 500,
			Prices: []PriceSample{{Time: baseTime + 100, Price: 45}}},
		{EventID: "e4", Asset: "LTC", StartTime: baseTime, InitialPrice: 120, RefBand: 5, MaxWindow: 200,
			Prices: []PriceSample{{Time: baseTime + 200, Price: 122}}},
		{EventID: "e5", Asset: "XRP", StartTime: baseTime, InitialPrice: 0.5, RefBand: 0.05, MaxWindow: 1000, Prices: []PriceSample{}},
		{EventID: "e6", Asset: "DOGE", StartTime: baseTime, InitialPrice: 0.1, RefBand: 0.01, MaxWindow: -100,
			Prices: []PriceSample{{Time: baseTime + 10, Price: 0.15}}},
	}
	results := ComputeReversionResponse(events)
	if len(results) != len(events) {
		t.Fatalf("expected %d results, got %d", len(events), len(results))
	}
	r1 := me05Event(results, "e1")
	if r1.Status != "recovered" || r1.DeviationSign != "positive" || r1.ReversionDelay == nil || *r1.ReversionDelay != 10 || r1.CompletedSamples != 1 {
		t.Errorf("e1 unexpected: %+v", r1)
	}
	r2 := me05Event(results, "e2")
	if r2.Status != "recovered" || r2.DeviationSign != "negative" || r2.ReversionDelay == nil || *r2.ReversionDelay != 30 || r2.CompletedSamples != 2 {
		t.Errorf("e2 unexpected: %+v", r2)
	}
	r3 := me05Event(results, "e3")
	if r3.ReversionOccurred || r3.ReversionDelay != nil || r3.CompletedSamples != 1 || !r3.RightCensored || r3.Status != "right_censored" {
		t.Errorf("e3 unexpected: %+v", r3)
	}
	r4 := me05Event(results, "e4")
	if r4.Status != "recovered" || r4.ReversionDelay == nil || *r4.ReversionDelay != 200 {
		t.Errorf("e4 unexpected: %+v", r4)
	}
	r5 := me05Event(results, "e5")
	if r5.ReversionOccurred || r5.ReversionDelay != nil || r5.CompletedSamples != 0 || r5.Status != "unknown" || !r5.MissingData {
		t.Errorf("e5 unexpected: %+v", r5)
	}
	r6 := me05Event(results, "e6")
	if r6.Status != "invalid" || r6.ReversionOccurred || r6.ReversionDelay != nil {
		t.Errorf("e6 unexpected: %+v", r6)
	}
}

func TestComputeReversionResponseAvailabilityAndSign(t *testing.T) {
	start := int64(1000)
	base := Event{EventID: "a", Asset: "BTC", StartTime: start, InitialPrice: 100,
		RefBand: 1, MaxWindow: 100, ExpectedSamples: 2,
		Prices: []PriceSample{
			{Time: start - 5, Price: 200},                        // left-truncated, must not set sign
			{Time: start + 10, KnownAt: start + 20, Price: 95},   // available later
			{Time: start + 30, KnownAt: start + 150, Price: 100}, // too late at default cutoff
		}}
	got := ComputeReversionResponse([]Event{base})[0]
	if got.DeviationSign != "negative" {
		t.Fatalf("pre-start sample leaked into sign: %+v", got)
	}
	if got.ValidSamples != 1 || got.MissingSamples != 1 || !got.MissingData || got.Status != "unknown" {
		t.Fatalf("availability/missing support not distinguished: %+v", got)
	}
	if got.ReversionOccurred || got.ReversionDelay != nil {
		t.Fatalf("unavailable sample was used for recovery: %+v", got)
	}
	// DecisionTime earlier than the default window is a right cutoff.
	base.DecisionTime = start + 25
	base.Prices = []PriceSample{
		{Time: start + 10, KnownAt: start + 20, Price: 95},
		{Time: start + 30, KnownAt: start + 30, Price: 100},
	}
	got = ComputeReversionResponse([]Event{base})[0]
	if got.ValidSamples != 1 || got.CompletedSamples != 1 || !got.MissingData || got.Status != "unknown" {
		t.Fatalf("decision-time cutoff not enforced: %+v", got)
	}
}

func TestComputeReversionResponseRightCensoringAndMissingData(t *testing.T) {
	start := int64(1000)
	complete := Event{EventID: "complete", Asset: "BTC", StartTime: start, InitialPrice: 100,
		RefBand: 1, MaxWindow: 100, ExpectedSamples: 2,
		Prices: []PriceSample{
			{Time: start + 10, Price: 95},
			{Time: start + 90, Price: 105},
		}}
	got := ComputeReversionResponse([]Event{complete})[0]
	if got.Status != "right_censored" || !got.RightCensored || got.MissingData || got.ReversionOccurred {
		t.Fatalf("complete no-recovery should be right censored: %+v", got)
	}
	missing := complete
	missing.EventID = "missing"
	missing.Prices = []PriceSample{{Time: start + 10, Price: 95}, {Time: start + 20, Missing: true}}
	got = ComputeReversionResponse([]Event{missing})[0]
	if got.Status != "unknown" || got.RightCensored || !got.MissingData || got.MissingSamples != 1 {
		t.Fatalf("missing data must not be reported as right-censored non-event: %+v", got)
	}
	noSamples := Event{EventID: "none", Asset: "ETH", StartTime: start, InitialPrice: 100,
		RefBand: 1, MaxWindow: 100}
	got = ComputeReversionResponse([]Event{noSamples})[0]
	if got.Status != "unknown" || !got.MissingData || got.ValidSamples != 0 {
		t.Fatalf("no-sample event should be unknown: %+v", got)
	}
}

func TestComputeReversionResponseWindowAndBandBoundaries(t *testing.T) {
	start := int64(1000)
	events := []Event{
		{EventID: "end-inclusive", Asset: "BTC", StartTime: start, InitialPrice: 100, RefBand: 5, MaxWindow: 50,
			Prices: []PriceSample{{Time: start + 50, Price: 102}}},
		{EventID: "after-end", Asset: "ETH", StartTime: start, InitialPrice: 100, RefBand: 5, MaxWindow: 50,
			Prices: []PriceSample{{Time: start + 51, Price: 102}}},
		{EventID: "start-inclusive", Asset: "BNB", StartTime: start, InitialPrice: 100, RefBand: 5, MaxWindow: 50,
			Prices: []PriceSample{{Time: start, Price: 102}}},
		{EventID: "band-edge", Asset: "LTC", StartTime: start, InitialPrice: 100, RefBand: 5, MaxWindow: 50,
			Prices: []PriceSample{{Time: start + 10, Price: 95}}},
		{EventID: "zero-band-exact", Asset: "XRP", StartTime: start, InitialPrice: 100, RefBand: 0, MaxWindow: 50,
			Prices: []PriceSample{{Time: start + 10, Price: 100}}},
	}
	got := ComputeReversionResponse(events)
	if r := me05Event(got, "end-inclusive"); !r.ReversionOccurred || r.ReversionDelay == nil || *r.ReversionDelay != 50 {
		t.Fatalf("max-window end sample not included: %+v", r)
	}
	if r := me05Event(got, "after-end"); r.ReversionOccurred || r.ValidSamples != 0 || r.Status != "unknown" {
		t.Fatalf("after-window sample was used: %+v", r)
	}
	if r := me05Event(got, "start-inclusive"); !r.ReversionOccurred {
		t.Fatalf("start sample not treated as post-event: %+v", r)
	}
	if r := me05Event(got, "band-edge"); r.ReversionOccurred {
		t.Fatalf("band edge should remain strict-interior by existing contract: %+v", r)
	}
	if r := me05Event(got, "zero-band-exact"); !r.ReversionOccurred || r.ReversionDelay == nil || *r.ReversionDelay != 10 {
		t.Fatalf("zero-width band exact match not recognized: %+v", r)
	}
}

func TestComputeReversionResponseOverlapDuplicatesAndInvalid(t *testing.T) {
	base := int64(1000)
	events := []Event{
		{EventID: "a", Asset: "BTC", StartTime: base, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: base + 10, Price: 102}}},
		{EventID: "b", Asset: "btc", StartTime: base + 50, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: base + 60, Price: 102}}},
		{EventID: "c", Asset: "ETH", StartTime: base, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: base + 10, Price: 102}}},
		{EventID: "dup", Asset: "DOGE", StartTime: base, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: base + 10, Price: 102}}},
		{EventID: "dup", Asset: "DOGE", StartTime: base + 200, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: base + 210, Price: 102}}},
		{EventID: "bad-order", Asset: "SOL", StartTime: base, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: base + 10, Price: 102}, {Time: base + 5, Price: 102}}},
		{EventID: "bad-known", Asset: "SOL", StartTime: base, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: base + 10, KnownAt: base + 5, Price: 102}}},
		{EventID: "bad-bottom", Asset: "SOL", StartTime: base, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: base + 10, Price: 0}}},
	}
	got := ComputeReversionResponse(events)
	if r := me05Event(got, "a"); r.Independent || !r.Overlap {
		t.Fatalf("a should overlap and be non-independent: %+v", r)
	}
	if r := me05Event(got, "b"); !r.Overlap || r.Independent {
		t.Fatalf("b should be marked overlap: %+v", r)
	}
	if r := me05Event(got, "c"); !r.Independent || r.Overlap {
		t.Fatalf("different-asset event should stay independent: %+v", r)
	}
	dups := 0
	for _, r := range got {
		if r.EventID == "dup" {
			dups++
			if r.Status != "invalid" || r.Independent {
				t.Fatalf("duplicate event id not rejected: %+v", r)
			}
		}
	}
	if dups != 2 {
		t.Fatalf("expected both duplicate events retained as invalid, got %d", dups)
	}
	for _, id := range []string{"bad-order", "bad-known", "bad-bottom"} {
		if r := me05Event(got, id); r.Status != "invalid" || r.ReversionOccurred {
			t.Fatalf("%s not rejected: %+v", id, r)
		}
	}
}

func TestComputeReversionResponseFailClosedAndNonMutation(t *testing.T) {
	base := Event{EventID: "ok", Asset: "BTC", StartTime: 1000, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
		Prices: []PriceSample{{Time: 1010, Price: 102}, {Time: 1020, Price: 99}}}
	original := base
	original.Prices = append([]PriceSample(nil), base.Prices...)
	_ = ComputeReversionResponse([]Event{base})
	if !reflect.DeepEqual(base, original) {
		t.Fatal("input event slice mutated")
	}
	bad := []Event{
		{EventID: "", Asset: "BTC", StartTime: 1000, InitialPrice: 100, RefBand: 5, MaxWindow: 100},
		{EventID: "x1", Asset: "", StartTime: 1000, InitialPrice: 100, RefBand: 5, MaxWindow: 100},
		{EventID: "x2", Asset: "BTC", StartTime: 1000, InitialPrice: math.NaN(), RefBand: 5, MaxWindow: 100},
		{EventID: "x3", Asset: "BTC", StartTime: 1000, InitialPrice: 100, RefBand: math.Inf(1), MaxWindow: 100},
		{EventID: "x4", Asset: "BTC", StartTime: 1000, InitialPrice: 100, RefBand: 5, MaxWindow: 0},
		{EventID: "x5", Asset: "BTC", StartTime: -1, InitialPrice: 100, RefBand: 5, MaxWindow: 100},
		{EventID: "x6", Asset: "BTC", StartTime: 1000, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			Prices: []PriceSample{{Time: 1010, Price: math.Inf(1)}}},
		{EventID: "x7", Asset: "BTC", StartTime: 1000, InitialPrice: 100, RefBand: 5, MaxWindow: 100,
			ExpectedSamples: 1, Prices: []PriceSample{{Time: 1010, Price: 102}, {Time: 1020, Price: 99}}},
	}
	got := ComputeReversionResponse(bad)
	for _, r := range got {
		if r.Status != "invalid" || r.ReversionOccurred || r.ReversionDelay != nil || r.Independent {
			t.Fatalf("invalid input did not fail closed: %+v", r)
		}
	}
}
