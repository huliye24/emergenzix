package historical

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"github.com/huliye24/emergenzix/platform/core/feature/state64"
	"math"
)

type HistDecision struct {
	At         int64
	State      string
	Consensus  int
	Horizon    int
	ForwardBps int64
}
type HistArmResult struct {
	Policy     int
	Run        Result
	Reconciled bool
}

// Policies 0..4 select only the stop multiple. Risk authority never changes.
func HistEngineBridge(symbol, version string, h, d []domain.Bar, policy int) (HistArmResult, error) {
	var a HistArmResult
	if version != "state64/v1-warm221" || (symbol != "BTCUSDT" && symbol != "ETHUSDT") || policy < 0 || policy > 4 {
		return a, fmt.Errorf("unsupported arm")
	}
	if len(h) != 263 || len(d) != 310 {
		return a, fmt.Errorf("missing preheat")
	}
	for k, bars := range [][]domain.Bar{h, d} {
		step := []int64{14400000, 86400000}[k]
		for i, x := range bars {
			if x.Instrument != symbol || x.Interval != []string{"4h", "1d"}[k] || x.CloseTime != x.OpenTime+step-1 || x.Low <= 0 || x.High < math.Max(x.Open, x.Close) || x.Low > math.Min(x.Open, x.Close) || !(x.Volume >= 0 && x.QuoteVolume >= x.TakerBuyQuote && x.TakerBuyQuote >= 0) || i > 0 && bars[i-1].CloseTime+1 != x.OpenTime {
				return a, fmt.Errorf("bar alignment")
			}
		}
	}
	if h[262].CloseTime != d[309].CloseTime {
		return a, fmt.Errorf("calendar")
	}
	cfg := DefaultConfig()
	cfg.ATRStop = 1.5 + float64(policy)/2
	r, e := Run(symbol, h, d, cfg)
	if e != nil {
		return a, e
	}
	// Independently reconstruct the closed ledger from fills, including both fees.
	balance := cfg.InitialCapital
	for _, t := range r.TradesList {
		if t.EntryMs < h[220].CloseTime || t.ExitMs < t.EntryMs || t.ExitMs > h[262].CloseTime || t.Qty <= 0 || t.Side*t.Side != 1 {
			return a, fmt.Errorf("invalid fill")
		}
		balance += t.Qty * (float64(t.Side)*(t.Exit-t.Entry) - cfg.FeeRate*(t.Exit+t.Entry))
	}
	a = HistArmResult{policy, r, r.EquityPoints > 0 && r.Trades == len(r.TradesList) && r.OpenRiskUSDT == 0 && math.Abs(balance-r.FinalEquity) < 1e-7}
	if !a.Reconciled {
		return a, fmt.Errorf("unreconciled")
	}
	return a, nil
}

// Features see only the closed prefix. Forward labels are attached afterwards.
func HistDecisionPanel(h, d []domain.Bar) ([]HistDecision, error) {
	if len(h) != 263 || len(d) != 310 {
		return nil, fmt.Errorf("size")
	}
	var out []HistDecision
	for i := 220; i < 262; i++ {
		cutoff := h[i].CloseTime
		last := len(d)
		for last > 0 && d[last-1].CloseTime > cutoff {
			last--
		}
		s, e := state64.Compute(h[:i+1:i+1], d[:last:last], cutoff)
		if e != nil {
			return nil, e
		}
		for _, n := range []int{1, 6, 42} {
			if (i-220)%n != 0 {
				continue
			}
			out = append(out, HistDecision{cutoff, s.Label, int(s.Side()), n, int64(math.Round(10000 * (h[i+n].Close/h[i+1].Open - 1)))})
		}
	}
	return out, nil
}
