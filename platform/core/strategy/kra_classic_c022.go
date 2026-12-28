package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"strings"
)

const C022MaxRows = 8192
const C022MaxPeriod = 2048
const C022MaxPrice int64 = 1000000000000

type C022Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, PriceUnit, TimeUnit string }
type C022Plan struct {
	Identity                                      C022Identity
	FrozenAt, FirstEnd, Step, DecisionLag, Cutoff int64
	Count, Period                                 int
	StrongThreshold                               float64
}
type C022Bar struct {
	Identity                                        C022Identity
	Start, End, AvailableAt, Open, High, Low, Close int64
	Known                                           bool
}
type C022Row struct {
	End, DecisionAt                                                    int64
	Evidence, Direction, Strength                                      string
	MovementKnown, DMIKnown, ADXKnown                                  bool
	TrueRange, PositiveDM, NegativeDM, PositiveDI, NegativeDI, DX, ADX float64
}
type C022Report struct {
	Identity                                                                                              C022Identity
	Expected, Observed, Unknown, NumericRangeUnknown, DMICount, ADXCount, Strong, Weak, Up, Down, Neutral int
	Rows                                                                                                  []C022Row
	EconomicStatus, Interpretation                                                                        string
}
type c022State struct {
	prior                    bool
	h, l, c                  float64
	movements, dxCount       int
	tr, pos, neg, dxSum, adx float64
}

func c022Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func c022Token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c022Valid(h, l, c float64) bool {
	return c022Finite(h) && c022Finite(l) && c022Finite(c) && l > 0 && h <= float64(C022MaxPrice) && l <= h && c >= l && c <= h
}

// Wilder ATR/DM use previous CLOSE for gaps and mutually exclusive winner
// movements (ties zero). First DMI after n movements; first ADX after n
// consecutive DX values (2n bars including the anchor). Then recursive
// Wilder smoothing consumes every subsequent bar. Zero TR or zero DM
// denominator gives explicit known zero after warmup, not missing data.
func (s *c022State) add(h, l, c float64, n int, threshold float64) C022Row {
	r := C022Row{Evidence: "KNOWN", Direction: "UNKNOWN", Strength: "UNKNOWN"}
	if !s.prior {
		s.prior = true
		s.h = h
		s.l = l
		s.c = c
		return r
	}
	r.MovementKnown = true
	r.TrueRange = math.Max(h-l, math.Max(math.Abs(h-s.c), math.Abs(l-s.c)))
	up, down := h-s.h, s.l-l
	if up > 0 && up > down {
		r.PositiveDM = up
	} else if down > 0 && down > up {
		r.NegativeDM = down
	}
	s.h = h
	s.l = l
	s.c = c
	s.movements++
	if s.movements <= n {
		s.tr += r.TrueRange
		s.pos += r.PositiveDM
		s.neg += r.NegativeDM
	} else {
		// Retention form avoids subtractive loss when previous sum is tiny.
		retention := float64(n-1) / float64(n)
		tr, pos, neg := s.tr*retention+r.TrueRange, s.pos*retention+r.PositiveDM, s.neg*retention+r.NegativeDM
		// Do not claim a directional zero when the smoothed residual has left
		// binary64 range (or subnormal decay stalls). Start a new warmup.
		lost := func(prev, raw, next float64) bool {
			return retention > 0 && prev > 0 && raw == 0 && (next == 0 || next == prev)
		}
		if lost(s.tr, r.TrueRange, tr) || lost(s.pos, r.PositiveDM, pos) || lost(s.neg, r.NegativeDM, neg) {
			*s = c022State{prior: true, h: h, l: l, c: c}
			r.Evidence = "KNOWN_BAR_NUMERIC_RANGE_UNKNOWN"
			return r
		}
		s.tr, s.pos, s.neg = tr, pos, neg
	}
	if s.movements < n {
		return r
	}
	r.DMIKnown = true
	r.Direction = "NEUTRAL"
	if s.tr > 0 {
		r.PositiveDI = 100 * (s.pos / s.tr)
		r.NegativeDI = 100 * (s.neg / s.tr)
	}
	if s.pos > s.neg {
		r.Direction = "UP"
	} else if s.neg > s.pos {
		r.Direction = "DOWN"
	}
	if s.pos+s.neg > 0 {
		r.DX = 100 * (math.Abs(s.pos-s.neg) / (s.pos + s.neg))
	}
	if s.dxCount < n {
		s.dxCount++
		s.dxSum += r.DX
		if s.dxCount < n {
			return r
		}
		s.adx = s.dxSum / float64(n)
		if s.dxSum > 0 && s.adx == 0 {
			s.dxCount = 0
			s.dxSum = 0
			r.Evidence = "KNOWN_BAR_NUMERIC_RANGE_UNKNOWN"
			return r
		}
	} else {
		next := (s.adx*float64(n-1) + r.DX) / float64(n)
		if n > 1 && s.adx > 0 && r.DX == 0 && (next == 0 || next == s.adx) {
			s.dxCount = 0
			s.dxSum = 0
			s.adx = 0
			r.Evidence = "KNOWN_BAR_NUMERIC_RANGE_UNKNOWN"
			return r
		}
		s.adx = next
	}
	r.ADXKnown = true
	r.ADX = s.adx
	r.Strength = "WEAK"
	if r.ADX >= threshold {
		r.Strength = "STRONG"
	}
	return r
}

