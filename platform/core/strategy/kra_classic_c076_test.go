package strategy

import "testing"

func TestKRAC076NewContractValid(t *testing.T) {
	c, err := KRAC076NewContract("ABC", 10.5, 10.0, 0.3)
	if err != nil {
		t.Fatalf("constructor returned error: %v", err)
	}
	if c.Symbol != "ABC" {
		t.Fatalf("expected symbol ABC, got %s", c.Symbol)
	}
}

func TestKRAC076NewContractInvalid(t *testing.T) {
	_, err := KRAC076NewContract("", 1.0, 1.0, 0.1)
	if err == nil {
		t.Fatalf("expected error for empty symbol, got none")
	}
	_, err = KRAC076NewContract("XYZ", 1.0, 1.0, -0.1)
	if err == nil {
		t.Fatalf("expected error for negative threshold, got none")
	}
}

func TestKRAC076IsArbitrage(t *testing.T) {
	c, _ := KRAC076NewContract("TEST", 12.0, 10.0, 1.0)
	if !c.IsArbitrage() {
		t.Fatalf("expected arbitrage (diff 2 > 1) to be true")
	}

	c2, _ := KRAC076NewContract("TEST", 10.0, 10.5, 1.0)
	if c2.IsArbitrage() {
		t.Fatalf("expected no arbitrage (diff 0.5 <= 1) to be false")
	}
}
