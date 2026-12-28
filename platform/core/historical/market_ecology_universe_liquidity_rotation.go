package historical

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"time"
)

const R279MaxMembers = 4096

type R279Trade struct {
	Member, Currency string
	Amount           float64
}

func r279ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func r279SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, x := range s {
		if !(x >= 'a' && x <= 'f' || x >= '0' && x <= '9') {
			return false
		}
	}
	return true
}
func r279UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Unix() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func r279Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func r279Float(x *big.Rat) (float64, error) {
	v, _ := x.Float64()
	if !r279Finite(v) || (v == 0 && x.Sign() != 0) {
		return 0, fmt.Errorf("R279 unrepresentable")
	}
	return v, nil
}

// LiquidityShares is an ordinal legacy helper for distinct already-aggregated
// member/currency rows. No universe/PIT completeness or capital-flow claim.
func LiquidityShares(trades []R279Trade) (map[string]map[string]float64, error) {
	if len(trades) > R279MaxMembers {
		return nil, fmt.Errorf("R279 cap")
	}
	seen := map[[2]string]bool{}
	totals := map[string]*big.Rat{}
	out := map[string]map[string]float64{}
	for _, t := range trades {
		k := [2]string{t.Member, t.Currency}
		if !r279ID(t.Member) || !r279ID(t.Currency) || !r279Finite(t.Amount) || t.Amount < 0 || seen[k] {
			return nil, fmt.Errorf("R279 invalid or duplicate member/currency")
		}
		seen[k] = true
		if totals[t.Currency] == nil {
			totals[t.Currency] = new(big.Rat)
		}
		totals[t.Currency].Add(totals[t.Currency], new(big.Rat).SetFloat64(t.Amount))
	}
	for _, total := range totals {
		if _, e := r279Float(total); e != nil {
			return nil, e
		}
	}
	for _, t := range trades {
		total := totals[t.Currency]
		if total.Sign() == 0 {
			continue
		}
		v, e := r279Float(new(big.Rat).Quo(new(big.Rat).SetFloat64(t.Amount), total))
		if e != nil {
			return nil, e
		}
		if out[t.Member] == nil {
			out[t.Member] = map[string]float64{}
		}
		out[t.Member][t.Currency] = v
	}
	return out, nil
}

type R279Member struct {
	Asset                                                string
	EffectiveFrom, EffectiveUntil, MembershipAvailableAt time.Time
}
type R279Window struct {
	FreezeAt, Start, End, Cutoff time.Time
	ExpectedCount                int
	Members                      []R279Member
}
type R279Plan struct {
	Scope, Universe, Venue, Source, SchemaSHA, QuoteUnit, NotionalKind, ConversionSHA string
	Baseline, Current                                                                 R279Window
}
type R279Observation struct {
	Scope, Universe, Venue, Source, SchemaSHA, QuoteUnit, NotionalKind, ConversionSHA, Asset, EvidenceSHA string
	Start, End, AvailableAt                                                                               time.Time
	Notional                                                                                              float64
	Known                                                                                                 bool
}
type R279AssetShare struct {
	Asset                        string
	Member, Observed, ShareKnown bool
	Notional, Share              float64
}
type R279WindowReport struct {
	Status                                       string
	Expected, Observed, Missing, ExplicitUnknown int
	CoverageKnown                                bool
	Coverage, ObservedTotal                      float64
	SharesKnown                                  bool
	Assets                                       []R279AssetShare
}
type R279Change struct {
	Asset, MembershipStatus string
	Baseline, Current       R279AssetShare
	ChangeKnown             bool
	ShareChange             float64
}
type R279Report struct {
	Status            string
	Baseline, Current R279WindowReport
	Changes           []R279Change
	ActualVerified    bool
}

