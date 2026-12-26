package strategy

import "testing"

func TestCreditSpread(t *testing.T) {
	spd, err := NewCreditSpread(100, 110, 5.0, 3.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Net credit should be 2.0
	if got := spd.NetCredit(); got != 2.0 {
		t.Fatalf("NetCredit expected 2.0 got %v", got)
	}

	// Max loss is (110-100) - 2 = 8
	if got := spd.MaxLoss(); got != 8.0 {
		t.Fatalf("MaxLoss expected 8.0 got %v", got)
	}

	// Payoff scenarios
	// Spot below short strike: all options expire worthless
	if got := spd.PayoffAt(90); got != 0.0 {
		t.Fatalf("PayoffAt 90 expected 0 got %v", got)
	}
	// Spot between strikes
	if got := spd.PayoffAt(105); got != -5.0 {
		t.Fatalf("PayoffAt 105 expected -5 got %v", got)
	}
	// Spot above long strike
	if got := spd.PayoffAt(115); got != -10.0 {
		t.Fatalf("PayoffAt 115 expected -10 got %v", got)
	}

	// Net results at expiry
	if got := spd.NetAtExpiry(90); got != 2.0 {
		t.Fatalf("NetAtExpiry 90 expected 2.0 got %v", got)
	}
	if got := spd.NetAtExpiry(105); got != -3.0 {
		t.Fatalf("NetAtExpiry 105 expected -3.0 got %v", got)
	}
	if got := spd.NetAtExpiry(115); got != -8.0 {
		t.Fatalf("NetAtExpiry 115 expected -8.0 got %v", got)
	}
}

func TestInvalidStrikeOrder(t *testing.T) {
	if _, err := NewCreditSpread(120, 110, 5.0, 3.0); err == nil {
		t.Fatalf("expected error for invalid strike order")
	}
}
