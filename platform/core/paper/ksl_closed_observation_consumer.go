package paper

import "github.com/huliye24/emergenzix/platform/core/domain"

// ProcessKSLClosedObservation returns a descriptive, non-executable decision
// from the shared validated contract. Source is provenance metadata only;
// neither a "paper" source nor a valid direction establishes runtime evidence,
// position, or order authority. The caller may independently record the result.
func ProcessKSLClosedObservation(obs domain.KSLClosedObservation) Decision {
	fail := Decision{Type: "FAILURE", Info: "invalid closed observation"}
	if err := obs.Validate(); err != nil {
		return fail
	}
	var info string
	switch obs.Side {
	case domain.Long:
		info = "long"
	case domain.Short:
		info = "short"
	case domain.Flat:
		info = "hold"
	default:
		return fail
	}
	return Decision{Instrument: obs.Instrument, Timestamp: obs.CloseMs, Type: "DECISION", Info: info}
}
