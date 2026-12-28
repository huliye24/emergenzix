package historical

import "fmt"

// ME22Quote represents a market snapshot containing spread and depth values.
// Positive values are considered valid; negative values indicate missing data.
// The struct is kept intentionally small for easy consumption.
//
//	Spread:  The bid‑ask spread in price units.
//	Depth:   The order‑book depth (e.g. total quantity at best price).
//
// A value of -1 is treated as a missing datum.
type ME22Quote struct {
	Spread float64
	Depth  float64
}

// ME22Result summarizes the fragility analysis over a sequence of quotes.
// All counters are non‑negative.
//
//   WideSpread               : number of samples where Spread >= wideThreshold
//   ThinDepth                : number of samples where Depth <= thinThreshold
//   JointFragile             : samples satisfying both conditions
//   DataMissing              : samples with any missing value
//   ConsecutiveFragilityEvents: number of contiguous segments of JointFragile
//   MaxConsecutiveFragilityLength: max run length of consecutive JointFragile
//   JointRatio               : JointFragile / (total non‑missing samples)
//
// RunLengths contains the length of each consecutive JointFragile segment.
// It is empty if no joint fragility was found.
//
// The struct is exported as per naming requirements.
//
//nolint:golint,govet
// TODO: Add documentation for each field.
//
//nolint:golint,gochecknoglobals // intentional
//
// Exported type.
// market_ecology_spread_depth_fragility.go
//

// ME22Result encapsulates analysis statistics.
//
//nolint:golint,gochecknoglobals // intentional

type ME22Result struct {
	WideSpread                    int
	ThinDepth                     int
	JointFragile                  int
	DataMissing                   int
	ConsecutiveFragilityEvents    int
	MaxConsecutiveFragilityLength int
	JointRatio                    float64
	RunLengths                    []int
}

// ME22Analyze performs a simple fragility assessment on the provided quotes.
// Missing values are indicated by negative numbers.  Counters are based on
// availability:  a quote contributes to WideSpread if its Spread is present
// and wide enough; similarly for ThinDepth with Depth.  JointFragile counts
// only when both fields are present and satisfy their thresholds.
// Errors are returned when thresholds are negative.
func ME22Analyze(quotes []ME22Quote, wideThreshold, thinThreshold float64) (ME22Result, error) {
	var res ME22Result
	if wideThreshold < 0 || thinThreshold < 0 {
		return res, fmt.Errorf("thresholds must be non‑negative")
	}
	// Track current run of joint fragility for consecutive segments
	curRun := 0
	maxRun := 0
	for _, q := range quotes {
		spreadPresent := q.Spread >= 0
		depthPresent := q.Depth >= 0
		if !spreadPresent || !depthPresent {
			res.DataMissing++
		}
		if spreadPresent {
			if q.Spread >= wideThreshold {
				res.WideSpread++
			}
		}
		if depthPresent {
			if q.Depth <= thinThreshold {
				res.ThinDepth++
			}
		}
		// Joint fragility requires both present and thresholds met
		if spreadPresent && depthPresent && q.Spread >= wideThreshold && q.Depth <= thinThreshold {
			res.JointFragile++
			curRun++
		} else {
			if curRun > 0 {
				res.RunLengths = append(res.RunLengths, curRun)
				if curRun > maxRun {
					maxRun = curRun
				}
				curRun = 0
			}
		}
	}
	if curRun > 0 {
		res.RunLengths = append(res.RunLengths, curRun)
		if curRun > maxRun {
			maxRun = curRun
		}
	}
	res.ConsecutiveFragilityEvents = len(res.RunLengths)
	res.MaxConsecutiveFragilityLength = maxRun
	// Compute joint ratio over non‑missing samples
	nonMissing := len(quotes) - res.DataMissing
	if nonMissing > 0 {
		res.JointRatio = float64(res.JointFragile) / float64(nonMissing)
	}
	return res, nil
}
