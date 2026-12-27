package strategy

// TrendBreakEP is a simplified offline trend break evaluation.
// It returns true if the price series shows an upward trend
// that exceeds the given threshold delta.
// The function is deterministic and requires no external data.
func KRAC146TrendBreakEP(series []float64, threshold float64) bool {
	if len(series) < 2 {
		return false
	}
	start := series[0]
	end := series[len(series)-1]
	return (end - start) >= threshold
}
