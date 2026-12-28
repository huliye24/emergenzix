package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func TestComputeDepthCurveBasic(t *testing.T) {
	bids := []R275DepthLevel{{Price: 100.0, Qty: 10}, {Price: 99.0, Qty: 5}}
	asks := []R275DepthLevel{{Price: 101.0, Qty: 8}, {Price: 102.0, Qty: 12}}
	mid, bidB, askB, err := ComputeDepthCurve(bids, asks, 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mid != 100.5 {
		t.Fatalf("mid should be 100.5, got %v", mid)
	}
	if len(bidB) != 2 || len(askB) != 2 {
		t.Fatalf("expected 2 bid and 2 ask buckets, got %d %d", len(bidB), len(askB))
	}
	// Check cumulative qty in first bid bucket corresponds to price 100.0
	if bidB[0].Qty != 10 || askB[0].Qty != 8 {
		t.Fatalf("unexpected first bucket qty: %v %v", bidB[0].Qty, askB[0].Qty)
	}
}

func TestComputeDepthCurveRejectsDuplicates(t *testing.T) {
	if _, _, _, e := ComputeDepthCurve([]R275DepthLevel{{100, 3}, {100, 7}}, []R275DepthLevel{{101, 4}}, 1000); e == nil {
		t.Fatal("duplicate price")
	}
}

func TestComputeDepthCurveCrossError(t *testing.T) {
	bids := []R275DepthLevel{{Price: 101.0, Qty: 10}}
	asks := []R275DepthLevel{{Price: 100.0, Qty: 8}}
	_, _, _, err := ComputeDepthCurve(bids, asks, 100)
	if err == nil {
		t.Fatal("expected error on crossing prices, got none")
	}
}

func TestComputeDepthCurveEmptySide(t *testing.T) {
	if _, _, _, e := ComputeDepthCurve(nil, []R275DepthLevel{{102, 5}}, 100); e == nil {
		t.Fatal("empty side")
	}
}

func TestComputeDepthCurveInvalidInterval(t *testing.T) {
	bids := []R275DepthLevel{{Price: 100.0, Qty: 10}}
	asks := []R275DepthLevel{{Price: 101.0, Qty: 5}}
	_, _, _, err := ComputeDepthCurve(bids, asks, 0)
	if err == nil {
		t.Fatal("expected error for non‑positive intervalBP, got none")
	}
}

func TestR275IndependentCumulative(t *testing.T) {
	_, b, a, e := ComputeDepthCurve([]R275DepthLevel{{100, 10}, {99, 5}}, []R275DepthLevel{{101, 8}, {102, 12}}, 100)
	if e != nil || len(b) != 2 || len(a) != 2 || b[1].Qty != 15 || a[1].Qty != 20 {
		t.Fatalf("non-cumulative curve: %v %v %v", b, a, e)
	}
	if _, _, _, e := ComputeDepthCurve(nil, []R275DepthLevel{{101, 8}}, 100); e == nil {
		t.Fatal("empty side fake mid")
	}
	if _, _, _, e := ComputeDepthCurve([]R275DepthLevel{{100, 1}, {100, 2}}, []R275DepthLevel{{101, 8}}, 100); e == nil {
		t.Fatal("duplicate accepted")
	}
}

func r275Fixture() (R275Envelope, R275Snapshot) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	p := R275Envelope{Scope: "SYNTHETIC_OFFLINE", Source: "fixture", Venue: "book", Asset: "BTC-USD", Version: "v1", BaseUnit: "BTC", QuoteUnit: "USD", PriceUnit: "USD/BTC", QuantityUnit: "BASE_LOTS", FrozenAt: now, Cutoff: now.Add(time.Hour), LotSize: .5, BandsBP: []int{100, 200, 300}, ExpectedBids: 2, ExpectedAsks: 2}
	s := R275Snapshot{Scope: p.Scope, Source: p.Source, Venue: p.Venue, Asset: p.Asset, Version: p.Version, BaseUnit: p.BaseUnit, QuoteUnit: p.QuoteUnit, PriceUnit: p.PriceUnit, QuantityUnit: p.QuantityUnit, EventAt: now, AvailableAt: now, LotSize: p.LotSize, Bids: []R275DepthLevel{{99, 2}, {98, 4}}, Asks: []R275DepthLevel{{101, 6}, {102, 8}}}
	return p, s
}
func TestR275ExactBandAndVisibleOnly(t *testing.T) {
	p, s := r275Fixture()
	r, e := R275VisibleDepth(p, s)
	if e != nil || r.Mid != 100 || len(r.Bands) != 3 || r.ActualExecutionVerified || r.Bands[0].BidQty != 2 || r.Bands[1].BidQty != 6 || r.Bands[1].AskQty != 14 || r.Bands[1].BidNotional != 295 || r.Bands[1].AskNotional != 711 || !r.Bands[1].BidRangeCovered || r.Bands[2].BidRangeCovered {
		t.Fatal(r, e)
	}
	s.Bids = s.Bids[:1]
	r, e = R275VisibleDepth(p, s)
	if e != nil || r.Status != "UNKNOWN_INCOMPLETE_SNAPSHOT" || r.ObservedBids != 1 || len(r.Bands) != 0 {
		t.Fatal(r, e)
	}
}
func TestR275Invalid(t *testing.T) {
	for _, f := range []func(*R275Envelope, *R275Snapshot){
		func(p *R275Envelope, s *R275Snapshot) { s.Bids[1].Price = 99 },
		func(p *R275Envelope, s *R275Snapshot) { s.Bids[1].Price = 100 },
		func(p *R275Envelope, s *R275Snapshot) { s.Bids[0].Price = 101 },
		func(p *R275Envelope, s *R275Snapshot) { s.Bids[0].Qty = 0 },
		func(p *R275Envelope, s *R275Snapshot) { s.Asks[0].Price = math.NaN() },
		func(p *R275Envelope, s *R275Snapshot) { s.QuoteUnit = "EUR" },
		func(p *R275Envelope, s *R275Snapshot) { s.AvailableAt = p.Cutoff.Add(time.Second) },
		func(p *R275Envelope, s *R275Snapshot) { p.BandsBP = []int{100, 100} },
		func(p *R275Envelope, s *R275Snapshot) { s.Bids[0].Qty = int(^uint(0) >> 1) },
		func(p *R275Envelope, s *R275Snapshot) { p.LotSize = math.MaxFloat64; s.LotSize = p.LotSize },
	} {
		p, s := r275Fixture()
		f(&p, &s)
		r, e := R275VisibleDepth(p, s)
		if e == nil || r.Status != "INVALID" || len(r.Bands) != 0 {
			t.Fatal(r, e)
		}
	}
}
func TestR275Reference(t *testing.T) {
	for k := 1; k <= 128; k++ {
		p, s := r275Fixture()
		s.Bids[0].Qty = k
		s.Asks[1].Qty = k + 2
		beforeB := append([]R275DepthLevel(nil), s.Bids...)
		beforeA := append([]R275DepthLevel(nil), s.Asks...)
		r, e := R275VisibleDepth(p, s)
		if e != nil {
			t.Fatal(e)
		}
		for i, b := range p.BandsBP {
			q1, q2 := 0, 0
			n1, n2 := 0., 0.
			for _, l := range s.Bids {
				if (100-l.Price)*100 <= float64(b) {
					q1 += l.Qty
					n1 += l.Price * float64(l.Qty) * .5
				}
			}
			for _, l := range s.Asks {
				if (l.Price-100)*100 <= float64(b) {
					q2 += l.Qty
					n2 += l.Price * float64(l.Qty) * .5
				}
			}
			x := r.Bands[i]
			if x.BidQty != q1 || x.AskQty != q2 || x.BidNotional != n1 || x.AskNotional != n2 {
				t.Fatal(x, q1, q2, n1, n2)
			}
		}
		if !reflect.DeepEqual(beforeB, s.Bids) || !reflect.DeepEqual(beforeA, s.Asks) {
			t.Fatal("mutation")
		}
	}
}

