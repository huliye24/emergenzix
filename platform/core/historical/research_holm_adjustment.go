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

// HolmAdjust computes the Holm step-down adjusted p-values for one complete,
// fixed, preregistered family. Raw p-values must already be valid under their
// own statistical assumptions. The function neither validates those assumptions
// nor guarantees family-wise control for fabricated p-values, post-hoc filtering
// or a family selected using the tested outcomes. Reject indicates only the
// requested mathematical comparison (adjusted p <= alpha), not significance
// certification, hypothesis promotion, strategy selection or order permission.
// The returned map is keyed by the original IDs; its iteration order is not
// part of the API. The input family is not mutated.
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
