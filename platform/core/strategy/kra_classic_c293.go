package strategy

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

const c293MaxSlots = 4096
const c293MaxReturnBP int64 = 1000000
const c293MaxLagMS int64 = 7 * 24 * 60 * 60 * 1000
const c293MaxTimestamp int64 = 253402300799999

type C293Market struct{ Role, Instrument, Venue, Source, DatasetVersion, CalendarVersion, ReturnUnit string }
type C293Slot struct {
	ID, Phase, CalendarSessionID             string
	BTCStart, BTCEnd, NasdaqStart, NasdaqEnd int64
	NasdaqOpen                               bool
}
type C293Plan struct {
	Partition, MatchRuleID                           string
	BTC, Nasdaq                                      C293Market
	FrozenAt, Cutoff, LagMillis, MinAbsCorrelationBP int64 // positive lag means Nasdaq window ends earlier
	MinMatched                                       int
	Slots                                            []C293Slot
}
type C293Return struct {
	SlotID                            string
	Market                            C293Market
	Start, End, AvailableAt, ReturnBP int64 // signed nonleveraged decimal return BP (>= -10000), as supplied, no price-level correlation
	Known                             bool
}
type C293Phase struct {
	Name                                                                                                             string
	ExpectedSlots, CalendarClosed, ExpectedPairs, Matched, MissingBTC, MissingNasdaq, LateBTC, LateNasdaq, Unmatched int
	Complete, MatchedCorrelationKnown, AboveThreshold                                                                bool
	SignedCorrelation                                                                                                float64 // descriptive matched subset only
	RelativeReturnSumBP                                                                                              int64   // BTC minus Nasdaq, matched subset only
}
type C293Report struct {
	Partition, MatchRuleID, Scope, EconomicStatus    string
	BTC, Nasdaq                                      C293Market
	FrozenAt, Cutoff, LagMillis, MinAbsCorrelationBP int64
	MinMatched                                       int
	Baseline, Recent                                 C293Phase
	BreakdownKnown, Breakdown, SignReversal          bool
}

