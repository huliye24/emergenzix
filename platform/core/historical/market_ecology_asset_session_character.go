package historical

import (
	"math"
	"time"
)

// Bucket is a predeclared UTC hour-of-week mapping, Monday=0.
// Start and End are close times in Unix seconds, [Start,End). Activity uses the frozen contract unit.
type SessionPlan struct {
	Contract                 string
	Start, End, Step, Cutoff int64
	Bucket                   [168]string
}
type SessionSample struct {
	Contract         string
	Close, Available int64
	Return, Activity float64
}
type SessionStats struct {
	Expected, Valid, Missing, Up, Down, Flat int
	MeanAbs, MeanActivity                    float64
	Defined                                  bool
}

func AssetSessions(p SessionPlan, v []SessionSample) (map[string]SessionStats, bool) {
	if p.Contract == "" || p.Start <= 0 || p.End <= p.Start || p.End > 253402300799 || p.Step <= 0 || (p.End-p.Start)%p.Step != 0 || (p.End-p.Start)/p.Step > 100000 || p.End-p.Step > p.Cutoff || len(v) > 100000 {
		return nil, false
	}
	r := map[string]SessionStats{}
	for _, k := range p.Bucket {
		if k == "" {
			return nil, false
		}
		r[k] = SessionStats{}
	}
	i := 0
	for at := p.Start; at < p.End; at += p.Step {
		t := time.Unix(at, 0).UTC()
		k := p.Bucket[(int(t.Weekday())+6)%7*24+t.Hour()]
		m := r[k]
		m.Expected++
		if i == len(v) || v[i].Close > at {
			m.Missing++
		} else {
			x := v[i]
			if x.Close != at || x.Contract != p.Contract || x.Available < at || x.Available > p.Cutoff || x.Activity < 0 {
				return nil, false
			}
			m.Valid++
			i++
			m.MeanAbs += math.Abs(x.Return)
			m.MeanActivity += x.Activity
			if math.IsNaN(m.MeanAbs) || math.IsNaN(m.MeanActivity) || math.IsInf(m.MeanAbs, 0) || math.IsInf(m.MeanActivity, 0) {
				return nil, false
			}
			if x.Return > 0 {
				m.Up++
			} else if x.Return < 0 {
				m.Down++
			} else {
				m.Flat++
			}
		}
		r[k] = m
	}
	if i != len(v) {
		return nil, false
	}
	for k, m := range r {
		if m.Valid > 0 {
			m.MeanAbs /= float64(m.Valid)
			m.MeanActivity /= float64(m.Valid)
			m.Defined = m.Missing == 0
			r[k] = m
		}
	}
	return r, true
}
