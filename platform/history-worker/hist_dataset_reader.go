package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"io"
	"math"
	"os"
	"syscall"
)

const histDataset = "4082ee373dd81e72b70a147d7a97cabc09c3147101d5478292d8ecdada987f0a"

type histBar struct {
	Start                          int64 `json:"open_ms"`
	End                            int64 `json:"close_ms"`
	Open, High, Low, Close, Volume float64
	Quote                          float64 `json:"quote_volume"`
	Buy                            float64 `json:"taker_buy_quote"`
}

func histCheck(sym, frame string, v []histBar, trial int) ([]domain.Bar, error) {
	n, step := 310, int64(86400000)
	if frame == "4h" {
		n = 540
		step /= 6
	}
	if len(v) != n {
		return nil, fmt.Errorf("window size")
	}
	out := make([]domain.Bar, n)
	start := int64(1640995200000) + int64(365+trial*7)*86400000 - int64(n)*step
	for i, x := range v {
		if x.Start != start+int64(i)*step || x.End != x.Start+step-1 || x.Low <= 0 || x.High < math.Max(x.Open, x.Close) || x.Low > math.Min(x.Open, x.Close) || x.Volume < 0 || x.Quote < 0 || x.Buy < 0 || x.Buy > x.Quote {
			return nil, fmt.Errorf("invalid closed bar %d", i)
		}
		out[i] = domain.Bar{Instrument: sym, Interval: frame, OpenTime: x.Start, CloseTime: x.End, Open: x.Open, High: x.High, Low: x.Low, Close: x.Close, Volume: x.Volume, QuoteVolume: x.Quote, TakerBuyQuote: x.Buy}
	}
	return out, nil
}

func histDatasetRead() (map[string]map[string][]histBar, error) {
	f, e := os.OpenFile("/data/kairos-lab/history/inputs/state64-cache.json", os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 8<<20))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != histDataset {
		return nil, fmt.Errorf("input identity")
	}
	var payload struct {
		Data map[string]map[string][]histBar
	}
	if e = json.Unmarshal(b, &payload); e != nil {
		return nil, e
	}
	return payload.Data, nil
}
