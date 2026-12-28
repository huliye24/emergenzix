package historical

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/feature/state64"
	"github.com/huliye24/emergenzix/platform/core/ledger"
	"github.com/huliye24/emergenzix/platform/core/risk"
	"math"
	"math/rand"
	"reflect"
	"sort"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const dayMs = int64(24 * 60 * 60 * 1000)

func makeBars(n int, intervalMs int64, endMs int64, base, slope float64) []domain.Bar {
	out := make([]domain.Bar, n)
	for i := 0; i < n; i++ {
		close := base + float64(i)*slope
		at := endMs - int64(n-1-i)*intervalMs
		out[i] = domain.Bar{
			Instrument: "BTCUSDT", Interval: "4h",
			OpenTime: at - intervalMs, CloseTime: at,
			Open: close - 0.1, High: close + 1, Low: close - 1, Close: close,
			Volume: 100, QuoteVolume: 100, TakerBuyQuote: 50,
		}
	}
	last := &out[n-1]
	last.Volume = 1000
	last.QuoteVolume = 1000
	last.TakerBuyQuote = 600
	last.High = last.Close + 10
	last.Low = last.Close - 10
	return out
}

func TestRunRisingMarketProducesTrades(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	r, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if r.Bars != 300 || r.FinalEquity <= 0 || math.IsNaN(r.FinalEquity) || math.IsInf(r.FinalEquity, 0) {
		t.Fatalf("bad result: %+v", r)
	}
	if r.Trades == 0 {
		t.Fatalf("expected at least one trade in a rising trend: %+v", r)
	}
	if r.Trades != len(r.TradesList) {
		t.Fatalf("trade count mismatch: %d != %d", r.Trades, len(r.TradesList))
	}
}

func TestRunStopLossIsRecorded(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	// Crush the last bar through the prior long stop.
	last := &h4[len(h4)-1]
	last.Open = last.Close
	last.Low = 0
	r, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	stopped := false
	for _, tr := range r.TradesList {
		if tr.Reason == "stop" {
			stopped = true
			break
		}
	}
	if !stopped {
		t.Fatalf("expected a stop trade, got %+v", r.TradesList)
	}
}

