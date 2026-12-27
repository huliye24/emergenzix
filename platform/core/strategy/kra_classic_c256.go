package strategy

// KRAClassicC256 is an offline weak-market relative-resilience probe.
//
// Hypothesis (offline diagnostic, not a verified live strategy): during a BTC
// pullback, an asset that gains in absolute terms and outperforms BTC is
// showing genuine strength rather than merely low volatility. The primitive
// also requires follow-through after the pullback: the asset must keep
// gaining and keep outperforming BTC. A flat or low-volatility asset that
// merely falls less than BTC fails the positive absolute-return gate.
//
// Input convention: bars contains the target instrument and a BTC benchmark,
// identified by bar.Instrument (BTC, BTCUSDT, BTCUSD, BTCUSDC, BTCBUSD). The
// two series may be interleaved or grouped, but each must be in strictly
// increasing CloseTime order and must have identical CloseTime at every
// aligned index. Other symbols are ignored. The input is never modified.
//
// Invalid bars, misaligned timestamps, insufficient bars, a BTC instrument
// target, or failing gates produce a nil Decision (no signal / flat).

import (
	"math"
	"strings"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	kraC256PullbackBars    = 5
	kraC256FollowBars      = 2
	kraC256MinBTCDrop      = 0.01
	kraC256MinAssetGain    = 0.002
	kraC256MinRelativeEdge = 0.01
	kraC256MinFollowGain   = 0.001
	kraC256MinBars         = kraC256PullbackBars + kraC256FollowBars + 1
)

// KRAClassicC256 is the strategy marker type.
type KRAClassicC256 struct{}

// Evaluate returns a long decision when a BTC pullback was followed by
// genuine absolute relative strength and positive follow-through.
func (k *KRAClassicC256) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	targetSymbol := strings.ToUpper(strings.TrimSpace(instrument))
	if targetSymbol == "" || kraC256IsBTC(targetSymbol) {
		return nil
	}

	target := make([]domain.Bar, 0)
	benchmark := make([]domain.Bar, 0)
	for _, b := range bars {
		symbol := strings.ToUpper(strings.TrimSpace(b.Instrument))
		switch {
		case symbol == targetSymbol:
			if !kraC256ValidBar(b) {
				return nil
			}
			if len(target) > 0 && b.CloseTime <= target[len(target)-1].CloseTime {
				return nil
			}
			target = append(target, b)
		case kraC256IsBTC(symbol):
			if !kraC256ValidBar(b) {
				return nil
			}
			if len(benchmark) > 0 && b.CloseTime <= benchmark[len(benchmark)-1].CloseTime {
				return nil
			}
			benchmark = append(benchmark, b)
		}
	}

	n := len(target)
	if n < kraC256MinBars || len(benchmark) != n {
		return nil
	}
	for i := 0; i < n; i++ {
		if target[i].CloseTime != benchmark[i].CloseTime {
			return nil
		}
	}

	pullEnd := n - 1 - kraC256FollowBars
	pullStart := pullEnd - kraC256PullbackBars
	if pullStart < 0 {
		return nil
	}

	btcReturn := benchmark[pullEnd].Close/benchmark[pullStart].Close - 1
	assetReturn := target[pullEnd].Close/target[pullStart].Close - 1
	if !kraC256Finite(btcReturn) || !kraC256Finite(assetReturn) {
		return nil
	}
	if btcReturn > -kraC256MinBTCDrop {
		return nil
	}
	// Genuine strength requires a positive absolute return; a flat or merely
	// low-volatility asset fails here even if it falls less than BTC.
	if assetReturn < kraC256MinAssetGain {
		return nil
	}
	relativeEdge := assetReturn - btcReturn
	if !kraC256Finite(relativeEdge) || relativeEdge < kraC256MinRelativeEdge {
		return nil
	}

	btcFollowReturn := benchmark[n-1].Close/benchmark[pullEnd].Close - 1
	assetFollowReturn := target[n-1].Close/target[pullEnd].Close - 1
	if !kraC256Finite(btcFollowReturn) || !kraC256Finite(assetFollowReturn) {
		return nil
	}
	if assetFollowReturn < kraC256MinFollowGain || assetFollowReturn <= btcFollowReturn {
		return nil
	}

	edgeScore := kraC256Clamp01((relativeEdge - kraC256MinRelativeEdge) / kraC256MinRelativeEdge)
	gainScore := kraC256Clamp01((assetReturn - kraC256MinAssetGain) / kraC256MinAssetGain)
	followScore := kraC256Clamp01(assetFollowReturn / kraC256MinFollowGain)
	confidence := kraC256Clamp01(0.5 + 0.2*edgeScore + 0.2*gainScore + 0.1*followScore)
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       domain.Long,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C256 WeakMarketResilience",
	}
}

func kraC256IsBTC(symbol string) bool {
	s := strings.ToUpper(strings.TrimSpace(symbol))
	switch s {
	case "BTC", "BTCUSDT", "BTCUSD", "BTCUSDC", "BTCBUSD":
		return true
	}
	return false
}

func kraC256Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kraC256Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func kraC256ValidBar(b domain.Bar) bool {
	if !kraC256Finite(b.Open) || !kraC256Finite(b.High) || !kraC256Finite(b.Low) ||
		!kraC256Finite(b.Close) || !kraC256Finite(b.Volume) ||
		!kraC256Finite(b.QuoteVolume) || !kraC256Finite(b.TakerBuyQuote) {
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
	return true
}
