package historical

import (
	"errors"
	"fmt"
	"time"
)

// HorizonDecay is a lightweight storage of signal values measured
// at multiple observation/forecast horizons. The baseline value is
// considered the reference; all other horizons are compared to it.
// The decay for a horizon is defined as
//   decay = (baseline - value) / baseline
// A positive decay means the feature has diminished relative to the
// baseline, while a negative value indicates an amplification.
//
// The implementation deliberately limits its public API to avoid
// inadvertent mis‑use in the broader code base.

type ME30HorizonDecay struct {
	baseline float64
	// values map from horizon duration (in seconds) to measured value.
	values map[time.Duration]float64
}

// NewHorizonDecay returns a new instance. baseline must be positive and
// non‑zero; otherwise an error is returned.
func ME30NewHorizonDecay(baseline float64) (*ME30HorizonDecay, error) {
	if baseline <= 0 {
		return nil, errors.New("baseline must be positive")
	}
	return &ME30HorizonDecay{baseline: baseline, values: make(map[time.Duration]float64)}, nil
}

// Add registers a measurement for a particular horizon. An error is
// returned if the horizon already exists or if the value is NaN.
func (hd *ME30HorizonDecay) Add(horizon time.Duration, value float64) error {
	if _, ok := hd.values[horizon]; ok {
		return fmt.Errorf("horizon %s already recorded", horizon)
	}
	if value != value { // NaN check
		return errors.New("horizon value cannot be NaN")
	}
	hd.values[horizon] = value
	return nil
}

// Decay returns the decay for a registered horizon. An error is
// returned if the horizon is unknown.
func (hd *ME30HorizonDecay) Decay(horizon time.Duration) (float64, error) {
	v, ok := hd.values[horizon]
	if !ok {
		return 0, fmt.Errorf("unknown horizon %s", horizon)
	}
	return (hd.baseline - v) / hd.baseline, nil
}

// Summary aggregates all registered horizons into a map keyed by
// duration; the values are the computed decays. If any horizon is
// polluted, an error is returned and no map is produced.
func (hd *ME30HorizonDecay) Summary() (map[time.Duration]float64, error) {
	if len(hd.values) == 0 {
		return nil, errors.New("no horizons registered")
	}
	m := make(map[time.Duration]float64)
	for h := range hd.values {
		dec, err := hd.Decay(h)
		if err != nil {
			return nil, err
		}
		m[h] = dec
	}
	return m, nil
}

// Baseline returns the current baseline value.
func (hd *ME30HorizonDecay) Baseline() float64 {
	return hd.baseline
}
