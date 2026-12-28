package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"math/big"
	"strconv"
	"strings"
)

const T900x325MaxBars = 100000

type T900x325C012Result struct {
	EMA, ATR, Upper, Lower                                       float64
	Signal                                                       string
	DonchianUpper, DonchianLower, BollingerUpper, BollingerLower float64
	PriorDonchianUpper, PriorDonchianLower                       float64
	DonchianBaseline, BollingerBaseline                          string
	Expected, Observed                                           int
	DecisionAt                                                   int64
	Status, Execution, Costs, Empirical                          string
}
type T900x325Plan struct {
	Instrument, Version, Source, Interval string
	Start, Step, Cutoff                   int64
	Expected                              int
}
type T900x325Sample struct {
	Bar             domain.Bar
	Version, Source string
	Available       int64
	Known           bool
}

func t900x325Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func t900x325IntervalOK(interval string, step int64) bool {
	// Canonical fixed UTC durations; no calendar-month interpretation.
	// Milliseconds are allowed for explicitly synthetic fixtures.
	for _, u := range []struct {
		suffix string
		ms     int64
	}{{"ms", 1}, {"s", 1000}, {"m", 60000}, {"h", 3600000}, {"d", 86400000}, {"w", 604800000}} {
		if strings.HasSuffix(interval, u.suffix) {
			q := strings.TrimSuffix(interval, u.suffix)
			v, e := strconv.ParseInt(q, 10, 64)
			return e == nil && v > 0 && strconv.FormatInt(v, 10) == q && v <= math.MaxInt64/u.ms && v*u.ms == step
		}
	}
	return false
}
func t900x325ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func t900x325Empty(status string) T900x325C012Result {
	return T900x325C012Result{Status: status, Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
}
func t900x325Config(a, b int, m float64) bool {
	return a > 0 && b > 0 && a <= T900x325MaxBars && b < T900x325MaxBars && m > 0 && t900x325Finite(m)
}
func t900x325ValidBar(b domain.Bar) bool {
	return t900x325Finite(b.Open) && t900x325Finite(b.High) && t900x325Finite(b.Low) && t900x325Finite(b.Close) &&
		b.Low > 0 && b.High >= b.Low && b.Open >= b.Low && b.Open <= b.High && b.Close >= b.Low && b.Close <= b.High
}
func t900x325Direction(close, upper, lower float64) string {
	if close > upper {
		return "long"
	}
	if close < lower {
		return "short"
	}
	return "flat"
}
func t900x325Rat(v float64) *big.Rat { return new(big.Rat).SetFloat64(v) }
func t900x325Float(v *big.Rat) (float64, bool) {
	x, _ := v.Float64()
	return x, t900x325Finite(x) && (x != 0 || v.Sign() == 0)
}
func t900x325Bounds(bars []domain.Bar) (hi, lo float64) {
	hi, lo = bars[0].High, bars[0].Low
	for _, b := range bars[1:] {
		hi = math.Max(hi, b.High)
		lo = math.Min(lo, b.Low)
	}
	return
}

// C012Keltner is a caller-frozen ordinal synthetic diagnostic, not a
// live signal. EMA is seeded by an SMA of its first period, ATR is
// documented arithmetic mean of the final atrPeriod true ranges, each
// including the preceding close. All bands are known at the current closed
// bar. Donchian bands of same window are descriptive; baseline breakout uses
// strictly preceding window. Bollinger population variance is over the same
// current window, multiplier 2. No model tuning, orders or return claims.
func T900x325C012Keltner(bars []domain.Bar, emaPeriod, atrPeriod int, mult float64) (T900x325C012Result, error) {
	bad := t900x325Empty("INVALID")
	if !t900x325Config(emaPeriod, atrPeriod, mult) || len(bars) > T900x325MaxBars {
		return bad, errors.New("invalid Keltner configuration or budget")
	}
	for _, b := range bars {
		if !t900x325ValidBar(b) {
			return bad, errors.New("invalid OHLC")
		}
	}
	if len(bars) < atrPeriod+1 || len(bars) < emaPeriod {
		r := t900x325Empty("UNKNOWN")
		r.Expected = len(bars)
		r.Observed = len(bars)
		return r, errors.New("insufficient Keltner history")
	}
	var seed big.Rat
	for i := 0; i < emaPeriod; i++ {
		seed.Add(&seed, t900x325Rat(bars[i].Close))
	}
	seed.Quo(&seed, big.NewRat(int64(emaPeriod), 1))
	ema, ok := t900x325Float(&seed)
	if !ok {
		return bad, errors.New("EMA seed arithmetic")
	}
	alpha := 2 / float64(emaPeriod+1)
	for i := emaPeriod; i < len(bars); i++ {
		if emaPeriod == 1 {
			ema = bars[i].Close
		} else {
			ema += (bars[i].Close - ema) * alpha
		}
		if !t900x325Finite(ema) || ema <= 0 {
			return bad, errors.New("EMA overflow")
		}
	}
	var trSum big.Rat
	// Exactly atrPeriod terms, including the boundary at len-atrPeriod.
	for i := len(bars) - atrPeriod; i < len(bars); i++ {
		hi, lo, prev := t900x325Rat(bars[i].High), t900x325Rat(bars[i].Low), t900x325Rat(bars[i-1].Close)
		tr := new(big.Rat).Sub(hi, lo)
		a := new(big.Rat).Abs(new(big.Rat).Sub(hi, prev))
		b := new(big.Rat).Abs(new(big.Rat).Sub(lo, prev))
		if a.Cmp(tr) > 0 {
			tr = a
		}
		if b.Cmp(tr) > 0 {
			tr = b
		}
		trSum.Add(&trSum, tr)
	}
	trSum.Quo(&trSum, big.NewRat(int64(atrPeriod), 1))
	atr, ok := t900x325Float(&trSum)
	if !ok {
		return bad, errors.New("ATR unrepresentable")
	}
	upperR := new(big.Rat).Mul(&trSum, t900x325Rat(mult))
	upperExact := new(big.Rat).Add(t900x325Rat(ema), upperR)
	upper, ok := t900x325Float(upperExact)
	if !ok {
		return bad, errors.New("upper Keltner band overflow")
	}
	lowerExact := new(big.Rat).Sub(t900x325Rat(ema), upperR)
	lower, ok := t900x325Float(lowerExact)
	if !ok {
		return bad, errors.New("lower Keltner band overflow")
	}
	window := bars[len(bars)-atrPeriod:]
	hi, lo := t900x325Bounds(window)
	priorHi, priorLo := t900x325Bounds(bars[len(bars)-atrPeriod-1 : len(bars)-1])
	// Exact first and second moments prevent overflow and common-offset
	// cancellation when deriving population variance. Binary64 moments have
	// bounded dyadic sizes; big.Float sqrt at fixed precision is final display.
	var sum, sq, term big.Rat
	for _, b := range window {
		x := t900x325Rat(b.Close)
		sum.Add(&sum, x)
		term.Mul(x, x)
		sq.Add(&sq, &term)
	}
	count := big.NewRat(int64(atrPeriod), 1)
	meanR := new(big.Rat).Quo(&sum, count)
	variance := new(big.Rat).Quo(&sq, count)
	term.Mul(meanR, meanR)
	variance.Sub(variance, &term)
	if variance.Sign() < 0 {
		return bad, errors.New("invalid Bollinger variance")
	}
	mean, ok := t900x325Float(meanR)
	if !ok {
		return bad, errors.New("Bollinger mean unrepresentable")
	}
	sdF := new(big.Float).SetPrec(256).SetRat(variance)
	sdF.Sqrt(sdF)
	sd, _ := sdF.Float64()
	if !t900x325Finite(sd) || (sd == 0 && variance.Sign() != 0) {
		return bad, errors.New("Bollinger scale unrepresentable")
	}
	bup, blo := mean+2*sd, mean-2*sd
	if !t900x325Finite(bup) || !t900x325Finite(blo) {
		return bad, errors.New("Bollinger band overflow")
	}
	r := t900x325Empty("OK")
	r.EMA, r.ATR, r.Upper, r.Lower = ema, atr, upper, lower
	r.DonchianUpper, r.DonchianLower = hi, lo
	r.PriorDonchianUpper, r.PriorDonchianLower = priorHi, priorLo
	r.BollingerUpper, r.BollingerLower = bup, blo
	close := bars[len(bars)-1].Close
	closeR := t900x325Rat(close)
	r.Signal = "flat"
	if closeR.Cmp(upperExact) > 0 {
		r.Signal = "long"
	} else if closeR.Cmp(lowerExact) < 0 {
		r.Signal = "short"
	}
	r.DonchianBaseline = t900x325Direction(close, priorHi, priorLo)
	// Compare the exact deviation squared to 4*variance, separately from
	// approximate display bands; no rounded band can fabricate a breakout.
	dev := new(big.Rat).Sub(closeR, meanR)
	term.Mul(dev, dev)
	r.BollingerBaseline = "flat"
	if term.Cmp(new(big.Rat).Mul(variance, big.NewRat(4, 1))) > 0 {
		if dev.Sign() > 0 {
			r.BollingerBaseline = "long"
		} else {
			r.BollingerBaseline = "short"
		}
	}
	r.Expected, r.Observed = len(bars), len(bars)
	return r, nil
}
func T900x325AuditKeltner(p T900x325Plan, in []T900x325Sample, emaPeriod, atrPeriod int, mult float64) (T900x325C012Result, error) {
	bad := t900x325Empty("INVALID")
	if !t900x325Config(emaPeriod, atrPeriod, mult) || !t900x325ID(p.Instrument) || !t900x325ID(p.Version) || !t900x325ID(p.Source) || !t900x325IntervalOK(p.Interval, p.Step) || p.Start < 0 || p.Step <= 0 || p.Start < p.Step || p.Cutoff < p.Start || p.Expected <= 0 || p.Expected > T900x325MaxBars || len(in) > p.Expected || (p.Cutoff-p.Start)/p.Step != int64(p.Expected-1) {
		return bad, errors.New("invalid frozen Keltner grid")
	}
	rows := make([]domain.Bar, p.Expected)
	prev := -1
	known := 0
	for _, s := range in {
		b := s.Bar
		if b.Instrument != p.Instrument || b.Interval != p.Interval || s.Version != p.Version || s.Source != p.Source || b.CloseTime < p.Start || b.CloseTime > p.Cutoff || (b.CloseTime-p.Start)%p.Step != 0 || b.OpenTime != b.CloseTime-p.Step {
			return bad, errors.New("invalid Keltner identity or grid")
		}
		i := int((b.CloseTime - p.Start) / p.Step)
		if i <= prev || i >= p.Expected {
			return bad, errors.New("duplicate or unordered Keltner row")
		}
		prev = i
		if !s.Known {
			if b.Open != 0 || b.High != 0 || b.Low != 0 || b.Close != 0 || s.Available != 0 {
				return bad, errors.New("unknown bar contains price payload")
			}
			continue
		}
		if !t900x325ValidBar(b) || s.Available < b.CloseTime || s.Available > p.Cutoff || s.Available-b.CloseTime >= p.Step {
			return bad, errors.New("invalid or late Keltner bar")
		}
		rows[i] = b
		known++
	}
	if known != p.Expected || known < atrPeriod+1 || known < emaPeriod {
		r := t900x325Empty("UNKNOWN")
		r.Expected = p.Expected
		r.Observed = known
		r.DecisionAt = p.Cutoff
		return r, nil
	}
	r, e := T900x325C012Keltner(rows, emaPeriod, atrPeriod, mult)
	r.DecisionAt = p.Cutoff
	return r, e
}
