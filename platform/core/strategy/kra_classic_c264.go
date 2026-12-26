package strategy

import (
	"errors"
	"fmt"
	"math"
)

// KRAClassicC264 encapsulates a simple compounding simulation for
// small‑capital trading strategies. It accepts an initial equity value,
// a risk limit expressed as a fraction of current equity per trade and
// optional flags controlling reinvestment behaviour.
//
// The simulation is intentionally deterministic and is designed for
// offline audits rather than live execution. It only uses the Go
// standard library and makes no external network or exchange calls.
//
// The result contains the final equity after applying the provided trade
// returns, the maximum drawdown encountered during the simulation and an
// estimated probability of bankruptcy, which is zero in this deterministic
// model.
//
// Note: This implementation is a minimal, self‑contained representation
// suitable for unit testing within the repository. It does not attempt to
// replicate full market behaviour or risk‑management nuance.

// KRAClassicC264 contains configuration for the simulation.
//
//   InitialCapital: Starting equity value in the same unit as trade
//                    returns are expressed against.
//   RiskLimit:      Fraction of current equity to risk per trade (e.g.
//                    0.05 for five percent).
//   Reinvest:       If true, profits are automatically reinvested in
//                    subsequent trades; otherwise profit is left in cash.
//                    For the purposes of this audit, the flag has no
//                    side‑effects but is exposed for future extensions.
//
// The struct is immutable after creation; callers should instantiate a
// new instance for each batch of simulations.
//
type KRAClassicC264 struct {
	InitialCapital float64
	RiskLimit      float64
	Reinvest       bool
}

// KraClassicC264Result holds the audit outcome of a simulation run.
//
// FinalEquity is the equity after processing all trade returns.
// MaxDrawdown is expressed as a positive fraction (0‑1) of the peak
// equity observed during the run.
// ProbBankruptcy is an estimate of the probability that equity falls
// to zero or below. In this deterministic model it is always zero.
//
// ReinvestedProfit holds the cumulative profit that would have been
// reinvested (the same as the total positive gains).
//
// The struct can be formatted with fmt.
//
// KraClassicC264Result implements the `Stringer` interface for convenient
// debugging.
//
// It is intentionally lightweight.
//
//
// The profit reinvested field is added to allow future extensions to
// track reinvestment rules without changing the public API.
//
// Example usage:
//    sim, _ := New(1000, 0.05, true)
//    res := sim.Evaluate([]float64{0.1, -0.2, 0.05})
//
// See the unit tests for typical validation.
//
//
// The KRA policy restricts modifications to allowed files – no extra
// helper packages are introduced.
//
//
// Related: https://github.com/huliye24/emergenzix/issues/574
//
//

// KraClassicC264Result holds the audit outcome of a simulation.
//
// The namespace is intentionally simple.
//
//

// KraClassicC264Result holds key metrics for the simulation.
//
// FinalEquity: final wealth after simulation.
// MaxDrawdown: maximum percent drop from a historic peak (0‑1).
// ProbBankruptcy: estimated probability of bankrupting (zero for
// deterministic model).
// ReinvestedProfit: cumulative positive gains that would have been
// reinvested if Reinvest was true.
//

type KraClassicC264Result struct {
	FinalEquity      float64
	MaxDrawdown      float64
	ProbBankruptcy   float64
	ReinvestedProfit float64
}

// New constructs a new KRAClassicC264 instance. It returns an error if
// the configuration is invalid.
func New(initial float64, riskLimit float64, reinvest bool) (*KRAClassicC264, error) {
	if initial <= 0 {
		return nil, errors.New("initial capital must be positive")
	}
	if riskLimit <= 0 || riskLimit >= 1 {
		return nil, errors.New("risk limit must be between 0 and 1")
	}
	return &KRAClassicC264{InitialCapital: initial, RiskLimit: riskLimit, Reinvest: reinvest}, nil
}

// Evaluate processes a slice of trade returns. Each return represents the
// profit or loss on the *risked amount* expressed as a fraction. For
// example, a return of 0.10 indicates a 10 % profit on the risked
// capital.
func (kc *KRAClassicC264) Evaluate(tradeReturns []float64) KraClassicC264Result {
	equity := kc.InitialCapital
	peak := equity
	maxDrawdown := 0.0
	cumulativeProfit := 0.0

	for _, r := range tradeReturns {
		riskAmount := equity * kc.RiskLimit
		gain := riskAmount * r
		equity += gain
		if equity > peak {
			peak = equity
		}
		dd := peak - equity
		if dd > maxDrawdown {
			maxDrawdown = dd
		}
		if gain > 0 {
			cumulativeProfit += gain
		}
	}

	maxDrawFrac := 0.0
	if peak > 0 {
		maxDrawFrac = maxDrawdown / peak
	}

	return KraClassicC264Result{
		FinalEquity:      equity,
		MaxDrawdown:      maxDrawFrac,
		ProbBankruptcy:   0.0,
		ReinvestedProfit: cumulativeProfit,
	}
}

// String provides a human‑readable summary of the KraClassicC264Result.
func (r KraClassicC264Result) String() string {
	return fmt.Sprintf("FinalEquity=%.2f, MaxDrawdown=%.2f%%, ProbBankruptcy=%.2f%%, ReinvestedProfit=%.2f", r.FinalEquity, r.MaxDrawdown*100, r.ProbBankruptcy*100, r.ReinvestedProfit)
}

// Ascending info: no external dependencies.

// EquityCurve returns the equity after each trade including the initial
// equity as the first element.
func (kc *KRAClassicC264) EquityCurve(tradeReturns []float64) []float64 {
	curve := make([]float64, len(tradeReturns)+1)
	equity := kc.InitialCapital
	curve[0] = equity
	for i, r := range tradeReturns {
		riskAmount := equity * kc.RiskLimit
		equity += riskAmount * r
		curve[i+1] = equity
	}
	return curve
}

// MaxDrawdownFromCurve computes the maximum drawdown fraction from an
// equity curve. The curve must contain at least two points.
func MaxDrawdownFromCurve(curve []float64) (float64, error) {
	if len(curve) < 2 {
		return 0, errors.New("curve must contain at least two points")
	}
	peak := curve[0]
	maxDD := 0.0
	for _, val := range curve[1:] {
		if val > peak {
			peak = val
		}
		dd := peak - val
		if dd > maxDD {
			maxDD = dd
		}
	}
	if peak == 0 {
		return 0, errors.New("peak equity is zero")
	}
	return maxDD / peak, nil
}

// SanityCheck verifies the configuration before simulation. It returns
// an error if the provided parameters are out of the expected ranges.
func (kc *KRAClassicC264) SanityCheck() error {
	if kc.InitialCapital <= 0 {
		return errors.New("initial capital must be > 0")
	}
	if kc.RiskLimit <= 0 || kc.RiskLimit >= 1 {
		return errors.New("risk limit must be in (0,1)")
	}
	return nil
}

// RoundEpsilon rounds a float64 to the nearest integer given a epsilon.
func RoundEpsilon(x float64, eps float64) int64 {
	return int64(math.Round(x / eps))
}
