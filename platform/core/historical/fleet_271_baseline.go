package historical

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// Fleet271C4Baseline describes the fixed Run baseline only. Run has no
// randomness; zero records that fact. No candidate identity is accepted.
type Fleet271C4Baseline struct {
	Version     string
	Seed        int64
	Config      Config
	InputSHA256 string
	Result      Result
}

func Fleet271C4Clock(symbol, interval string, bars []domain.Bar, step int64) error {
	if step <= 0 {
		return fmt.Errorf("%s: clock step must be positive (%d)", interval, step)
	}
	if len(bars) < 220 {
		return fmt.Errorf("%s: insufficient warmup (%d closed bars)", interval, len(bars))
	}
	for i, b := range bars {
		if b.Instrument != symbol || b.Interval != interval || b.OpenTime < 0 || b.OpenTime%step != 0 ||
			b.CloseTime <= b.OpenTime || b.CloseTime-b.OpenTime != step ||
			(i > 0 && b.OpenTime != bars[i-1].CloseTime) {
			return fmt.Errorf("%s: invalid clock or instrument at %d", interval, i)
		}
		if b.Low <= 0 || b.Low > math.Min(b.Open, b.Close) || b.High < math.Max(b.Open, b.Close) ||
			b.Volume < 0 || b.QuoteVolume < 0 || b.TakerBuyQuote < 0 || b.TakerBuyQuote > b.QuoteVolume {
			return fmt.Errorf("%s: invalid bar at %d", interval, i)
		}
	}
	return nil
}

// Fleet271C4Run requires continuous UTC bars with exclusive close timestamps.
// The last daily bar must be the last fully closed day at the 4h cutoff.
func Fleet271C4Run(symbol string, h4, d1 []domain.Bar) (Fleet271C4Baseline, error) {
	var empty Fleet271C4Baseline
	if symbol != "BTCUSDT" && symbol != "ETHUSDT" {
		return empty, fmt.Errorf("unsupported baseline instrument %q", symbol)
	}
	const day = 86400000
	if err := Fleet271C4Clock(symbol, "4h", h4, day/6); err != nil {
		return empty, err
	}
	if err := Fleet271C4Clock(symbol, "1d", d1, day); err != nil {
		return empty, err
	}
	if d1[len(d1)-1].CloseTime != h4[len(h4)-1].CloseTime/day*day {
		return empty, fmt.Errorf("daily cutoff mismatch")
	}
	b := Fleet271C4Baseline{Version: "state64-baseline-v1", Seed: 0, Config: DefaultConfig()}
	b.Config.FeeRate, b.Config.Slippage = 0.0005, 0.0002
	b.Config.Risk.CapitalUSDT = b.Config.InitialCapital
	// JSON rejects nonfinite numbers before they can reach Run.
	data, err := json.Marshal([]any{b.Version, b.Seed, b.Config, symbol, h4, d1})
	if err != nil {
		return empty, err
	}
	b.InputSHA256 = fmt.Sprintf("%x", sha256.Sum256(data))
	b.Result, err = Run(symbol, h4, d1, b.Config)
	if err != nil {
		return empty, err
	}
	if b.Result.EquityPoints == 0 {
		return empty, fmt.Errorf("baseline produced no observations")
	}
	return b, nil
}
