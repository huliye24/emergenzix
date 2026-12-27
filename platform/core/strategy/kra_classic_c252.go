package strategy

// KRAClassicC252 is an offline state-conditional expectation and stop
// simulation diagnostic for the NEMT x Bruni composite hypothesis.
//
// The primitive links four steps:
//  1. market state: fast 3-bar SMA versus slow 8-bar SMA, with a frozen
//     0.5% trend threshold; range states never emit a decision;
//  2. conditional expectation: mean 3-bar forward return of historical
//     samples in the current state, computed only with data whose forward
//     window has already closed;
//  3. frozen signal: the conditional mean must exceed the 0.1% edge and beat
//     the unconditional baseline on the same paths by at least 0.1%
//     (same-path ablation);
//  4. risk simulation: an ATR-based stop (1.5 x 5-bar ATR) is applied to the
//     same historical paths with a 5 bps round-trip cost. The simulated mean
//     must be positive in the signal direction.
//
// The input must be sorted by CloseTime ascending and is never modified.
// Invalid or non-finite bars, inconsistent high/low ranges, non-positive
// prices, negative volume, conflicting timestamps, or insufficient samples
// produce a nil Decision. This is a deterministic offline diagnostic only:
// no funding model, no live order, and no claim of verified performance.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	kraC252Fast           = 3
	kraC252Slow           = 8
	kraC252Forward        = 3
	kraC252MinSamples     = 4
	kraC252TrendThreshold = 0.005
	kraC252MinEdge        = 0.001
	kraC252ATRPeriod      = 5
	kraC252StopMultiple   = 1.5
	kraC252RoundTripCost  = 0.0005
	kraC252MinBars        = (kraC252Slow - 1) + kraC252Forward + kraC252MinSamples
)

// KRAClassicC252 is the strategy marker type.
type KRAClassicC252 struct{}

// Evaluate computes the state-conditional expectation, applies the frozen
// signal and risk-simulation gates, and returns a decision when all pass.
func (k *KRAClassicC252) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	n := len(bars)
	if n < kraC252MinBars || !kraC252ValidBars(bars) {
		return nil
	}
	last := n - 1
	state := kraC252StateAt(bars, last)
	if state != 1 && state != -1 {
		return nil
	}

	sampleStart := kraC252Slow - 1
	sampleEnd := n - 1 - kraC252Forward
	if sampleEnd < sampleStart {
		return nil
	}

	baseSum, condSum := 0.0, 0.0
	baseCount, condCount := 0, 0
	for i := sampleStart; i <= sampleEnd; i++ {
		ret := bars[i+kraC252Forward].Close/bars[i].Close - 1
		if !kraC252Finite(ret) {
			return nil
		}
		baseSum += ret
		baseCount++
		if kraC252StateAt(bars, i) == state {
			condSum += ret
			condCount++
		}
	}
	if baseCount < kraC252MinSamples || condCount < kraC252MinSamples {
		return nil
	}
	base := baseSum / float64(baseCount)
	cond := condSum / float64(condCount)
	if !kraC252Finite(base) || !kraC252Finite(cond) {
		return nil
	}

	var side domain.Side
	switch state {
	case 1:
		if cond < kraC252MinEdge || cond-base < kraC252MinEdge {
			return nil
		}
		side = domain.Long
	case -1:
		if cond > -kraC252MinEdge || base-cond < kraC252MinEdge {
			return nil
		}
		side = domain.Short
	default:
		return nil
	}

	currentATR := kraC252ATR(bars, last, kraC252ATRPeriod)
	if !kraC252Finite(currentATR) || currentATR <= 0 {
		return nil
	}
	entry := bars[last].Close
	stopDistance := kraC252StopMultiple * currentATR
	if !kraC252Finite(entry) || !kraC252Finite(stopDistance) || stopDistance <= 0 {
		return nil
	}
	stop := entry - float64(side)*stopDistance
	if !kraC252Finite(stop) || stop <= 0 {
		return nil
	}

	// Same-path risk simulation with an ATR stop and round-trip cost.
	simSum := 0.0
	simCount := 0
	for i := sampleStart; i <= sampleEnd; i++ {
		if kraC252StateAt(bars, i) != state {
			continue
		}
		sampleATR := kraC252ATR(bars, i, kraC252ATRPeriod)
		if !kraC252Finite(sampleATR) || sampleATR <= 0 {
			continue
		}
		sampleEntry := bars[i].Close
		sampleStop := sampleEntry - float64(side)*kraC252StopMultiple*sampleATR
		if !kraC252Finite(sampleStop) || sampleStop <= 0 {
			continue
		}
		exit := bars[i+kraC252Forward].Close
		for j := i + 1; j <= i+kraC252Forward; j++ {
			if side == domain.Long && bars[j].Low <= sampleStop {
				exit = sampleStop
				break
			}
			if side == domain.Short && bars[j].High >= sampleStop {
				exit = sampleStop
				break
			}
		}
		sampleReturn := (exit/sampleEntry-1)*float64(side) - kraC252RoundTripCost
		if !kraC252Finite(sampleReturn) {
			return nil
		}
		simSum += sampleReturn
		simCount++
	}
	if simCount < kraC252MinSamples {
		return nil
	}
	simulated := simSum / float64(simCount)
	if !kraC252Finite(simulated) || simulated <= 0 {
		return nil
	}

	edgeScore := kraC252Clamp01((math.Abs(cond) - kraC252MinEdge) / kraC252MinEdge)
	simScore := kraC252Clamp01(simulated / math.Abs(cond))
	confidence := kraC252Clamp01(0.5 + 0.25*edgeScore + 0.25*simScore)
	reason := "C252 StateConditionalLong"
	if side == domain.Short {
		reason = "C252 StateConditionalShort"
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Stop:       stop,
		Confidence: confidence,
		Reason:     reason,
	}
}

