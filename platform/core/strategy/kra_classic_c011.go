package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"strconv"
	"strings"
)

const T900x323MaxBars = 100000

type T900x323K011 struct{ Fast, Slow, Signal int }
type T900x323MACDReport struct {
	Expected, Observed                           int
	FastEMA, SlowEMA, MACD, SignalEMA, Histogram float64
	Trend, EMABaseline                           int
	Status, Execution, Costs, Empirical          string
	DecisionAt                                   int64
}
type T900x323Plan struct {
	Instrument, Version, Source, Interval string
	Start, Step, Cutoff                   int64
	Expected                              int
}
type T900x323Sample struct {
	Bar             domain.Bar
	Version, Source string
	Available       int64
	Known           bool
}

func t900x323Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func t900x323IntervalOK(interval string, step int64) bool {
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
func t900x323ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func t900x323Valid(k *T900x323K011) bool {
	return k != nil && k.Fast > 0 && k.Fast < k.Slow && k.Slow <= T900x323MaxBars && k.Signal > 0 && k.Signal <= T900x323MaxBars && k.Slow+k.Signal-1 <= T900x323MaxBars
}
func t900x323Empty(status string) T900x323MACDReport {
	return T900x323MACDReport{Status: status, Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
}
func t900x323Direction(x float64) int {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}
func t900x323Advance(mean, x float64, p int) (float64, bool) {
	if p == 1 {
		return x, t900x323Finite(x)
	}
	// First-value seeded EWMA. Difference form preserves a constant path.
	delta := x - mean
	next := mean + delta*(2/float64(p+1))
	return next, t900x323Finite(delta) && t900x323Finite(next)
}

// T900x323MACD calculates an ordinal frozen synthetic indicator. Both price
// EMAs are first-close seeded and considered warmed after Slow samples.
// Signal EMA is seeded by the first warmed MACD and requires Signal samples.
// Confirming direction is sign(MACD - signal); sign(MACD) is the separate
// fast-vs-slow EMA baseline. Exact equality is neutral, not a reversal.
// No order or actual profitability claim; this ordinal API has no PIT metadata.
func T900x323MACD(k *T900x323K011, bars []domain.Bar) (T900x323MACDReport, error) {
	bad := t900x323Empty("INVALID")
	if !t900x323Valid(k) || len(bars) > T900x323MaxBars {
		return bad, errors.New("invalid MACD config or budget")
	}
	for _, b := range bars {
		if !t900x323Finite(b.Close) || b.Close <= 0 {
			return bad, errors.New("invalid close")
		}
	}
	r := t900x323Empty("UNKNOWN")
	r.Expected = len(bars)
	r.Observed = len(bars)
	if len(bars) < k.Slow+k.Signal-1 {
		return r, nil
	}
	fast, slow, sig := bars[0].Close, bars[0].Close, 0.
	for i, b := range bars {
		if i > 0 {
			var ok bool
			fast, ok = t900x323Advance(fast, b.Close, k.Fast)
			if !ok || fast <= 0 {
				return bad, errors.New("fast EMA overflow")
			}
			slow, ok = t900x323Advance(slow, b.Close, k.Slow)
			if !ok || slow <= 0 {
				return bad, errors.New("slow EMA overflow")
			}
		}
		if i >= k.Slow-1 {
			d := fast - slow
			if !t900x323Finite(d) {
				return bad, errors.New("MACD overflow")
			}
			if i == k.Slow-1 {
				sig = d
			} else {
				var ok bool
				sig, ok = t900x323Advance(sig, d, k.Signal)
				if !ok {
					return bad, errors.New("signal EMA overflow")
				}
			}
		}
	}
	d := fast - slow
	h := d - sig
	if !t900x323Finite(d) || !t900x323Finite(h) {
		return bad, errors.New("MACD arithmetic overflow")
	}
	r.FastEMA, r.SlowEMA, r.MACD, r.SignalEMA, r.Histogram = fast, slow, d, sig, h
	r.Trend = t900x323Direction(h)
	r.EMABaseline = t900x323Direction(d)
	r.Status = "OK"
	return r, nil
}

// T900x323AuditMACD binds the ordinal diagnostic to a caller-supplied full
// frozen closed-bar grid in UTC milliseconds. Each observed price must identify
// instrument, interval, source and version, and availability in its own slot,
// before the decision cutoff. Missing grid rows remain UNKNOWN (no forward fill).
func T900x323AuditMACD(k *T900x323K011, p T900x323Plan, in []T900x323Sample) (T900x323MACDReport, error) {
	bad := t900x323Empty("INVALID")
	if !t900x323Valid(k) || !t900x323ID(p.Instrument) || !t900x323ID(p.Version) || !t900x323ID(p.Source) || !t900x323IntervalOK(p.Interval, p.Step) || p.Start < 0 || p.Step <= 0 || p.Start < p.Step || p.Cutoff < p.Start || p.Expected <= 0 || p.Expected > T900x323MaxBars || len(in) > p.Expected || (p.Cutoff-p.Start)/p.Step != int64(p.Expected-1) {
		return bad, errors.New("invalid frozen MACD grid")
	}
	bars := make([]domain.Bar, p.Expected)
	prev := -1
	known := 0
	decision := p.Cutoff
	for _, s := range in {
		b := s.Bar
		if b.Instrument != p.Instrument || b.Interval != p.Interval || s.Version != p.Version || s.Source != p.Source || b.CloseTime < p.Start || b.CloseTime > p.Cutoff || (b.CloseTime-p.Start)%p.Step != 0 || b.OpenTime != b.CloseTime-p.Step {
			return bad, errors.New("MACD source or time grid mismatch")
		}
		i := int((b.CloseTime - p.Start) / p.Step)
		if i <= prev || i >= p.Expected {
			return bad, errors.New("duplicate or unordered MACD bar")
		}
		prev = i
		if !s.Known {
			if b.Close != 0 || s.Available != 0 {
				return bad, errors.New("unknown close contains payload")
			}
			continue
		}
		if !t900x323Finite(b.Close) || b.Close <= 0 || s.Available < b.CloseTime || s.Available > p.Cutoff || s.Available-b.CloseTime >= p.Step {
			return bad, errors.New("invalid or late MACD close")
		}
		bars[i] = b
		known++
	}
	if known != p.Expected {
		r := t900x323Empty("UNKNOWN")
		r.Expected = p.Expected
		r.Observed = known
		r.DecisionAt = decision
		return r, nil
	}
	r, e := T900x323MACD(k, bars)
	r.DecisionAt = decision
	return r, e
}

// Positions preserves the legacy tuple; false includes neutral and undefined.
// Synthetic users needing status, direction, baseline and PIT should use AuditMACD.
func (k *T900x323K011) Positions(bars []domain.Bar) (fastEMA, signalEMA float64, trend bool) {
	r, e := T900x323MACD(k, bars)
	if e != nil || r.Status != "OK" {
		return 0, 0, false
	}
	return r.FastEMA, r.SignalEMA, r.Trend > 0
}
