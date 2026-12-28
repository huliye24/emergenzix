package historical

import (
	"testing"
	"time"
)

func TestME26QuoteDislocation_Sync(t *testing.T) {
	ref := time.Unix(1_000_000_000, 0)
	qA := ME26Quote{Venue: "V1", Time: ref, Bid: 100.0, Ask: 101.0, Symbol: "BTC", ContractType: "spot", SettlementCurrency: "USD", PriceConvVer: 1}
	qB := ME26Quote{Venue: "V2", Time: ref, Bid: 99.8, Ask: 100.2, Symbol: "BTC", ContractType: "spot", SettlementCurrency: "USD", PriceConvVer: 1}

	results := ME26CalculateVenueDislocation([]ME26Quote{qA, qB}, 5*time.Second, 30*time.Minute, ref)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	res := results[0]
	if res.Category != "SYNC" {
		t.Fatalf("expected SYNC, got %s", res.Category)
	}
	expectedDiff := 0.5 // |100.5 - 100.0|
	if res.PriceDiff != expectedDiff {
		t.Fatalf("expected diff %v, got %v", expectedDiff, res.PriceDiff)
	}
}

func TestME26QuoteDislocation_Stale(t *testing.T) {
	ref := time.Unix(1_000_000_000, 0)
	qA := ME26Quote{Venue: "V1", Time: ref, Bid: 100.0, Ask: 101.0, Symbol: "BTC", ContractType: "spot", SettlementCurrency: "USD", PriceConvVer: 1}
	qB := ME26Quote{Venue: "V2", Time: ref.Add(-(30*time.Minute + 1*time.Second)), Bid: 99.8, Ask: 100.2, Symbol: "BTC", ContractType: "spot", SettlementCurrency: "USD", PriceConvVer: 1}

	results := ME26CalculateVenueDislocation([]ME26Quote{qA, qB}, 5*time.Second, 30*time.Minute, ref)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	res := results[0]
	if res.Category != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN, got %s", res.Category)
	}
}

func TestME26QuoteDislocation_Async(t *testing.T) {
	ref := time.Unix(1_000_000_000, 0)
	qA := ME26Quote{Venue: "V1", Time: ref, Bid: 100.0, Ask: 101.0, Symbol: "BTC", ContractType: "spot", SettlementCurrency: "USD", PriceConvVer: 1}
	qB := ME26Quote{Venue: "V2", Time: ref.Add(10 * time.Second), Bid: 99.8, Ask: 100.2, Symbol: "BTC", ContractType: "spot", SettlementCurrency: "USD", PriceConvVer: 1}

	results := ME26CalculateVenueDislocation([]ME26Quote{qA, qB}, 5*time.Second, 30*time.Minute, ref)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	res := results[0]
	if res.Category != "ASYNC" {
		t.Fatalf("expected ASYNC, got %s", res.Category)
	}
}
