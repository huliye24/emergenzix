package strategy

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

const c025MaxRows = 8192
const c025MaxPeriod = 512
const c025MaxWork = 1000000
const c025Scope = "SYNTHETIC_ONLY"

func c025Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func c025Valid(h, l, c float64) bool {
	return c025Finite(h) && c025Finite(l) && c025Finite(c) && l > 0 && h >= l && c >= l && c <= h
}
func c025Token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c025Rat(v float64) *big.Rat { return new(big.Rat).SetFloat64(v) }
func c025Float(v *big.Rat) (float64, bool) {
	f, _ := v.Float64()
	return f, c025Finite(f) && (f != 0 || v.Sign() == 0)
}
func c025WR(h, l, c []float64) (float64, bool) {
	hi, lo := h[0], l[0]
	for i := range h {
		hi = math.Max(hi, h[i])
		lo = math.Min(lo, l[i])
	}
	if hi == lo {
		return 0, false
	}
	q := new(big.Rat).Quo(new(big.Rat).Sub(c025Rat(c[len(c)-1]), c025Rat(hi)), new(big.Rat).Sub(c025Rat(hi), c025Rat(lo)))
	q.Mul(q, big.NewRat(100, 1))
	return c025Float(q)
}

// Legacy ordinal arithmetic only. NaN is the explicit unknown/invalid sentinel.
func T900x339WilliamsRSimple(highs, lows, closes []float64, period int) float64 {
	n := len(highs)
	if period < 1 || period > c025MaxPeriod || n < period || n > c025MaxRows || len(lows) != n || len(closes) != n {
		return math.NaN()
	}
	for i := range highs {
		if !c025Valid(highs[i], lows[i], closes[i]) {
			return math.NaN()
		}
	}
	x, ok := c025WR(highs[n-period:], lows[n-period:], closes[n-period:])
	if !ok {
		return math.NaN()
	}
	return x
}
func c025Reversal(previous, current float64) string {
	if !c025Finite(previous) || !c025Finite(current) {
		return "UNKNOWN"
	}
	if previous <= -80 && current > -80 {
		return "UP"
	}
	if previous >= -20 && current < -20 {
		return "DOWN"
	}
	return "NONE"
}
func T900x339IsReversal(highs, lows, closes []float64, period int) bool {
	p, c := TestT900x339Helper(highs, lows, closes, period)
	d := c025Reversal(p, c)
	return d == "UP" || d == "DOWN"
}
func TestT900x339Helper(highs, lows, closes []float64, period int) (float64, float64) {
	n := len(highs)
	if n < 2 || len(lows) != n || len(closes) != n {
		return math.NaN(), math.NaN()
	}
	return T900x339WilliamsRSimple(highs[:n-1], lows[:n-1], closes[:n-1], period), T900x339WilliamsRSimple(highs, lows, closes, period)
}

type C025Identity struct{ Scope, Dataset, Version, Source, Instrument, PriceUnit, TimeUnit string }
type C025Plan struct {
	Identity                              C025Identity
	FrozenAt, FirstEnd, Step, Lag, Cutoff int64
	Count, Period, Horizon                int
}
type C025Bar struct {
	Identity         C025Identity
	End, AvailableAt int64
	High, Low, Close float64
	Known            bool
}
type C025Row struct {
	End, DecisionAt, OutcomeEnd                                                int64
	WRKnown, RSIKnown, BollingerKnown, OutcomeKnown, CommonKnown               bool
	WilliamsR, RSI, ForwardReturn                                              float64
	WRZone, RSIZone, BollingerZone, WRReversal, RSIReversal, BollingerReversal string
}
type C025Comparison struct {
	Up, Down, None int
	// Arithmetic means of raw subsequent close-to-close returns, by frozen category.
	// Known only for nonempty categories on the common denominator.
	UpMean, DownMean, NoneMean    float64
	UpKnown, DownKnown, NoneKnown bool
}
type C025Report struct {
	Expected, Observed, Missing, ExpectedComparisons, CommonComparisons int
	Rows                                                                []C025Row
	Williams, RSI, Bollinger                                            C025Comparison
	Status, Execution, Costs, Empirical                                 string
}

