package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"github.com/huliye24/emergenzix/platform/core/historical"
	"io"
	"math"
	"os"
	"path/filepath"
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
	return histReadFrozen("/data/kairos-lab/history/inputs/state64-cache.json")
}
func histReadFrozen(file string) (map[string]map[string][]histBar, error) {
	f, e := os.OpenFile(file, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	before, e := f.Stat()
	if e != nil || !before.Mode().IsRegular() || before.Size() <= 0 || before.Size() > 8<<20 {
		return nil, fmt.Errorf("input size")
	}
	b, e := io.ReadAll(io.LimitReader(f, 8<<20+1))
	after, err := os.Lstat(file)
	if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) || int64(len(b)) != before.Size() {
		return nil, fmt.Errorf("changed input")
	}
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

// Strict observation streams are separate from the legacy close-only cache.
// The digest and size come from a frozen manifest, never a caller's pathname.
type histManifest struct {
	Digest, Symbol, Frame    string
	Size, Start, End, Cutoff int64
	Count                    int
}
type histTick struct {
	Symbol, Frame       string
	Final               bool
	Published, Received int64
	Bar                 histBar
}

func histReadObservations(root string, m histManifest) ([]historical.HistObservation, error) {
	step := int64(14400000)
	if m.Frame == "1d" {
		step = 86400000
	} else if m.Frame != "4h" {
		return nil, fmt.Errorf("interval")
	}
	if !histHex.MatchString(m.Digest) || (m.Symbol != "BTCUSDT" && m.Symbol != "ETHUSDT") || m.Count < 1 || m.Count > 4096 || m.Size < 1 || m.Size > 8<<20 || m.Start <= 0 || m.Start%step != 0 || m.End != m.Start+int64(m.Count)*step-1 || m.End < m.Start || m.Cutoff < m.End {
		return nil, fmt.Errorf("manifest")
	}
	info, e := os.Lstat(root)
	if e != nil || !info.IsDir() {
		return nil, fmt.Errorf("input root")
	}
	path := filepath.Join(root, m.Digest+".jsonl")
	f, e := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() != m.Size || st.Mode().Perm()&0222 != 0 {
		return nil, fmt.Errorf("not frozen")
	}
	sum := sha256.New()
	dec := json.NewDecoder(io.TeeReader(io.LimitReader(f, m.Size+1), sum))
	dec.DisallowUnknownFields()
	v := make([]historical.HistObservation, 0, m.Count)
	for i := 0; i < m.Count; i++ {
		var r histTick
		if e := dec.Decode(&r); e != nil {
			return nil, e
		}
		x := r.Bar
		if r.Symbol != m.Symbol || r.Frame != m.Frame || !r.Final || x.Start != m.Start+int64(i)*step || x.End != x.Start+step-1 || r.Published < x.End || r.Received < r.Published || r.Received > m.Cutoff || x.Low <= 0 || x.High < math.Max(x.Open, x.Close) || x.Low > math.Min(x.Open, x.Close) || x.Volume < 0 || x.Quote < 0 || x.Buy < 0 || x.Buy > x.Quote {
			return nil, fmt.Errorf("invalid observation %d", i)
		}
		b := domain.Bar{Instrument: r.Symbol, Interval: r.Frame, OpenTime: x.Start, CloseTime: x.End, Open: x.Open, High: x.High, Low: x.Low, Close: x.Close, Volume: x.Volume, QuoteVolume: x.Quote, TakerBuyQuote: x.Buy}
		v = append(v, historical.HistObservation{Bar: b, Published: r.Published, Received: r.Received, Final: true})
	}
	if dec.Decode(new(any)) != io.EOF || fmt.Sprintf("%x", sum.Sum(nil)) != m.Digest {
		return nil, fmt.Errorf("corrupt input")
	}
	end, e := os.Lstat(path)
	if e != nil || !os.SameFile(st, end) || end.Size() != m.Size || !end.ModTime().Equal(st.ModTime()) || end.Mode() != st.Mode() {
		return nil, fmt.Errorf("changed input")
	}
	return v, nil
}
