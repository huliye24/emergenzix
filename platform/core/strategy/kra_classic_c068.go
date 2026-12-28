package strategy

import "errors"

// SimulateCascade simulates a cascade liquidation effect based on exposure magnitudes.
// It receives a slice of exposure values and a threshold. Exposures exceeding the
// threshold contribute to a cumulative cascade amount. If the cascade amount is zero
// the function returns nil error. If there is any cascade, it returns the aggregated
// cascade amount and an error describing the detection.
func KRAC068SimulateCascade(exposures []float64, threshold float64) (float64, error) {
	var cascade float64
	for _, e := range exposures {
		if e > threshold {
			cascade += e - threshold
		}
	}
	if cascade == 0 {
		return 0, nil
	}
	return cascade, errors.New("cascade detected")
}
