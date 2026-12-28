package strategy

import (
	"math"
	"time"
)

// Retain the legacy symbol, but unbound cost/PnL scalars cannot justify
// a position reduction or an observation. The diagnostic below never issues a decision.
type T900x357KRAClassicC042 struct{}

func (*T900x357KRAClassicC042) SellDecision(realizedCost, unrealisedPnL float64) bool { return false }

const KRAC042MaxSlots = 4096

type KRAC042Plan struct {
	Instrument, Source, Version, PriceUnit, Cohort, Split string
	Start, Cutoff                                         time.Time
	Step                                                  time.Duration
	Expected                                              int
}
type KRAC042Observation struct {
	Instrument, Source, Version, PriceUnit, Cohort, Split string
	At, AvailableAt, BasisAvailableAt, MarkAvailableAt    time.Time // action receipt, basis receipt, mark receipt independently
	Action, Side                                          string    // DISPOSE (observed reduction/cover), HOLD, NO_POSITION, UNKNOWN; LONG/SHORT
	Basis, Mark                                           float64   // positive price per unit, gross before cost
}
type KRAC042Group struct {
	Opportunities, Disposals, Holds int
	DisposalFraction                *float64
}
type KRAC042Sample struct {
	At, ActionAvailableAt, BasisAvailableAt, MarkAvailableAt time.Time
	Class, Action, Side                                      string
	Basis, Mark, GrossMoveBP                                 float64
}
type KRAC042Report struct {
	Status, Reason, Economics, Costs, SourceEvidence        string
	Expected, Observed, Missing, Unknown, NoPosition, Valid int
	Winners, Losers, Flat                                   KRAC042Group
	DispositionGap                                          *float64 // descriptive disposal fraction difference, never causal
	Samples                                                 []KRAC042Sample
	ActualVerified                                          bool
}