func TestR275MidpointExactAndReportIdentity(t *testing.T) {
	p, s := r275Fixture()
	p.ExpectedBids = 1
	p.ExpectedAsks = 1
	s.Bids = []R275DepthLevel{{1, 2}}
	s.Asks = []R275DepthLevel{{math.Nextafter(1, 2), 2}}
	r, e := R275VisibleDepth(p, s)
	if e != nil || r.Mid != 1 || len(r.Bands) != 3 {
		t.Fatalf("invalid adjacent-price fixture: %+v %v", r, e)
	}
	reflectReport := reflect.ValueOf(r)
	mid := reflectReport.FieldByName("MidExact")
	rounded := reflectReport.FieldByName("MidRounded")
	if !mid.IsValid() || mid.String() != "9007199254740993/9007199254740992" || !rounded.IsValid() || !rounded.Bool() {
		t.Fatalf("missing exact midpoint/rounding disclosure: %+v", r)
	}
	for k, v := range map[string]string{"Scope": p.Scope, "Source": p.Source, "Venue": p.Venue, "Asset": p.Asset, "Version": p.Version, "BaseUnit": p.BaseUnit, "QuoteUnit": p.QuoteUnit, "PriceUnit": p.PriceUnit, "QuantityUnit": p.QuantityUnit} {
		f := reflectReport.FieldByName(k)
		if !f.IsValid() || f.String() != v {
			t.Fatalf("missing frozen report identity %s", k)
		}
	}
	for k, v := range map[string]time.Time{"FrozenAt": p.FrozenAt, "Cutoff": p.Cutoff, "EventAt": s.EventAt, "AvailableAt": s.AvailableAt} {
		f := reflectReport.FieldByName(k)
		if !f.IsValid() || !f.Interface().(time.Time).Equal(v) {
			t.Fatalf("missing frozen report timing %s", k)
		}
	}
	lot := reflectReport.FieldByName("LotSize")
	if !lot.IsValid() || lot.Float() != p.LotSize {
		t.Fatal("missing lot size")
	}
}
