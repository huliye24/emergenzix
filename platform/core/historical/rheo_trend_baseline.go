package historical

import (
	"errors"
	"math"
	"math/big"
	"time"
)

// RHEODailyBar is caller-provided spot research data. Day identifies a UTC
// daily open; AvailableAt is the first availability of the completed bar.
// Open is used only as a replay execution/mark assumption, never a predictor.
type RHEODailyBar struct {
	Day, AvailableAt           time.Time
	BaseAsset                  string // caller-supplied provenance metadata; not source authentication.
	Open, Close                float64
	QuoteVolume, TakerBuyQuote float64
	FlowKnown                  bool
}

type RHEOBaselineMode string

const (
	RHEOCash      RHEOBaselineMode = "cash"
	RHEOHold      RHEOBaselineMode = "hold"
	RHEOTrend90   RHEOBaselineMode = "trend90"
	RHEODualTrend RHEOBaselineMode = "dual90_30"
	RHEODualFlow  RHEOBaselineMode = "dual90_30_flow7"
)

const rheoDay = 24 * time.Hour

type RHEODecision struct {
	AsOf, SignalDay    time.Time
	Known              bool
	Reason             string
	Weight             float64 // 0 or 1; unknown decisions abstain.
	Return90, Return30 float64 // log returns, not simple returns
	Flow7              float64 // rounded diagnostic; FlowSign is the exact decision sign.
	FlowSign           int
	FlowKnown          bool
}

func rheoFinite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func rheoPrice(x float64) bool  { return rheoFinite(x) && x > 0 }
func rheoUTC(t time.Time) bool {
	if t.IsZero() || t.Location() != time.UTC {
		return false
	}
	s := t.Unix()
	return time.Unix(s, int64(t.Nanosecond())).UTC().Equal(t) &&
		(t.Before(time.Unix(0, 0).UTC()) == (s < 0))
}
func rheoGrid(t time.Time) bool {
	return rheoUTC(t) && t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0
}
func rheoShift(t time.Time, d time.Duration) (time.Time, bool) {
	x := t.Add(d)
	return x, rheoGrid(x) && x.Sub(t) == d &&
		((d > 0 && x.After(t)) || (d < 0 && x.Before(t)) || (d == 0 && x.Equal(t)))
}
func rheoMode(m RHEOBaselineMode) bool {
	switch m {
	case RHEOCash, RHEOHold, RHEOTrend90, RHEODualTrend, RHEODualFlow:
		return true
	}
	return false
}

func rheoIndex(bars []RHEODailyBar, cutoff time.Time, inclusive bool) (map[int64]RHEODailyBar, error) {
	m := make(map[int64]RHEODailyBar)
	for _, b := range bars {
		// Future bars are irrelevant, including their numeric contents.
		if b.Day.After(cutoff) || (!inclusive && b.Day.Equal(cutoff)) {
			continue
		}
		if !rheoGrid(b.Day) || b.BaseAsset != "BTC" {
			return nil, errors.New("invalid daily grid or BTC metadata")
		}
		k := b.Day.Unix()
		if _, ok := m[k]; ok {
			return nil, errors.New("duplicate daily bar")
		}
		m[k] = b
	}
	return m, nil
}

// RHEOTrendAt uses at most the day t-2 close at decision open t. This leaves
// one complete day between the signal bar closing and assumed execution.
// Missing or late observations yield an explicit unknown flat decision.
func RHEOTrendAt(bars []RHEODailyBar, asOf time.Time, mode RHEOBaselineMode) (RHEODecision, error) {
	if !rheoGrid(asOf) || !rheoMode(mode) {
		return RHEODecision{}, errors.New("invalid decision time or mode")
	}
	signal, ok := rheoShift(asOf, -2*rheoDay)
	if !ok {
		return RHEODecision{}, errors.New("unrepresentable signal day")
	}
	m, err := rheoIndex(bars, signal, true)
	if err != nil {
		return RHEODecision{}, err
	}
	return rheoDecide(m, asOf.UTC(), mode), nil
}

