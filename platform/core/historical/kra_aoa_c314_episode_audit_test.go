package historical

import (
	"math/big"
	"reflect"
	"strings"
	"testing"
)

func TestKRAAOAC314LegacyFailsClosed(t *testing.T) {
	if r := NewKRAAOAC314Audit([]KRAAOAC314Event{{Instrument: "XBTUSD", Side: "BUY", Qty: 1}}).Process(); r != nil {
		t.Fatal(r)
	}
}
func KRAAOAC314Fixture() KRAAOAC314Plan {
	return KRAAOAC314Plan{DatasetSHA: strings.Repeat("a", 64), SourceSHA: strings.Repeat("b", 64), Venue: "synthetic", Instrument: "XBTUSD", ContractVersion: "fixture-v1", Partition: "SYNTHETIC", SettlementRule: "INVERSE_FIFO_EXACT_USD_CENTS_BTC", MultiplierTicks: 100, Start: 100, End: 200, Cutoff: 220, InitialFlatKnown: true}
}
func KRAAOAC314Trade(p KRAAOAC314Plan, id, order, side string, q, price, at, fee int64) KRAAOAC314Event {
	return KRAAOAC314Event{ExecutionID: id, OrderID: order, Side: side, Qty: q, Timestamp: at, Venue: p.Venue, Instrument: p.Instrument, Type: KRAAOAC314EventTrade, DatasetSHA: p.DatasetSHA, SourceSHA: p.SourceSHA, ContractVersion: p.ContractVersion, Currency: "BTC", Liquidity: "MAKER", ReceiptAt: at + 1, PriceTicks: price, FeeKnown: true, FeeSats: fee}
}
func KRAAOAC314Cash(p KRAAOAC314Plan, id string, kind KRAAOAC314EventType, at, amount int64) KRAAOAC314Event {
	return KRAAOAC314Event{ExecutionID: id, Timestamp: at, Venue: p.Venue, Instrument: p.Instrument, Type: kind, DatasetSHA: p.DatasetSHA, SourceSHA: p.SourceSHA, ContractVersion: p.ContractVersion, Currency: "BTC", ReceiptAt: at + 1, CashflowSats: amount}
}
func TestKRAAOAC314PartialAndReverseConservation(t *testing.T) {
	p := KRAAOAC314Fixture()
	a := []KRAAOAC314Event{KRAAOAC314Trade(p, "a1", "order", "BUY", 6, 10000, 109, 60), KRAAOAC314Trade(p, "a2", "order", "BUY", 4, 10000, 110, 40), KRAAOAC314Trade(p, "b", "reduce", "SELL", 4, 20000, 120, 40)}
	r, e := KRAAOAC314Reconstruct(p, a)
	if e != nil || r.FinalPosition != 6 || len(r.Episodes) != 1 || r.Episodes[0].RemainingQty != 6 || r.Reversals != 0 || r.Completed != 0 || r.Reductions != 1 || r.GrossBTC != "1/50" || !r.Episodes[0].Censored {
		t.Fatal(r, e)
	}
	a = append(a, KRAAOAC314Cash(p, "fund", KRAAOAC314EventFunding, 125, 200), KRAAOAC314Trade(p, "c", "reverse", "SELL", 9, 20000, 130, 90), KRAAOAC314Trade(p, "d", "cover", "BUY", 3, 10000, 140, -30), KRAAOAC314Cash(p, "dep", KRAAOAC314EventTransfer, 150, 1000), KRAAOAC314Cash(p, "settle", KRAAOAC314EventSettlement, 160, 50))
	before := append([]KRAAOAC314Event(nil), a...)
	// Gross long .05, short .015 = .065 BTC; fees 200 sats, funding 200
	// sats cancel; deposit 1000 and settlement50 separately.
	p.ExpectedEvents = KRAAOAC314Expected(a)
	p.EventManifestSHA = strings.Repeat("d", 64)
	p.WalletKnown = true
	p.InitialSats = 100000000
	p.FinalSats = 106501050
	p.WalletReceiptSHA = strings.Repeat("c", 64)
	r, e = KRAAOAC314Reconstruct(p, a)
	if e != nil || r.Status != "SYNTHETIC_AUDIT_ONLY" || r.Completed != 2 || r.FinalPosition != 0 || r.Reversals != 1 || r.FillCount != 5 || r.KnownOrders != 4 || r.MultiFillOrders != 1 || r.BuyQty != 13 || r.SellQty != 13 || r.GrossBTC != "13/200" || r.RealizedNetBTC != "13/200" || r.WalletStatus != "MATCH_SYNTHETIC_CONVENTION" || r.ClosedWins != 2 || r.ClosedNetUnknown != 0 || r.Episodes[0].ClosedQty != 10 || r.Episodes[1].OpenQty != 3 || r.Episodes[0].FeesBTC != "1/500000" || r.Episodes[1].FeesBTC != "0" || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
}
func TestKRAAOAC314DuplicateAndUnknown(t *testing.T) {
	p := KRAAOAC314Fixture()
	a := KRAAOAC314Trade(p, "a", "", "BUY", 10, 10000, 110, 0)
	r, e := KRAAOAC314Reconstruct(p, []KRAAOAC314Event{a, a})
	if e != nil || r.Unique != 1 || r.Duplicate != 1 || r.FillCount != 1 || r.FinalPosition != 10 {
		t.Fatal(r, e)
	}
	b := a
	b.Qty = 11
	r, e = KRAAOAC314Reconstruct(p, []KRAAOAC314Event{a, b})
	if e == nil || r.Episodes != nil {
		t.Fatal(r, e)
	}
	b = KRAAOAC314Trade(p, "b", "", "SELL", 10, 20000, 110, 0)
	r, e = KRAAOAC314Reconstruct(p, []KRAAOAC314Event{a, b})
	if e != nil || r.Status != "UNKNOWN" || r.Episodes != nil {
		t.Fatal(r, e)
	}
	a.Sequence = 1
	b.Sequence = 2
	r, e = KRAAOAC314Reconstruct(p, []KRAAOAC314Event{b, a})
	if e != nil || r.Completed != 1 || r.GrossBTC != "1/20" {
		t.Fatal(r, e)
	}
	p.InitialFlatKnown = false
	r, e = KRAAOAC314Reconstruct(p, []KRAAOAC314Event{a, b})
	if e != nil || r.Status != "UNKNOWN" || r.Episodes != nil {
		t.Fatal(r, e)
	}
}
func TestKRAAOAC314FIFOAndFeeUnknown(t *testing.T) {
	p := KRAAOAC314Fixture()
	a := []KRAAOAC314Event{KRAAOAC314Trade(p, "a", "o", "BUY", 2, 10000, 110, 0), KRAAOAC314Trade(p, "b", "o", "BUY", 2, 20000, 120, 0), KRAAOAC314Trade(p, "c", "p", "SELL", 3, 40000, 130, 0), KRAAOAC314Trade(p, "d", "q", "SELL", 1, 10000, 140, 0)}
	r, e := KRAAOAC314Reconstruct(p, a)
	if e != nil || r.Completed != 1 || r.GrossBTC != "1/80" || r.Adds != 1 || r.Reductions != 1 {
		t.Fatal(r, e)
	}
	a[2].FeeKnown = false
	r, e = KRAAOAC314Reconstruct(p, a)
	if e != nil || r.NetKnown || r.ClosedNetUnknown != 1 || r.WalletStatus != "UNKNOWN" || r.FeeUnknownFills != 1 {
		t.Fatal(r, e)
	}
}
func TestKRAAOAC314InvalidAndReference(t *testing.T) {
	p := KRAAOAC314Fixture()
	a := KRAAOAC314Trade(p, "a", "o", "BUY", 1, 10000, 110, 0)
	for _, f := range []func(*KRAAOAC314Event){func(v *KRAAOAC314Event) { v.Currency = "USD" }, func(v *KRAAOAC314Event) { v.PriceTicks = 0 }, func(v *KRAAOAC314Event) { v.Qty = KRAAOAC314MaxQty + 1 }, func(v *KRAAOAC314Event) { v.ReceiptAt = 221 }, func(v *KRAAOAC314Event) { v.Side = "UNKNOWN" }, func(v *KRAAOAC314Event) { v.SourceSHA = "wrong" }} {
		b := a
		f(&b)
		r, e := KRAAOAC314Reconstruct(p, []KRAAOAC314Event{b})
		if e == nil || r.Episodes != nil {
			t.Fatal(r, e)
		}
	}
	r, e := KRAAOAC314Reconstruct(p, nil)
	if e != nil || r.Status != "UNKNOWN" || r.FillCount != 0 {
		t.Fatal(r, e)
	}
	// Direct inverse hand-reference for independent complete long/short lots.
	for q := int64(1); q <= 20; q++ {
		a := []KRAAOAC314Event{KRAAOAC314Trade(p, "a", "", "BUY", q, 10000, 110, 0), KRAAOAC314Trade(p, "b", "", "SELL", q, 20000, 120, 0), KRAAOAC314Trade(p, "c", "", "SELL", q, 10000, 130, 0), KRAAOAC314Trade(p, "d", "", "BUY", q, 20000, 140, 0)}
		p.ExpectedEvents = KRAAOAC314Expected(a)
		p.EventManifestSHA = strings.Repeat("d", 64)
		r, e := KRAAOAC314Reconstruct(p, a)
		ref := big.NewRat(q, 200).RatString()
		if e != nil || r.Completed != 2 || r.Episodes[0].GrossBTC != ref || r.Episodes[1].GrossBTC != "-"+ref || r.GrossBTC != "0" || r.ClosedWins != 1 || r.ClosedLosses != 1 {
			t.Fatal(r, e, ref)
		}
	}
}
func TestKRAAOAC314OriginalFalseReverse(t *testing.T) {
	a := []KRAAOAC314Event{{Instrument: "XBTUSD", Side: "BUY", Qty: 10, Timestamp: 1, Price: 100, Type: KRAAOAC314EventTrade}, {Instrument: "XBTUSD", Side: "SELL", Qty: 4, Timestamp: 2, Price: 200, Type: KRAAOAC314EventTrade}}
	r := NewKRAAOAC314Audit(a).Process()["XBTUSD"]
	if len(r) > 1 {
		t.Fatal("partial reduction fabricated fake short", r)
	}
}

