package strategy

import (
	"fmt"
	"math"
	"math/big"
	"time"
)

const C014MaxRows = 100000

type T900x327Bar struct {
	Time                   time.Time
	Open, High, Low, Close float64
}
type T900x327KraClassicC014 struct {
	length int
	gap    float64
}

func T900x327NewKraClassicC014(length int, gap float64) *T900x327KraClassicC014 {
	return &T900x327KraClassicC014{length, gap}
}

// Time denotes bar-open UTC; AvailableAt is when the closed OHLC became
// observable. One fixed UTC midnight session, one explicit bar duration,
// fixed first length bars; no rolling or cross-day range. This is a
// close-confirmed diagnostic, not an order or execution claim.
type T900x327TimedBar struct {
	Bar         T900x327Bar
	AvailableAt time.Time
}
type T900x327OpeningResult struct {
	SessionOpen, Decision            time.Time
	ExpectedOpening, ObservedOpening int
	Direction                        int // +1/-1 breakout; 0 no breakout only when Defined
	Defined                          bool
	Status                           string
	RangeHigh, RangeLow              float64
	OpenGapBPS                       float64
	GapDefined                       bool
}

func c014finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func c014UTC(t time.Time) bool {
	_, off := t.Zone()
	return !t.IsZero() && off == 0 && time.Unix(0, t.UnixNano()).Equal(t)
}
func c014Midnight(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}
func c014Rat(x float64) *big.Rat { return new(big.Rat).SetFloat64(x) }
func c014Float(x *big.Rat) (float64, error) {
	v, _ := x.Float64()
	if !c014finite(v) || (v == 0 && x.Sign() != 0) {
		return 0, fmt.Errorf("unrepresentable diagnostic")
	}
	return v, nil
}
func (s *T900x327KraClassicC014) Evaluate(rows []T900x327TimedBar, slot time.Duration, decision time.Time) (T900x327OpeningResult, error) {
	const day = 24 * time.Hour
	if s == nil || s.length < 1 || s.length > C014MaxRows || !c014finite(s.gap) || s.gap < 0 || slot <= 0 || slot > day || day%slot != 0 || int64(s.length) >= int64(day/slot) || len(rows) > C014MaxRows || !c014UTC(decision) {
		return T900x327OpeningResult{}, fmt.Errorf("invalid frozen session configuration")
	}
	session := c014Midnight(decision)
	// Decision exactly at midnight belongs to the new session.
	result := T900x327OpeningResult{SessionOpen: session, Decision: decision, ExpectedOpening: s.length, Status: "UNKNOWN_MISSING_OPENING"}
	start := -1
	for i, r := range rows {
		b := r.Bar
		if !c014UTC(b.Time) || !c014UTC(r.AvailableAt) || !c014UTC(b.Time.Add(slot)) || r.AvailableAt.Before(b.Time.Add(slot)) || r.AvailableAt.After(decision) || b.Time.Sub(c014Midnight(b.Time))%slot != 0 || (i > 0 && !b.Time.After(rows[i-1].Bar.Time)) {
			return T900x327OpeningResult{}, fmt.Errorf("invalid bar or availability chronology")
		}
		for _, v := range []float64{b.Open, b.High, b.Low, b.Close} {
			if !c014finite(v) || v <= 0 {
				return T900x327OpeningResult{}, fmt.Errorf("invalid price")
			}
		}
		if b.Low > b.Open || b.Low > b.Close || b.High < b.Open || b.High < b.Close {
			return T900x327OpeningResult{}, fmt.Errorf("invalid OHLC envelope")
		}
		if !b.Time.Before(session) && start < 0 {
			start = i
		}
	}
	if start < 0 {
		return result, nil
	}
	bars := rows[start:]
	// Require every current-session slot from midnight; missing slots are
	// unknown, not implicitly reconstructed or resampled.
	for i, r := range bars {
		want := session.Add(time.Duration(i) * slot)
		if !r.Bar.Time.Equal(want) {
			result.Status = "UNKNOWN_MISSING_SLOT"
			return result, nil
		}
		if i < s.length {
			if i == 0 {
				result.RangeHigh = r.Bar.High
				result.RangeLow = r.Bar.Low
			} else {
				result.RangeHigh = math.Max(result.RangeHigh, r.Bar.High)
				result.RangeLow = math.Min(result.RangeLow, r.Bar.Low)
			}
			result.ObservedOpening++
		}
	}
	if len(bars) <= s.length {
		return result, nil
	}
	last := bars[len(bars)-1].Bar
	// Missing a later already-closed slot invalidates a stale decision.
	if !decision.Before(last.Time.Add(slot).Add(slot)) {
		result.Status = "UNKNOWN_STALE"
		return result, nil
	}
	prior := bars[len(bars)-2].Bar
	gap := new(big.Rat).Quo(new(big.Rat).Sub(c014Rat(last.Open), c014Rat(prior.Close)), c014Rat(prior.Close))
	gap.Mul(gap, big.NewRat(10000, 1))
	var err error
	result.OpenGapBPS, err = c014Float(gap)
	if err != nil {
		return T900x327OpeningResult{}, err
	}
	result.GapDefined = true
	// Compare exact float64 values without overflow/rounding in thresholds.
	closeRat := c014Rat(last.Close)
	hi, lo := c014Rat(result.RangeHigh), c014Rat(result.RangeLow)
	if closeRat.Cmp(hi) > 0 && new(big.Rat).Sub(closeRat, hi).Cmp(c014Rat(s.gap)) >= 0 {
		result.Direction = 1
	}
	if closeRat.Cmp(lo) < 0 && new(big.Rat).Sub(lo, closeRat).Cmp(c014Rat(s.gap)) >= 0 {
		result.Direction = -1
	}
	result.Defined = true
	result.Status = "DEFINED"
	return result, nil
}

