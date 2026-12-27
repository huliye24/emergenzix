package historical

import (
	"testing"
	"time"
)

func TestKRAAOAC316MatchExecutionKRA(t *testing.T) {
	externals := []KRAAOAC316ExternalRecord{
		{
			ID:              "E1",
			MarketTradeID:   "T1",
			Venue:           "NYSE",
			Instrument:      "AAPL",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			Side:            "BUY",
			Price:           150.0,
			Qty:             100,
		},
		{
			ID:              "E2",
			MarketTradeID:   "",
			Venue:           "NYSE",
			Instrument:      "AAPL",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			Side:            "BUY",
			Price:           150.0,
			Qty:             100,
		},
		{
			ID:              "E3",
			MarketTradeID:   "",
			Venue:           "NYSE",
			Instrument:      "AAPL",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 0, 5, time.UTC),
			Side:            "BUY",
			Price:           150.0,
			Qty:             100,
		},
		{
			ID:              "E4",
			MarketTradeID:   "",
			Venue:           "NASDAQ",
			Instrument:      "GOOG",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 5, 0, time.UTC),
			Side:            "SELL",
			Price:           2500.0,
			Qty:             10,
		},
		{
			ID:              "E5",
			MarketTradeID:   "T5",
			Venue:           "",
			Instrument:      "",
			ContractVersion: "",
			EventTime:       time.Time{},
			Side:            "",
			Price:           0,
			Qty:             0,
		},
		{
			ID:              "E6",
			MarketTradeID:   "T1",
			Venue:           "NYSE",
			Instrument:      "AAPL",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			Side:            "SELL", // conflict side
			Price:           150.0,
			Qty:             100,
		},
	}

	publics := []KRAAOAC316PublicRecord{
		{
			ID:              "T1",
			Venue:           "NYSE",
			Instrument:      "AAPL",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			Side:            "BUY",
			Price:           150.0,
			Qty:             100,
		},
		{
			ID:              "T2",
			Venue:           "NYSE",
			Instrument:      "AAPL",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			Side:            "BUY",
			Price:           150.0,
			Qty:             100,
		},
		{
			ID:              "T3",
			Venue:           "NYSE",
			Instrument:      "AAPL",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC),
			Side:            "BUY",
			Price:           150.0,
			Qty:             100,
		},
		{
			ID:              "T4",
			Venue:           "NASDAQ",
			Instrument:      "GOOG",
			ContractVersion: "1",
			EventTime:       time.Date(2023, 1, 1, 10, 0, 5, 0, time.UTC),
			Side:            "SELL",
			Price:           2500.0,
			Qty:             10,
		},
	}

	results := KRAAOAC316MatchExecutionKRA(externals, publics)

	expected := map[string]string{
		"E1": KRAAOAC316StatusMatch,
		"E2": KRAAOAC316StatusAmbiguous,
		"E3": KRAAOAC316StatusUnmatched,
		"E4": KRAAOAC316StatusMatch,
		"E5": KRAAOAC316StatusUnknown,
		"E6": KRAAOAC316StatusConflict,
	}

	if len(results) != len(externals) {
		t.Fatalf("expected %d results, got %d", len(externals), len(results))
	}

	for _, r := range results {
		exp, ok := expected[r.ExternalID]
		if !ok {
			t.Fatalf("unexpected external id %s in results", r.ExternalID)
		}
		if r.Status != exp {
			t.Fatalf("external %s: expected status %s, got %s", r.ExternalID, exp, r.Status)
		}
	}
}
