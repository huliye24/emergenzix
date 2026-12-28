package strategy

import "math"

// KILSN06Calibration holds the observed maximum statistic and the null distribution of maximum statistics.
// All fields are immutable inputs; use zero values strictly for testing.
// The struct name and all exported symbols are uniquely prefixed to avoid clashes.
//
// ObservedMax is the highest statistic observed in the search-family under study.
// NullMaxima contains the complete set of maximum statistics observed in each null replication.
// If NullMaxima is empty or invalid the calibration is reported UNKNOWN.
const KILSN06Prefix = "KILSN06"

type KILSN06Calibration struct {
	ObservedMax float64   // observed maximum statistic
	NullMaxima  []float64 // null distribution of maximum statistics
}

// KILSN06EmpiricalCalibration computes the empirical p‑value for the
// observed maximum statistic against the null distribution of maximum
// statistics. The calibration follows the convention described in issue #812:
//
//	p = (1 + #nullMaxima ≥ observedMax) / (len(nullMaxima) + 1)
//
// If the null distribution is empty or otherwise invalid the function
// returns NaN and status "UNKNOWN".
// A status of "OK" indicates a successful computation.
func KILSN06EmpiricalCalibration(data KILSN06Calibration) (float64, string) {
	if len(data.NullMaxima) == 0 {
		return math.NaN(), "UNKNOWN"
	}
	// Count of null maxima greater than or equal to the observed maximum.
	var exceed int
	for _, v := range data.NullMaxima {
		if v >= data.ObservedMax {
			exceed++
		}
	}
	p := (1.0 + float64(exceed)) / (float64(len(data.NullMaxima)) + 1.0)
	return p, "OK"
}
