package historical

import (
	"errors"
	"math"
	"sort"
	"strings"
)

type HolmHypothesis struct {
	ID string
	P  float64
}
type HolmDecision struct {
	Adjusted float64
	Reject   bool
}

func HolmAdjust(in []HolmHypothesis, alpha float64) (map[string]HolmDecision, int, error) {
	m := len(in)
	bad := errors.New("invalid hypothesis family")
	if m < 1 || m > 100000 || !(alpha > 0 && alpha < 1) {
		return nil, 0, bad
	}
	r := make(map[string]HolmDecision, m)
	for _, h := range in {
		_, dup := r[h.ID]
		if dup || strings.TrimSpace(h.ID) == "" || !(h.P >= 0 && h.P <= 1) {
			return nil, 0, bad
		}
		r[h.ID] = HolmDecision{}
	}
	a := append([]HolmHypothesis(nil), in...)
	sort.Slice(a, func(i, j int) bool { return a[i].P < a[j].P || a[i].P == a[j].P && a[i].ID < a[j].ID })
	v := 0.
	for i, h := range a {
		v = math.Min(1, math.Max(v, float64(m-i)*h.P))
		r[h.ID] = HolmDecision{v, v <= alpha}
	}
	return r, m, nil
}