func KRAAOAC314Expected(a []KRAAOAC314Event) []KRAAOAC314ExpectedEvent {
	out := make([]KRAAOAC314ExpectedEvent, 0, len(a))
	for _, e := range a {
		out = append(out, KRAAOAC314ExpectedEvent{e.ExecutionID, e.Type})
	}
	return out
}
func TestKRAAOAC314WalletCensus(t *testing.T) {
	p := KRAAOAC314Fixture()
	p.WalletKnown = true
	p.InitialSats = 100000000
	p.FinalSats = p.InitialSats
	p.WalletReceiptSHA = strings.Repeat("c", 64)
	p.EventManifestSHA = strings.Repeat("d", 64)
	a := []KRAAOAC314Event{KRAAOAC314Trade(p, "buy", "", "BUY", 1, 10000, 110, 0), KRAAOAC314Trade(p, "sell", "", "SELL", 1, 10000, 120, 0), KRAAOAC314Cash(p, "deposit", KRAAOAC314EventTransfer, 130, 1000), KRAAOAC314Cash(p, "withdraw", KRAAOAC314EventTransfer, 140, -1000)}
	p.ExpectedEvents = KRAAOAC314Expected(a)
	r, e := KRAAOAC314Reconstruct(p, a[:2])
	if e != nil || r.WalletStatus != "UNKNOWN" || r.EventCensusComplete || r.MissingEventCount != 2 || r.ExpectedByType[3] != 2 || r.ObservedByType[3] != 0 {
		t.Fatal("omitted balanced transfers", r, e)
	}
	b := append([]KRAAOAC314Event(nil), a...)
	b[3].ReceiptAt = 0
	r, e = KRAAOAC314Reconstruct(p, b)
	if e != nil || r.WalletStatus != "UNKNOWN" || r.ReceiptUnknown != 1 || !r.EventCensusComplete {
		t.Fatal("unknown event receipt", r, e)
	}
	r, e = KRAAOAC314Reconstruct(p, a)
	if e != nil || r.WalletStatus != "MATCH_SYNTHETIC_CONVENTION" || !r.EventCensusComplete {
		t.Fatal("complete synthetic census", r, e)
	}
}

