package strategy

import "testing"

func TestConcentrationChecker_Exceed(t *testing.T) {
	checker := NewConcentrationChecker(200)
	positions := []Position{
		{Asset: "BTC", Category: "crypto", Value: 100},
		{Asset: "ETH", Category: "crypto", Value: 150},
		{Asset: "AAPL", Category: "stock", Value: 200},
	}

	res := checker.Check(positions)

	if !res.Exceeded {
		t.Fatalf("expected Exceeded true, got false; exposure:%v", res.Exposure)
	}

	cryptoExposure := res.Exposure["crypto"]
	if cryptoExposure != 250 {
		t.Fatalf("expected crypto exposure 250, got %v", cryptoExposure)
	}

	stockExposure := res.Exposure["stock"]
	if stockExposure != 200 {
		t.Fatalf("expected stock exposure 200, got %v", stockExposure)
	}

	// Verify exceeded by category
	if !checker.ExceededByCategory("crypto", res.Exposure) {
		t.Fatalf("expected crypto to be exceeded")
	}

	if checker.ExceededByCategory("stock", res.Exposure) {
		t.Fatalf("expected stock not to be exceeded")
	}
}

func TestConcentrationChecker_NoExceed(t *testing.T) {
	checker := NewConcentrationChecker(300)
	positions := []Position{
		{Asset: "BTC", Category: "crypto", Value: 100},
		{Asset: "ETH", Category: "crypto", Value: 150},
		{Asset: "AAPL", Category: "stock", Value: 200},
	}

	res := checker.Check(positions)

	if res.Exceeded {
		t.Fatalf("expected Exceeded false, got true; exposure:%v", res.Exposure)
	}
}
