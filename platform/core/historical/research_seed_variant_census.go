package historical

import (
	"errors"
	"strings"
)

type SeedVariantRow struct{ Contract, Seed, Variant, Outcome, Evidence string }
type GridCount struct{ Expected, Success, Failure, NoObservation, Unknown, Missing int }
type SeedVariantReport struct {
	Total             GridCount
	BySeed, ByVariant map[string]GridCount
	CompletePairs     int
}

func (c *GridCount) observe(kind string) {
	c.Expected++
	switch kind {
	case "success":
		c.Success++
	case "failure":
		c.Failure++
	case "no_observation":
		c.NoObservation++
	case "missing":
		c.Missing++
	default:
		c.Unknown++
	}
}

// SeedVariantCensus retains missing slots. CompletePairs counts seeds with
// successful evidence in every arm. It does not measure a strategy win rate.
func SeedVariantCensus(contract string, seeds, variants []string, rows []SeedVariantRow) (SeedVariantReport, error) {
	bad := errors.New("invalid grid identity, duplicate or budget")
	if strings.TrimSpace(contract) == "" || len(seeds) == 0 || len(variants) == 0 || len(seeds) > 100000/len(variants) || len(rows) > len(seeds)*len(variants) {
		return SeedVariantReport{}, bad
	}
	r := SeedVariantReport{BySeed: map[string]GridCount{}, ByVariant: map[string]GridCount{}}
	initIDs := func(ids []string, m map[string]GridCount) bool {
		for _, id := range ids {
			if _, ok := m[id]; ok || len(id) > 128 || strings.TrimSpace(id) == "" || strings.ContainsAny(id, "\r\n\t") {
				return false
			}
			m[id] = GridCount{}
		}
		return true
	}
	if !initIDs(seeds, r.BySeed) || !initIDs(variants, r.ByVariant) {
		return SeedVariantReport{}, bad
	}
	cells := map[[2]string]string{}
	for _, x := range rows {
		k := [2]string{x.Seed, x.Variant}
		_, s := r.BySeed[x.Seed]
		_, v := r.ByVariant[x.Variant]
		if !s || !v || x.Contract != contract || cells[k] != "" {
			return SeedVariantReport{}, bad
		}
		kind := x.Outcome
		if strings.TrimSpace(x.Evidence) == "" || kind != "success" && kind != "failure" && kind != "no_observation" {
			kind = "unknown"
		}
		cells[k] = kind
	}
	for _, s := range seeds {
		a := r.BySeed[s]
		for _, v := range variants {
			b := r.ByVariant[v]
			kind := cells[[2]string{s, v}]
			if kind == "" {
				kind = "missing"
			}
			r.Total.observe(kind)
			a.observe(kind)
			b.observe(kind)
			r.ByVariant[v] = b
		}
		r.BySeed[s] = a
		if a.Success == len(variants) {
			r.CompletePairs++
		}
	}
	return r, nil
}
