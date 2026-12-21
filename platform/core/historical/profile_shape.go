package historical

// ProfileShape analyzes a series of 4h returns expressed as basis points (bp).
// It returns statistics about sign runs, neutral counts, sign flips, and
// drawdown characteristics.  Returned values are rounded to integer
// basis points and durations in periods.
//
// A positive return has positive sign, a negative return has negative sign, and
// a zero or declared gap is considered neutral and breaks a run.
//
// Only the peak‐to‐trough drawdown and its recovery duration are calculated
// using cumulative equity.  If the equity never recovers to the peak after a
// trough, the recovery is considered censored.
func ProfileShape(rets []int) (runs []int, flips int, neutrals int, maxDrawdown int, recoveryDur int, censored bool) {
	if len(rets) == 0 {
		return
	}
	// Run-length analysis
	prevSign := 0
	curRun := 0
	for _, r := range rets {
		sign := signOf(r)
		if sign == 0 {
			neutrals++
			if curRun > 0 {
				runs = append(runs, curRun)
				curRun = 0
				prevSign = 0
			} else if prevSign != 0 {
				// gap, close previous run
				runs = append(runs, curRun)
				curRun = 0
				prevSign = 0
			}
			continue
		}
		if sign == prevSign {
			curRun++
		} else {
			if curRun > 0 {
				runs = append(runs, curRun)
				flips++
			}
			curRun = 1
		}
		prevSign = sign
	}
	if curRun > 0 {
		runs = append(runs, curRun)
	}

	// Drawdown calculation using cumulative equity starting at 1.0
	equity := 1.0
	peak := equity
	maxDD := 0.0
	ddStartIdx := -1
	for i, r := range rets {
		equity *= (1.0 + float64(r)/10000.0)
		if equity > peak {
			peak = equity
			ddStartIdx = -1
		} else {
			dd := 1.0 - equity/peak
			if dd > maxDD {
				maxDD = dd
				ddStartIdx = i
			}
		}
	}
	// convert to int bp drawdown
	maxDrawdown = int(roundToInt(maxDD * 10000.0))
	// recovery duration from ddStartIdx to reach peak again
	if ddStartIdx >= 0 {
		peakVal := peak
		for i := ddStartIdx + 1; i < len(rets); i++ {
			equity *= (1.0 + float64(rets[i])/10000.0)
			if equity >= peakVal {
				recoveryDur = i - ddStartIdx
				return
			}
		}
		// censored
		censored = true
	}
	return
}

func signOf(v int) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

func roundToInt(f float64) float64 {
	if f < 0 {
		return float64(int(f - 0.5))
	}
	return float64(int(f + 0.5))
}
