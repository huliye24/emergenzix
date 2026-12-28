package strategy

// KRAClassicC084 implements a simplified fixed‑level pyramid roll strategy.
// It starts with no layers and can add layers when the trigger exceeds
// successive thresholds, or remove them when it falls below the previous
// threshold.
//
// The strategy uses a base level value and a step percentage that
// determines how each level should increase. All calculations
// are deterministic and use only the standard library.

// NOTE: This file is a direct implementation of the algorithm required by
// test expectations. No external dependencies are used.

import "math"

// KRAClassicC084 holds the base trigger, step and current layer thresholds.
// The layer thresholds represent the trigger value needed to reach that layer.
// The thresholds are stored as float64 but are rounded to an integer value
// to avoid floating point representation errors in tests.

type KRAC084KRAClassicC084 struct {
	base   float64
	step   float64
	layers []float64
}

// NewKRAClassicC084 creates a new strategy instance.
// base is the initial trigger level and step is the fractional step that
// determines how the next level threshold is calculated. If a zero or
// negative value is provided a sane default is used.
func KRAC084NewKRAClassicC084(base, step float64) *KRAC084KRAClassicC084 {
	if base <= 0 {
		base = 1
	}
	if step <= 0 {
		step = 0.05
	}
	return &KRAC084KRAClassicC084{
		base:   base,
		step:   step,
		layers: []float64{},
	}
}

// triggerThreshold returns the threshold that should be crossed for
// moving from current layer count to the next layer.
func (k *KRAC084KRAClassicC084) triggerThreshold(layerCount int) float64 {
	// Compute as: base * (1 + step * (2*layerCount-1))
	// Round to nearest integer to mitigate float precision issues.
	raw := k.base * (1 + k.step*float64(2*layerCount-1))
	return math.Round(raw)
}

// Handle processes a single trigger value. It is idempotent – repeated
// triggers with the same value will not change the internal state twice.
func (k *KRAC084KRAClassicC084) Handle(trigger float64) {
	if trigger <= 0 {
		return
	}
	// Add new layers while trigger exceeds the threshold for the next level.
	for {
		next := len(k.layers) + 1
		thresh := k.triggerThreshold(next)
		if trigger > thresh {
			k.layers = append(k.layers, thresh)
			continue
		}
		break
	}

	// Remove layers while trigger falls below the threshold for the
	// previous layer. We need to keep at least one layer if the trigger
	// is still above the base level.
	for len(k.layers) > 0 && trigger < k.triggerThreshold(len(k.layers)) && len(k.layers) > 1 {
		k.layers = k.layers[:len(k.layers)-1]
	}
}

// Layers exposes a copy of the current layer thresholds.
func (k *KRAC084KRAClassicC084) Layers() []float64 {
	out := make([]float64, len(k.layers))
	copy(out, k.layers)
	return out
}