func rheoDecide(m map[int64]RHEODailyBar, asOf time.Time, mode RHEOBaselineMode) RHEODecision {
	signal, ok := rheoShift(asOf, -2*rheoDay)
	d := RHEODecision{AsOf: asOf, SignalDay: signal, Reason: "unknown"}
	if !ok {
		d.Reason = "invalid_signal_day"
		return d
	}
	if mode == RHEOCash {
		d.Known = true
		d.Reason = "cash"
		return d
	}
	if mode == RHEOHold {
		d.Known = true
		d.Weight = 1
		d.Reason = "hold"
		return d
	}
	// Do not skip a gap by selecting an earlier available bar. Validate all
	// 91 closes, so a rolling-period input with a gap is never called complete.
	for i := 90; i >= 0; i-- {
		t, ok := rheoShift(d.SignalDay, -time.Duration(i)*rheoDay)
		if !ok {
			d.Reason = "invalid_history_day"
			return d
		}
		b, ok := m[t.Unix()]
		if !ok {
			d.Reason = "missing_history"
			return d
		}
		closed, valid := rheoShift(b.Day, rheoDay)
		if !valid || !rheoUTC(b.AvailableAt) || b.AvailableAt.Before(closed) || b.AvailableAt.After(asOf) {
			d.Reason = "time_unavailable"
			return d
		}
		if !rheoPrice(b.Close) {
			d.Reason = "invalid_close"
			return d
		}
	}
	c := m[d.SignalDay.Unix()].Close
	p90 := m[d.SignalDay.Add(-90*rheoDay).Unix()].Close
	p30 := m[d.SignalDay.Add(-30*rheoDay).Unix()].Close
	// log returns avoid overflow in the ratio of finite prices.
	d.Return90 = math.Log(c) - math.Log(p90)
	d.Return30 = math.Log(c) - math.Log(p30)
	if !rheoFinite(d.Return90) || !rheoFinite(d.Return30) {
		d.Reason = "invalid_return"
		return d
	}
	flowPositive := false
	if mode == RHEODualFlow {
		// Seven exact binary64 rational observations preserve the sign
		// even when the displayed ratio rounds to zero or sums overflow.
		var quote, signed big.Rat
		for i := 0; i < 7; i++ {
			b := m[d.SignalDay.Add(-time.Duration(i)*rheoDay).Unix()]
			if !b.FlowKnown || !rheoFinite(b.QuoteVolume) || !rheoFinite(b.TakerBuyQuote) ||
				b.QuoteVolume < 0 || b.TakerBuyQuote < 0 || b.TakerBuyQuote > b.QuoteVolume {
				d.Reason = "flow_unavailable"
				return d
			}
			q := new(big.Rat).SetFloat64(b.QuoteVolume)
			buy := new(big.Rat).SetFloat64(b.TakerBuyQuote)
			quote.Add(&quote, q)
			net := new(big.Rat).Sub(new(big.Rat).Mul(buy, big.NewRat(2, 1)), q)
			signed.Add(&signed, net)
		}
		if quote.Sign() == 0 {
			d.Reason = "zero_flow_denominator"
			return d
		}
		d.FlowSign = signed.Sign()
		flowPositive = d.FlowSign > 0
		d.Flow7, _ = new(big.Rat).Quo(&signed, &quote).Float64()
		if !rheoFinite(d.Flow7) || d.Flow7 < -1 || d.Flow7 > 1 {
			d.Reason = "invalid_flow"
			return d
		}
		d.FlowKnown = true
	}
	d.Known = true
	// Equality is flat even for extreme finite prices whose log rounds
	// to the same value. Use exact positive-price ordering for the sign.
	long := c > p90
	if mode != RHEOTrend90 {
		long = long && c > p30
	}
	if mode == RHEODualFlow {
		long = long && flowPositive
	}
	d.Reason = "flat"
	if long {
		d.Weight = 1
		d.Reason = "trend_long"
	}
	return d
}

type RHEOReplayStep struct {
	Day                                       time.Time
	Decision                                  RHEODecision
	MarketReturn, CostRate, NetReturn, Equity float64
}

type RHEOReplayResult struct {
	Mode                                                   RHEOBaselineMode
	Start, End                                             time.Time
	Complete                                               bool // false if any decision was unknown; not an acceptance flag.
	Days, UnknownDays, PositionChanges, ExposedDays        int
	Equity, NetReturn, MaxDrawdown, CAGR, Exposure, Sharpe float64
	SharpeKnown                                            bool
	Steps                                                  []RHEOReplayStep
}

