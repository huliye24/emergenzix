package historical

import (
	"fmt"
	"math"
	"sort"

	"github.com/huliye24/emergenzix/platform/core/domain"
	"github.com/huliye24/emergenzix/platform/core/feature/state64"
	"github.com/huliye24/emergenzix/platform/core/ledger"
	"github.com/huliye24/emergenzix/platform/core/risk"
)

type Config struct {
	InitialCapital float64
	FeeRate        float64
	Slippage       float64
	ATRStop        float64
	AddATR         float64
	Risk           risk.Config
}

func DefaultConfig() Config {
	return Config{
		InitialCapital: 71,
		FeeRate:        0.0005,
		Slippage:       0.0002,
		ATRStop:        2.5,
		AddATR:         0.5,
		Risk:           risk.DefaultConfig(),
	}
}

type Trade struct {
	Instrument string  `json:"instrument"`
	EntryMs    int64   `json:"entry_ms"`
	ExitMs     int64   `json:"exit_ms"`
	Side       int     `json:"side"`
	Entry      float64 `json:"entry"`
	Exit       float64 `json:"exit"`
	Stop       float64 `json:"stop"`
	Qty        float64 `json:"qty"`
	PnL        float64 `json:"pnl"`
	Reason     string  `json:"reason"`
}

type Result struct {
	Instrument     string  `json:"instrument"`
	Bars           int     `json:"bars"`
	FinalEquity    float64 `json:"final_equity"`
	NetPnL         float64 `json:"net_pnl"`
	ReturnPct      float64 `json:"return_pct"`
	MaxDrawdownPct float64 `json:"max_drawdown_pct"`
	Halted         bool    `json:"halted"`
	HaltedAtMs     int64   `json:"halted_at_ms,omitempty"`
	OpenRiskUSDT   float64 `json:"open_risk_usdt"`
	Trades         int     `json:"trades"`
	TradesList     []Trade `json:"trades_detail"`
	EquityPoints   int     `json:"equity_points"`
}

func sortBars(in []domain.Bar) []domain.Bar {
	out := append([]domain.Bar(nil), in...)
	sort.Slice(out, func(i, j int) bool { return out[i].CloseTime < out[j].CloseTime })
	return out
}

