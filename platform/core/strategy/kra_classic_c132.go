package strategy

// KRAClassicC132 implements an offline, deterministic statistical test of the
// "low win rate, high payoff" hypothesis (KRA C132).
//
// Each consecutive close-to-close return is treated as one equal-notional
// synthetic trade with a frozen 10 bps round-trip cost. The primitive
// computes, after that cost:
//   - win/loss/scratch counts and win rate (wins divided by resolved trades,
//     scratches excluded);
//   - average win, average loss, payoff ratio and profit factor;
//   - per-trade expectancy;
//   - peak-to-trough maximum drawdown of the compounded equity curve;
//   - the worst trade and the mean of the worst lower tail (ceil(5%)).
//
// The hypothesis passes only when there are at least 8 trades, at least 2
// net wins and 2 net losses, a win rate strictly below 50%, a payoff ratio of
// at least 2.0, positive expectancy and a profit factor above 1.0. Only then
// does Evaluate return a neutral diagnostic DecisionWait/Flat carrying the
// measured statistics in Evidence. This is not an independent alpha, and no
// order is created. Fees and slippage beyond the frozen round-trip cost and
// funding are zero.
//
// The input bars are sorted by CloseTime when timestamps are supplied and are
// never modified. Non-finite or non-positive prices, inconsistent OHLC
// ranges, negative volume, malformed or non-increasing timestamps and
// insufficient samples produce nil.

import (
	"fmt"
	"math"
	"sort"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	KRAC132kraC132RoundTripCost = 0.0010
	KRAC132kraC132MinTrades     = 8
	KRAC132kraC132MinWins       = 2
	KRAC132kraC132MinLosses     = 2
	KRAC132kraC132MaxWinRate    = 0.50
	KRAC132kraC132MinPayoff     = 2.0
	KRAC132kraC132MinBars       = KRAC132kraC132MinTrades + 1
	KRAC132kraC132MaxBars       = 100000
)

// KRAClassicC132 is the strategy marker type.
type KRAC132KRAClassicC132 struct{}

// kraC132Metrics holds the post-cost trade statistics used by tests.
type KRAC132kraC132Metrics struct {
	Trades        int
	Wins          int
	Losses        int
	Scratches     int
	WinRate       float64
	Payoff        float64
	Expectancy    float64
	ProfitFactor  float64
	MaxDrawdown   float64
	WorstTrade    float64
	LowerTailMean float64
}

// Evaluate runs the post-cost distribution test and returns a neutral
// diagnostic decision only when the low-win-rate/high-payoff coverage
// hypothesis holds.
func (k *KRAC132KRAClassicC132) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	m, ok := KRAC132kraC132Measure(bars)
	if !ok {
		return nil
	}
	if m.WinRate >= KRAC132kraC132MaxWinRate || m.Payoff < KRAC132kraC132MinPayoff ||
		m.Expectancy <= 0 || m.ProfitFactor <= 1 {
		return nil
	}

	payoffScore := KRAC132kraC132Clamp01((m.Payoff - KRAC132kraC132MinPayoff) / KRAC132kraC132MinPayoff)
	coverageScore := KRAC132kraC132Clamp01((m.ProfitFactor - 1) / 1)
	riskScore := KRAC132kraC132Clamp01(1 - m.MaxDrawdown)
	confidence := KRAC132kraC132Clamp01(0.25 + 0.25*payoffScore + 0.25*coverageScore + 0.25*riskScore)
	evidence := []string{
		fmt.Sprintf("trades=%d wins=%d losses=%d scratches=%d", m.Trades, m.Wins, m.Losses, m.Scratches),
		fmt.Sprintf("win_rate=%.6f payoff=%.6f", m.WinRate, m.Payoff),
		fmt.Sprintf("expectancy=%.8f profit_factor=%.6f", m.Expectancy, m.ProfitFactor),
		fmt.Sprintf("max_drawdown=%.6f worst_trade=%.8f lower_tail_mean=%.8f", m.MaxDrawdown, m.WorstTrade, m.LowerTailMean),
		fmt.Sprintf("round_trip_cost=%.4f funding=0 slippage=0", KRAC132kraC132RoundTripCost),
	}
	return &domain.Decision{
		Kind:       domain.DecisionWait,
		Instrument: instrument,
		Side:       domain.Flat,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C132 LowWinHighPayoffCovered",
		Evidence:   evidence,
	}
}

