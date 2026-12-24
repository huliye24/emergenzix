package state64

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

var BitNames = [...]string{
	"1d_trend", "4h_trend", "momentum", "volume", "taker_buy", "volatility",
}

// State64 is the six-bit market feature snapshot used by Kairos/Emergenzix.
// It is descriptive, not an entry signal and not a prediction.
type State64 struct {
	State         int     `json:"state"`
	Label         string  `json:"label"`
	Bits          [6]int  `json:"bits"`
	Trend1D       string  `json:"trend_1d"`
	Trend4H       string  `json:"trend_4h"`
	ATR14         float64 `json:"atr14"`
	Last4HCloseMs int64   `json:"last_4h_close_ms"`
	Last1DCloseMs int64   `json:"last_1d_close_ms"`
	H4Bars        int     `json:"h4_bars"`
	D1Bars        int     `json:"d1_bars"`
}

// Side returns the consensus direction implied by the two trend bits.
func (s State64) Side() domain.Side {
	if s.Trend1D == "up" && s.Trend4H == "up" {
		return domain.Long
	}
	if s.Trend1D == "down" && s.Trend4H == "down" {
		return domain.Short
	}
	return domain.Flat
}

func median(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	x := append([]float64(nil), vals...)
	sort.Float64s(x)
	n := len(x)
	if n%2 == 1 {
		return x[n/2]
	}
	return (x[n/2-1] + x[n/2]) / 2
}

func ema(vals []float64, period int) []float64 {
	if len(vals) == 0 || period <= 0 {
		return nil
	}
	k := 2.0 / float64(period+1)
	e := vals[0]
	out := make([]float64, 0, len(vals))
	for _, v := range vals {
		e = v*k + e*(1-k)
		out = append(out, e)
	}
	return out
}

func trendSeries(closes []float64) []string {
	if len(closes) < 220 {
		return make([]string, len(closes))
	}
	e := ema(closes, 200)
	out := make([]string, len(closes))
	for i := range closes {
		if i < 220 || e[i-20] == 0 {
			out[i] = "unknown"
			continue
		}
		slope := (e[i] - e[i-20]) / e[i-20] * 100
		switch {
		case slope > 0.5:
			out[i] = "up"
		case slope < -0.5:
			out[i] = "down"
		default:
			out[i] = "range"
		}
	}
	return out
}

func atrSeries(bars []domain.Bar) []float64 {
	out := make([]float64, len(bars))
	var trs [14]float64
	next, count := 0, 0
	prev := 0.0
	for i, b := range bars {
		tr := b.High - b.Low
		if i > 0 {
			tr = math.Max(tr, math.Max(math.Abs(b.High-prev), math.Abs(b.Low-prev)))
		}
		trs[next] = tr
		next++
		if next == len(trs) {
			next = 0
		}
		if count < len(trs) {
			count++
		}
		sum := 0.0
		// Preserve the exact oldest-to-newest order, including warm-up.
		if count < len(trs) {
			for _, v := range trs[:count] {
				sum += v
			}
		} else {
			for _, v := range trs[next:] {
				sum += v
			}
			for _, v := range trs[:next] {
				sum += v
			}
		}
		out[i] = sum / float64(count)
		prev = b.Close
	}
	return out
}

func closedSorted(in []domain.Bar, asOfMs int64) []domain.Bar {
	out := make([]domain.Bar, 0, len(in))
	for _, b := range in {
		if b.CloseTime <= asOfMs {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CloseTime < out[j].CloseTime })
	return out
}

// Compute calculates State64 using only bars closed at or before asOfMs.
// The caller should pass the observation timestamp; future bars are ignored
// and fail-closed behavior applies when history is insufficient.
func Compute(h4, d1 []domain.Bar, asOfMs int64) (State64, error) {
	if asOfMs <= 0 {
		return State64{}, fmt.Errorf("asOfMs must be > 0")
	}
	h4 = closedSorted(h4, asOfMs)
	d1 = closedSorted(d1, asOfMs)
	if len(h4) < 220 || len(d1) < 220 {
		return State64{}, fmt.Errorf("insufficient closed bars: h4=%d d1=%d need 220", len(h4), len(d1))
	}
	c4 := make([]float64, len(h4))
	c1 := make([]float64, len(d1))
	for i, b := range h4 {
		c4[i] = b.Close
	}
	for i, b := range d1 {
		c1[i] = b.Close
	}
	tr4, tr1 := trendSeries(c4), trendSeries(c1)
	last4, last1 := len(h4)-1, len(d1)-1
	vols := make([]float64, last4)
	for i := 0; i < last4; i++ {
		vols[i] = h4[i].Volume
	}
	volHigh := last4 >= 20 && h4[last4].Volume > median(vols[last4-20:last4])
	taker := h4[last4].QuoteVolume > 0 &&
		h4[last4].TakerBuyQuote/h4[last4].QuoteVolume > 0.5
	atrs := atrSeries(h4)
	atrHigh := last4 >= 20 && atrs[last4] > median(atrs[last4-20:last4])
	bits := [6]int{}
	if tr1[last1] == "up" {
		bits[0] = 1
	}
	if tr4[last4] == "up" {
		bits[1] = 1
	}
	if last4 > 0 && h4[last4].Close > h4[last4-1].Close {
		bits[2] = 1
	}
	if volHigh {
		bits[3] = 1
	}
	if taker {
		bits[4] = 1
	}
	if atrHigh {
		bits[5] = 1
	}
	var sb strings.Builder
	for _, b := range bits {
		sb.WriteString(strconv.Itoa(b))
	}
	label := sb.String()
	state, err := strconv.ParseInt(label, 2, 32)
	if err != nil {
		return State64{}, err
	}
	return State64{
		State: int(state), Label: label, Bits: bits,
		Trend1D: tr1[last1], Trend4H: tr4[last4], ATR14: atrs[last4],
		Last4HCloseMs: h4[last4].CloseTime, Last1DCloseMs: d1[last1].CloseTime,
		H4Bars: len(h4), D1Bars: len(d1),
	}, nil
}
