package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/historical"
)

// Validate by recomputing both legs independently. Keep the final fifth sealed.
func histReplay(ctx context.Context, j histJob) error {
	data, e := histDatasetRead()
	if e != nil {
		return e
	}
	trial := int((j.Seq - 1) % 155)
	end := 365 + trial*7
	for i, sym := range []string{"BTCUSDT", "ETHUSDT"} {
		if e := ctx.Err(); e != nil {
			return e
		}
		day, hour := data[sym]["d1"], data[sym]["h4"]
		if end*5 > len(day)*4 || end*30 > len(hour)*4 {
			return fmt.Errorf("sealed or incomplete")
		}
		d, e := histCheck(sym, "1d", day[end-310:end], trial)
		if e != nil {
			return e
		}
		h, e := histCheck(sym, "4h", hour[(end-90)*6:end*6], trial)
		if e != nil {
			return e
		}
		r, e := historical.Run(sym, h, d, historical.DefaultConfig())
		if e != nil {
			return e
		}
		b, e := json.Marshal(r)
		if e != nil || r.EquityPoints < 1 || r.Trades != len(r.TradesList) || fmt.Sprintf("%x", sha256.Sum256(b)) != [2]string{j.BTC, j.ETH}[i] {
			return fmt.Errorf("replay mismatch")
		}
	}
	return ctx.Err()
}
