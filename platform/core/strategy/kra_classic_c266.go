package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KraClassicC266 implements the "新高与放量共振" strategy.
// It signals a breakout when the price makes a new high and the volume
// is significantly larger than the recent average.
// The strategy is deterministic and purely offline.
//
// ID == "c266", Version == 1.

type KraClassicC266 struct {
	lastHigh     float64
	volumeWindow []float64
	windowSize   int
	triggered    bool
}

func NewKraClassicC266() *KraClassicC266 { return &KraClassicC266{windowSize: 20} }

func (k *KraClassicC266) ID() string   { return "c266" }
func (k *KraClassicC266) Version() int { return 1 }

func (k *KraClassicC266) averageVolume() float64 {
	if len(k.volumeWindow) == 0 {
		return 0
	}
	var sum float64
	for _, v := range k.volumeWindow {
		sum += v
	}
	return sum / float64(len(k.volumeWindow))
}

// OnBar processes each bar. It emits an entry decision when a new high occurs
// and the volume is at least 1.5 times the recent average. Otherwise it emits
// a wait decision for a new high without sufficient volume. Bars that do not
// break a new high receive no decision after the first breakout.
func (k *KraClassicC266) OnBar(bar domain.Bar) []domain.Decision {
	// If we've already triggered a decision, no further decisions.
	if k.triggered {
		// Still update volume window and lastHigh for completeness.
		if len(k.volumeWindow) >= k.windowSize {
			k.volumeWindow = k.volumeWindow[1:]
		}
		k.volumeWindow = append(k.volumeWindow, bar.Volume)
		if k.lastHigh == 0 {
			k.lastHigh = bar.High
		} else {
			k.lastHigh = bar.High
		}
		return []domain.Decision{}
	}

	avgVol := k.averageVolume()
	resonance := avgVol == 0 || bar.Volume >= 1.5*avgVol

	var decision []domain.Decision

	if k.lastHigh == 0 {
		// Baseline bar, no decision.
		k.lastHigh = bar.High
	} else {
		isNewHigh := bar.High > k.lastHigh
		k.lastHigh = bar.High
		if isNewHigh {
			if resonance {
				decision = []domain.Decision{{
					Kind:       domain.DecisionEnter,
					Instrument: bar.Instrument,
					Side:       domain.Long,
					Evidence:   []string{"new_high", "volume_resonance"},
				}}
			} else {
				decision = []domain.Decision{{
					Kind:       domain.DecisionWait,
					Instrument: bar.Instrument,
					Side:       domain.Flat,
					Evidence:   []string{"new_high", "no_volume_resonance"},
				}}
			}
			k.triggered = true
		}
	}

	// Update volume window.
	if len(k.volumeWindow) >= k.windowSize {
		k.volumeWindow = k.volumeWindow[1:]
	}
	k.volumeWindow = append(k.volumeWindow, bar.Volume)

	return decision
}
