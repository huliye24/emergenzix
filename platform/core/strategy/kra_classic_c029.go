package strategy

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	T900x344C029MaxBars   = 100000
	T900x344C029MaxWindow = 1000
	T900x344C029MaxWork   = 5000000
)

// T900x344Candlestick is the legacy geometry-only candle. Its Timestamp is
// the pivot bar time, NOT the time at which a symmetric swing is confirmed.
// It is not a caller-authorized backtest or signal.
type T900x344Candlestick struct {
	Timestamp                      time.Time
	Open, High, Low, Close, Volume float64
}

func t900x344Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func t900x344ID(x string) bool {
	return len(x) > 0 && len(x) <= 128 && utf8.ValidString(x) && strings.TrimSpace(x) == x && strings.IndexFunc(x, unicode.IsControl) < 0
}
func t900x344WindowOK(n, w int) bool {
	return n >= 0 && n <= T900x344C029MaxBars && w >= 1 && w <= T900x344C029MaxWindow && n <= T900x344C029MaxWork/(2*w+1)
}

// T900x344SwingHighLow retains the legacy geometric diagnostic. Both sides
// MUST contain n observations. No incomplete-tail exception or implied
// historical action: use T900x344ConfirmSwings for point-in-time levels and
// explicit availability. Invalid input fails closed as nil, nil.
func T900x344SwingHighLow(bars []T900x344Candlestick, n int) (highs, lows []T900x344Candlestick) {
	if !t900x344WindowOK(len(bars), n) || len(bars) <= 2*n {
		return nil, nil
	}
	for i, b := range bars {
		if b.Timestamp.IsZero() || (i > 0 && !b.Timestamp.After(bars[i-1].Timestamp)) ||
			!t900x344Finite(b.High) || !t900x344Finite(b.Low) || !t900x344Finite(b.Open) ||
			!t900x344Finite(b.Close) || !t900x344Finite(b.Volume) || b.Low <= 0 || b.High < b.Low ||
			b.Open < b.Low || b.Open > b.High || b.Close < b.Low || b.Close > b.High || b.Volume < 0 {
			return nil, nil
		}
	}
	for i := n; i < len(bars)-n; i++ {
		h, l := true, true
		for j := i - n; j <= i+n; j++ {
			if j == i {
				continue
			}
			if bars[j].High >= bars[i].High {
				h = false
			}
			if bars[j].Low <= bars[i].Low {
				l = false
			}
		}
		if h {
			highs = append(highs, bars[i])
		}
		if l {
			lows = append(lows, bars[i])
		}
	}
	return
}

// T900x344C029Config freezes a regular closed-bar grid, observation cutoff,
// symmetric window and research metadata before evaluation. UTC Unix millis,
// one declared price unit, strictly synthetic in-memory research only. A
// source/registry duplicate audit and E0/holdout verification remain external
// prerequisites for any empirical interpretation.
type T900x344C029Config struct {
	SourceID, DatasetVersion, Market, PriceUnit, TimeUnit, Scope string
	FrozenAt, FirstClose, StepMillis, Cutoff                     int64
	ExpectedBars, Window                                         int
}
type T900x344C029Bar struct {
	SourceID, DatasetVersion, Market, PriceUnit, TimeUnit, Scope string
	CloseAt, AvailableAt                                         int64
	Known                                                        bool
	High, Low                                                    float64
}
type T900x344C029Level struct {
	Known                bool
	Price                float64
	PivotAt, ConfirmedAt int64
}
type T900x344C029Row struct {
	CloseAt, DecisionAt                  int64
	Status                               string
	Evaluated, NewResistance, NewSupport bool
	Resistance, Support                  T900x344C029Level
}
type T900x344C029Report struct {
	Config                                                     T900x344C029Config
	Status, CostStatus, PerformanceStatus                      string
	ExpectedBars, InputBars, ValidBars, UnknownBars            int
	ExpectedCandidates, EvaluatedCandidates, UnknownCandidates int
	Rows                                                       []T900x344C029Row
	TradingPermitted                                           bool
}

