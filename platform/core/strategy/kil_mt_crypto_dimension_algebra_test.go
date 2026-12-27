package strategy

import "testing"

func TestKILMT02DimensionOperations(t *testing.T) {
	price := KILMT02Price()
	baseAmt := KILMT02BaseAmount()
	// Multiplication: price * base amount -> quote dimension
	prod, err := price.Mul(baseAmt)
	if err != nil {
		t.Fatalf("price*baseAmt failed: %v", err)
	}
	if prod.Quote != 1 || prod.Base != 0 || prod.Time != 0 || prod.Contract != 0 || prod.Rate != 0 {
		t.Fatalf("unexpected product dimension: %v", prod)
	}

	// Division: price / price -> dimensionless
	quot, err := price.Div(price)
	if err != nil {
		t.Fatalf("price/price failed: %v", err)
	}
	if !quot.IsDimensionless() {
		t.Fatalf("division result not dimensionless: %v", quot)
	}

	// Addition: price + volume should reject
	volume := KILMT02Volume()
	if _, err := price.Add(volume); err == nil {
		t.Fatalf("expected addition of price and volume to fail")
	}

	// Log: log(price) should reject
	if _, err := KILMT02Log(price); err == nil {
		t.Fatalf("expected log of non‑dimensionless to fail")
	}

	// Log of dimensionless: should succeed and return dimensionless
	dimless := KILMT02Dimensionless()
	if _, err := KILMT02Log(dimless); err != nil {
		t.Fatalf("log of dimensionless failed: %v", err)
	}

	// Division resulting dimensionless ratio: baseAmt / baseAmt should be dimensionless
	if r, err := baseAmt.Div(baseAmt); err != nil || !r.IsDimensionless() {
		t.Fatalf("baseAmt/ baseAmt should be dimensionless: got %v err %v", r, err)
	}

	// Overflow test: create dimensions at KILMT02MaxExp and try to multiply
	overflowCap := KILMT02Dimension{Base: KILMT02MaxExp}
	if _, err := overflowCap.Mul(KILMT02Dimension{Base: 1}); err == nil {
		t.Fatalf("expected overflow on multiplication")
	}

	// Subtraction of equal dimensions
	sub, err := baseAmt.Sub(baseAmt)
	if err != nil || !sub.IsDimensionless() {
		t.Fatalf("subtraction of identical dimensions failed: %v %v", sub, err)
	}

	// Subtraction of non‑congruent dims should fail
	if _, err := price.Sub(baseAmt); err == nil {
		t.Fatalf("expected subtraction of mismatched dims to fail")
	}
}

func TestKILMT02InvalidDimensionOperations(t *testing.T) {
	// Different quote currency simulation: same base exponents but different quote.
	// Our simple algebra cannot tag currency, but we ensure operation fails if any exponent differs.
	price1 := KILMT02Price()                       // B:-1 Q:1
	price2 := KILMT02Dimension{Base: -1, Quote: 2} // B:-1 Q:2
	if _, err := price1.Mul(price2); err == nil {
		t.Fatalf("expected multiplication of mismatched quote dimensions to fail")
	}

	// Contract vs base quantity: attempt to add contract to base amount
	if _, err := KILMT02Contract().Add(KILMT02BaseAmount()); err == nil {
		t.Fatalf("expected addition of contract and base qty to fail")
	}
}