func KRAC132kraC132Measure(bars []domain.Bar) (KRAC132kraC132Metrics, bool) {
	var m KRAC132kraC132Metrics
	n := len(bars)
	if n < KRAC132kraC132MinBars || n > KRAC132kraC132MaxBars || !KRAC132kraC132ValidBars(bars) {
		return m, false
	}
	trades := n - 1
	m.Trades = trades
	returns := make([]float64, 0, trades)
	winSum, lossSum, sumNet := 0.0, 0.0, 0.0
	equity, peak, maxDrawdown := 1.0, 1.0, 0.0
	worst := math.Inf(1)

	for i := 1; i < n; i++ {
		ret := bars[i].Close/bars[i-1].Close - 1 - KRAC132kraC132RoundTripCost
		if !KRAC132kraC132Finite(ret) || ret <= -1 {
			return m, false
		}
		returns = append(returns, ret)
		sumNet += ret
		switch {
		case ret > 0:
			m.Wins++
			winSum += ret
		case ret < 0:
			m.Losses++
			lossSum += -ret
		default:
			m.Scratches++
		}
		if ret < worst {
			worst = ret
		}
		equity *= 1 + ret
		if !KRAC132kraC132Finite(equity) || equity <= 0 {
			return m, false
		}
		if equity > peak {
			peak = equity
		}
		drawdown := (peak - equity) / peak
		if !KRAC132kraC132Finite(drawdown) || drawdown < 0 {
			return m, false
		}
		if drawdown > maxDrawdown {
			maxDrawdown = drawdown
		}
	}
	if m.Wins < KRAC132kraC132MinWins || m.Losses < KRAC132kraC132MinLosses {
		return m, false
	}

	m.WinRate = float64(m.Wins) / float64(m.Wins+m.Losses)
	m.Payoff = (winSum / float64(m.Wins)) / (lossSum / float64(m.Losses))
	m.Expectancy = sumNet / float64(trades)
	m.ProfitFactor = winSum / lossSum
	m.MaxDrawdown = maxDrawdown
	m.WorstTrade = worst

	sort.Float64s(returns)
	tailCount := (trades + 19) / 20
	if tailCount < 1 {
		tailCount = 1
	}
	tailSum := 0.0
	for i := 0; i < tailCount; i++ {
		tailSum += returns[i]
	}
	m.LowerTailMean = tailSum / float64(tailCount)

	if !KRAC132kraC132Finite(m.WinRate) || !KRAC132kraC132Finite(m.Payoff) ||
		!KRAC132kraC132Finite(m.Expectancy) || !KRAC132kraC132Finite(m.ProfitFactor) ||
		!KRAC132kraC132Finite(m.MaxDrawdown) || !KRAC132kraC132Finite(m.WorstTrade) ||
		!KRAC132kraC132Finite(m.LowerTailMean) {
		return m, false
	}
	return m, true
}

func KRAC132kraC132ValidBars(bars []domain.Bar) bool {
	timestamped := bars[0].CloseTime != 0 || bars[0].OpenTime != 0
	prevCloseTime := int64(0)
	for i, b := range bars {
		if !KRAC132kraC132Finite(b.Open) || !KRAC132kraC132Finite(b.High) || !KRAC132kraC132Finite(b.Low) ||
			!KRAC132kraC132Finite(b.Close) || !KRAC132kraC132Finite(b.Volume) ||
			!KRAC132kraC132Finite(b.QuoteVolume) || !KRAC132kraC132Finite(b.TakerBuyQuote) {
			return false
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 {
			return false
		}
		if b.Volume < 0 || b.QuoteVolume < 0 || b.TakerBuyQuote < 0 {
			return false
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		hasTime := b.CloseTime != 0 || b.OpenTime != 0
		if hasTime != timestamped {
			return false
		}
		if hasTime {
			if b.CloseTime <= 0 || (b.OpenTime != 0 && b.OpenTime >= b.CloseTime) {
				return false
			}
			if i > 0 && b.CloseTime <= prevCloseTime {
				return false
			}
			prevCloseTime = b.CloseTime
		}
	}
	return true
}

func KRAC132kraC132Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func KRAC132kraC132Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
