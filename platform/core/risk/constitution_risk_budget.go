package risk

import (
	"errors"
	"math"
	"time"
)

// ConstitutionRiskBudgetState is the account-level new-risk state.
type ConstitutionRiskBudgetState string

const (
	ConstitutionBudgetNormal     ConstitutionRiskBudgetState = "NORMAL"
	ConstitutionBudgetSoftPause  ConstitutionRiskBudgetState = "SOFT_PAUSE_NEW_RISK"
	ConstitutionBudgetHardBreach ConstitutionRiskBudgetState = "HARD_CAP_BREACH"
)

// ConstitutionRiskBudgetInput is a frozen accounting snapshot. The caller
// supplies all values; this function never reads a clock or account.
type ConstitutionRiskBudgetInput struct {
	DayStartEquity   float64
	CurrentEquity    float64
	RealizedPnL      float64
	UnrealizedPnL    float64
	ExternalCashFlow float64 // net deposits (+) / withdrawals (-) during the day
	HighWaterMark    float64 // cash-flow-adjusted high-water mark
	SoftPauseUSDT    float64 // 6.9 is a soft pause of NEW risk
	HardCapUSDT      float64 // 7.45 is an independent hard account cap
	DayStart         time.Time
	AsOf             time.Time
}

// ConstitutionRiskBudgetResult separates soft pause from hard breach. The
// 7.45 cap remains independent even when the 6.9 soft gate has already fired.
type ConstitutionRiskBudgetResult struct {
	State          ConstitutionRiskBudgetState
	DailyPnL       float64
	DailyLoss      float64
	Drawdown       float64
	LossBasis      float64
	SoftRemaining  float64
	HardRemaining  float64
	NewRiskAllowed bool
	SoftPause      bool
	HardBreach     bool
	ResetAt        time.Time
}

func constitutionFinite(v ...float64) bool {
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}

// ConstitutionEvaluateRiskBudget implements the v2.1 soft/hard budget and
// cash-flow-neutral accounting rules. Daily loss is:
//
//	-(current_equity - day_start_equity - net_external_cash_flow)
//
// Drawdown is measured from the caller-supplied cash-flow-adjusted high-water
// mark. The conservative loss basis is max(daily loss, drawdown). A hard
// breach is evaluated directly against the hard cap, not inferred from the
// soft threshold.
func ConstitutionEvaluateRiskBudget(in ConstitutionRiskBudgetInput) (ConstitutionRiskBudgetResult, error) {
	if !constitutionFinite(in.DayStartEquity, in.CurrentEquity, in.RealizedPnL, in.UnrealizedPnL,
		in.ExternalCashFlow, in.HighWaterMark, in.SoftPauseUSDT, in.HardCapUSDT) {
		return ConstitutionRiskBudgetResult{}, errors.New("risk budget contains non-finite input")
	}
	if in.SoftPauseUSDT <= 0 || in.HardCapUSDT <= 0 || in.SoftPauseUSDT >= in.HardCapUSDT {
		return ConstitutionRiskBudgetResult{}, errors.New("soft pause and hard cap must be positive with soft < hard")
	}
	if in.DayStart.IsZero() || in.AsOf.IsZero() {
		return ConstitutionRiskBudgetResult{}, errors.New("day start and as-of are required")
	}
	day := in.DayStart.UTC()
	if day.Hour() != 0 || day.Minute() != 0 || day.Second() != 0 || day.Nanosecond() != 0 {
		return ConstitutionRiskBudgetResult{}, errors.New("day start must be UTC midnight")
	}
	reset := day.Add(24 * time.Hour)
	asOf := in.AsOf.UTC()
	if asOf.Before(day) || !asOf.Before(reset) {
		return ConstitutionRiskBudgetResult{}, errors.New("as-of must lie inside the declared UTC day")
	}
	if in.DayStartEquity < 0 || in.CurrentEquity < 0 || in.HighWaterMark < 0 {
		return ConstitutionRiskBudgetResult{}, errors.New("equity and high-water mark must be non-negative")
	}

	dailyPnL := in.CurrentEquity - in.DayStartEquity - in.ExternalCashFlow
	dailyLoss := math.Max(0, -dailyPnL)
	// The high-water mark is cash-flow-adjusted at the day boundary; remove
	// today's external flow before comparing it with current equity so that a
	// withdrawal cannot manufacture a drawdown or a deposit cannot hide one.
	adjustedEquity := in.CurrentEquity - in.ExternalCashFlow
	drawdown := math.Max(0, in.HighWaterMark-adjustedEquity)
	basis := math.Max(dailyLoss, drawdown)

	res := ConstitutionRiskBudgetResult{
		DailyPnL: dailyPnL, DailyLoss: dailyLoss, Drawdown: drawdown, LossBasis: basis,
		SoftRemaining: math.Max(0, in.SoftPauseUSDT-basis),
		HardRemaining: math.Max(0, in.HardCapUSDT-basis),
		ResetAt:       reset,
	}
	switch {
	case basis >= in.HardCapUSDT:
		res.State = ConstitutionBudgetHardBreach
		res.HardBreach = true
		res.SoftPause = true
		res.SoftRemaining = 0
		res.HardRemaining = 0
	case basis >= in.SoftPauseUSDT:
		res.State = ConstitutionBudgetSoftPause
		res.SoftPause = true
		res.NewRiskAllowed = false
	default:
		res.State = ConstitutionBudgetNormal
		res.NewRiskAllowed = true
	}
	return res, nil
}
