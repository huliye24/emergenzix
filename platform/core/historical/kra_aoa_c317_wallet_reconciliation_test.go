package historical

import (
	"math"
	"testing"
)

func TestKRAAOAC317ReconcileTwoChains_Valid(t *testing.T) {
	chain := KRAAOAC317CashFlow{StartBalance: 10000, EndBalance: 11430, Deposits: 2000, Withdrawals: 1000, NetTradingProfit: 500, FundingFee: 50, CommissionRebate: 20, SettlementAdj: 0}
	res := KRAAOAC317ReconcileTwoChains(chain, chain)
	if !res.Chain1Valid || !res.Chain2Valid {
		t.Fatalf("expected chains to be valid – got %v", res)
	}
	if len(res.DiffFields) != 0 {
		t.Fatalf("expected no differences – got %v", res.DiffFields)
	}
	if !res.EndBalanceCorrect {
		t.Fatalf("expected end balance to be correct – got %v", res)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("expected no errors – got %v", res.Errors)
	}
}

func TestKRAAOAC317ReconcileTwoChains_Differences(t *testing.T) {
	chain1 := KRAAOAC317CashFlow{StartBalance: 10000, EndBalance: 11430, Deposits: 2000, Withdrawals: 1000, NetTradingProfit: 500, FundingFee: 50, CommissionRebate: 20, SettlementAdj: 0}
	chain2 := KRAAOAC317CashFlow{StartBalance: 10000, EndBalance: 11430, Deposits: 2500, Withdrawals: 1000, NetTradingProfit: 500, FundingFee: 50, CommissionRebate: 20, SettlementAdj: 0}
	res := KRAAOAC317ReconcileTwoChains(chain1, chain2)
	if !res.KnownFields {
		t.Fatalf("expected KnownFields true – got %v", res.KnownFields)
	}
	if len(res.DiffFields) == 0 || !kraaoac317Contains(res.DiffFields, "Deposits") {
		t.Fatalf("expected Deposits to be reported in diff – got %v", res.DiffFields)
	}
	if res.EndBalanceCorrect {
		t.Fatalf("expected end balance incorrect – got %v", res.EndBalanceCorrect)
	}
}

func TestKRAAOAC317ReconcileTwoChains_Unknown(t *testing.T) {
	nan := math.NaN()
	chain := KRAAOAC317CashFlow{StartBalance: nan, EndBalance: 11430, Deposits: 2000, Withdrawals: 1000, NetTradingProfit: 500, FundingFee: 50, CommissionRebate: 20, SettlementAdj: 0}
	res := KRAAOAC317ReconcileTwoChains(chain, chain)
	if res.KnownFields {
		t.Fatalf("expected KnownFields false due to NaN – got %v", res.KnownFields)
	}
}

func kraaoac317Contains(slice []string, v string) bool {
	for _, s := range slice {
		if s == v {
			return true
		}
	}
	return false
}
