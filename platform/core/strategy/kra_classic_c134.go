package strategy

// KRAClassicC134 implements an offline, deterministic simulation of the
// periodic profit isolation hypothesis (KRA C134).
//
// The frozen synthetic account model is self-contained:
//   - simulated available margin starts at 10,000 USDT;
//   - each consecutive close-to-close return is applied only to available
//     margin (isolated funds never earn or absorb trading P&L);
//   - every 4th bar, when available margin is above the post-sweep
//     high-water mark, 50% of the new profit is moved into an isolated
//     bucket and subtracted from available margin;
//   - isolated funds are monotonic and are never added back to the margin
//     base, so the strategy cannot automatically reuse them as collateral.
//
// Fees, funding and slippage are frozen at zero. A run must contain at least
// one positive isolation sweep and keep available + isolated finite and
// non-negative. This is a neutral offline diagnostic (DecisionWait/Flat), not
// an independent alpha and never an order.
//
// The input bars are sorted by CloseTime when timestamps are supplied and are
// never modified. Non-finite or non-positive prices, inconsistent OHLC
// ranges, negative volume, malformed or non-increasing timestamps and
// insufficient samples produce nil.

import (
	"fmt"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	KRAC134kraC134InitialEquity  = 10000.0
	KRAC134kraC134IsolationEvery = 4
	KRAC134kraC134SweepFraction  = 0.5
	KRAC134kraC134MinBars        = KRAC134kraC134IsolationEvery + 1
	KRAC134kraC134MaxBars        = 100000
	KRAC134kraC134Epsilon        = 1e-9
)

// KRAClassicC134 is the strategy marker type.
type KRAC134KRAClassicC134 struct{}

// kraC134Result is the deterministic simulation state used by tests.
type KRAC134kraC134Result struct {
	InitialEquity float64
	Available     float64
	Isolated      float64
	HighWater     float64
	MarginBase    float64
	Sweeps        int
	Invariant     bool
}

// Evaluate runs the profit-isolation simulation and returns a neutral
// diagnostic decision only when at least one sweep occurred and the
// no-reuse invariant held throughout.
func (k *KRAC134KRAClassicC134) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	res, ok := KRAC134kraC134Simulate(bars)
	if !ok || !res.Invariant || res.Sweeps == 0 || res.Isolated <= 0 {
		return nil
	}
	total := res.Available + res.Isolated
	if !KRAC134kraC134Finite(total) || total <= 0 {
		return nil
	}
	confidence := KRAC134kraC134Clamp01(0.5 + 0.5*(res.Isolated/total))
	evidence := []string{
		fmt.Sprintf("sweeps=%d available=%.6f isolated=%.6f total=%.6f", res.Sweeps, res.Available, res.Isolated, total),
		fmt.Sprintf("high_water=%.6f margin_base=%.6f isolated_reusable=false", res.HighWater, res.MarginBase),
		fmt.Sprintf("isolation_every=%d sweep_fraction=%.2f", KRAC134kraC134IsolationEvery, KRAC134kraC134SweepFraction),
		"fees=0 funding=0 slippage=0",
	}
	return &domain.Decision{
		Kind:       domain.DecisionWait,
		Instrument: instrument,
		Side:       domain.Flat,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C134 ProfitIsolationEnforced",
		Evidence:   evidence,
	}
}

func KRAC134kraC134Simulate(bars []domain.Bar) (KRAC134kraC134Result, bool) {
	var res KRAC134kraC134Result
	if len(bars) < KRAC134kraC134MinBars || len(bars) > KRAC134kraC134MaxBars || !KRAC134kraC134ValidBars(bars) {
		return res, false
	}
	available := KRAC134kraC134InitialEquity
	isolated := 0.0
	highWater := available
	marginBase := available
	sweeps := 0
	invariant := true

	for i := 1; i < len(bars); i++ {
		prev := bars[i-1].Close
		price := bars[i].Close
		ret := price/prev - 1
		if !KRAC134kraC134Finite(ret) || ret <= -1 {
			return res, false
		}
		marginBase = available
		available *= 1 + ret
		if !KRAC134kraC134Finite(available) || available < 0 {
			return res, false
		}
		if i%KRAC134kraC134IsolationEvery == 0 && available > highWater {
			profit := available - highWater
			sweep := profit * KRAC134kraC134SweepFraction
			if !KRAC134kraC134Finite(profit) || !KRAC134kraC134Finite(sweep) || sweep <= 0 {
				return res, false
			}
			beforeTotal := available + isolated
			beforeIsolated := isolated
			available -= sweep
			isolated += sweep
			afterTotal := available + isolated
			if !KRAC134kraC134Finite(available) || available < 0 || !KRAC134kraC134Finite(isolated) {
				return res, false
			}
			if isolated < beforeIsolated || math.Abs(afterTotal-beforeTotal) > KRAC134kraC134Epsilon*math.Max(1, beforeTotal) {
				invariant = false
			}
			highWater = available
			sweeps++
		}
		if available < 0 || isolated < 0 || !KRAC134kraC134Finite(available+isolated) {
			invariant = false
		}
	}
	res.InitialEquity = KRAC134kraC134InitialEquity
	res.Available = available
	res.Isolated = isolated
	res.HighWater = highWater
	res.MarginBase = marginBase
	res.Sweeps = sweeps
	res.Invariant = invariant
	return res, true
}

func KRAC134kraC134ValidBars(bars []domain.Bar) bool {
	timestamped := bars[0].CloseTime != 0 || bars[0].OpenTime != 0
	prevCloseTime := int64(0)
	for i, b := range bars {
		if !KRAC134kraC134Finite(b.Open) || !KRAC134kraC134Finite(b.High) || !KRAC134kraC134Finite(b.Low) ||
			!KRAC134kraC134Finite(b.Close) || !KRAC134kraC134Finite(b.Volume) ||
			!KRAC134kraC134Finite(b.QuoteVolume) || !KRAC134kraC134Finite(b.TakerBuyQuote) {
			return false
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 {
			return false
		}
		if b.Volume < 0 || b.QuoteVolume < 0 || b.TakerBuyQuote < 0 {
			return false
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		hasTime := b.CloseTime != 0 || b.OpenTime != 0
		if hasTime != timestamped {
			return false
		}
		if hasTime {
			if b.CloseTime <= 0 || (b.OpenTime != 0 && b.OpenTime >= b.CloseTime) {
				return false
			}
			if i > 0 && b.CloseTime <= prevCloseTime {
				return false
			}
			prevCloseTime = b.CloseTime
		}
	}
	return true
}

func KRAC134kraC134Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func KRAC134kraC134Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