func TestRunInsufficientHistoryFailsClosedWithoutTrades(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(100, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	r, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if r.Trades != 0 || r.FinalEquity != DefaultConfig().InitialCapital {
		t.Fatalf("insufficient history must not trade: %+v", r)
	}
}

func TestRunRejectsUnsupportedInstrument(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	r, err := Run("AMDUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	// Unsupported leverage is rejected by the risk kernel, so no trade opens.
	if r.Trades != 0 {
		t.Fatalf("unsupported instrument must not trade: %+v", r)
	}
}

// replay131Baseline is the frozen pre-optimization Run at faf73f0a4ff749419fef6a68855e21244115b99f.
// The reference preserves risk, ledger, stops, sorting and every original error path.
func replay131BaselineSort(in []domain.Bar) []domain.Bar {
	out := append([]domain.Bar(nil), in...)
	sort.Slice(out, func(i, j int) bool { return out[i].CloseTime < out[j].CloseTime })
	return out
}

func replay131Baseline(instrument string, h4, d1 []domain.Bar, cfg Config) (Result, error) {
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
	h4, d1 = replay131BaselineSort(h4), replay131BaselineSort(d1)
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
		state, err := state64.Compute(h4[:i+1], d1, bar.CloseTime)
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

func replay131EqualBits(a, b reflect.Value) bool {
	if a.Type() != b.Type() {
		return false
	}
	switch a.Kind() {
	case reflect.Float64:
		return math.Float64bits(a.Float()) == math.Float64bits(b.Float())
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if !replay131EqualBits(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Slice:
		if a.IsNil() != b.IsNil() || a.Len() != b.Len() {
			return false
		}
		for i := 0; i < a.Len(); i++ {
			if !replay131EqualBits(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(a.Interface(), b.Interface())
	}
}
func replay131AssertEquivalent(t *testing.T, instrument string, h4, d1 []domain.Bar, cfg Config) Result {
	t.Helper()
	h4Before, d1Before := append([]domain.Bar(nil), h4...), append([]domain.Bar(nil), d1...)
	a, ae := replay131Baseline(instrument, h4, d1, cfg)
	b, be := Run(instrument, h4, d1, cfg)
	if (ae == nil) != (be == nil) || ae != nil && (reflect.TypeOf(ae) != reflect.TypeOf(be) || ae.Error() != be.Error()) {
		t.Fatalf("error mismatch: %v vs %v", ae, be)
	}
	if !replay131EqualBits(reflect.ValueOf(a), reflect.ValueOf(b)) {
		t.Fatalf("result mismatch: %+v vs %+v", a, b)
	}
	if !replay131EqualBits(reflect.ValueOf(h4Before), reflect.ValueOf(h4)) || !replay131EqualBits(reflect.ValueOf(d1Before), reflect.ValueOf(d1)) {
		t.Fatal("mutated caller input")
	}
	return b
}
func replay131Fixture(n, future int) ([]domain.Bar, []domain.Bar) {
	const end = int64(1800000000000)
	h4 := makeBars(n, dayMs/6, end, 500, .5)
	d1 := makeBars(240+n/6, dayMs, end, 500, .5)
	if future > 0 {
		d1 = append(d1, makeBars(future, dayMs, end+int64(future)*dayMs, 1e8, 10)...)
	}
	return h4, d1
}
func TestReplay131ReferenceEquivalence(t *testing.T) {
	cfg := DefaultConfig()
	t.Run("rising-tail-and-costs", func(t *testing.T) {
		h, d := replay131Fixture(300, 2000)
		c := cfg
		c.FeeRate = .001
		c.Slippage = .003
		r := replay131AssertEquivalent(t, "BTCUSDT", h, d, c)
		if r.Trades == 0 {
			t.Fatal("fixture did not trade")
		}
		plain := replay131AssertEquivalent(t, "BTCUSDT", h, d[:len(d)-2000], c)
		if !replay131EqualBits(reflect.ValueOf(r), reflect.ValueOf(plain)) {
			t.Fatal("future daily tail influenced replay")
		}
	})
	t.Run("falling", func(t *testing.T) {
		const end = int64(1800000000000)
		h := makeBars(300, dayMs/6, end, 500, -.5)
		d := makeBars(290, dayMs, end, 500, -.5)
		r := replay131AssertEquivalent(t, "BTCUSDT", h, d, cfg)
		found := false
		for _, tr := range r.TradesList {
			if tr.Side == int(domain.Short) {
				found = true
			}
		}
		if !found {
			t.Fatal("fixture did not open a short")
		}
	})
	t.Run("gap-stop", func(t *testing.T) {
		h, d := replay131Fixture(300, 100)
		h[270].Open = h[270].Close * .5
		h[270].Low = h[270].Open * .9
		r := replay131AssertEquivalent(t, "BTCUSDT", h, d, cfg)
		found := false
		for _, tr := range r.TradesList {
			if tr.Reason == "stop" && tr.ExitMs == h[270].CloseTime {
				found = true
			}
		}
		if !found {
			t.Fatal("fixture did not trigger gap stop")
		}
	})
	t.Run("early-halt", func(t *testing.T) {
		h, d := replay131Fixture(300, 100)
		c := cfg
		c.Risk.CumulativeLossUSDT = .001
		c.FeeRate = .1
		r := replay131AssertEquivalent(t, "BTCUSDT", h, d, c)
		if !r.Halted || r.HaltedAtMs >= h[len(h)-1].CloseTime {
			t.Fatal("fixture did not halt early")
		}
	})
	t.Run("shuffled-ties", func(t *testing.T) {
		h, d := replay131Fixture(300, 80)
		// Equal-time records at cutoff retain distinct prices; shuffled inputs force both sorts.
		tie := d[250]
		tie.Close += 3
		tie.High += 3
		tie.Low += 3
		tie.Open += 3
		d = append(d, tie)
		tie = h[250]
		tie.Close -= 1
		tie.Open -= 1
		tie.High -= 1
		tie.Low -= 1
		h = append(h, tie)
		rng := rand.New(rand.NewSource(131))
		rng.Shuffle(len(h), func(i, j int) { h[i], h[j] = h[j], h[i] })
		rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
		replay131AssertEquivalent(t, "BTCUSDT", h, d, cfg)
	})
	t.Run("missing-and-errors", func(t *testing.T) {
		h, d := replay131Fixture(300, 0)
		for _, x := range []struct {
			name, instrument string
			h, d             []domain.Bar
			c                Config
		}{
			{"empty", "BTCUSDT", nil, nil, cfg}, {"empty-daily", "BTCUSDT", h, nil, cfg}, {"warmup", "BTCUSDT", h[:100], d, cfg},
			{"unsupported", "AMDUSDT", h, d, cfg}, {"invalid-instrument", "", h, d, cfg}, {"empty-config", "BTCUSDT", h, d, Config{}},
			{"daily-short", "BTCUSDT", h, d[:10], cfg},
		} {
			t.Run(x.name, func(t *testing.T) { replay131AssertEquivalent(t, x.instrument, x.h, x.d, x.c) })
		}
		c := cfg
		c.Risk.MaxTranches = 0
		replay131AssertEquivalent(t, "BTCUSDT", h, d, c)
		c = cfg
		c.FeeRate = -1
		replay131AssertEquivalent(t, "BTCUSDT", h, d, c)
	})
	t.Run("long-run", func(t *testing.T) {
		h, d := replay131Fixture(2000, 2000)
		replay131AssertEquivalent(t, "BTCUSDT", h, d, cfg)
	})
}
func BenchmarkReplay131(b *testing.B) {
	for _, n := range []int{300, 2000} {
		for _, tail := range []int{0, 2000} {
			h, d := replay131Fixture(n, tail)
			for _, arm := range []struct {
				name string
				fn   func(string, []domain.Bar, []domain.Bar, Config) (Result, error)
			}{{"baseline", replay131Baseline}, {"candidate", Run}} {
				b.Run(fmt.Sprintf("bars%d/tail%d/%s", n, tail, arm.name), func(b *testing.B) {
					cfg := DefaultConfig()
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						if _, err := arm.fn("BTCUSDT", h, d, cfg); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}
