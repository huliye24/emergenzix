package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"strings"
)

const c021MaxRows = 8192
const c021MaxPeriod = 512
const c021Scope = "SYNTHETIC_ONLY"

func c021Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func c021Token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c021Valid(h, l float64) bool {
	return c021Finite(h) && c021Finite(l) && l >= 1e-9 && h <= 1e12 && h >= l
}
func c021Params(start, inc, max float64) bool {
	return c021Finite(start) && c021Finite(inc) && c021Finite(max) && start > 0 && inc > 0 && max >= start && max <= 1 && inc <= 1
}

type C021Point struct {
	SAR, Extreme, Factor float64
	Direction, Reversal  string
}

func c021SAR(highs, lows []float64, start, inc, max float64, initial string) ([]C021Point, error) {
	n := len(highs)
	if n == 0 || n > c021MaxRows || len(lows) != n || !c021Params(start, inc, max) || (initial != "UP" && initial != "DOWN") {
		return nil, errors.New("invalid SAR input")
	}
	for i := range highs {
		if !c021Valid(highs[i], lows[i]) {
			return nil, errors.New("invalid SAR bar")
		}
	}
	out := make([]C021Point, n)
	up := initial == "UP"
	sar, ep, af := lows[0], highs[0], start
	if !up {
		sar, ep = highs[0], lows[0]
	}
	out[0] = C021Point{sar, ep, af, initial, "NONE"}
	for i := 1; i < n; i++ {
		// Advance the prior state, then constrain the provisional stop to
		// the preceding one/two completed bars. Never use future bars.
		next := sar + af*(ep-sar)
		if !c021Finite(next) {
			return nil, errors.New("SAR arithmetic")
		}
		rev := "NONE"
		if up {
			next = math.Min(next, lows[i-1])
			if i >= 2 {
				next = math.Min(next, lows[i-2])
			}
			if lows[i] < next {
				up = false
				rev = "DOWN"
				next = math.Max(ep, highs[i])
				ep, af = lows[i], start
			} else if highs[i] > ep {
				ep = highs[i]
				af = math.Min(max, af+inc)
			}
		} else {
			next = math.Max(next, highs[i-1])
			if i >= 2 {
				next = math.Max(next, highs[i-2])
			}
			if highs[i] > next {
				up = true
				rev = "UP"
				next = math.Min(ep, lows[i])
				ep, af = highs[i], start
			} else if lows[i] < ep {
				ep = lows[i]
				af = math.Min(max, af+inc)
			}
		}
		sar = next
		d := "DOWN"
		if up {
			d = "UP"
		}
		out[i] = C021Point{sar, ep, af, d, rev}
	}
	return out, nil
}

// Legacy ordinal arithmetic helper, initial UP is a declared convention.
func T900x334ParabolicSAR(highs, lows []float64, startFactor, increment, maxFactor float64) []float64 {
	points, e := c021SAR(highs, lows, startFactor, increment, maxFactor, "UP")
	if e != nil {
		return nil
	}
	out := make([]float64, len(points))
	for i, p := range points {
		out[i] = p.SAR
	}
	return out
}

type C021Identity struct{ Scope, Dataset, Version, Source, Instrument, PriceUnit, TimeUnit string }
type C021Plan struct {
	Identity                              C021Identity
	FrozenAt, FirstEnd, Step, Lag, Cutoff int64
	Count, TurtlePeriod                   int
	StartFactor, Increment, MaxFactor     float64
	InitialDirection                      string
}
type C021Bar struct {
	Identity               C021Identity
	End, AvailableAt       int64
	Open, High, Low, Close float64
	Known                  bool
}
type C021Row struct {
	End, DecisionAt          int64
	SARKnown, TurtleKnown    bool
	SAR                      C021Point
	TurtleUpper, TurtleLower float64
	TurtleDirection          string
}
type C021Report struct {
	Expected, Observed, Missing, KnownSAR, KnownTurtle, Common, Reversals, GapReversals int
	Rows                                                                                []C021Row
	Status, Execution, Costs, Empirical                                                 string
}