// Legacy arithmetic-only helper does not establish timestamp availability.
// NaN is the documented unknown/invalid sentinel (never a valid strength).
func T900x337ADX(bars []domain.Bar, period int) float64 {
	if period < 1 || period > C022MaxPeriod || len(bars) > C022MaxRows || len(bars) < 2*period {
		return math.NaN()
	}
	s := c022State{}
	var r C022Row
	for _, v := range bars {
		if !c022Valid(v.High, v.Low, v.Close) {
			return math.NaN()
		}
		r = s.add(v.High, v.Low, v.Close, period, 20)
	}
	if !r.ADXKnown {
		return math.NaN()
	}
	return r.ADX
}
func T900x337TrendStrength(bars []domain.Bar, period int) string {
	v := T900x337ADX(bars, period)
	if math.IsNaN(v) {
		return "UNKNOWN"
	}
	if v >= 20 {
		return "STRONG"
	}
	return "WEAK"
}

// C022Audit is a causal closed-bar synthetic direction/strength diagnostic.
// Missing or late data break a contiguous smoothing segment, never imputed.
// No orders, costs, actual performance or operational strategy claim.
func C022Audit(p C022Plan, rows []C022Bar) (C022Report, error) {
	bad := func() (C022Report, error) { return C022Report{}, errors.New("invalid C022 frozen synthetic evidence") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "INTEGER_PRICE_TICKS" || id.TimeUnit != "UTC-ms" || !c022Token(id.Dataset) || !c022Token(id.Version) || !c022Token(id.Instrument) || !c022Token(id.Venue) || !c022Token(id.Source) || p.Step <= 0 || p.FirstEnd < p.Step || p.FirstEnd%p.Step != 0 || p.FrozenAt < 0 || p.FrozenAt > p.FirstEnd-p.Step || p.Count < 1 || p.Count > C022MaxRows || len(rows) > C022MaxRows || p.Period < 1 || p.Period > C022MaxPeriod || p.DecisionLag < 0 || p.DecisionLag >= p.Step || !c022Finite(p.StrongThreshold) || p.StrongThreshold <= 0 || p.StrongThreshold > 100 {
		return bad()
	}
	const maxTime int64 = 253402300799999
	if p.FirstEnd > maxTime || (p.Count > 1 && p.Step > (maxTime-p.FirstEnd)/int64(p.Count-1)) {
		return bad()
	}
	last := p.FirstEnd + int64(p.Count-1)*p.Step
	if last > maxTime-p.DecisionLag || p.Cutoff < last+p.DecisionLag || p.Cutoff > maxTime {
		return bad()
	}
	by := map[int64]C022Bar{}
	late := map[int64]bool{} // transport-only: no identity/payload/duplicate inference from unavailable row
	for _, v := range rows {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.End < p.FirstEnd || v.End > last || (v.End-p.FirstEnd)%p.Step != 0 {
			return bad()
		}
		// Only declared slot end is needed to establish its decision visibility.
		// A later revision cannot invalidate the timely historical observation.
		if v.AvailableAt > v.End+p.DecisionLag {
			late[v.End] = true
			continue
		}
		if v.Identity != id || v.Start != v.End-p.Step {
			return bad()
		}
		if _, ok := by[v.End]; ok {
			return bad()
		}
		by[v.End] = v
		if !v.Known {
			if v.AvailableAt != 0 || v.Open != 0 || v.High != 0 || v.Low != 0 || v.Close != 0 {
				return bad()
			}
		} else if v.AvailableAt < v.End || v.AvailableAt > maxTime {
			return bad()
		}
	}
	out := C022Report{Identity: id, Expected: p.Count, EconomicStatus: "UNKNOWN_NO_EXECUTION_COST_OR_RETURN_MODEL", Interpretation: "SYNTHETIC_WILDER_DIAGNOSTIC_ONLY"}
	s := c022State{}
	for i := 0; i < p.Count; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		d := end + p.DecisionLag
		q := C022Row{End: end, DecisionAt: d, Evidence: "MISSING", Direction: "UNKNOWN", Strength: "UNKNOWN"}
		v, ok := by[end]
		if !ok && late[end] {
			q.Evidence = "LATE"
		} // timely missing placeholder wins over later transport
		if !ok || !v.Known {
			out.Unknown++
			s = c022State{}
			out.Rows = append(out.Rows, q)
			continue
		}
		if !c022Valid(float64(v.High), float64(v.Low), float64(v.Close)) || v.Open < v.Low || v.Open > v.High {
			return bad()
		}
		q = s.add(float64(v.High), float64(v.Low), float64(v.Close), p.Period, p.StrongThreshold)
		q.End = end
		q.DecisionAt = d
		out.Observed++
		if q.Evidence == "KNOWN_BAR_NUMERIC_RANGE_UNKNOWN" {
			out.NumericRangeUnknown++
		}
		if q.DMIKnown {
			out.DMICount++
			switch q.Direction {
			case "UP":
				out.Up++
			case "DOWN":
				out.Down++
			default:
				out.Neutral++
			}
		}
		if q.ADXKnown {
			out.ADXCount++
			if q.Strength == "STRONG" {
				out.Strong++
			} else {
				out.Weak++
			}
		}
		out.Rows = append(out.Rows, q)
	}
	return out, nil
}