func c293ID(s string) bool  { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c293Time(v int64) bool { return v > 0 && v <= c293MaxTimestamp }
func c293Market(m C293Market, role string) bool {
	if m.Role != role || m.ReturnUnit != "DECIMAL_RETURN_BP" {
		return false
	}
	// Canonical synthetic instrument labels only; no arbitrary role relabeling
	// (e.g. ETH, SPX, or an ETF proxy). Actual source/contract authenticity
	// is not established by matching these names.
	if role == "BTC" {
		if m.Instrument != "BTCUSDT" && m.Instrument != "BTCUSD" {
			return false
		}
	} else if role == "NASDAQ" {
		if m.Instrument != "NDX" && m.Instrument != "IXIC" {
			return false
		}
	} else {
		return false
	}
	for _, s := range []string{m.Instrument, m.Venue, m.Source, m.DatasetVersion, m.CalendarVersion} {
		if !c293ID(s) {
			return false
		}
	}
	return true
}

type c293Sums struct {
	sx, sy, sxx, syy, sxy int64
	n                     int
}

func (s *c293Sums) add(x, y int64) {
	s.n++
	s.sx += x
	s.sy += y
	s.sxx += x * x
	s.syy += y * y
	s.sxy += x * y
}
func (s c293Sums) corr(threshold int64) (float64, bool, bool, int) {
	centered := func(sumProd, sa, sb int64) *big.Int {
		return new(big.Int).Sub(new(big.Int).Mul(big.NewInt(int64(s.n)), big.NewInt(sumProd)), new(big.Int).Mul(big.NewInt(sa), big.NewInt(sb)))
	}
	vx, vy := centered(s.sxx, s.sx, s.sx), centered(s.syy, s.sy, s.sy)
	if vx.Sign() <= 0 || vy.Sign() <= 0 {
		return 0, false, false, 0
	}
	cov := centered(s.sxy, s.sx, s.sy)
	vprod := new(big.Int).Mul(vx, vy)
	csq := new(big.Int).Mul(cov, cov)
	// Compare the exact squared correlation to the preregistered magnitude threshold.
	left := new(big.Int).Mul(csq, big.NewInt(100000000))
	right := new(big.Int).Mul(vprod, big.NewInt(threshold*threshold))
	above := left.Cmp(right) >= 0
	if csq.Cmp(vprod) == 0 {
		return float64(cov.Sign()), true, above, cov.Sign()
	}
	cv, _ := new(big.Float).SetInt(cov).Float64()
	vv, _ := new(big.Float).SetInt(vprod).Float64()
	value := cv / math.Sqrt(vv)
	if value >= 1 {
		value = math.Nextafter(1, 0)
	} else if value <= -1 {
		value = math.Nextafter(-1, 0)
	}
	return value, true, above, cov.Sign()
}

type c293Key struct{ slot, role string }

// C293CalendarStudy is a fixed-lag, synthetic paired-return diagnostic.
// Windows align by exact UTC interval and actual declared calendar/session
// status, never shifting a compressed price array across closed sessions.
// Baseline/recent phases frozen before the first window; matched statistics
// remain subset diagnostics, and breakdown requires complete valid cohorts.
// No lag optimization, predictive or economic return claim.
func C293CalendarStudy(p C293Plan, rows []C293Return) (C293Report, error) {
	fail := func() (C293Report, error) { return C293Report{}, errors.New("invalid frozen C293 calendar study") }
	if (p.Partition != "SYNTHETIC" && p.Partition != "OFFLINE_DEVELOPMENT") || !c293ID(p.MatchRuleID) || !c293Market(p.BTC, "BTC") || !c293Market(p.Nasdaq, "NASDAQ") || p.BTC.Instrument == p.Nasdaq.Instrument || !c293Time(p.FrozenAt) || !c293Time(p.Cutoff) || p.Cutoff < p.FrozenAt || p.LagMillis < -c293MaxLagMS || p.LagMillis > c293MaxLagMS || p.MinAbsCorrelationBP <= 0 || p.MinAbsCorrelationBP > 10000 || p.MinMatched < 3 || p.MinMatched > c293MaxSlots || len(p.Slots) == 0 || len(p.Slots) > c293MaxSlots || len(rows) > 2*len(p.Slots) {
		return fail()
	}
	slots := map[string]C293Slot{}
	calIDs := map[string]bool{}
	var previousBTC, previousNasdaq int64 = p.FrozenAt, p.FrozenAt
	recent := false
	baseN, recentN := 0, 0
	for _, s := range p.Slots {
		if !c293ID(s.ID) || !c293ID(s.CalendarSessionID) || calIDs[s.CalendarSessionID] || !c293Time(s.BTCStart) || !c293Time(s.BTCEnd) || !c293Time(s.NasdaqStart) || !c293Time(s.NasdaqEnd) || s.BTCStart < previousBTC || s.NasdaqStart < previousNasdaq || s.BTCEnd <= s.BTCStart || s.NasdaqEnd <= s.NasdaqStart || s.BTCEnd-s.BTCStart != s.NasdaqEnd-s.NasdaqStart || s.BTCEnd-s.NasdaqEnd != p.LagMillis {
			return fail()
		}
		if _, ok := slots[s.ID]; ok {
			return fail()
		}
		switch s.Phase {
		case "BASELINE":
			if recent {
				return fail()
			}
			baseN++
		case "RECENT":
			recent = true
			recentN++
		default:
			return fail()
		}
		slots[s.ID] = s
		calIDs[s.CalendarSessionID] = true
		previousBTC = s.BTCEnd
		previousNasdaq = s.NasdaqEnd
	}
	if baseN == 0 || recentN == 0 {
		return fail()
	}
	by := map[c293Key]C293Return{}
	for _, r := range rows {
		s, ok := slots[r.SlotID]
		if !ok {
			return fail()
		}
		if r.Market == p.BTC {
			if r.Start != s.BTCStart || r.End != s.BTCEnd {
				return fail()
			}
		} else if r.Market == p.Nasdaq {
			if !s.NasdaqOpen || r.Start != s.NasdaqStart || r.End != s.NasdaqEnd {
				return fail()
			}
		} else {
			return fail()
		}
		key := c293Key{r.SlotID, r.Market.Role}
		if _, ok := by[key]; ok {
			return fail()
		}
		if r.Known {
			if !c293Time(r.AvailableAt) || r.AvailableAt < r.End || r.ReturnBP < -10000 || r.ReturnBP > c293MaxReturnBP {
				return fail()
			}
		} else if r.AvailableAt != 0 || r.ReturnBP != 0 {
			return fail()
		}
		by[key] = r
	}
	out := C293Report{Partition: p.Partition, MatchRuleID: p.MatchRuleID, Scope: "SYNTHETIC_CALENDAR_FIXED_LAG_MATCHED_RETURNS_NOT_PREDICTION", EconomicStatus: "UNKNOWN_NO_EXECUTION_OR_PNL_EVIDENCE", BTC: p.BTC, Nasdaq: p.Nasdaq, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, LagMillis: p.LagMillis, MinAbsCorrelationBP: p.MinAbsCorrelationBP, MinMatched: p.MinMatched, Baseline: C293Phase{Name: "BASELINE"}, Recent: C293Phase{Name: "RECENT"}}
	var sums [2]c293Sums
	for _, s := range p.Slots {
		i := 0
		g := &out.Baseline
		if s.Phase == "RECENT" {
			i = 1
			g = &out.Recent
		}
		g.ExpectedSlots++
		if !s.NasdaqOpen {
			g.CalendarClosed++
			continue
		}
		g.ExpectedPairs++
		b, bo := by[c293Key{s.ID, p.BTC.Role}]
		n, no := by[c293Key{s.ID, p.Nasdaq.Role}]
		bk, nk := bo && b.Known, no && n.Known
		if !bk {
			g.MissingBTC++
		} else if b.AvailableAt > p.Cutoff {
			g.LateBTC++
			bk = false
		}
		if !nk {
			g.MissingNasdaq++
		} else if n.AvailableAt > p.Cutoff {
			g.LateNasdaq++
			nk = false
		}
		if !bk || !nk {
			g.Unmatched++
			continue
		}
		g.Matched++
		g.RelativeReturnSumBP += b.ReturnBP - n.ReturnBP
		sums[i].add(b.ReturnBP, n.ReturnBP)
	}
	signs := [2]int{}
	for i, g := range []*C293Phase{&out.Baseline, &out.Recent} {
		g.Complete = g.ExpectedPairs > 0 && g.Matched == g.ExpectedPairs
		if g.Matched < p.MinMatched {
			continue
		}
		v, known, above, sign := sums[i].corr(p.MinAbsCorrelationBP)
		if !known {
			continue
		}
		g.MatchedCorrelationKnown = true
		g.SignedCorrelation = v
		g.AboveThreshold = above
		signs[i] = sign
	}
	out.BreakdownKnown = out.Baseline.Complete && out.Recent.Complete && out.Baseline.MatchedCorrelationKnown && out.Recent.MatchedCorrelationKnown
	if out.BreakdownKnown {
		out.SignReversal = signs[0]*signs[1] < 0
		out.Breakdown = out.Baseline.AboveThreshold && (!out.Recent.AboveThreshold || out.SignReversal)
	}
	return out, nil
}
