package strategy

// KRAClassicC227 is the offline research primitive for KRA C227
// ("跨周期资本生存测试", cross-cycle capital survival test).
//
// Hypothesis: replaying long bear markets, sharp drops followed by rebounds,
// sustained declines and delisting-like collapses shows that a fixed survival
// gate keeps capital alive. This long-only spot diagnostic primitive uses
// close-to-close trailing drawdown over a 60-bar lookback and a 20-bar SMA
// trend-repair check with fixed a priori thresholds:
//
//   - drawdown >= 80%: collapse / delisting-like event -> defensive exit;
//   - drawdown >= 25%: survival budget breached -> defensive exit;
//   - 10 or more consecutive lower closes: sustained decline -> defensive exit;
//   - drawdown >= 20% (but below the survival stop): no new long is proposed,
//     so a sharp-drop rebound is not chased;
//   - otherwise a long is proposed only after trend repair (20-bar SMA rising
//     and close above it).
//
// DecisionExit carries Side Long to flatten the primitive's long-only
// exposure. RiskUSDT is always 0 and Stop is left for the risk kernel: this
// primitive only emits an offline proposal and never has order authority, never
// uses leverage, and never relaxes existing risk controls. The no-stop
// spot-holding baseline is treated only as an isolated counterexample, not as
// a strategy route to live or leveraged accounts.
//
// Timestamps are optional for caller-supplied synthetic fixtures; if any bar
// carries a CloseTime, every bar must have a positive, strictly increasing
// CloseTime. Invalid or insufficient input returns nil (fail closed). The
// input slice is never modified. No network, files, clock, account, order or
// live logic is used.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	kraC227Lookback         = 60
	kraC227TrendWindow      = 20
	kraC227MinBars          = kraC227Lookback
	kraC227DeclineLimit     = 10
	kraC227MaxDrawdown      = 0.25
	kraC227CrashDrawdown    = 0.20
	kraC227CollapseDrawdown = 0.80
)

// KRAClassicC227 is a stateless strategy primitive.
type KRAClassicC227 struct{}

// Evaluate applies the capital-survival gate to the latest bar of the supplied
// replay path.
func (k *KRAClassicC227) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if !kraC227ValidBars(bars, kraC227MinBars) {
		return nil
	}
	n := len(bars)
	peak := kraC227PeakClose(bars, kraC227Lookback)
	if peak <= 0 || !kraC227Finite(peak) {
		return nil
	}
	drawdown := (peak - bars[n-1].Close) / peak
	if !kraC227Finite(drawdown) || drawdown < 0 {
		return nil
	}
	switch {
	case drawdown >= kraC227CollapseDrawdown:
		return kraC227Decision(instrument, domain.DecisionExit, domain.Long, "C227 CapitalSurvivalCollapse")
	case drawdown >= kraC227MaxDrawdown:
		return kraC227Decision(instrument, domain.DecisionExit, domain.Long, "C227 CapitalSurvivalStop")
	}
	if kraC227DeclineStreak(bars, kraC227Lookback) >= kraC227DeclineLimit {
		return kraC227Decision(instrument, domain.DecisionExit, domain.Long, "C227 CapitalSurvivalDecline")
	}
	if drawdown >= kraC227CrashDrawdown {
		return nil
	}
	if !kraC227TrendUp(bars, n) {
		return nil
	}
	return kraC227Decision(instrument, domain.DecisionEnter, domain.Long, "C227 CapitalSurvivalEntry")
}

func kraC227Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kraC227ValidBars(bars []domain.Bar, min int) bool {
	if len(bars) < min {
		return false
	}
	hasTime := false
	for _, b := range bars {
		if b.CloseTime != 0 {
			hasTime = true
			break
		}
	}
	var prevTime int64
	for i, b := range bars {
		if !kraC227Finite(b.Open) || !kraC227Finite(b.High) || !kraC227Finite(b.Low) ||
			!kraC227Finite(b.Close) || !kraC227Finite(b.Volume) {
			return false
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.Volume < 0 {
			return false
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close ||
			b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if hasTime {
			if b.CloseTime <= 0 || (i > 0 && b.CloseTime <= prevTime) {
				return false
			}
			prevTime = b.CloseTime
		}
	}
	return true
}

func kraC227PeakClose(bars []domain.Bar, lookback int) float64 {
	n := len(bars)
	peak := bars[n-lookback].Close
	for i := n - lookback + 1; i < n; i++ {
		if bars[i].Close > peak {
			peak = bars[i].Close
		}
	}
	return peak
}

func kraC227DeclineStreak(bars []domain.Bar, lookback int) int {
	n := len(bars)
	streak := 0
	for i := n - 1; i > n-lookback; i-- {
		if bars[i].Close < bars[i-1].Close {
			streak++
		} else {
			break
		}
	}
	return streak
}

func kraC227SMA(bars []domain.Bar, end, window int) float64 {
	sum := 0.0
	for i := end - window; i < end; i++ {
		sum += bars[i].Close
	}
	return sum / float64(window)
}

func kraC227TrendUp(bars []domain.Bar, n int) bool {
	smaCurr := kraC227SMA(bars, n, kraC227TrendWindow)
	smaPrev := kraC227SMA(bars, n-1, kraC227TrendWindow)
	return smaCurr > smaPrev && bars[n-1].Close > smaCurr
}

func kraC227Decision(instrument string, kind domain.DecisionKind, side domain.Side, reason string) *domain.Decision {
	return &domain.Decision{
		Kind:       kind,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: 1.0,
		Reason:     reason,
	}
}