func TestKRAAOAC314ManifestIdentity(t *testing.T) {
	p := KRAAOAC314Fixture()
	p.WalletKnown = true
	p.InitialSats = 100000000
	p.FinalSats = p.InitialSats
	p.WalletReceiptSHA = strings.Repeat("c", 64)
	a := []KRAAOAC314Event{KRAAOAC314Trade(p, "buy", "", "BUY", 1, 10000, 110, 0), KRAAOAC314Trade(p, "sell", "", "SELL", 1, 10000, 120, 0)}
	r, e := KRAAOAC314Reconstruct(p, a)
	if e != nil || r.WalletStatus != "UNKNOWN" {
		t.Fatal(r, e)
	}
	p.EventManifestSHA = strings.Repeat("d", 64)
	p.ExpectedEvents = KRAAOAC314Expected(a)
	p.ExpectedEvents[1].Type = KRAAOAC314EventTransfer
	r, e = KRAAOAC314Reconstruct(p, a)
	if e != nil || r.EventCensusComplete || r.MissingEventCount != 1 || r.UnexpectedEventCount != 1 || r.WalletStatus != "UNKNOWN" {
		t.Fatal(r, e)
	}
	p.ExpectedEvents[1] = p.ExpectedEvents[0]
	if _, e = KRAAOAC314Reconstruct(p, a); e == nil {
		t.Fatal("duplicate manifest ID")
	}
}

