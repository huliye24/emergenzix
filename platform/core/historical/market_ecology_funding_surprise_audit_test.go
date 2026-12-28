package historical

import (
	"math"
	"testing"
	"time"
)

// helper to parse RFC3339 timestamps.
func ME24parse(ts string) time.Time {
	t, _ := time.Parse(time.RFC3339, ts)
	return t
}

// Test cases for AuditFundingSurprise function.
func TestME24AuditFundingSurprise(t *testing.T) {
	tests := []struct {
		name      string
		forecasts []ME24FundingRate
		actuals   []ME24FundingRate
		want      []ME24FundingSurprise
	}{
		{
			name: "positive direction",
			forecasts: []ME24FundingRate{
				{Contract: "BTCUSD", SettlementID: "1", Unit: "USD", Rate: 0.01, Timestamp: ME24parse("2023-01-01T00:00:00Z")},
			},
			actuals: []ME24FundingRate{
				{Contract: "BTCUSD", SettlementID: "1", Unit: "USD", Rate: 0.015, Timestamp: ME24parse("2023-01-02T00:00:00Z")},
			},
			want: []ME24FundingSurprise{{Contract: "BTCUSD", SettlementID: "1", Unit: "USD", Forecast: ME24FundingRate{Contract: "BTCUSD", SettlementID: "1", Unit: "USD", Rate: 0.01, Timestamp: ME24parse("2023-01-01T00:00:00Z")}, Actual: ME24FundingRate{Contract: "BTCUSD", SettlementID: "1", Unit: "USD", Rate: 0.015, Timestamp: ME24parse("2023-01-02T00:00:00Z")}, Known: true, Dir: 1, Abs: 0.005}},
		},
		{
			name:      "negative direction",
			forecasts: []ME24FundingRate{{Contract: "ETHUSD", SettlementID: "2", Unit: "USD", Rate: -0.02, Timestamp: ME24parse("2023-01-01T00:00:00Z")}},
			actuals:   []ME24FundingRate{{Contract: "ETHUSD", SettlementID: "2", Unit: "USD", Rate: -0.022, Timestamp: ME24parse("2023-01-02T00:00:00Z")}},
			want:      []ME24FundingSurprise{{Contract: "ETHUSD", SettlementID: "2", Unit: "USD", Forecast: ME24FundingRate{Contract: "ETHUSD", SettlementID: "2", Unit: "USD", Rate: -0.02, Timestamp: ME24parse("2023-01-01T00:00:00Z")}, Actual: ME24FundingRate{Contract: "ETHUSD", SettlementID: "2", Unit: "USD", Rate: -0.022, Timestamp: ME24parse("2023-01-02T00:00:00Z")}, Known: true, Dir: -1, Abs: 0.002}},
		},
		{
			name:      "zero direction",
			forecasts: []ME24FundingRate{{Contract: "BTCUSD", SettlementID: "3", Unit: "USD", Rate: 0.0, Timestamp: ME24parse("2023-01-01T00:00:00Z")}},
			actuals:   []ME24FundingRate{{Contract: "BTCUSD", SettlementID: "3", Unit: "USD", Rate: 0.0, Timestamp: ME24parse("2023-01-02T00:00:00Z")}},
			want:      []ME24FundingSurprise{{Contract: "BTCUSD", SettlementID: "3", Unit: "USD", Forecast: ME24FundingRate{Contract: "BTCUSD", SettlementID: "3", Unit: "USD", Rate: 0.0, Timestamp: ME24parse("2023-01-01T00:00:00Z")}, Actual: ME24FundingRate{Contract: "BTCUSD", SettlementID: "3", Unit: "USD", Rate: 0.0, Timestamp: ME24parse("2023-01-02T00:00:00Z")}, Known: true, Dir: 0, Abs: 0.0}},
		},
		{
			name:      "actual before forecast - unknown",
			forecasts: []ME24FundingRate{{Contract: "BTCUSD", SettlementID: "4", Unit: "USD", Rate: 0.01, Timestamp: ME24parse("2023-01-02T00:00:00Z")}},
			actuals:   []ME24FundingRate{{Contract: "BTCUSD", SettlementID: "4", Unit: "USD", Rate: 0.011, Timestamp: ME24parse("2023-01-01T00:00:00Z")}},
			want:      []ME24FundingSurprise{{Contract: "BTCUSD", SettlementID: "4", Unit: "USD", Forecast: ME24FundingRate{Contract: "BTCUSD", SettlementID: "4", Unit: "USD", Rate: 0.01, Timestamp: ME24parse("2023-01-02T00:00:00Z")}, Actual: ME24FundingRate{Contract: "BTCUSD", SettlementID: "4", Unit: "USD", Rate: 0.011, Timestamp: ME24parse("2023-01-01T00:00:00Z")}, Known: false}},
		},
		{
			name:      "missing actual",
			forecasts: []ME24FundingRate{{Contract: "ETHUSD", SettlementID: "5", Unit: "USD", Rate: -0.01, Timestamp: ME24parse("2023-01-01T00:00:00Z")}},
			actuals:   []ME24FundingRate{},
			want:      []ME24FundingSurprise{{Contract: "ETHUSD", SettlementID: "5", Unit: "USD", Forecast: ME24FundingRate{Contract: "ETHUSD", SettlementID: "5", Unit: "USD", Rate: -0.01, Timestamp: ME24parse("2023-01-01T00:00:00Z")}, Actual: ME24FundingRate{}, Known: false}},
		},
		{
			name:      "unit mismatch - treated as unknown",
			forecasts: []ME24FundingRate{{Contract: "BTCUSD", SettlementID: "6", Unit: "USD", Rate: 0.01, Timestamp: ME24parse("2023-01-01T00:00:00Z")}},
			actuals:   []ME24FundingRate{{Contract: "BTCUSD", SettlementID: "6", Unit: "EUR", Rate: 0.011, Timestamp: ME24parse("2023-01-02T00:00:00Z")}},
			want:      []ME24FundingSurprise{{Contract: "BTCUSD", SettlementID: "6", Unit: "USD", Forecast: ME24FundingRate{Contract: "BTCUSD", SettlementID: "6", Unit: "USD", Rate: 0.01, Timestamp: ME24parse("2023-01-01T00:00:00Z")}, Actual: ME24FundingRate{}, Known: false}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ME24AuditFundingSurprise(tc.forecasts, tc.actuals)
			if len(got) != len(tc.want) {
				t.Fatalf("expected %d results, got %d", len(tc.want), len(got))
			}
			for i := range got {
				if got[i].Contract != tc.want[i].Contract || got[i].SettlementID != tc.want[i].SettlementID || got[i].Unit != tc.want[i].Unit {
					t.Fatalf("index %d key mismatch: got %+v want %+v", i, got[i], tc.want[i])
				}
				if !got[i].Known {
					if tc.want[i].Known {
						t.Fatalf("expected known true for index %d", i)
					}
					continue
				}
				if math.Abs(got[i].Abs-tc.want[i].Abs) >= 1e-12 {
					t.Fatalf("index %d abs mismatch: got %f want %f", i, got[i].Abs, tc.want[i].Abs)
				}
				if got[i].Dir != tc.want[i].Dir {
					t.Fatalf("index %d dir mismatch: got %d want %d", i, got[i].Dir, tc.want[i].Dir)
				}
			}
		})
	}
}
