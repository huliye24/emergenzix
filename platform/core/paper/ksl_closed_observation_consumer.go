package paper

import "github.com/huliye24/emergenzix/platform/core/domain"

const kslClosedObservationInvalidReason = "invalid closed observation"

// ProcessKSLClosedObservation is a pure, read-only adapter that converts a
// validated shared closed observation into an existing paper.Decision.
// It never interprets raw State as a direction and never emits an order.
func ProcessKSLClosedObservation(obs domain.KSLClosedObservation) Decision {
	if err := obs.Validate(); err != nil {
		return Decision{
			Instrument: obs.Instrument,
			Timestamp:  obs.CloseMs,
			Type:       "FAILURE",
			Info:       kslClosedObservationInvalidReason,
		}
	}
	info := "hold"
	switch obs.Side {
	case domain.Long:
		info = "long"
	case domain.Short:
		info = "short"
	case domain.Flat:
		info = "hold"
	default:
		return Decision{
			Instrument: obs.Instrument,
			Timestamp:  obs.CloseMs,
			Type:       "FAILURE",
			Info:       kslClosedObservationInvalidReason,
		}
	}
	return Decision{
		Instrument: obs.Instrument,
		Timestamp:  obs.CloseMs,
		Type:       "DECISION",
		Info:       info,
	}
}
