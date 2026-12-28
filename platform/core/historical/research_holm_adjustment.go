package historical

import (
	"errors"
	"math"
	"sort"
	"strings"
)

type T900x154HolmResult struct {
	M        int
	Alpha    float64
	Adjusted map[string]float64
	Rejected map[string]bool
	Order    []string
}

// T900x154HolmMaxFamily bounds a complete preregistered hypothesis family.
const T900x154HolmMaxFamily = 1000000

// T900x154HolmAdjust computes step-down Holm adjusted p-values over a fixed,
// complete preregistered family. This legacy map API accepts only data whose
// unique IDs were validated BEFORE construction of the map: Go maps silently
// replace duplicate keys, which cannot be reconstructed here. For raw
// hypothesis records use T900x154HolmAdjustRecords, which rejects duplicates.
// Raw p-values must already be valid under their own assumptions; this
// routine cannot establish family-wise control for fabricated p-values,
// post-hoc family filtering, or outcome-dependent selection. Rejected is
// only a mathematical comparison, not hypothesis promotion or trading approval.

func T900x154HolmAdjust(pvalues map[string]float64, alpha float64) (T900x154HolmResult, error) {
	out := T900x154HolmResult{Alpha: alpha, Adjusted: map[string]float64{}, Rejected: map[string]bool{}}
	if len(pvalues) == 0 || len(pvalues) > T900x154HolmMaxFamily || math.IsNaN(alpha) || math.IsInf(alpha, 0) || alpha <= 0 || alpha >= 1 {
		return out, errors.New("invalid family or alpha")
	}
	type item struct {
		id string
		p  float64
	}
	items := make([]item, 0, len(pvalues))
	for id, p := range pvalues {
		if strings.TrimSpace(id) == "" || math.IsNaN(p) || math.IsInf(p, 0) || p < 0 || p > 1 {
			return out, errors.New("invalid hypothesis id or p-value")
		}
		items = append(items, item{id: id, p: p})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].p == items[j].p {
			return items[i].id < items[j].id
		}
		return items[i].p < items[j].p
	})
	m := len(items)
	running := 0.0
	for i, it := range items {
		raw := float64(m-i) * it.p
		if raw > 1 {
			raw = 1
		}
		if raw > running {
			running = raw
		}
		adj := running
		out.Adjusted[it.id] = adj
		out.Rejected[it.id] = adj <= alpha
		out.Order = append(out.Order, it.id)
	}
	out.M = m
	return out, nil
}

// T900x154HolmRecord represents one original hypothesis record. All records,
// not just selected results, must be supplied for preregistered-family adjustment.
type T900x154HolmRecord struct {
	ID string
	P  float64
}

// T900x154HolmAdjustRecords validates each original record and rejects
// duplicates before constructing the legacy map. It returns no partial
// adjustment on invalid input and does not mutate caller records.
func T900x154HolmAdjustRecords(records []T900x154HolmRecord, alpha float64) (T900x154HolmResult, error) {
	out := T900x154HolmResult{Alpha: alpha, Adjusted: map[string]float64{}, Rejected: map[string]bool{}}
	if len(records) == 0 || len(records) > T900x154HolmMaxFamily || !(alpha > 0 && alpha < 1) {
		return out, errors.New("invalid family or alpha")
	}
	pvalues := make(map[string]float64, len(records))
	for _, r := range records {
		if strings.TrimSpace(r.ID) == "" || !(r.P >= 0 && r.P <= 1) {
			return out, errors.New("invalid hypothesis id or p-value")
		}
		if _, exists := pvalues[r.ID]; exists {
			return out, errors.New("duplicate hypothesis id")
		}
		pvalues[r.ID] = r.P
	}
	return T900x154HolmAdjust(pvalues, alpha)
}
