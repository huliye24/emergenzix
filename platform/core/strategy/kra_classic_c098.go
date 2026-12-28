package strategy

// CrossCurrencyRisk computes the total risk for a set of contracts where
// a synchronous shock is assumed. The function returns two values:
//
//	sum       – the sum of individual contract risks, which is the
//	             independent‑hazard assumption.
//	correlated – the risk in a perfectly correlated scenario, or the
//	             maximum single‑contract exposure. These values are
//	             returned in that order.
//
// The calculation is deterministic and has no side effects. It is safe to
// use in unit tests or offline research simulations.
func KRAC098CrossCurrencyRisk(exposures map[string]float64) (sum, correlated float64) {
	// If no exposures are provided, return zero values.
	if len(exposures) == 0 {
		return 0, 0
	}

	sum = 0
	correlated = 0

	for _, risk := range exposures {
		sum += risk
		if risk > correlated {
			correlated = risk
		}
	}

	return sum, correlated
}
