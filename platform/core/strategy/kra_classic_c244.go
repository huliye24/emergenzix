package strategy

// KRAClassicC244 is an offline, deterministic volume-profile key-level probe.
//
// Hypothesis (offline diagnostic, not a verified live strategy): the point of
// control (POC) of a volume-by-price profile built from actual traded volume
// acts as a reference level. When a bar crosses that level and the following
// bar closes beyond it, the cross is classified as continuation; when the
// following bar closes back through the level, it is classified as reversal.
// Only bars before the crossing bar are used to build the profile, so the
// level never uses future information.
//
// The input must be sorted by CloseTime ascending and is never modified.
// Invalid bars (non-finite values, non-positive prices, inconsistent
// high/low, negative volume, or conflicting timestamps) produce a nil
// Decision. A nil Decision means no signal / flat and must not be treated as
// a trading instruction.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const kraC244ProfileBins = 4

// KRAClassicC244 is the strategy marker type.
type KRAClassicC244 struct{}

// Evaluate returns a deterministic entry decision when the last two bars show
// a cross of the profile POC followed by continuation or reversal.
func (k *KRAClassicC244) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	n := len(bars)
	if n < 6 || !kraC244ValidBars(bars) {
		return nil
	}

	// Build the volume profile from the bars before the crossing bar
	// (bars[n-2]); the final bar is the post-cross outcome bar.
	profileEnd := n - 2
	typicals := make([]float64, profileEnd)
	minTypical := 0.0
	maxTypical := 0.0
	for i := 0; i < profileEnd; i++ {
		b := bars[i]
		typical := (b.High + b.Low + b.Close) / 3
		if !kraC244Finite(typical) {
			return nil
		}
		typicals[i] = typical
		if i == 0 || typical < minTypical {
			minTypical = typical
		}
		if i == 0 || typical > maxTypical {
			maxTypical = typical
		}
	}
	if maxTypical-minTypical <= 0 {
		return nil
	}

	volumes := make([]float64, kraC244ProfileBins)
	totalVolume := 0.0
	for i := 0; i < profileEnd; i++ {
		b := bars[i]
		if b.Volume <= 0 {
			continue
		}
		idx := int((typicals[i] - minTypical) / (maxTypical - minTypical) * float64(kraC244ProfileBins))
		if idx < 0 {
			idx = 0
		}
		if idx >= kraC244ProfileBins {
			idx = kraC244ProfileBins - 1
		}
		volumes[idx] += b.Volume
		totalVolume += b.Volume
	}
	if !kraC244Finite(totalVolume) || totalVolume <= 0 {
		return nil
	}

	// Deterministic tie-break: the lowest bin wins when volumes are equal.
	poc := 0
	for i := 1; i < kraC244ProfileBins; i++ {
		if volumes[i] > volumes[poc] {
			poc = i
		}
	}
	if volumes[poc] <= 0 {
		return nil
	}
	width := (maxTypical - minTypical) / float64(kraC244ProfileBins)
	level := minTypical + (float64(poc)+0.5)*width
	if !kraC244Finite(level) || level <= 0 {
		return nil
	}

	cross := bars[n-2]
	outcome := bars[n-1]
	upCross := cross.Open < level && cross.Close > level
	downCross := cross.Open > level && cross.Close < level
	if !upCross && !downCross {
		return nil
	}
	if outcome.Close == level {
		return nil
	}

	side := domain.Flat
	reason := ""
	switch {
	case upCross && outcome.Close > level:
		side = domain.Long
		reason = "C244 VolumeProfileContinuation"
	case upCross && outcome.Close < level:
		side = domain.Short
		reason = "C244 VolumeProfileReversal"
	case downCross && outcome.Close < level:
		side = domain.Short
		reason = "C244 VolumeProfileContinuation"
	case downCross && outcome.Close > level:
		side = domain.Long
		reason = "C244 VolumeProfileReversal"
	default:
		return nil
	}

	confidence := kraC244Clamp01(0.5 + 0.5*volumes[poc]/totalVolume)
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     reason,
	}
}

func kraC244Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kraC244Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func kraC244ValidBars(bars []domain.Bar) bool {
	prevCloseTime := int64(0)
	for i, b := range bars {
		if !kraC244Finite(b.Open) || !kraC244Finite(b.High) || !kraC244Finite(b.Low) ||
			!kraC244Finite(b.Close) || !kraC244Finite(b.Volume) ||
			!kraC244Finite(b.QuoteVolume) || !kraC244Finite(b.TakerBuyQuote) {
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