// The Turtle control is strictly prior-window Donchian close breakout.
// This is a frozen synthetic mechanism comparison, not replication of the
// complete historical Turtle system or a trading/execution instruction.
func C021Audit(p C021Plan, in []C021Bar) (C021Report, error) {
	bad := C021Report{Status: "INVALID", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	z := p.Identity
	if z.Scope != c021Scope || !c021Token(z.Dataset) || !c021Token(z.Version) || !c021Token(z.Source) || !c021Token(z.Instrument) || !c021Token(z.PriceUnit) || z.TimeUnit != "UTC-ms" ||
		p.Count < 1 || p.Count > c021MaxRows || p.TurtlePeriod < 1 || p.TurtlePeriod > c021MaxPeriod || p.Count > 1000000/p.TurtlePeriod || p.Step <= 0 || p.Lag < 0 || p.Lag >= p.Step || p.FrozenAt < 0 || p.FirstEnd <= p.FrozenAt || p.Cutoff < p.FirstEnd || (p.Cutoff-p.FirstEnd)/p.Step != int64(p.Count-1) || !c021Params(p.StartFactor, p.Increment, p.MaxFactor) || (p.InitialDirection != "UP" && p.InitialDirection != "DOWN") || len(in) > p.Count {
		return bad, errors.New("invalid frozen SAR plan")
	}
	rows := make([]C021Bar, p.Count)
	last := -1
	known := 0
	for _, b := range in {
		if b.Identity != z || b.End < p.FirstEnd || b.End > p.Cutoff || (b.End-p.FirstEnd)%p.Step != 0 {
			return bad, errors.New("SAR identity/grid")
		}
		i := int((b.End - p.FirstEnd) / p.Step)
		if i <= last || i >= p.Count {
			return bad, errors.New("SAR duplicate/order")
		}
		last = i
		if !b.Known {
			if b.AvailableAt != 0 || b.Open != 0 || b.High != 0 || b.Low != 0 || b.Close != 0 {
				return bad, errors.New("SAR missing payload")
			}
			continue
		}
		if b.AvailableAt < b.End || b.AvailableAt > p.Cutoff || b.AvailableAt-b.End > p.Lag || !c021Valid(b.High, b.Low) || !c021Finite(b.Open) || !c021Finite(b.Close) || b.Open < b.Low || b.Open > b.High || b.Close < b.Low || b.Close > b.High {
			return bad, errors.New("SAR bar/PIT")
		}
		rows[i] = b
		known++
	}
	out := C021Report{Expected: p.Count, Observed: known, Missing: p.Count - known, Status: "UNKNOWN", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	// Recursive SAR cannot reconstruct lost extrema across a missing slot.
	// Only the complete prefix from the frozen start is evaluated.
	prefix := 0
	for prefix < len(rows) && rows[prefix].Known {
		prefix++
	}
	var pts []C021Point
	if prefix > 0 {
		h, l := make([]float64, prefix), make([]float64, prefix)
		for i := 0; i < prefix; i++ {
			h[i], l[i] = rows[i].High, rows[i].Low
		}
		var e error
		pts, e = c021SAR(h, l, p.StartFactor, p.Increment, p.MaxFactor, p.InitialDirection)
		if e != nil {
			return bad, e
		}
	}
	for i := range rows {
		at := p.FirstEnd + int64(i)*p.Step
		r := C021Row{End: at, TurtleDirection: "UNKNOWN"}
		if p.Lag <= p.Cutoff-at {
			r.DecisionAt = at + p.Lag
		}
		if i < prefix && r.DecisionAt != 0 {
			r.SARKnown = true
			r.SAR = pts[i]
			out.KnownSAR++
			if pts[i].Reversal != "NONE" {
				out.Reversals++
				if i > 0 && ((pts[i].Reversal == "DOWN" && rows[i].Open < rows[i-1].Low) || (pts[i].Reversal == "UP" && rows[i].Open > rows[i-1].High)) {
					out.GapReversals++
				}
			}
		}
		if i >= p.TurtlePeriod && rows[i].Known && r.DecisionAt != 0 {
			all := true
			hi, lo := rows[i-p.TurtlePeriod].High, rows[i-p.TurtlePeriod].Low
			for _, b := range rows[i-p.TurtlePeriod : i] {
				if !b.Known {
					all = false
					break
				}
				hi = math.Max(hi, b.High)
				lo = math.Min(lo, b.Low)
			}
			if all {
				r.TurtleKnown = true
				r.TurtleUpper, r.TurtleLower = hi, lo
				r.TurtleDirection = "NONE"
				if rows[i].Close > hi {
					r.TurtleDirection = "UP"
				} else if rows[i].Close < lo {
					r.TurtleDirection = "DOWN"
				}
				out.KnownTurtle++
			}
		}
		if r.SARKnown && r.TurtleKnown {
			out.Common++
		}
		out.Rows = append(out.Rows, r)
	}
	if out.KnownSAR == p.Count && p.Count > p.TurtlePeriod && out.Common == p.Count-p.TurtlePeriod {
		out.Status = "SYNTHETIC_COMPARISON_ONLY"
	}
	return out, nil
}

// C021NamedTurtlePlan freezes the exact repository C001 entry-comparator
// configuration in addition to the SAR/Donchian diagnostic. Analyze accepts
// ExitLookback as configuration but does not implement lifecycle exits.
type C021NamedTurtlePlan struct {
	Core                    C021Plan
	ATRPeriod, ExitLookback int
}
type C021NamedTurtleRow struct {
	End, DecisionAt                           int64
	C001Known, CommonKnown                    bool
	Breakout, StopKnown, StopUsable           bool
	C001Side, DonchianSide, StopStatus        string
	PreviousHigh, PreviousLow, N, Entry, Stop float64
}
type C021NamedTurtleReport struct {
	SAR                                                     C021Report
	Rows                                                    []C021NamedTurtleRow
	Expected, Observed, Missing, Common                     int
	Comparator, Status, ExitLifecycle, Execution, Empirical string
}

// C021AuditNamedTurtle reuses the exact existing C001 Analyze on the
// same frozen OHLC prefix suffix. It never calls C001 Evaluate or creates
// trading decisions. This is the named C001 entry, ATR N and 2N-stop
// comparator ONLY, not a claim to reproduce full historical Turtle lifecycle,
// portfolio sizing, realised fills, exits or returns. The C002 alternative
// is a distinct close-price breakout API and is not silently substituted.
func C021AuditNamedTurtle(p C021NamedTurtlePlan, in []C021Bar) (C021NamedTurtleReport, error) {
	bad := C021NamedTurtleReport{Comparator: "KRA_C001_ANALYZE_ENTRY_ATR_2N_STOP", Status: "INVALID", ExitLifecycle: "NOT_EVALUATED", Execution: "NOT_EVALUATED", Empirical: "HOLD"}
	core := p.Core
	if p.ATRPeriod < 1 || p.ATRPeriod > c021MaxPeriod || p.ExitLookback < 1 || p.ExitLookback > c021MaxPeriod || core.TurtlePeriod < 1 || core.TurtlePeriod > c021MaxPeriod || core.Count < 1 || core.Count > c021MaxRows || core.FirstEnd < core.Step {
		return bad, errors.New("invalid C001 comparison configuration")
	}
	need := core.TurtlePeriod + p.ATRPeriod + 1
	if core.Count > 1000000/need {
		return bad, errors.New("C001 comparison work budget")
	}
	r, e := C021Audit(core, in)
	if e != nil {
		return bad, e
	}
	out := bad
	out.Status = "UNKNOWN"
	out.SAR = r
	grid := make([]domain.Bar, core.Count)
	known := make([]bool, core.Count)
	for _, b := range in {
		if !b.Known {
			continue
		}
		i := int((b.End - core.FirstEnd) / core.Step)
		grid[i] = domain.Bar{Instrument: core.Identity.Instrument, OpenTime: b.End - core.Step, CloseTime: b.End, Open: b.Open, High: b.High, Low: b.Low, Close: b.Close}
		known[i] = true
	}
	model := KRAC001KRAClassicC001{EntryLookback: core.TurtlePeriod, ExitLookback: p.ExitLookback, ATRPeriod: p.ATRPeriod}
	for i, s := range r.Rows {
		row := C021NamedTurtleRow{End: s.End, DecisionAt: s.DecisionAt, C001Side: "UNKNOWN", DonchianSide: "UNKNOWN", StopStatus: "UNKNOWN"}
		if i >= need-1 {
			out.Expected++
			all := s.DecisionAt != 0
			for j := i - need + 1; j <= i && all; j++ {
				all = known[j]
			}
			if all {
				res, err := model.Analyze(grid[i-need+1:i+1], core.Identity.Instrument)
				if err != nil {
					return bad, err
				}
				if !c021Finite(res.PrevHigh) || !c021Finite(res.PrevLow) || !c021Finite(res.N) || res.N < 0 || !c021Finite(res.Entry) || !c021Finite(res.Stop) {
					return bad, errors.New("nonfinite C001 result")
				}
				row.C001Known = true
				row.Breakout = res.Breakout
				row.PreviousHigh, row.PreviousLow, row.N = res.PrevHigh, res.PrevLow, res.N
				row.C001Side, row.DonchianSide = "NONE", "NONE"
				if res.Side != "" {
					row.C001Side = res.Side
				}
				if res.Baseline != "" {
					row.DonchianSide = res.Baseline
				}
				row.StopStatus = "NO_ENTRY"
				if res.Breakout {
					if (res.Side != "long" && res.Side != "short") || res.Entry <= 0 {
						return bad, errors.New("invalid C001 entry result")
					}
					row.Entry, row.Stop, row.StopKnown = res.Entry, res.Stop, true
					row.StopStatus = "HYPOTHETICAL_2N_STOP"
					row.StopUsable = res.N > 0 && res.Stop > 0 && ((res.Side == "long" && res.Stop < res.Entry) || (res.Side == "short" && res.Stop > res.Entry))
					if !row.StopUsable {
						row.StopStatus = "HYPOTHETICAL_NONUSABLE_STOP"
					}
				}
				// The existing Donchian reference must agree on the exact entry
				// direction; a changed dependency must fail closed.
				if !s.TurtleKnown || row.PreviousHigh != s.TurtleUpper || row.PreviousLow != s.TurtleLower || !((s.TurtleDirection == "UP" && row.DonchianSide == "long" && row.C001Side == "long") || (s.TurtleDirection == "DOWN" && row.DonchianSide == "short" && row.C001Side == "short") || (s.TurtleDirection == "NONE" && row.DonchianSide == "NONE" && row.C001Side == "NONE")) {
					return bad, errors.New("C001 same-world reference mismatch")
				}
				out.Observed++
				row.CommonKnown = s.SARKnown
				if row.CommonKnown {
					out.Common++
				}
			} else {
				out.Missing++
			}
		}
		out.Rows = append(out.Rows, row)
	}
	if out.Expected > 0 && out.Missing == 0 && out.Common == out.Expected {
		out.Status = "SYNTHETIC_C001_ENTRY_COMPARISON_ONLY"
	}
	return out, nil
}
