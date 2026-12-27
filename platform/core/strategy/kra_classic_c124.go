package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC124 implements an offline EMA and anchored-VWAP confluence
// diagnostic. The EMA is seeded with the first kraC124Period closes and then
// smoothed through every later close in the slice. The AVWAP is anchored at
// the first bar of the caller-supplied slice, so the caller controls the
// anchor point. Only bars already present in the slice are used.
//
// A Long decision requires the last close to be above both indicators and a
// Short decision requires it to be below both. If the indicators disagree or
// either one is exactly at the close, Evaluate returns nil so the combined
// confluence can be compared against the single-factor baselines.
const (
	KRAC124kraC124Period    = 20
	KRAC124kraC124MaxBars   = 10000
	KRAC124kraC124MaxPrice  = 1e12
	KRAC124kraC124MaxAmount = 1e18
)

// KRAClassicC124 is a stateless confluence marker.
type KRAC124KRAClassicC124 struct{}

// Evaluate checks EMA/AVWAP confluence. bars must be chronologically ordered,
// complete and contain at least kraC124Period entries; non-positive total
// volume leaves the AVWAP undefined and returns nil. RiskUSDT is always zero.
func (k *KRAC124KRAClassicC124) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < KRAC124kraC124Period || len(bars) > KRAC124kraC124MaxBars {
		return nil
	}
	if !KRAC124kraC124ValidSeries(bars, instrument) {
		return nil
	}
	ema, ok := KRAC124kraC124EMA(bars)
	if !ok {
		return nil
	}
	avwap, ok := KRAC124kraC124AVWAP(bars)
	if !ok {
		return nil
	}
	last := bars[len(bars)-1].Close
	emaSide := KRAC124kraC124Side(last, ema)
	avwapSide := KRAC124kraC124Side(last, avwap)
	if emaSide == domain.Flat || avwapSide == domain.Flat || emaSide != avwapSide {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       emaSide,
		RiskUSDT:   0,
		Confidence: 1.0,
		Reason:     "C124 EMA-AVWAP Confluence",
	}
}

// kraC124EMA computes the EMA with the first kraC124Period closes as its SMA
// seed, then applies the standard smoothing factor through all later closes.
func KRAC124kraC124EMA(bars []domain.Bar) (float64, bool) {
	if len(bars) < KRAC124kraC124Period {
		return 0, false
	}
	var seedSum float64
	for i := 0; i < KRAC124kraC124Period; i++ {
		if !KRAC124kraC124Finite(bars[i].Close) || bars[i].Close <= 0 {
			return 0, false
		}
		seedSum += bars[i].Close
	}
	ema := seedSum / float64(KRAC124kraC124Period)
	alpha := 2.0 / float64(KRAC124kraC124Period+1)
	for i := KRAC124kraC124Period; i < len(bars); i++ {
		if !KRAC124kraC124Finite(bars[i].Close) || bars[i].Close <= 0 {
			return 0, false
		}
		ema = bars[i].Close*alpha + ema*(1-alpha)
	}
	if !KRAC124kraC124Finite(ema) || ema <= 0 {
		return 0, false
	}
	return ema, true
}

// kraC124AVWAP computes the volume-weighted average typical price from the
// first bar of the slice. It fails closed when total volume is non-positive.
func KRAC124kraC124AVWAP(bars []domain.Bar) (float64, bool) {
	var weightedSum, volumeSum float64
	for _, b := range bars {
		if !KRAC124kraC124Finite(b.Volume) || b.Volume < 0 {
			return 0, false
		}
		typical := (b.High + b.Low + b.Close) / 3
		if !KRAC124kraC124Finite(typical) || typical <= 0 {
			return 0, false
		}
		weightedSum += typical * b.Volume
		volumeSum += b.Volume
		if !KRAC124kraC124Finite(weightedSum) || !KRAC124kraC124Finite(volumeSum) {
			return 0, false
		}
	}
	if volumeSum <= 0 {
		return 0, false
	}
	avwap := weightedSum / volumeSum
	if !KRAC124kraC124Finite(avwap) || avwap <= 0 {
		return 0, false
	}
	return avwap, true
}

// kraC124EMASide isolates the single-EMA comparison for baseline tests.
func KRAC124kraC124EMASide(bars []domain.Bar) domain.Side {
	ema, ok := KRAC124kraC124EMA(bars)
	if !ok || len(bars) == 0 {
		return domain.Flat
	}
	return KRAC124kraC124Side(bars[len(bars)-1].Close, ema)
}

// kraC124AVWAPSide isolates the single-AVWAP comparison for baseline tests.
func KRAC124kraC124AVWAPSide(bars []domain.Bar) domain.Side {
	avwap, ok := KRAC124kraC124AVWAP(bars)
	if !ok || len(bars) == 0 {
		return domain.Flat
	}
	return KRAC124kraC124Side(bars[len(bars)-1].Close, avwap)
}

func KRAC124kraC124Side(price, level float64) domain.Side {
	switch {
	case price > level:
		return domain.Long
	case price < level:
		return domain.Short
	default:
		return domain.Flat
	}
}

func KRAC124kraC124ValidSeries(bars []domain.Bar, instrument string) bool {
	var previousCloseTime int64
	for i, b := range bars {
		if b.OpenTime < 0 || b.CloseTime <= b.OpenTime || b.CloseTime <= 0 {
			return false
		}
		if i > 0 && b.CloseTime <= previousCloseTime {
			return false
		}
		previousCloseTime = b.CloseTime
		if b.Instrument != "" && instrument != "" && b.Instrument != instrument {
			return false
		}
		prices := [...]float64{b.Open, b.High, b.Low, b.Close}
		for _, p := range prices {
			if !KRAC124kraC124Finite(p) || p <= 0 || p > KRAC124kraC124MaxPrice {
				return false
			}
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if !KRAC124kraC124Finite(b.Volume) || b.Volume < 0 || b.Volume > KRAC124kraC124MaxAmount {
			return false
		}
		if !KRAC124kraC124Finite(b.QuoteVolume) || b.QuoteVolume < 0 || b.QuoteVolume > KRAC124kraC124MaxAmount {
			return false
		}
	}
	return true
}

func KRAC124kraC124Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
