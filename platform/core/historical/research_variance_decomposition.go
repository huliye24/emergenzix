package historical

import (
	"errors"
	"math"
	"sort"
	"strconv"
)

type SSRow struct {
	ID, Contract, Group string
	Value               float64
}
type SSGroup struct {
	Count int
	Mean  float64
}
type SSReport struct {
	Groups                                  map[string]SSGroup
	Grand, Total, Within, Between, Fraction float64
}

// GroupVariance uses a fixed origin for all centered calculations and a
// relative reconstruction tolerance of 1e-10 (absolute near zero).
func GroupVariance(rows []SSRow) (SSReport, error) {
	bad := errors.New("invalid variance input or arithmetic")
	if len(rows) == 0 || len(rows) > 1000000 {
		return SSReport{}, bad
	}
	a := append([]SSRow(nil), rows...)
	sort.Slice(a, func(i, j int) bool { return a[i].ID < a[j].ID })
	r := SSReport{Groups: map[string]SSGroup{}, Fraction: math.NaN()}
	origin := a[0].Value
	ids := []string{}
	for i, x := range a {
		if x.ID == "" || x.Group == "" || x.Contract == "" || x.Contract != a[0].Contract || i > 0 && x.ID == a[i-1].ID || math.IsNaN(x.Value) || math.IsInf(x.Value, 0) {
			return SSReport{}, bad
		}
		v := x.Value - origin
		g := r.Groups[x.Group]
		if g.Count == 0 {
			ids = append(ids, x.Group)
		}
		g.Count++
		g.Mean += (v - g.Mean) / float64(g.Count)
		r.Groups[x.Group] = g
		r.Grand += (v - r.Grand) / float64(i+1)
	}
	for _, x := range a {
		v := x.Value - origin
		d := v - r.Grand
		w := v - r.Groups[x.Group].Mean
		r.Total += d * d
		r.Within += w * w
	}
	for _, id := range ids {
		g := r.Groups[id]
		d := g.Mean - r.Grand
		r.Between += float64(g.Count) * d * d
		g.Mean += origin
		r.Groups[id] = g
	}
	r.Grand += origin
	delta := r.Total - (r.Within + r.Between)
	if math.IsNaN(delta) || math.IsInf(delta, 0) || math.Abs(delta) > 1e-10*math.Max(1, r.Total) {
		return SSReport{}, bad
	}
	if r.Total > 0 {
		r.Fraction = r.Between / r.Total
	}
	return r, nil
}
func DecomposeSS(v []float64, g []int) (float64, float64, float64, float64, float64, error) {
	if len(v) != len(g) || len(v) > 1000000 {
		return 0, 0, 0, 0, 0, errors.New("shape")
	}
	a := make([]SSRow, len(v))
	for i, x := range v {
		a[i] = SSRow{strconv.Itoa(i), "single-array", strconv.Itoa(g[i]), x}
	}
	r, e := GroupVariance(a)
	return r.Grand, r.Total, r.Within, r.Between, r.Fraction, e
}
