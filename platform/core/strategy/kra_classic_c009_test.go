package strategy

import (
	"math"
	"testing"
)

func TestT900x324C009CarryExplicitCosts(t *testing.T) {
	in := T900x324C009CarryInput{Spot: 100, Future: 105, FundingRate: 0.01, FinancingRate: 0.005, FeeBps: 10, SpotQty: 1, FutureQty: 1, Available: true}
	res, err := T900x324C009Carry(in)
	if err != nil || res.Status != "OK" || math.Abs(res.BasisReturn-0.05) > 1e-12 || math.Abs(res.BasisPnL-5) > 1e-12 || math.Abs(res.FundingPnL-1.05) > 1e-12 || math.Abs(res.FinancingCost-0.5) > 1e-12 || math.Abs(res.Fees-0.205) > 1e-12 || math.Abs(res.Net-5.345) > 1e-12 {
		t.Fatalf("carry costs wrong: %+v err=%v", res, err)
	}
	mismatch := in
	mismatch.FutureQty = 1.2
	mres, err := T900x324C009Carry(mismatch)
	if err != nil || mres.MismatchCost <= 0 || mres.Net >= res.Net {
		t.Fatalf("leg mismatch not penalized: %+v err=%v", mres, err)
	}
}

func TestT900x324C009CarryUnknownInvalidAndNoMutation(t *testing.T) {
	base := T900x324C009CarryInput{Spot: 100, Future: 105, FundingRate: 0.01, FinancingRate: 0.005, FeeBps: 10, SpotQty: 1, FutureQty: 1, Available: true}
	missing := base
	missing.Available = false
	before := missing
	res, err := T900x324C009Carry(missing)
	if err != nil || res.Status != "UNKNOWN" || missing != before {
		t.Fatalf("missing data must be UNKNOWN/immutable: %+v err=%v", res, err)
	}
	noQty := base
	noQty.SpotQty = 0
	if res, err := T900x324C009Carry(noQty); err != nil || res.Status != "UNKNOWN" {
		t.Fatalf("zero spot quantity must be UNKNOWN: %+v err=%v", res, err)
	}
	invalid := base
	invalid.Future = math.NaN()
	if _, err := T900x324C009Carry(invalid); err == nil {
		t.Fatal("NaN future must reject")
	}
	invalid = base
	invalid.FeeBps = -1
	if _, err := T900x324C009Carry(invalid); err == nil {
		t.Fatal("negative fee must reject")
	}
}
