package historical

import (
	"math"
	"testing"
	"time"
)

func krac318Find(report KRAAOAC318Report, symbol, liquidity string) (KRAAOAC318Group, bool) {
	for _, g := range report.Groups {
		if g.Symbol == symbol && g.Liquidity == liquidity {
			return g, true
		}
	}
	return KRAAOAC318Group{}, false
}

func TestKRAAOAC318AttributionBasic(t *testing.T) {
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	fills := []KRAAOAC318Fill{
		{FillID: "f1", OrderID: "o1", Symbol: "BTCUSD", EventTime: start.Add(time.Hour),
			Liquidity: "taker", Notional: 1000, NotionalUnit: "USD", Fee: 0.5,
			FeeCurrency: "USD", ContractVersion: "v1", SettlementKey: "s1"},
		{FillID: "f2", OrderID: "o2", Symbol: "BTCUSD", EventTime: start.Add(2 * time.Hour),
			Liquidity: "maker", Notional: 500, NotionalUnit: "USD", Fee: -0.1,
			FeeCurrency: "USD", ContractVersion: "v1", SettlementKey: "s2"},
	}
	settlements := []KRAAOAC318Settlement{
		{SettlementKey: "s1", Fee: 0.5, Currency: "USD"},
		{SettlementKey: "s2", Fee: -0.1, Currency: "USD"},
	}
	funding := []KRAAOAC318Funding{{Symbol: "BTCUSD", Currency: "USD", Amount: 0.25, EventTime: start.Add(3 * time.Hour)}}
	report := KRAAOAC318Attribute(start, end, fills, settlements, funding)
	if report.Status != KRAAOAC318StatusOK {
		t.Fatalf("expected OK, got %s (%v)", report.Status, report.Conflicts)
	}
	if report.Unit != "USD" {
		t.Fatalf("expected unit USD, got %q", report.Unit)
	}
	taker, ok := krac318Find(report, "BTCUSD", "taker")
	if !ok || taker.Count != 1 || taker.GrossFee != 0.5 || taker.Rebate != 0 || !taker.HasPerUnitCost || math.Abs(taker.PerUnitCost-0.0005) > 1e-12 {
		t.Fatalf("unexpected taker group: %+v", taker)
	}
	maker, ok := krac318Find(report, "BTCUSD", "maker")
	if !ok || maker.Count != 1 || maker.GrossFee != 0 || maker.Rebate != -0.1 || !maker.HasPerUnitCost || math.Abs(maker.PerUnitCost+0.0002) > 1e-12 {
		t.Fatalf("unexpected maker group: %+v", maker)
	}
	if report.FundingNet != 0.25 || report.FundingCount != 1 {
		t.Fatalf("unexpected funding: %+v", report)
	}
}

func TestKRAAOAC318SplitOrderKeepsActualLiquidity(t *testing.T) {
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	fills := []KRAAOAC318Fill{
		{FillID: "a", OrderID: "same", Symbol: "ETHUSD", EventTime: start.Add(time.Minute),
			Liquidity: "maker", Notional: 100, NotionalUnit: "USD", Fee: -0.01, FeeCurrency: "USD", ContractVersion: "v1"},
		{FillID: "b", OrderID: "same", Symbol: "ETHUSD", EventTime: start.Add(2 * time.Minute),
			Liquidity: "taker", Notional: 100, NotionalUnit: "USD", Fee: 0.05, FeeCurrency: "USD", ContractVersion: "v1"},
	}
	report := KRAAOAC318Attribute(time.Time{}, time.Time{}, fills, nil, []KRAAOAC318Funding{{Symbol: "ETHUSD", Currency: "USD", Amount: 0}})
	maker, ok := krac318Find(report, "ETHUSD", "maker")
	if !ok || maker.Count != 1 {
		t.Fatalf("expected maker fill: %+v", report)
	}
	taker, ok := krac318Find(report, "ETHUSD", "taker")
	if !ok || taker.Count != 1 {
		t.Fatalf("expected taker fill: %+v", report)
	}
}

func TestKRAAOAC318MissingAndConflict(t *testing.T) {
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	empty := KRAAOAC318Attribute(start, start.Add(time.Hour), nil, nil, nil)
	if empty.Status != KRAAOAC318StatusUnknown {
		t.Fatalf("empty report must be UNKNOWN, got %s", empty.Status)
	}
	dup := []KRAAOAC318Fill{
		{FillID: "x", Symbol: "BTCUSD", EventTime: start, Liquidity: "taker",
			Notional: 100, NotionalUnit: "USD", Fee: 0.1, FeeCurrency: "USD"},
		{FillID: "x", Symbol: "BTCUSD", EventTime: start, Liquidity: "taker",
			Notional: 100, NotionalUnit: "USD", Fee: 0.1, FeeCurrency: "USD"},
	}
	conflict := KRAAOAC318Attribute(time.Time{}, time.Time{}, dup, nil, []KRAAOAC318Funding{{Symbol: "BTCUSD", Currency: "USD", Amount: 0}})
	if conflict.Status != KRAAOAC318StatusConflict {
		t.Fatalf("duplicate fill must be CONFLICT, got %s", conflict.Status)
	}
	mismatch := []KRAAOAC318Fill{{FillID: "m", Symbol: "BTCUSD", EventTime: start, Liquidity: "unknown",
		Notional: 100, NotionalUnit: "USD", Fee: 0.1, FeeCurrency: "USD", SettlementKey: "missing"}}
	conflict = KRAAOAC318Attribute(time.Time{}, time.Time{}, mismatch, nil, []KRAAOAC318Funding{{Symbol: "BTCUSD", Currency: "USD", Amount: 0}})
	if conflict.Status != KRAAOAC318StatusConflict {
		t.Fatalf("missing settlement must be CONFLICT, got %s", conflict.Status)
	}
	unknownLiquidity := []KRAAOAC318Fill{{FillID: "u", Symbol: "BTCUSD", EventTime: start, Liquidity: "",
		Notional: 100, NotionalUnit: "USD", Fee: 0.1, FeeCurrency: "USD"}}
	report := KRAAOAC318Attribute(time.Time{}, time.Time{}, unknownLiquidity, nil, []KRAAOAC318Funding{{Symbol: "BTCUSD", Currency: "USD", Amount: 0}})
	g, ok := krac318Find(report, "BTCUSD", "unknown")
	if !ok || g.UnknownCount != 1 {
		t.Fatalf("missing liquidity must stay unknown: %+v", report)
	}
}

func TestKRAAOAC318RejectsNonFinite(t *testing.T) {
	report := KRAAOAC318Attribute(time.Time{}, time.Time{}, []KRAAOAC318Fill{{
		FillID: "n", Symbol: "BTCUSD", Notional: math.NaN(), NotionalUnit: "USD",
		Fee: 1, FeeCurrency: "USD", Liquidity: "taker",
	}}, nil, []KRAAOAC318Funding{{Symbol: "BTCUSD", Currency: "USD", Amount: 0}})
	if report.Status != KRAAOAC318StatusPartial && report.Status != KRAAOAC318StatusUnknown {
		t.Fatalf("non-finite fill must not be OK: %s", report.Status)
	}
}
