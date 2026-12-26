package historical

import "math"

// Errors use the caller's original unit and squared unit, respectively.
// A mean is defined only over Valid matched pairs within a cohort.
type HorizonObservation struct {
	Cohort, Unit, Sample string
	Seconds              int64
	Forecast, Actual     float64
	Missing              bool
}
type HorizonMetrics struct {
	Expected, Valid, Missing int
	MAE, MSE                 float64
	Defined                  bool
}

func HorizonErrors(v []HorizonObservation) (map[int64]HorizonMetrics, bool) {
	if len(v) == 0 || len(v) > 100000 {
		return nil, false
	}
	r := map[int64]HorizonMetrics{}
	type key struct {
		s string
		h int64
	}
	seen := map[key]bool{}
	for _, x := range v {
		k := key{x.Sample, x.Seconds}
		d := x.Forecast - x.Actual
		if x.Cohort == "" || x.Unit == "" || x.Cohort != v[0].Cohort || x.Unit != v[0].Unit || x.Sample == "" || x.Seconds <= 0 || seen[k] || math.IsNaN(d) || math.IsInf(d, 0) {
			return nil, false
		}
		seen[k] = true
		m := r[x.Seconds]
		m.Expected++
		if x.Missing {
			m.Missing++
		} else {
			m.Valid++
			m.MAE += math.Abs(d)
			m.MSE += d * d
			if math.IsInf(m.MSE, 0) {
				return nil, false
			}
		}
		r[x.Seconds] = m
	}
	for h, m := range r {
		if m.Valid > 0 {
			m.Defined = true
			m.MAE /= float64(m.Valid)
			m.MSE /= float64(m.Valid)
			r[h] = m
		}
	}
	return r, true
}