func TestKRAAOAC314OrderSideIdentity(t *testing.T) {
	p := KRAAOAC314Fixture()
	a := []KRAAOAC314Event{KRAAOAC314Trade(p, "buy", "one", "BUY", 10, 10000, 110, 0), KRAAOAC314Trade(p, "sell", "one", "SELL", 4, 20000, 120, 0)}
	if r, e := KRAAOAC314Reconstruct(p, a); e == nil {
		t.Fatal("opposite fills assigned to one order identity", r)
	}
}
func TestKRAAOAC314MissingExpectedTradeFunding(t *testing.T) {
	p := KRAAOAC314Fixture()
	a := []KRAAOAC314Event{KRAAOAC314Trade(p, "buy", "b", "BUY", 1, 10000, 110, 0), KRAAOAC314Trade(p, "sell", "s", "SELL", 1, 20000, 130, 0)}
	p.EventManifestSHA = strings.Repeat("d", 64)
	for _, kind := range []KRAAOAC314EventType{KRAAOAC314EventTrade, KRAAOAC314EventFunding} {
		p.ExpectedEvents = append(KRAAOAC314Expected(a), KRAAOAC314ExpectedEvent{"missing", kind})
		r, e := KRAAOAC314Reconstruct(p, a)
		if e != nil || r.NetKnown || r.RealizedNetBTC != "" || len(r.Episodes) != 1 || r.Episodes[0].NetKnown || r.Episodes[0].NetBTC != "" || r.ClosedWins != 0 || r.ClosedNetUnknown != 1 || r.PositionPathComplete || !r.ObservedNetKnown || r.ObservedRealizedNetBTC != "1/200" || !r.Episodes[0].ObservedNetKnown || r.Episodes[0].ObservedNetBTC != "1/200" || r.Start != p.Start || r.End != p.End || r.Cutoff != p.Cutoff || r.InputRows != 2 || r.ExpectedEventCount != 3 || r.ReceiptKnown != 2 {
			t.Fatal("incomplete census returned full net", kind, r, e)
		}
	}
}

func TestKRAAOAC314CompleteObservedVersusPeriod(t *testing.T) {
	p := KRAAOAC314Fixture()
	a := []KRAAOAC314Event{KRAAOAC314Trade(p, "b", "b", "BUY", 1, 10000, 110, 0), KRAAOAC314Trade(p, "s", "s", "SELL", 1, 20000, 130, 0)}
	r, e := KRAAOAC314Reconstruct(p, a)
	if e != nil || r.NetKnown || r.PositionPathComplete || !r.ObservedNetKnown || r.Status != "UNKNOWN" || r.Episodes[0].NetKnown || !r.Episodes[0].ObservedNetKnown {
		t.Fatal("unfrozen census mislabeled", r, e)
	}
	p.ExpectedEvents = KRAAOAC314Expected(a)
	p.EventManifestSHA = strings.Repeat("d", 64)
	r, e = KRAAOAC314Reconstruct(p, a)
	if e != nil || !r.NetKnown || !r.PositionPathComplete || r.RealizedNetBTC != "1/200" || r.Episodes[0].NetBTC != "1/200" || r.ClosedWins != 1 || r.MonetaryScope != "COMPLETE_SYNTHETIC_CENSUS" {
		t.Fatal("complete synthetic census", r, e)
	}
	a[0].ReceiptAt = 0
	r, e = KRAAOAC314Reconstruct(p, a)
	if e != nil || r.NetKnown || r.PositionPathComplete || !r.ObservedNetKnown || r.Episodes[0].NetKnown || r.ReceiptKnown != 1 || r.ReceiptUnknown != 1 {
		t.Fatal("unknown receipt mislabeled", r, e)
	}
}
