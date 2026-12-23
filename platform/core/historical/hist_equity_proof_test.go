package historical

import "testing"

func TestVerifyEquitySuccess(t *testing.T) {
	initial := 1000.0
	trades := []ProofTrade{
		NewProofTrade("buy", 1, 100),
		NewProofTrade("sell", 1, 110),
	}
	fees := []float64{1, 1}
	final, err := VerifyEquity(initial, trades, fees)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if final != 1008.0 {
		t.Fatalf("expected final cash 1008, got %g", final)
	}
}

func TestSellOnly(t *testing.T) {
	initial := 1000.0
	trades := []ProofTrade{NewProofTrade("sell", 1, 100)}
	fees := []float64{1}
	_, err := VerifyEquity(initial, trades, fees)
	if err == nil {
		t.Fatalf("expected error for sell without buy, got nil")
	}
}

func TestPartialFill(t *testing.T) {
	initial := 1000.0
	trades := []ProofTrade{
		NewProofTrade("buy", 1, 100),
		NewProofTrade("sell", 0.5, 110),
	}
	fees := []float64{1}
	_, err := VerifyEquity(initial, trades, fees)
	if err == nil {
		t.Fatalf("expected error for unclosed position, got nil")
	}
}

func TestUnclosedPosition(t *testing.T) {
	initial := 1000.0
	trades := []ProofTrade{NewProofTrade("buy", 1, 100)}
	fees := []float64{1}
	_, err := VerifyEquity(initial, trades, fees)
	if err == nil {
		t.Fatalf("expected error for open position, got nil")
	}
}

func TestNoTrades(t *testing.T) {
	initial := 1000.0
	trades := []ProofTrade{}
	fees := []float64{}
	final, err := VerifyEquity(initial, trades, fees)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if final != initial {
		t.Fatalf("expected final cash %g, got %g", initial, final)
	}
}

func TestDuplicateFees(t *testing.T) {
	initial := 1000.0
	trades := []ProofTrade{
		NewProofTrade("buy", 1, 100),
		NewProofTrade("sell", 1, 110),
	}
	// duplicate same fee
	fees := []float64{1, 1}
	final, err := VerifyEquity(initial, trades, fees)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if final != 1008.0 {
		t.Fatalf("expected final cash 1008, got %g", final)
	}
}