func kraC252StateAt(bars []domain.Bar, idx int) int {
	if idx < kraC252Slow-1 || idx >= len(bars) {
		return 0
	}
	fast := kraC252MeanClose(bars, idx-kraC252Fast+1, idx)
	slow := kraC252MeanClose(bars, idx-kraC252Slow+1, idx)
	if !kraC252Finite(fast) || !kraC252Finite(slow) || slow <= 0 {
		return 0
	}
	if fast > slow*(1+kraC252TrendThreshold) {
		return 1
	}
	if fast < slow*(1-kraC252TrendThreshold) {
		return -1
	}
	return 0
}

func kraC252MeanClose(bars []domain.Bar, start, end int) float64 {
	if start < 0 || end >= len(bars) || start > end {
		return 0
	}
	sum := 0.0
	for i := start; i <= end; i++ {
		sum += bars[i].Close
	}
	return sum / float64(end-start+1)
}

func kraC252ATR(bars []domain.Bar, idx, period int) float64 {
	if idx < 0 || idx >= len(bars) || period <= 0 {
		return 0
	}
	start := idx - period + 1
	if start < 0 {
		start = 0
	}
	sum := 0.0
	count := 0
	for j := start; j <= idx; j++ {
		b := bars[j]
		prevClose := b.Close
		if j > 0 {
			prevClose = bars[j-1].Close
		}
		tr := b.High - b.Low
		if v := math.Abs(b.High - prevClose); v > tr {
			tr = v
		}
		if v := math.Abs(b.Low - prevClose); v > tr {
			tr = v
		}
		sum += tr
		count++
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func kraC252Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kraC252Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func kraC252ValidBars(bars []domain.Bar) bool {
	prevCloseTime := int64(0)
	for i, b := range bars {
		if !kraC252Finite(b.Open) || !kraC252Finite(b.High) || !kraC252Finite(b.Low) ||
			!kraC252Finite(b.Close) || !kraC252Finite(b.Volume) ||
			!kraC252Finite(b.QuoteVolume) || !kraC252Finite(b.TakerBuyQuote) {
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
		if b.CloseTime <= 0 {
			return false
		}
		if b.OpenTime != 0 && b.OpenTime >= b.CloseTime {
			return false
		}
		if i > 0 && b.CloseTime <= prevCloseTime {
			return false
		}
		prevCloseTime = b.CloseTime
	}
	return true
}