// RHEOReplaySpot implements an explicit research-only friction model:
// a unit starting equity, long/flat fractional allocation, open-to-open
// marking with a proportional charge on every change including final exit.
// No funding, cash yield, intra-day drawdown, order fill model or execution API.
func RHEOReplaySpot(bars []RHEODailyBar, start, end time.Time, mode RHEOBaselineMode, fee float64) (RHEOReplayResult, error) {
	if !rheoGrid(start) || !rheoGrid(end) || !end.After(start) || !rheoMode(mode) ||
		!rheoFinite(fee) || fee < 0 || fee >= 1 {
		return RHEOReplayResult{}, errors.New("invalid replay config")
	}
	start, end = start.UTC(), end.UTC()
	m, err := rheoIndex(bars, end, true)
	if err != nil {
		return RHEOReplayResult{}, err
	}
	// Require every execution/mark open, including the final boundary.
	for t := start; ; {
		b, ok := m[t.Unix()]
		if !ok || !rheoPrice(b.Open) {
			return RHEOReplayResult{}, errors.New("missing or invalid execution open")
		}
		if t.Equal(end) {
			break
		}
		next, valid := rheoShift(t, rheoDay)
		if !valid || next.After(end) {
			return RHEOReplayResult{}, errors.New("invalid execution progression")
		}
		t = next
	}
	r := RHEOReplayResult{Mode: mode, Start: start, End: end, Complete: true, Equity: 1}
	peak, prev, mean, m2 := 1.0, 0.0, 0.0, 0.0
	for t := start; t.Before(end); t = t.Add(rheoDay) {
		d := rheoDecide(m, t, mode)
		if !d.Known {
			r.UnknownDays++
			r.Complete = false
			d.Weight = 0
		}
		change := math.Abs(d.Weight - prev)
		cost := fee * change
		if change > 0 {
			r.PositionChanges++
		}
		if d.Weight > 0 {
			r.ExposedDays++
		}
		px, next := m[t.Unix()].Open, m[t.Add(rheoDay).Unix()].Open
		ratio := next / px
		market := ratio - 1
		if !rheoPrice(ratio) {
			return RHEOReplayResult{}, errors.New("non-finite or exhausted market ratio")
		}
		// Account for cost before marking next open (important when price rises).
		before := r.Equity * (1 - cost)
		if !rheoPrice(before) {
			return RHEOReplayResult{}, errors.New("equity overflow or underflow")
		}
		r.MaxDrawdown = math.Max(r.MaxDrawdown, 1-before/peak)
		// Retain the original price ratio on exposed days. Subtracting
		// and adding one can lose significant digits on a large decline.
		factor := 1 - cost
		if d.Weight > 0 {
			factor *= ratio
		}
		nextEquity := r.Equity * factor
		if !rheoPrice(nextEquity) || !rheoPrice(factor) {
			return RHEOReplayResult{}, errors.New("invalid equity")
		}
		peak = math.Max(peak, nextEquity)
		r.MaxDrawdown = math.Max(r.MaxDrawdown, 1-nextEquity/peak)
		// Final exit at the last known open; account for it in the final step.
		if t.Add(rheoDay).Equal(end) && d.Weight > 0 {
			r.PositionChanges++
			nextEquity *= 1 - fee
			factor *= 1 - fee
			cost = 1 - (1-cost)*(1-fee)
			r.MaxDrawdown = math.Max(r.MaxDrawdown, 1-nextEquity/peak)
			if !rheoPrice(nextEquity) || !rheoPrice(factor) {
				return RHEOReplayResult{}, errors.New("invalid final equity")
			}
		}
		net := factor - 1
		r.Days++
		delta := net - mean
		mean += delta / float64(r.Days)
		m2 += delta * (net - mean)
		if !rheoFinite(mean) || !rheoFinite(m2) {
			return RHEOReplayResult{}, errors.New("invalid return moment")
		}
		r.Equity = nextEquity
		r.Steps = append(r.Steps, RHEOReplayStep{Day: t, Decision: d, MarketReturn: market, CostRate: cost, NetReturn: net, Equity: r.Equity})
		prev = d.Weight
	}
	r.NetReturn = r.Equity - 1
	r.CAGR = math.Expm1(math.Log(r.Equity) * 365 / float64(r.Days))
	r.Exposure = float64(r.ExposedDays) / float64(r.Days)
	if !rheoFinite(r.CAGR) {
		return RHEOReplayResult{}, errors.New("invalid annualized return")
	}
	if r.Days > 1 && m2 > 0 {
		r.Sharpe = mean / math.Sqrt(m2/float64(r.Days-1)) * math.Sqrt(365)
		if !rheoFinite(r.Sharpe) {
			return RHEOReplayResult{}, errors.New("invalid sharpe")
		}
		r.SharpeKnown = true
	}
	return r, nil
}
