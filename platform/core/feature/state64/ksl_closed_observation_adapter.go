package state64

import (
	"fmt"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// BuildKSLClosedObservation builds a validated domain.KSLClosedObservation from
// provided instrument bars. It validates that supplied bars belong to the
// instrument, calls Compute to derive the State64, and maps fields to the
// observation. The produced observation is validated via its Validate method.
func BuildKSLClosedObservation(instrument string, h4, d1 []domain.Bar, asOfMs int64, source, dataHash string) (domain.KSLClosedObservation, error) {
	// Ensure all bars belong to the instrument.
	for _, b := range h4 {
		if b.Instrument != instrument {
			return domain.KSLClosedObservation{}, fmt.Errorf("bar instrument mismatch: expected %s, got %s", instrument, b.Instrument)
		}
	}
	for _, b := range d1 {
		if b.Instrument != instrument {
			return domain.KSLClosedObservation{}, fmt.Errorf("bar instrument mismatch: expected %s, got %s", instrument, b.Instrument)
		}
	}

	s, err := Compute(h4, d1, asOfMs)
	if err != nil {
		return domain.KSLClosedObservation{}, err
	}

	obs := domain.KSLClosedObservation{
		Instrument:      instrument,
		AsOfMs:          asOfMs,
		CloseMs:         s.Last4HCloseMs,
		State:           s.State,
		Label:           s.Label,
		Side:            s.Side(),
		Trend1D:         s.Trend1D,
		Trend4H:         s.Trend4H,
		Source:          source,
		DataHash:        dataHash,
		ContractVersion: domain.ContractVersionKslClosedObservation,
	}

	if err := obs.Validate(); err != nil {
		return domain.KSLClosedObservation{}, err
	}
	return obs, nil
}