func kraC042ID(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == '/') {
			return false
		}
	}
	return true
}
func kraC042Time(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1970 && t.Year() <= 2100
}
func kraC042Price(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 1e-12 && v <= 1e12
}
func kraC042Result(p KRAC042Plan, rows []KRAC042Observation) KRAC042Report {
	out := KRAC042Report{Status: "UNKNOWN", Reason: "INSUFFICIENT_COMPLETE_CENSUS", Economics: "UNKNOWN_NO_REALIZED_PNL_FEE_FUNDING_SLIPPAGE_OR_EXIT_EVIDENCE", Costs: "GROSS_MARK_ONLY", SourceEvidence: "CALLER_SYNTHETIC_UNVERIFIED"}
	invalid := func(reason string) KRAC042Report {
		return KRAC042Report{Status: "INVALID", Reason: reason, Economics: out.Economics, Costs: out.Costs, SourceEvidence: out.SourceEvidence}
	}
	for _, s := range []string{p.Instrument, p.Source, p.Version, p.PriceUnit, p.Cohort} {
		if !kraC042ID(s) {
			return invalid("INVALID_IDENTITY")
		}
	}
	if p.Split != "SYNTHETIC_HOLDOUT" || !kraC042Time(p.Start) || !kraC042Time(p.Cutoff) || p.Expected < 1 || p.Expected > KRAC042MaxSlots || p.Step < time.Second || p.Step > 24*time.Hour || len(rows) > p.Expected {
		return invalid("INVALID_PLAN")
	}
	end := p.Start.Add(time.Duration(p.Expected-1) * p.Step)
	if !kraC042Time(end) || end.After(p.Cutoff) {
		return invalid("INVALID_WINDOW")
	}
	out.Expected = p.Expected
	bySlot := map[int]KRAC042Observation{}
	for _, r := range rows {
		if r.Instrument != p.Instrument || r.Source != p.Source || r.Version != p.Version || r.PriceUnit != p.PriceUnit || r.Cohort != p.Cohort || r.Split != p.Split || !kraC042Time(r.At) || r.At.Before(p.Start) || r.At.After(end) {
			return invalid("ROW_IDENTITY_OR_TIME")
		}
		dt := r.At.Sub(p.Start)
		if dt%p.Step != 0 {
			return invalid("OFF_GRID")
		}
		i := int(dt / p.Step)
		if _, ok := bySlot[i]; ok {
			return invalid("DUPLICATE_SLOT")
		}
		bySlot[i] = r
		if !kraC042Time(r.AvailableAt) || r.AvailableAt.Before(r.At) {
			return invalid("INVALID_AVAILABLE_AT")
		}
	}
	for i := 0; i < p.Expected; i++ {
		r, ok := bySlot[i]
		if !ok {
			out.Missing++
			continue
		}
		out.Observed++
		if r.AvailableAt.After(p.Cutoff) || r.Action == "UNKNOWN" {
			out.Unknown++
			continue
		}
		if r.Action == "NO_POSITION" {
			if r.Side != "" || r.Basis != 0 || r.Mark != 0 || !r.BasisAvailableAt.IsZero() || !r.MarkAvailableAt.IsZero() {
				return invalid("NO_POSITION_CONTRADICTION")
			}
			out.NoPosition++
			continue
		}
		if r.Action != "DISPOSE" && r.Action != "HOLD" || r.Side != "LONG" && r.Side != "SHORT" {
			return invalid("INVALID_OBSERVATION")
		}
		// Basis and mark must both have been known at the original opportunity.
		// The observed action receipt can arrive later, but only through cutoff.
		// Do not inspect unavailable mark/basis payloads, even if populated.
		if r.BasisAvailableAt.IsZero() || r.MarkAvailableAt.IsZero() {
			out.Unknown++
			continue
		}
		if !kraC042Time(r.BasisAvailableAt) || !kraC042Time(r.MarkAvailableAt) {
			return invalid("INVALID_PRICE_RECEIPT_TIME")
		}
		if r.BasisAvailableAt.After(r.At) || r.MarkAvailableAt.After(r.At) {
			out.Unknown++
			continue
		}
		if !kraC042Price(r.Basis) || !kraC042Price(r.Mark) {
			return invalid("INVALID_OBSERVATION")
		}
		sign := 1.0
		if r.Side == "SHORT" {
			sign = -1
		}
		move := sign * (r.Mark - r.Basis) / r.Basis * 1e4
		var g *KRAC042Group
		class := "FLAT"
		switch {
		case move > 0:
			g = &out.Winners
			class = "GAIN"
		case move < 0:
			g = &out.Losers
			class = "LOSS"
		default:
			g = &out.Flat
		}
		g.Opportunities++
		if r.Action == "DISPOSE" {
			g.Disposals++
		} else {
			g.Holds++
		}
		out.Valid++
		out.Samples = append(out.Samples, KRAC042Sample{r.At, r.AvailableAt, r.BasisAvailableAt, r.MarkAvailableAt, class, r.Action, r.Side, r.Basis, r.Mark, move})
	}
	for _, g := range []*KRAC042Group{&out.Winners, &out.Losers, &out.Flat} {
		if g.Opportunities > 0 {
			v := float64(g.Disposals) / float64(g.Opportunities)
			g.DisposalFraction = &v
		}
	}
	if out.Missing == 0 && out.Unknown == 0 && out.Winners.DisposalFraction != nil && out.Losers.DisposalFraction != nil {
		v := *out.Winners.DisposalFraction - *out.Losers.DisposalFraction
		out.DispositionGap = &v
		out.Status = "DESCRIPTIVE_SYNTHETIC_ONLY"
		out.Reason = "NO_SOURCE_OR_CAUSAL_OR_ECONOMIC_CLAIM"
	}
	return out
}

// KRAC042Evaluate compares caller-observed position-reduction opportunities against held
// opportunities by unrealized gross gain/loss, not recommendations.
// Costs, financing, actual fills and economic results remain UNKNOWN.
func KRAC042Evaluate(p KRAC042Plan, rows []KRAC042Observation) KRAC042Report {
	return kraC042Result(p, rows)
}
