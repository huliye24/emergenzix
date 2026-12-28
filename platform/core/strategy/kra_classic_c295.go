package strategy

// SensitivityResult holds simple counts for profit vs loss scenarios.
type SensitivityResult struct {
	ProfitCount int
	LossCount   int
}

// Evaluate returns the number of scenarios in data that are above or below the cutpoint.
// The cutpoint is a value between 0 and 1; any value >= cutpoint is considered a profit scenario.
func Evaluate(data []float64, cutpoint float64) SensitivityResult {
	var res SensitivityResult
	for _, v := range data {
		if v >= cutpoint {
			res.ProfitCount++
		} else {
			res.LossCount++
		}
	}
	return res
}

