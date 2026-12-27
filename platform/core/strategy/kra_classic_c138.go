package strategy

// KRAClassicC138 implements an offline, deterministic simulation of the
// "effective leverage upper bound" risk hypothesis (KRA C138).
//
// The frozen synthetic model is self-contained:
//   - the first bar's body sets the position side (close > open = long,
//     close < open = short; a flat body is insufficient evidence);
//   - simulated equity starts at 10,000 USDT and the initial position is
//     sized at 2.0x equity;
//   - every 4th bar a candidate expansion adds 50% to the position quantity;
//   - leverage is |quantity * close| / simulated equity;
//   - a candidate whose pre- or post-expansion leverage exceeds the frozen
//     3.0x ceiling is rejected and Evaluate returns nil (fail closed);
//   - a post-expansion leverage exactly at the ceiling is accepted.
//
// Fees, funding and slippage are frozen at zero. This is a diagnostic only:
// it never emits, sizes or routes an order, and the returned neutral
// DecisionWait/Flat is not an independent alpha.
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
	KRAC138kraC138InitialEquity     = 10000.0
	KRAC138kraC138BaseLeverage      = 2.0
	KRAC138kraC138ExpansionEvery    = 4
	KRAC138kraC138ExpansionFraction = 0.5
	KRAC138kraC138MaxLeverage       = 3.0
	KRAC138kraC138MinBars           = KRAC138kraC138ExpansionEvery + 1
	KRAC138kraC138MaxBars           = 100000
	KRAC138kraC138Epsilon           = 1e-12
)

// KRAClassicC138 is the strategy marker type.
type KRAC138KRAClassicC138 struct{}

// kraC138Result is the deterministic simulation state used by tests.
type KRAC138kraC138Result struct {
	Side            domain.Side
	Equity          float64
	Qty             float64
	Expansions      int
	PreLeverage     float64
	PostLeverage    float64
	MaxPostLeverage float64
	Rejected        bool
	RejectedAt      int
}

// Evaluate runs the leverage-bound simulation and returns a neutral
// diagnostic decision when at least one expansion was admitted and every
// candidate stayed within the frozen ceiling.
func (k *KRAC138KRAClassicC138) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	res, ok := KRAC138kraC138Simulate(bars)
	if !ok || res.Rejected || res.Expansions == 0 {
		return nil
	}
	headroom := KRAC138kraC138Clamp01((KRAC138kraC138MaxLeverage - res.MaxPostLeverage) / KRAC138kraC138MaxLeverage)
	confidence := KRAC138kraC138Clamp01(0.5 + 0.5*headroom)
	evidence := []string{
		fmt.Sprintf("side=%s", res.Side.String()),
		fmt.Sprintf("expansions=%d equity=%.6f qty=%.8f", res.Expansions, res.Equity, res.Qty),
		fmt.Sprintf("last_pre_leverage=%.8f last_post_leverage=%.8f", res.PreLeverage, res.PostLeverage),
		fmt.Sprintf("max_post_leverage=%.8f ceiling=%.4f", res.MaxPostLeverage, KRAC138kraC138MaxLeverage),
		"fees=0 funding=0 slippage=0",
	}
	return &domain.Decision{
		Kind:       domain.DecisionWait,
		Instrument: instrument,
		Side:       domain.Flat,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C138 EffectiveLeverageWithinBound",
		Evidence:   evidence,
	}
}

func KRAC138kraC138Simulate(bars []domain.Bar) (KRAC138kraC138Result, bool) {
	var res KRAC138kraC138Result
	if len(bars) < KRAC138kraC138MinBars || len(bars) > KRAC138kraC138MaxBars || !KRAC138kraC138ValidBars(bars) {
		return res, false
	}
	first := bars[0]
	switch {
	case first.Close > first.Open:
		res.Side = domain.Long
	case first.Close < first.Open:
		res.Side = domain.Short
	default:
		return res, false
	}

	equity := KRAC138kraC138InitialEquity
	qty := KRAC138kraC138BaseLeverage * KRAC138kraC138InitialEquity / first.Close
	if !KRAC138kraC138Finite(qty) || qty <= 0 {
		return res, false
	}
	res.MaxPostLeverage = KRAC138kraC138BaseLeverage

	for i := 1; i < len(bars); i++ {
		price := bars[i].Close
		equity += float64(res.Side) * qty * (price - bars[i-1].Close)
		if !KRAC138kraC138Finite(equity) || equity <= 0 {
			return res, false
		}
		pre := qty * price / equity
		if !KRAC138kraC138Finite(pre) || pre <= 0 {
			return res, false
		}
		if pre > KRAC138kraC138MaxLeverage+KRAC138kraC138Epsilon {
			res.Equity = equity
			res.Qty = qty
			res.PreLeverage = pre
			res.Rejected = true
			res.RejectedAt = i
			return res, true
		}
		if i%KRAC138kraC138ExpansionEvery == 0 {
			afterQty := qty * (1 + KRAC138kraC138ExpansionFraction)
			post := afterQty * price / equity
			res.PreLeverage = pre
			res.PostLeverage = post
			if !KRAC138kraC138Finite(post) || post > KRAC138kraC138MaxLeverage+KRAC138kraC138Epsilon {
				res.Equity = equity
				res.Qty = qty
				res.Rejected = true
				res.RejectedAt = i
				return res, true
			}
			qty = afterQty
			res.Expansions++
			if post > res.MaxPostLeverage {
				res.MaxPostLeverage = post
			}
		}
	}
	res.Equity = equity
	res.Qty = qty
	return res, true
}

func KRAC138kraC138ValidBars(bars []domain.Bar) bool {
	timestamped := bars[0].CloseTime != 0 || bars[0].OpenTime != 0
	prevCloseTime := int64(0)
	for i, b := range bars {
		if !KRAC138kraC138Finite(b.Open) || !KRAC138kraC138Finite(b.High) || !KRAC138kraC138Finite(b.Low) ||
			!KRAC138kraC138Finite(b.Close) || !KRAC138kraC138Finite(b.Volume) ||
			!KRAC138kraC138Finite(b.QuoteVolume) || !KRAC138kraC138Finite(b.TakerBuyQuote) {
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

func KRAC138kraC138Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func KRAC138kraC138Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