func c025Zone(v float64, lo, hi float64) string {
	if v <= lo {
		return "LOW"
	}
	if v >= hi {
		return "HIGH"
	}
	return "MID"
}
func c025Exit(p, c string) string {
	if p == "UNKNOWN" || c == "UNKNOWN" {
		return "UNKNOWN"
	}
	if p == "LOW" && c != "LOW" {
		return "UP"
	}
	if p == "HIGH" && c != "HIGH" {
		return "DOWN"
	}
	return "NONE"
}
func c025RSI(c []float64) (float64, bool) {
	// Simple frozen-window gain/loss RSI control (not recursive Wilder).
	var gain, loss big.Rat
	for i := 1; i < len(c); i++ {
		d := new(big.Rat).Sub(c025Rat(c[i]), c025Rat(c[i-1]))
		if d.Sign() > 0 {
			gain.Add(&gain, d)
		} else {
			loss.Sub(&loss, d)
		}
	}
	den := new(big.Rat).Add(&gain, &loss)
	if den.Sign() == 0 {
		return 0, false
	}
	return c025Float(new(big.Rat).Mul(new(big.Rat).Quo(&gain, den), big.NewRat(100, 1)))
}
func c025Bollinger(c []float64) (string, bool) {
	// Same-window population 2-sigma band, exact squared deviation comparison.
	var sum, squares big.Rat
	for _, v := range c {
		x := c025Rat(v)
		sum.Add(&sum, x)
		squares.Add(&squares, new(big.Rat).Mul(x, x))
	}
	n := big.NewRat(int64(len(c)), 1)
	mu := new(big.Rat).Quo(&sum, n)
	variance := new(big.Rat).Sub(new(big.Rat).Quo(&squares, n), new(big.Rat).Mul(mu, mu))
	if variance.Sign() <= 0 {
		return "UNKNOWN", false
	}
	dev := new(big.Rat).Sub(c025Rat(c[len(c)-1]), mu)
	if new(big.Rat).Mul(dev, dev).Cmp(new(big.Rat).Mul(variance, big.NewRat(4, 1))) >= 0 {
		if dev.Sign() < 0 {
			return "LOW", true
		}
		return "HIGH", true
	}
	return "MID", true
}
func C025Audit(p C025Plan, in []C025Bar) (C025Report, error) {
	bad := C025Report{Status: "INVALID", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	z := p.Identity
	if z.Scope != c025Scope || !c025Token(z.Dataset) || !c025Token(z.Version) || !c025Token(z.Source) || !c025Token(z.Instrument) || !c025Token(z.PriceUnit) || z.TimeUnit != "UTC-ms" ||
		p.Count < 1 || p.Count > c025MaxRows || p.Period < 2 || p.Period > c025MaxPeriod || p.Horizon < 1 || p.Horizon > c025MaxPeriod || p.Count > c025MaxWork/p.Period || p.Step <= 0 || p.Lag < 0 || p.Lag >= p.Step || p.FrozenAt < 0 || p.FirstEnd <= p.FrozenAt || p.Cutoff < p.FirstEnd || (p.Cutoff-p.FirstEnd)/p.Step != int64(p.Count-1) || len(in) > p.Count {
		return bad, errors.New("invalid frozen C025 plan")
	}
	rows := make([]C025Bar, p.Count)
	last := -1
	known := 0
	for _, b := range in {
		if b.Identity != z || b.End < p.FirstEnd || b.End > p.Cutoff || (b.End-p.FirstEnd)%p.Step != 0 {
			return bad, errors.New("C025 identity/grid")
		}
		i := int((b.End - p.FirstEnd) / p.Step)
		if i <= last || i >= p.Count {
			return bad, errors.New("C025 duplicate/order")
		}
		last = i
		if !b.Known {
			if b.AvailableAt != 0 || b.High != 0 || b.Low != 0 || b.Close != 0 {
				return bad, errors.New("C025 missing payload")
			}
			continue
		}
		if b.AvailableAt < b.End || b.AvailableAt > p.Cutoff || b.AvailableAt-b.End > p.Lag || !c025Valid(b.High, b.Low, b.Close) {
			return bad, errors.New("C025 price/PIT")
		}
		rows[i] = b
		known++
	}
	out := C025Report{Expected: p.Count, Observed: known, Missing: p.Count - known, Status: "UNKNOWN", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	h, l, c := make([]float64, p.Period), make([]float64, p.Period), make([]float64, p.Period)
	for i := 0; i < p.Count; i++ {
		at := p.FirstEnd + int64(i)*p.Step
		r := C025Row{End: at, WRZone: "UNKNOWN", RSIZone: "UNKNOWN", BollingerZone: "UNKNOWN", WRReversal: "UNKNOWN", RSIReversal: "UNKNOWN", BollingerReversal: "UNKNOWN"}
		if p.Lag <= p.Cutoff-at {
			r.DecisionAt = at + p.Lag
		}
		if i >= p.Period-1 && r.DecisionAt != 0 {
			all := true
			for j, b := range rows[i-p.Period+1 : i+1] {
				if !b.Known {
					all = false
					break
				}
				h[j], l[j], c[j] = b.High, b.Low, b.Close
			}
			if all {
				r.WilliamsR, r.WRKnown = c025WR(h, l, c)
				if r.WRKnown {
					r.WRZone = c025Zone(r.WilliamsR, -80, -20)
				}
				r.RSI, r.RSIKnown = c025RSI(c)
				if r.RSIKnown {
					r.RSIZone = c025Zone(r.RSI, 30, 70)
				}
				r.BollingerZone, r.BollingerKnown = c025Bollinger(c)
				if len(out.Rows) > 0 {
					prev := out.Rows[len(out.Rows)-1]
					r.WRReversal = c025Exit(prev.WRZone, r.WRZone)
					r.RSIReversal = c025Exit(prev.RSIZone, r.RSIZone)
					r.BollingerReversal = c025Exit(prev.BollingerZone, r.BollingerZone)
				}
			}
		}
		// Outcome is stored separately and cannot change the current indicator.
		if i >= p.Period && i+p.Horizon < p.Count {
			out.ExpectedComparisons++
			j := i + p.Horizon
			r.OutcomeEnd = p.FirstEnd + int64(j)*p.Step
			if rows[i].Known && rows[j].Known && r.DecisionAt != 0 && r.OutcomeEnd > r.DecisionAt {
				q := new(big.Rat).Quo(new(big.Rat).Sub(c025Rat(rows[j].Close), c025Rat(rows[i].Close)), c025Rat(rows[i].Close))
				r.ForwardReturn, r.OutcomeKnown = c025Float(q)
			}
			r.CommonKnown = r.OutcomeKnown && r.WRReversal != "UNKNOWN" && r.RSIReversal != "UNKNOWN" && r.BollingerReversal != "UNKNOWN"
			if r.CommonKnown {
				out.CommonComparisons++
			}
		}
		out.Rows = append(out.Rows, r)
	}
	for model, dst := range []*C025Comparison{&out.Williams, &out.RSI, &out.Bollinger} {
		var sums [3]big.Rat
		for _, r := range out.Rows {
			if !r.CommonKnown {
				continue
			}
			d := [3]string{r.WRReversal, r.RSIReversal, r.BollingerReversal}[model]
			j := 2
			if d == "UP" {
				j = 0
			} else if d == "DOWN" {
				j = 1
			}
			sums[j].Add(&sums[j], c025Rat(r.ForwardReturn))
			switch j {
			case 0:
				dst.Up++
			case 1:
				dst.Down++
			case 2:
				dst.None++
			}
		}
		for j, n := range []int{dst.Up, dst.Down, dst.None} {
			if n == 0 {
				continue
			}
			v, ok := c025Float(new(big.Rat).Quo(&sums[j], big.NewRat(int64(n), 1)))
			switch j {
			case 0:
				dst.UpMean, dst.UpKnown = v, ok
			case 1:
				dst.DownMean, dst.DownKnown = v, ok
			case 2:
				dst.NoneMean, dst.NoneKnown = v, ok
			}
		}
	}
	if out.ExpectedComparisons > 0 && out.CommonComparisons == out.ExpectedComparisons {
		out.Status = "SYNTHETIC_COMPARISON_ONLY"
	}
	return out, nil
}
