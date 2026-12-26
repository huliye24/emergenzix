package strategy

import (
	"math"
	"strings"
)

// ProfileThreeLevelsCase is a single frozen offline hypothesis (#425), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Time counts for three adjacent price bins within one closed UTC session. Ties use lower bin. Expand from POC to 70 percent coverage.
type ProfileThreeLevelsCase struct {
	Snapshot                                 string
	FrozenAt, Available, AsOf                int64
	Known                                    bool
	Low, Mid, High, SessionStart, SessionEnd float64
}
type ProfileThreeLevelsResult struct {
	POC, Left, Right int
	Coverage         float64
}

func (x ProfileThreeLevelsCase) Evaluate() (ProfileThreeLevelsResult, bool) {
	var r ProfileThreeLevelsResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Low, x.Mid, x.High, x.SessionStart, x.SessionEnd} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.SessionStart <= 0 || x.SessionStart >= x.SessionEnd || x.SessionEnd > float64(x.Available) || x.Low < 0 || x.Mid < 0 || x.High < 0 || x.Low+x.Mid+x.High == 0 || math.Trunc(x.Low) != x.Low || math.Trunc(x.Mid) != x.Mid || math.Trunc(x.High) != x.High {
		return r, false
	}
	a := [3]float64{x.Low, x.Mid, x.High}
	for i, c := range a {
		if c > a[r.POC] {
			r.POC = i
		}
	}
	r.Left = r.POC
	r.Right = r.POC
	total := x.Low + x.Mid + x.High
	sum := a[r.POC]
	for sum < .7*total {
		if r.Left > 0 && (r.Right == 2 || a[r.Left-1] >= a[r.Right+1]) {
			r.Left--
			sum += a[r.Left]
		} else {
			r.Right++
			sum += a[r.Right]
		}
	}
	r.Coverage = sum / total
	return r, true
}