// T900x344ConfirmSwings generates strictly historical, point-in-time support
// and resistance anchors from confirmed symmetric windows. At row i only a
// pivot at i-Window can be confirmed, and only if all 2*Window+1 bars are
// known/available. The level is first emitted at the rightmost bar's
// AvailableAt, never retroactively at the pivot. Past rows remain immutable
// if a later prefix is appended. Ties are not swings. Missing/late rows are
// never filled or used, and preserve missing denominators. This is a modern
// offline geometry proxy; not actual fills, trading returns, or claim of alpha.
// Fees, funding and slippage are not evaluated because no position is taken.
func T900x344ConfirmSwings(c T900x344C029Config, bars []T900x344C029Bar) (T900x344C029Report, error) {
	var zero T900x344C029Report
	if c.Scope != "SYNTHETIC_ENGINEERING" || c.TimeUnit != "UTC_UNIX_MS" || !t900x344ID(c.SourceID) || !t900x344ID(c.DatasetVersion) || !t900x344ID(c.Market) || (c.PriceUnit != "USD" && c.PriceUnit != "USDT" && c.PriceUnit != "USDC") ||
		!t900x344WindowOK(c.ExpectedBars, c.Window) || c.ExpectedBars < 1 || len(bars) > c.ExpectedBars ||
		c.StepMillis <= 0 || c.FirstClose <= c.StepMillis || c.FrozenAt <= 0 || c.FrozenAt > c.FirstClose-c.StepMillis || c.Cutoff < c.FrozenAt ||
		int64(c.ExpectedBars-1) > (math.MaxInt64-c.FirstClose)/c.StepMillis {
		return zero, fmt.Errorf("invalid frozen C029 grid, budget or metadata")
	}
	r := T900x344C029Report{Config: c, Status: "UNKNOWN", CostStatus: "NOT_EVALUATED_NO_TRADES", PerformanceStatus: "UNKNOWN_NO_EXECUTION", ExpectedBars: c.ExpectedBars, InputBars: len(bars), Rows: make([]T900x344C029Row, 0, len(bars))}
	if c.ExpectedBars > 2*c.Window {
		r.ExpectedCandidates = c.ExpectedBars - 2*c.Window
	}
	valid := make([]bool, len(bars))
	var lastAvailable int64
	var support, resistance T900x344C029Level
	for i, b := range bars {
		expectedClose := c.FirstClose + int64(i)*c.StepMillis
		row := T900x344C029Row{CloseAt: expectedClose, Status: "UNKNOWN"}
		if expectedClose > c.Cutoff {
			row.Status = "AFTER_CUTOFF"
			r.Rows = append(r.Rows, row)
			continue
		}
		// Ignore all payload of unseen receipts, even malformed missing markers.
		// The frozen positional slot remains missing in the as-of view.
		if b.AvailableAt > c.Cutoff {
			row.Status = "MISSING"
			r.Rows = append(r.Rows, row)
			continue
		}
		if b.CloseAt != expectedClose {
			return zero, fmt.Errorf("C029 off-grid close at row %d", i)
		}
		if !b.Known {
			// Explicit missing bar is a break in confirmation continuity.
			if b.AvailableAt != 0 || b.High != 0 || b.Low != 0 {
				return zero, fmt.Errorf("missing C029 row carries payload")
			}
			row.Status = "MISSING"
			r.Rows = append(r.Rows, row)
			continue
		}
		if b.AvailableAt < b.CloseAt || b.AvailableAt < lastAvailable {
			return zero, fmt.Errorf("C029 invalid availability at row %d", i)
		}
		lastAvailable = b.AvailableAt
		if b.SourceID != c.SourceID || b.DatasetVersion != c.DatasetVersion || b.Market != c.Market || b.PriceUnit != c.PriceUnit || b.TimeUnit != c.TimeUnit || b.Scope != c.Scope {
			return zero, fmt.Errorf("C029 row identity/unit mismatch at row %d", i)
		}
		if !t900x344Finite(b.High) || !t900x344Finite(b.Low) || b.Low <= 0 || b.High < b.Low {
			return zero, fmt.Errorf("C029 invalid high/low at row %d", i)
		}
		valid[i] = true
		r.ValidBars++
		row.DecisionAt = b.AvailableAt
		row.Status = "WAITING_FOR_WINDOW"
		if i >= 2*c.Window {
			pivot := i - c.Window
			complete := true
			for j := i - 2*c.Window; j <= i; j++ {
				if !valid[j] {
					complete = false
					break
				}
			}
			if complete {
				h, l := true, true
				for j := i - 2*c.Window; j <= i; j++ {
					if j == pivot {
						continue
					}
					if bars[j].High >= bars[pivot].High {
						h = false
					}
					if bars[j].Low <= bars[pivot].Low {
						l = false
					}
				}
				row.Evaluated, row.Status = true, "WINDOW_CONFIRMED"
				r.EvaluatedCandidates++
				if h {
					resistance = T900x344C029Level{true, bars[pivot].High, bars[pivot].CloseAt, b.AvailableAt}
					row.NewResistance = true
				}
				if l {
					support = T900x344C029Level{true, bars[pivot].Low, bars[pivot].CloseAt, b.AvailableAt}
					row.NewSupport = true
				}
			} else {
				row.Status = "UNKNOWN_WINDOW"
			}
		}
		// Existing known historical anchors stay explicit; no new anchor
		// is generated until a full valid window is observed.
		row.Resistance, row.Support = resistance, support
		r.Rows = append(r.Rows, row)
	}
	r.UnknownBars = r.ExpectedBars - r.ValidBars
	r.UnknownCandidates = r.ExpectedCandidates - r.EvaluatedCandidates
	if r.ExpectedCandidates > 0 && r.UnknownBars == 0 && r.UnknownCandidates == 0 {
		r.Status = "COMPLETE_SYNTHETIC_GEOMETRY"
	}
	return r, nil
}