// R279LiquidityMigration describes only turnover-share migration, not net
// capital flows. Frozen full-window membership is per historical window;
// no present-day market cap, no source/venue mixing, no missing-to-zero.
func R279LiquidityMigration(p R279Plan, baseline, current []R279Observation) (R279Report, error) {
	fail := func(msg string) (R279Report, error) { return R279Report{Status: "INVALID"}, fmt.Errorf("R279 %s", msg) }
	for _, v := range []string{p.Universe, p.Venue, p.Source, p.QuoteUnit} {
		if !r279ID(v) {
			return fail("identity")
		}
	}
	if p.Scope != "SYNTHETIC_OFFLINE" || !r279SHA(p.SchemaSHA) || !(p.NotionalKind == "TRADE_QUOTE_NOTIONAL" && p.ConversionSHA == "" || p.NotionalKind == "CONVERTED_QUOTE_NOTIONAL" && r279SHA(p.ConversionSHA)) {
		return fail("scope or units")
	}
	for _, w := range []R279Window{p.Baseline, p.Current} {
		if !r279UTC(w.FreezeAt) || !r279UTC(w.Start) || !r279UTC(w.End) || !r279UTC(w.Cutoff) || w.FreezeAt.After(w.Start) || !w.Start.Before(w.End) || w.Cutoff.Before(w.End) || w.ExpectedCount < 0 || w.ExpectedCount > R279MaxMembers || len(w.Members) != w.ExpectedCount {
			return fail("window envelope")
		}
	}
	if p.Baseline.Cutoff.After(p.Current.Cutoff) || p.Current.Start.Before(p.Baseline.End) || p.Baseline.End.UnixNano()-p.Baseline.Start.UnixNano() != p.Current.End.UnixNano()-p.Current.Start.UnixNano() {
		return fail("noncomparable or overlapping windows")
	}
	seenEvidence := map[string]bool{}
	window := func(w R279Window, rows []R279Observation) (R279WindowReport, map[string]*big.Rat, error) {
		invalid := func() (R279WindowReport, map[string]*big.Rat, error) {
			return R279WindowReport{}, nil, fmt.Errorf("invalid member or observation")
		}
		if len(rows) > w.ExpectedCount {
			return invalid()
		}
		assets := map[string]R279AssetShare{}
		exact := map[string]*big.Rat{}
		for _, m := range w.Members {
			if !r279ID(m.Asset) || !r279UTC(m.EffectiveFrom) || !r279UTC(m.MembershipAvailableAt) || m.MembershipAvailableAt.After(w.FreezeAt) || m.EffectiveFrom.After(w.Start) || (!m.EffectiveUntil.IsZero() && (!r279UTC(m.EffectiveUntil) || m.EffectiveUntil.Before(w.End) || !m.EffectiveFrom.Before(m.EffectiveUntil))) {
				return invalid()
			}
			if _, ok := assets[m.Asset]; ok {
				return invalid()
			}
			assets[m.Asset] = R279AssetShare{Asset: m.Asset, Member: true}
		}
		r := R279WindowReport{Status: "UNKNOWN_INCOMPLETE_COHORT", Expected: w.ExpectedCount}
		total := new(big.Rat)
		seen := map[string]bool{}
		for _, x := range rows {
			a, ok := assets[x.Asset]
			if !ok || seen[x.Asset] || x.Scope != p.Scope || x.Universe != p.Universe || x.Venue != p.Venue || x.Source != p.Source || x.SchemaSHA != p.SchemaSHA || x.QuoteUnit != p.QuoteUnit || x.NotionalKind != p.NotionalKind || x.ConversionSHA != p.ConversionSHA || !r279UTC(x.Start) || !r279UTC(x.End) || !x.Start.Equal(w.Start) || !x.End.Equal(w.End) {
				return invalid()
			}
			seen[x.Asset] = true
			if !x.Known {
				if x.Notional != 0 || x.EvidenceSHA != "" || !x.AvailableAt.IsZero() {
					return invalid()
				}
				r.ExplicitUnknown++
				continue
			}
			if !r279UTC(x.AvailableAt) || x.AvailableAt.Before(w.End) || x.AvailableAt.After(w.Cutoff) || !r279SHA(x.EvidenceSHA) || seenEvidence[x.EvidenceSHA] || !r279Finite(x.Notional) || x.Notional < 0 {
				return invalid()
			}
			seenEvidence[x.EvidenceSHA] = true
			v := new(big.Rat).SetFloat64(x.Notional)
			exact[x.Asset] = v
			total.Add(total, v)
			a.Observed = true
			a.Notional = x.Notional
			assets[x.Asset] = a
			r.Observed++
		}
		r.Missing = r.Expected - r.Observed - r.ExplicitUnknown
		if r.Expected > 0 {
			r.CoverageKnown = true
			r.Coverage = float64(r.Observed) / float64(r.Expected)
		}
		var e error
		r.ObservedTotal, e = r279Float(total)
		if e != nil {
			return invalid()
		}
		if r.Expected > 0 && r.Observed == r.Expected {
			if total.Sign() == 0 {
				r.Status = "UNKNOWN_ZERO_TOTAL"
			} else {
				r.Status = "SYNTHETIC_COMPLETE_TURNOVER_SHARE"
				r.SharesKnown = true
				for k, a := range assets {
					v := new(big.Rat).Quo(exact[k], total)
					exact[k] = v
					a.Share, e = r279Float(v)
					if e != nil {
						return invalid()
					}
					a.ShareKnown = true
					assets[k] = a
				}
			}
		}
		keys := make([]string, 0, len(assets))
		for k := range assets {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			r.Assets = append(r.Assets, assets[k])
		}
		return r, exact, nil
	}
	b, bExact, e := window(p.Baseline, baseline)
	if e != nil {
		return fail(e.Error())
	}
	c, cExact, e := window(p.Current, current)
	if e != nil {
		return fail(e.Error())
	}
	r := R279Report{Status: "SYNTHETIC_TURNOVER_ONLY", Baseline: b, Current: c}
	if !b.SharesKnown || !c.SharesKnown {
		r.Status = "UNKNOWN_COMPARISON"
	}
	bc, cc := map[string]R279AssetShare{}, map[string]R279AssetShare{}
	keys := map[string]bool{}
	for _, a := range b.Assets {
		bc[a.Asset] = a
		keys[a.Asset] = true
	}
	for _, a := range c.Assets {
		cc[a.Asset] = a
		keys[a.Asset] = true
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	for _, k := range sorted {
		old, ob := bc[k]
		now, nb := cc[k]
		x := R279Change{Asset: k, Baseline: old, Current: now, MembershipStatus: "CONTINUING"}
		if !ob {
			x.MembershipStatus = "ENTERED"
		} else if !nb {
			x.MembershipStatus = "EXITED"
		}
		// Entrants/exits are reported separately, never compare missing nonmember to zero.
		if ob && nb && b.SharesKnown && c.SharesKnown {
			x.ChangeKnown = true
			x.ShareChange, e = r279Float(new(big.Rat).Sub(cExact[k], bExact[k]))
			if e != nil {
				return fail("unrepresentable change")
			}
		}
		r.Changes = append(r.Changes, x)
	}
	return r, nil
}
