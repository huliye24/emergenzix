package paper

import (
	"math"
	"testing"
)

// TestValidateOrderRejects checks that various invalid orders are atomically rejected
// without mutating the account state or ledger beyond the reject record.
func TestValidateOrderRejects(t *testing.T) {
	a := NewAccount(100000)
	a.AddInstrument("EURUSD")

	tests := []struct {
		name  string
		order Order
	}{
		{"empty-id", Order{ID: "", Instrument: "EURUSD", Side: SideBuy, Quantity: 10, Price: 1.0}},
		{"nan-quantity", Order{ID: "nq1", Instrument: "EURUSD", Side: SideBuy, Quantity: math.NaN(), Price: 1.0}},
		{"inf-quantity", Order{ID: "iq1", Instrument: "EURUSD", Side: SideBuy, Quantity: math.Inf(1), Price: 1.0}},
		{"nan-price", Order{ID: "np1", Instrument: "EURUSD", Side: SideBuy, Quantity: 10, Price: math.NaN()}},
		{"inf-price", Order{ID: "ip1", Instrument: "EURUSD", Side: SideBuy, Quantity: 10, Price: math.Inf(1)}},
		{"zero-price", Order{ID: "zp1", Instrument: "EURUSD", Side: SideBuy, Quantity: 10, Price: 0}},
		{"negative-price", Order{ID: "np2", Instrument: "EURUSD", Side: SideBuy, Quantity: 10, Price: -1}},
		{"overflow-cost", Order{ID: "oc1", Instrument: "EURUSD", Side: SideBuy, Quantity: 1e308, Price: 1e308}},
		{"overflow-proceeds", Order{ID: "op1", Instrument: "EURUSD", Side: SideSell, Quantity: 1e308, Price: 1e308}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			beforeCash := a.Cash
			beforeEquity := a.Equity
			beforePosCount := len(a.Positions)

			if err := a.ApplyOrder(tc.order); err == nil {
				t.Fatalf("%s: expected error, got nil", tc.name)
			}

			led := a.Ledger()
			if led[len(led)-1].Type != "REJECT" {
				t.Fatalf("%s: last ledger entry not REJECT", tc.name)
			}

			if a.Cash != beforeCash || a.Equity != beforeEquity || len(a.Positions) != beforePosCount {
				t.Fatalf("%s: state changed after reject", tc.name)
			}
		})
	}
}

// TestValidOrderAndDuplicate ensures a valid order updates state and a duplicate
// order is rejected atomically without changing the state established by the
// earlier successful order.
func TestValidOrderAndDuplicate(t *testing.T) {
	a := NewAccount(100000)
	a.AddInstrument("EURUSD")

	// Successful order
	if err := a.ApplyOrder(Order{ID: "v1", Instrument: "EURUSD", Side: SideBuy, Quantity: 10, Price: 1.0}); err != nil {
		t.Fatalf("valid order failed: %v", err)
	}

	if a.Cash != 99990 {
		t.Fatalf("cash after valid order incorrect, got %v", a.Cash)
	}

	// Duplicate order should reject and leave state
	beforeCash := a.Cash
	beforeQty := a.Positions["EURUSD"].Quantity
	if err := a.ApplyOrder(Order{ID: "v1", Instrument: "EURUSD", Side: SideBuy, Quantity: 5, Price: 1.1}); err == nil {
		t.Fatalf("expected duplicate reject")
	}

	if a.Cash != beforeCash || a.Positions["EURUSD"].Quantity != beforeQty {
		t.Fatalf("state changed on duplicate order")
	}
}
