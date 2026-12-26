package risk

import (
	"math"
	"testing"
	"time"
)

func budgetBase() ConstitutionRiskBudgetInput {
	day := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	return ConstitutionRiskBudgetInput{
		DayStartEquity: 1000, CurrentEquity: 1000, HighWaterMark: 1000,
		SoftPauseUSDT: 6.9, HardCapUSDT: 7.45, DayStart: day, AsOf: day.Add(12 * time.Hour),
	}
}

func TestConstitutionRiskBudgetSoftAndHardIndependent(t *testing.T) {
	in := budgetBase()
	in.CurrentEquity = 993.05 // loss 6.95: soft pause, below hard
	res, err := ConstitutionEvaluateRiskBudget(in)
	if err != nil {
		t.Fatal(err)
	}
	if !res.SoftPause || res.HardBreach || res.NewRiskAllowed || res.State != ConstitutionBudgetSoftPause {
		t.Fatalf("soft gate wrong: %+v", res)
	}
	if math.Abs(res.HardRemaining-0.50) > 1e-9 {
		t.Fatalf("hard cap lost independent meaning: %+v", res)
	}
	in.CurrentEquity = 992.55 // exactly 7.45 hard breach
	res, err = ConstitutionEvaluateRiskBudget(in)
	if err != nil {
		t.Fatal(err)
	}
	if !res.HardBreach || res.NewRiskAllowed || res.HardRemaining != 0 {
		t.Fatalf("hard breach wrong: %+v", res)
	}
}

func TestConstitutionRiskBudgetCashFlowAndHighWaterMark(t *testing.T) {
	in := budgetBase()
	// A 20 USDT deposit must not look like daily profit.
	in.CurrentEquity = 1020
	in.ExternalCashFlow = 20
	res, err := ConstitutionEvaluateRiskBudget(in)
	if err != nil {
		t.Fatal(err)
	}
	if res.DailyPnL != 0 || res.DailyLoss != 0 || res.Drawdown != 0 || res.State != ConstitutionBudgetNormal {
		t.Fatalf("external cash flow distorted daily PnL/drawdown: %+v", res)
	}
	// Withdrawal must not look like loss.
	in.CurrentEquity = 980
	in.ExternalCashFlow = -20
	res, err = ConstitutionEvaluateRiskBudget(in)
	if err != nil {
		t.Fatal(err)
	}
	if res.DailyLoss != 0 || res.Drawdown != 0 || res.State != ConstitutionBudgetNormal {
		t.Fatalf("withdrawal distorted daily loss/drawdown: %+v", res)
	}
	// High-water mark drawdown is evaluated even when today's PnL is zero.
	in = budgetBase()
	in.HighWaterMark = 1007
	in.CurrentEquity = 1000
	res, err = ConstitutionEvaluateRiskBudget(in)
	if err != nil {
		t.Fatal(err)
	}
	if !res.SoftPause || res.NewRiskAllowed {
		t.Fatalf("high-water drawdown did not pause new risk: %+v", res)
	}
}

func TestConstitutionRiskBudgetValidation(t *testing.T) {
	if _, err := ConstitutionEvaluateRiskBudget(ConstitutionRiskBudgetInput{}); err == nil {
		t.Fatal("zero input accepted")
	}
	in := budgetBase()
	in.SoftPauseUSDT = 8
	in.HardCapUSDT = 8
	if _, err := ConstitutionEvaluateRiskBudget(in); err == nil {
		t.Fatal("soft equal to hard accepted")
	}
	in = budgetBase()
	in.CurrentEquity = math.NaN()
	if _, err := ConstitutionEvaluateRiskBudget(in); err == nil {
		t.Fatal("NaN equity accepted")
	}
	in = budgetBase()
	in.DayStart = in.DayStart.Add(time.Hour)
	if _, err := ConstitutionEvaluateRiskBudget(in); err == nil {
		t.Fatal("non-midnight day start accepted")
	}
	in = budgetBase()
	in.AsOf = in.DayStart.Add(24 * time.Hour)
	if _, err := ConstitutionEvaluateRiskBudget(in); err == nil {
		t.Fatal("as-of outside declared day accepted")
	}
	res, err := ConstitutionEvaluateRiskBudget(budgetBase())
	if err != nil {
		t.Fatal(err)
	}
	if !res.ResetAt.Equal(in.DayStart.Add(24 * time.Hour)) {
		t.Fatalf("reset time wrong: %v", res.ResetAt)
	}
}
