package historical

import (
	"strings"
	"testing"
)

func TestValidateCoverage(t *testing.T) {
	entries := []Coverage{
		// 1. Valid entry.
		{
			Venue:    "NASDAQ",
			Contract: "BTC-USD",
			Cycle:    "4h",
			Period:   "Daily",
			Preheat:  true,
			Source:   "Historical",
			Bytes:    1000,
			Hash:     "3e8",
			Supports: false,
		},
		// 2. Missing daily line.
		{
			Venue:    "NASDAQ",
			Contract: "ETH-USD",
			Cycle:    "4h",
			Period:   "Hourly",
			Preheat:  true,
			Source:   "Historical",
			Bytes:    2000,
			Hash:     "7d0",
			Supports: false,
		},
		// 3. Missing preheat.
		{
			Venue:    "NASDAQ",
			Contract: "LTC-USD",
			Cycle:    "4h",
			Period:   "Daily",
			Preheat:  false,
			Source:   "Historical",
			Bytes:    1500,
			Hash:     "5dc",
			Supports: false,
		},
		// 4. Unsupported cycle/period.
		{
			Venue:    "NASDAQ",
			Contract: "XRP-USD",
			Cycle:    "1h",
			Period:   "Daily",
			Preheat:  true,
			Source:   "Historical",
			Bytes:    1200,
			Hash:     "4b0",
			Supports: false,
		},
		// 5. Supported via explicit flag.
		{
			Venue:    "NASDAQ",
			Contract: "XRP-USD",
			Cycle:    "1h",
			Period:   "Daily",
			Preheat:  true,
			Source:   "Historical",
			Bytes:    1200,
			Hash:     "4b0",
			Supports: true,
		},
		// 6. State64 raw order book.
		{
			Venue:    "NASDAQ",
			Contract: "State64-ABC",
			Cycle:    "4h",
			Period:   "Daily",
			Preheat:  true,
			Source:   "RawOrderBook",
			Bytes:    500,
			Hash:     "1f4",
			Supports: false,
		},
		// 7. Hash mismatch.
		{
			Venue:    "NASDAQ",
			Contract: "DOGE-USD",
			Cycle:    "4h",
			Period:   "Daily",
			Preheat:  true,
			Source:   "Historical",
			Bytes:    800,
			Hash:     "abc",
			Supports: false,
		},
		// 8. OHLC only source.
		{
			Venue:    "NASDAQ",
			Contract: "BTC-USD",
			Cycle:    "4h",
			Period:   "Daily",
			Preheat:  true,
			Source:   "OHLC",
			Bytes:    1000,
			Hash:     "3e8",
			Supports: false,
		},
	}

	errs := ValidateCoverage(entries)
	expectedErrorCount := 6 // all but the first and the explicit support case are errors
	if len(errs) != expectedErrorCount {
		t.Fatalf("expected %d errors, got %d", expectedErrorCount, len(errs))
	}

	// Check that each expected error message is present.
	messages := []string{
		"missing daily line",
		"missing preheat zone",
		"unsupported cycle/period",
		"raw order book not supported for State64 contract",
		"hash mismatch",
		"OHLC source not support precise trade sequence",
	}
	for _, msg := range messages {
		found := false
		for _, e := range errs {
			if strings.Contains(e.Error(), msg) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected error containing %q not found", msg)
		}
	}
}
