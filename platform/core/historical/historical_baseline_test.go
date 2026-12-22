package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// generate4hBars creates n daily bars for instrument with 4h interval starting at startMs.
func generate4hBars(instrument string, startMs int64, n int) []domain.Bar {
	bars := make([]domain.Bar, n)
	interval := int64(4 * 60 * 60 * 1000) // 4h in ms
	for i := 0; i < n; i++ {
		open := 100.0 + float64(i)
		close := open + 5.0
		high := close + 5.0
		low := open - 5.0
		bars[i] = domain.Bar{
			Instrument:    instrument,
			Interval:      "4h",
			OpenTime:      startMs + int64(i)*interval,
			CloseTime:     startMs + int64(i+1)*interval,
			Open:          open,
			High:          high,
			Low:           low,
			Close:         close,
			Volume:        1000 + float64(i),
			QuoteVolume:   2000 + float64(i),
			TakerBuyQuote: 1500 + float64(i),
		}
	}
	return bars
}

// generateDailyBars creates n daily bars for instrument starting at startMs.
func generateDailyBars(instrument string, startMs int64, n int) []domain.Bar {
	bars := make([]domain.Bar, n)
	interval := int64(24 * 60 * 60 * 1000) // 24h in ms
	for i := 0; i < n; i++ {
		open := 100.0 + float64(i)
		close := open + 5.0
		high := close + 5.0
		low := open - 5.0
		bars[i] = domain.Bar{
			Instrument:    instrument,
			Interval:      "1d",
			OpenTime:      startMs + int64(i)*interval,
			CloseTime:     startMs + int64(i+1)*interval,
			Open:          open,
			High:          high,
			Low:           low,
			Close:         close,
			Volume:        10000 + float64(i),
			QuoteVolume:   20000 + float64(i),
			TakerBuyQuote: 15000 + float64(i),
		}
	}
	return bars
}

// hashDecisions computes SHA256 of the JSON marshaled List of Trades.
func hashDecisions(trades []Trade) string {
	b, _ := json.Marshal(trades)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func TestHistoricalBaseline(t *testing.T) {
	startMs := int64(0)
	nBars := 220

	btcH4 := generate4hBars("BTCUSDT", startMs, nBars)
	btcD1 := generateDailyBars("BTCUSDT", startMs, nBars)
	ethH4 := generate4hBars("ETHUSDT", startMs, nBars)
	ethD1 := generateDailyBars("ETHUSDT", startMs, nBars)

	cfg := DefaultConfig()
	cfg.InitialCapital = 1000

	btcResult, err := Run("BTCUSDT", btcH4, btcD1, cfg)
	if err != nil {
		t.Fatalf("BTC run error: %v", err)
	}
	ethResult, err := Run("ETHUSDT", ethH4, ethD1, cfg)
	if err != nil {
		t.Fatalf("ETH run error: %v", err)
	}

	btcHash := hashDecisions(btcResult.TradesList)
	ethHash := hashDecisions(ethResult.TradesList)

	md := fmt.Sprintf(`# Historical Prototype Baseline
## Summary
- Instruments: BTCUSDT, ETHUSDT
- Bars: %d 4‑h bars each
- Time range: %d to %d

### BTCUSDT
- Final Equity: %.2f
- Net PnL: %.2f
- Trades: %d
- Halted: %v
- Decisions SHA‑256: %s

### ETHUSDT
- Final Equity: %.2f
- Net PnL: %.2f
- Trades: %d
- Halted: %v
- Decisions SHA‑256: %s

`, nBars, startMs, startMs+int64(nBars)*4*60*60*1000, btcResult.FinalEquity, btcResult.NetPnL, btcResult.Trades, btcResult.Halted, btcHash, ethResult.FinalEquity, ethResult.NetPnL, ethResult.Trades, ethResult.Halted, ethHash)

	path := "../../../docs/research/HISTORICAL_PROTOTYPE_BASELINE.md"
	if err := ioutil.WriteFile(path, []byte(md), 0644); err != nil {
		t.Fatalf("write baseline file: %v", err)
	}
}
