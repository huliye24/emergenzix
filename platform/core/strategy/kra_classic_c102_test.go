package strategy

import (
	"math"
	"testing"
)

func TestKRAC102KRAClassicC102SeparatesCategories(t *testing.T) {
	records := []KRAC102KRAClassicC102Record{
		{ID: "t1", Kind: KRAC102KRAClassicC102Trade, Amount: 15, Verified: true},
		{ID: "d1", Kind: KRAC102KRAClassicC102Deposit, Amount: 100, Verified: true},
		{ID: "w1", Kind: KRAC102KRAClassicC102Withdrawal, Amount: 40, Verified: true},
		{ID: "f1", Kind: KRAC102KRAClassicC102Funding, Amount: -2, Verified: true},
		{ID: "r1", Kind: KRAC102KRAClassicC102Realized, Amount: 9, Verified: true},
		{ID: "u1", Kind: KRAC102KRAClassicC102Unrealized, Amount: 7, Verified: true},
	}
	res, err := KRAC102KRAClassicC102Audit(records)
	if err != nil || res.Status != "OK" || res.TradePnL != 15 || res.Deposits != 100 || res.Withdrawals != 40 || res.Funding != -2 || res.RealizedPnL != 9 || res.UnrealizedPnL != 7 {
		t.Fatalf("categories wrong: %+v err=%v", res, err)
	}
}

func TestKRAC102KRAClassicC102UnknownNotFabricated(t *testing.T) {
	records := []KRAC102KRAClassicC102Record{
		{ID: "ok", Kind: KRAC102KRAClassicC102Trade, Amount: 5, Verified: true},
		{ID: "unknown", Kind: KRAC102KRAClassicC102Trade, Amount: 999, Verified: false},
	}
	res, err := KRAC102KRAClassicC102Audit(records)
	if err != nil || res.Status != "UNKNOWN" || res.Unknown != 1 || res.TradePnL != 5 {
		t.Fatalf("unknown record handled incorrectly: %+v err=%v", res, err)
	}
}

func TestKRAC102KRAClassicC102Invalid(t *testing.T) {
	cases := [][]KRAC102KRAClassicC102Record{
		{{ID: "a", Kind: "fee", Amount: 1, Verified: true}},
		{{ID: "a", Kind: KRAC102KRAClassicC102Trade, Amount: math.NaN(), Verified: true}},
		{{ID: "a", Kind: KRAC102KRAClassicC102Trade, Amount: 1, Verified: true}, {ID: "a", Kind: KRAC102KRAClassicC102Trade, Amount: 2, Verified: true}},
	}
	for i, records := range cases {
		if _, err := KRAC102KRAClassicC102Audit(records); err == nil {
			t.Fatalf("case %d expected error", i)
		}
	}
}