// Legacy wrapper models synthetic 1-minute bars with availability at bar
// close; unknown or invalid returns false. Real timestamp/availability
// evidence is not provided by this legacy API; use Evaluate for that.
func (s *T900x327KraClassicC014) BreakoutSignal(bars []T900x327Bar) bool {
	if len(bars) == 0 || len(bars) > C014MaxRows {
		return false
	}
	rows := make([]T900x327TimedBar, len(bars))
	for i, b := range bars {
		rows[i] = T900x327TimedBar{b, b.Time.Add(time.Minute)}
	}
	r, e := s.Evaluate(rows, time.Minute, rows[len(rows)-1].AvailableAt)
	return e == nil && r.Defined && r.Direction != 0
}

// Explicit future synthetic entry/exit mark outcomes, only evaluated after
// their availability and never treated as fills. CostBPS is caller frozen
// round-trip fees/slippage/funding combined in entry-notional bps; no implied
// execution or portfolio drawdown/left-tail. Direction uses the signal,
// not a hindsight choice. Missing evidence is never an implicit zero.
type T900x327Mark struct {
	Price             float64
	Time, AvailableAt time.Time
}
type T900x327CostResult struct {
	GrossBPS, CostBPS, NetBPS float64
	Defined                   bool
}

func T900x327HypotheticalCost(signal T900x327OpeningResult, entry, exit T900x327Mark, costBPS float64, cutoff time.Time) (T900x327CostResult, error) {
	if !signal.Defined || signal.Direction == 0 {
		return T900x327CostResult{}, nil
	}
	if signal.Direction != 1 && signal.Direction != -1 || !c014UTC(signal.Decision) || !c014UTC(cutoff) || !c014finite(costBPS) || costBPS < 0 {
		return T900x327CostResult{}, fmt.Errorf("invalid diagnostic cost or direction")
	}
	for _, m := range []T900x327Mark{entry, exit} {
		if !c014finite(m.Price) || m.Price <= 0 || !c014UTC(m.Time) || !c014UTC(m.AvailableAt) || m.AvailableAt.Before(m.Time) || m.AvailableAt.After(cutoff) {
			return T900x327CostResult{}, fmt.Errorf("invalid mark evidence")
		}
	}
	if !entry.Time.After(signal.Decision) || !exit.Time.After(entry.Time) || exit.Time.Before(entry.AvailableAt) {
		return T900x327CostResult{}, fmt.Errorf("non-causal mark ordering")
	}
	q := new(big.Rat).Quo(new(big.Rat).Sub(c014Rat(exit.Price), c014Rat(entry.Price)), c014Rat(entry.Price))
	q.Mul(q, big.NewRat(int64(10000*signal.Direction), 1))
	gross, e := c014Float(q)
	if e != nil {
		return T900x327CostResult{}, e
	}
	net, e := c014Float(new(big.Rat).Sub(q, c014Rat(costBPS)))
	if e != nil {
		return T900x327CostResult{}, e
	}
	return T900x327CostResult{gross, costBPS, net, true}, nil
}
