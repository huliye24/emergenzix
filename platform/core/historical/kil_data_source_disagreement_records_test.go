package historical

import (
	"testing"
	"time"
)

func TestKILDA19EvaluateObservations(t *testing.T) {
	now := time.Now()
	tol := KILDA19Tolerance{Relative: 0.01, MaxTimeDiff: 30 * time.Second}
	rule := "KILDA19-Rule-01"

	base := KILDA19Observation{
		ID:         "obs1",
		Instrument: "BTCUSD",
		Unit:       "BTC",
		Quantity:   1.0,
		Price:      100.0,
		Currency:   "USD",
		Timestamp:  now,
		Valid:      true,
		Unknown:    false,
	}

	dup := base

	tests := []struct {
		name string
		src1 KILDA19Observation
		src2 KILDA19Observation
		want KILDA19DisagreementStatus
	}{
		{
			name: "Agreement within tolerance",
			src1: base,
			src2: KILDA19Observation{Instrument: "BTCUSD", Unit: "BTC", Quantity: 1.0, Price: 100.5, Currency: "USD", Timestamp: now, Valid: true, Unknown: false},
			want: KILDA19StatusAgreement,
		},
		{
			name: "Conflict beyond tolerance",
			src1: base,
			src2: KILDA19Observation{Instrument: "BTCUSD", Unit: "BTC", Quantity: 1.0, Price: 110.0, Currency: "USD", Timestamp: now, Valid: true, Unknown: false},
			want: KILDA19StatusConflict,
		},
		{
			name: "Uncomparable due to currency",
			src1: base,
			src2: KILDA19Observation{Instrument: "BTCUSD", Unit: "BTC", Quantity: 1.0, Price: 100.0, Currency: "EUR", Timestamp: now, Valid: true, Unknown: false},
			want: KILDA19StatusUncomparable,
		},
		{
			name: "Stale record",
			src1: KILDA19Observation{Instrument: "BTCUSD", Unit: "BTC", Quantity: 1.0, Price: 100.0, Currency: "USD", Timestamp: now.Add(-1 * time.Minute), Valid: true, Unknown: false},
			src2: KILDA19Observation{Instrument: "BTCUSD", Unit: "BTC", Quantity: 1.0, Price: 100.0, Currency: "USD", Timestamp: now, Valid: true, Unknown: false},
			want: KILDA19StatusStale,
		},
		{
			name: "Unknown source",
			src1: KILDA19Observation{Instrument: "BTCUSD", Unit: "BTC", Quantity: 1.0, Price: 100.0, Currency: "USD", Timestamp: now, Valid: true, Unknown: true},
			src2: base,
			want: KILDA19StatusUnknown,
		},
		{
			name: "Missing observations",
			src1: KILDA19Observation{Instrument: "BTCUSD", Unit: "BTC", Valid: false},
			src2: KILDA19Observation{Instrument: "BTCUSD", Unit: "BTC", Valid: false},
			want: KILDA19StatusMissing,
		},
		{
			name: "Duplicate records agreement",
			src1: dup,
			src2: dup,
			want: KILDA19StatusAgreement,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := KILDA19Evaluate(tt.src1, tt.src2, tol, now, rule)
			if res.Status != tt.want {
				t.Fatalf("expected status %s, got %s", tt.want, res.Status)
			}
			// Verify evidence contains rule version when rule is provided
			if rule != "" && rule != res.RuleVersion {
				t.Fatalf("expected rule version %s, got %s", rule, res.RuleVersion)
			}
		})
	}
}