func Run(instrument string, h4, d1 []domain.Bar, cfg Config) (Result, error) {
	if instrument == "" {
		return Result{}, fmt.Errorf("instrument is required")
	}
	if cfg.InitialCapital <= 0 || cfg.ATRStop <= 0 || cfg.AddATR <= 0 {
		return Result{}, fmt.Errorf("invalid replay config")
	}
	cfg.Risk.CapitalUSDT = cfg.InitialCapital
	riskEngine, err := risk.New(cfg.Risk)
	if err != nil {
		return Result{}, err
	}
	book, err := ledger.NewBook(cfg.InitialCapital)
	if err != nil {
		return Result{}, err
	}
	h4, d1 = sortBars(h4), sortBars(d1)
	tranches := ledger.NewTrancheBook()
	result := Result{Instrument: instrument, Bars: len(h4), TradesList: []Trade{}}
	if len(h4) == 0 {
		result.FinalEquity = cfg.InitialCapital
		return result, nil
	}
	peak := cfg.InitialCapital
	maxDD := 0.0
	equityPoints := 0
	nextID := 0

	closeTranche := func(t domain.Tranche, exit float64, exitMs int64, reason string) {
		side := domain.Short
		if t.Side == domain.Short {
			side = domain.Long
		}
		qty := math.Abs(t.Qty)
		fill := domain.Fill{
			Instrument: instrument, Side: side, Qty: qty, Price: exit,
			Fee:     qty * exit * cfg.FeeRate,
			OrderID: fmt.Sprintf("exit-%s-%s-%d", instrument, t.ID, exitMs),
		}
		_ = book.ApplyFill(fill)
		_, _ = tranches.Remove(t.ID)
		result.TradesList = append(result.TradesList, Trade{
			Instrument: instrument, EntryMs: t.EntryMs, ExitMs: exitMs, Side: int(t.Side),
			Entry: t.Entry, Exit: exit, Stop: t.Stop, Qty: qty,
			PnL:    qty*float64(t.Side)*(exit-t.Entry) - fill.Fee,
			Reason: reason,
		})
	}

	haltAll := func(price float64, at int64, reason string) {
		for _, t := range tranches.List() {
			closeTranche(t, price, at, reason)
		}
	}

	// h4 and d1 are private sorted copies; the closed-day cursor is monotonic.
	dailyEnd := 0
	for i, bar := range h4 {
		// 1) independent stops are checked on the current bar first.
		for _, t := range tranches.List() {
			if t.Side == domain.Long && bar.Low <= t.Stop {
				fill := t.Stop
				if bar.Open <= t.Stop {
					fill = bar.Open
				}
				closeTranche(t, fill*(1-cfg.Slippage), bar.CloseTime, "stop")
			} else if t.Side == domain.Short && bar.High >= t.Stop {
				fill := t.Stop
				if bar.Open >= t.Stop {
					fill = bar.Open
				}
				closeTranche(t, fill*(1+cfg.Slippage), bar.CloseTime, "stop")
			}
		}
		// 2) compute State64 only from history closed at this bar.
		// Include every daily close at the cutoff, including equal-time duplicates.
		for dailyEnd < len(d1) && d1[dailyEnd].CloseTime <= bar.CloseTime {
			dailyEnd++
		}
		state, err := state64.Compute(h4[:i+1], d1[:dailyEnd], bar.CloseTime)
		if err != nil {
			continue
		}
		// 3) mark and cumulative-loss floor.
		eq, err := book.Equity(map[string]float64{instrument: bar.Close})
		if err != nil {
			return result, err
		}
		if eq > peak {
			peak = eq
		}
		if dd := (peak - eq) / peak; dd > maxDD {
			maxDD = dd
		}
		equityPoints++
		if eq <= cfg.InitialCapital-cfg.Risk.CumulativeLossUSDT+1e-9 {
			haltAll(bar.Close, bar.CloseTime, "loss_cap")
			result.Halted = true
			result.HaltedAtMs = bar.CloseTime
			break
		}
		own := tranches.List()
		ownSide := domain.Flat
		if len(own) > 0 {
			ownSide = own[len(own)-1].Side
		}
		// 4) State64 invalidation exit.
		if ownSide != domain.Flat {
			if state.Side() == 0 || state.Side() != ownSide {
				haltAll(bar.Close, bar.CloseTime, "state_exit")
				own = nil
				ownSide = domain.Flat
			}
		}
		// 5) first probe / ladder add at the bar close.
		if state.Side() != domain.Flat && len(own) < cfg.Risk.MaxTranches {
			add := len(own) == 0
			if !add {
				last := own[len(own)-1]
				priceMove := (bar.Close - last.Entry) * float64(state.Side())
				add = priceMove >= cfg.AddATR*state.ATR14
			}
			if add {
				entry := bar.Close
				if state.Side() == domain.Short {
					entry = bar.Close * (1 - cfg.Slippage)
				} else {
					entry = bar.Close * (1 + cfg.Slippage)
				}
				stop := entry - float64(state.Side())*cfg.ATRStop*state.ATR14
				decision := riskEngine.ApproveTranche(risk.Request{
					Instrument: instrument, Side: state.Side(), Entry: entry, Stop: stop,
					RiskUSDT: cfg.Risk.TrancheRiskUSDT, EquityUSDT: eq, Existing: own,
				})
				if decision.Halted {
					haltAll(bar.Close, bar.CloseTime, "loss_cap")
					result.Halted = true
					result.HaltedAtMs = bar.CloseTime
					break
				}
				if decision.Approved {
					tid := fmt.Sprintf("%s-%d", instrument, nextID)
					nextID++
					qty := decision.Qty
					fill := domain.Fill{
						Instrument: instrument, Side: state.Side(), Qty: qty, Price: entry,
						Fee:     qty * entry * cfg.FeeRate,
						OrderID: fmt.Sprintf("entry-%s-%s", instrument, tid),
					}
					if err := book.ApplyFill(fill); err != nil {
						return result, err
					}
					t := domain.Tranche{
						ID: tid, Instrument: instrument, Side: state.Side(),
						Entry: entry, Stop: stop, Qty: float64(state.Side()) * qty,
						RiskUSDT: decision.RiskUSDT, EntryMs: bar.CloseTime, EntryState: state.Label,
					}
					if err := tranches.Add(t); err != nil {
						return result, err
					}
					own = append(own, t)
				}
			}
		}
	}
	// Close remaining positions at the last known close.
	if len(h4) > 0 {
		last := h4[len(h4)-1]
		haltAll(last.Close, last.CloseTime, "end")
	}
	finalEq, err := book.Equity(map[string]float64{instrument: h4[len(h4)-1].Close})
	if err != nil {
		return result, err
	}
	result.FinalEquity = finalEq
	result.NetPnL = finalEq - cfg.InitialCapital
	result.ReturnPct = (finalEq/cfg.InitialCapital - 1) * 100
	result.MaxDrawdownPct = maxDD * 100
	result.OpenRiskUSDT = tranches.OpenRisk()
	result.Trades = len(result.TradesList)
	result.EquityPoints = equityPoints
	return result, nil
}
