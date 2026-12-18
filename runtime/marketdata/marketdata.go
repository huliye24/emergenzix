package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	SchemaVersion = "marketdata.v1"
	ServiceName   = "emx-marketdata"
)

type Bar struct {
	OpenTime  int64   `json:"open_time"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
	CloseTime int64   `json:"close_time"`
}

type Gap struct {
	PrevCloseTime int64 `json:"prev_close_time"`
	NextOpenTime  int64 `json:"next_open_time"`
	MissingOpen   int64 `json:"missing_open_time,omitempty"`
}

type Snapshot struct {
	SchemaVersion string `json:"schema_version"`
	Source        string `json:"source"`
	Symbol        string `json:"symbol"`
	Interval      string `json:"interval"`
	FetchedAt     string `json:"fetched_at"`
	FirstOpenTime int64  `json:"first_open_time,omitempty"`
	LastCloseTime int64  `json:"last_close_time,omitempty"`
	Bars          []Bar  `json:"bars"`
	Gaps          []Gap  `json:"gaps"`
	Fresh         bool   `json:"fresh"`
	Ready         bool   `json:"ready"`
	Error         string `json:"error,omitempty"`
	ContentHash   string `json:"content_hash"`
}

var intervalDurations = map[string]time.Duration{
	"15m": 15 * time.Minute,
	"1h":  time.Hour,
	"4h":  4 * time.Hour,
	"1d":  24 * time.Hour,
}

func ParseKlines(payload []byte, symbol, interval string, now time.Time) ([]Bar, error) {
	if _, ok := intervalDurations[interval]; !ok {
		return nil, fmt.Errorf("unsupported interval %q", interval)
	}
	var rows [][]json.RawMessage
	if err := json.Unmarshal(payload, &rows); err != nil {
		return nil, fmt.Errorf("decode klines: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	bars := make([]Bar, 0, len(rows))
	var previousOpen int64
	first := true
	for i, row := range rows {
		if len(row) < 7 {
			return nil, fmt.Errorf("kline row %d has %d fields, need at least 7", i, len(row))
		}
		ot, err := rawInt(row[0])
		if err != nil {
			return nil, fmt.Errorf("row %d open_time: %w", i, err)
		}
		o, err := rawFloat(row[1])
		if err != nil {
			return nil, fmt.Errorf("row %d open: %w", i, err)
		}
		h, err := rawFloat(row[2])
		if err != nil {
			return nil, fmt.Errorf("row %d high: %w", i, err)
		}
		l, err := rawFloat(row[3])
		if err != nil {
			return nil, fmt.Errorf("row %d low: %w", i, err)
		}
		c, err := rawFloat(row[4])
		if err != nil {
			return nil, fmt.Errorf("row %d close: %w", i, err)
		}
		v, err := rawFloat(row[5])
		if err != nil {
			return nil, fmt.Errorf("row %d volume: %w", i, err)
		}
		ct, err := rawInt(row[6])
		if err != nil {
			return nil, fmt.Errorf("row %d close_time: %w", i, err)
		}
		if !first && ot <= previousOpen {
			return nil, fmt.Errorf("row %d is out of order or duplicate (open_time %d)", i, ot)
		}
		first = false
		previousOpen = ot
		if ct >= now.UnixMilli() {
			continue // formation bar must not enter the canonical snapshot
		}
		if ot <= 0 || ct <= ot {
			return nil, fmt.Errorf("row %d invalid open/close times", i)
		}
		if o <= 0 || h <= 0 || l <= 0 || c <= 0 || v < 0 {
			return nil, fmt.Errorf("row %d invalid OHLCV", i)
		}
		if math.IsNaN(o) || math.IsNaN(h) || math.IsNaN(l) || math.IsNaN(c) || math.IsNaN(v) ||
			math.IsInf(o, 0) || math.IsInf(h, 0) || math.IsInf(l, 0) || math.IsInf(c, 0) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("row %d contains non-finite number", i)
		}
		if h < l || h < o || h < c || l > o || l > c {
			return nil, fmt.Errorf("row %d inconsistent high/low", i)
		}
		bars = append(bars, Bar{OpenTime: ot, Open: o, High: h, Low: l, Close: c, Volume: v, CloseTime: ct})
	}
	return bars, nil
}

func rawInt(raw json.RawMessage) (int64, error) {
	var n json.Number
	if err := json.Unmarshal(raw, &n); err == nil {
		return n.Int64()
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return 0, err
	}
	return strconv.ParseInt(s, 10, 64)
}

func rawFloat(raw json.RawMessage) (float64, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return strconv.ParseFloat(s, 64)
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, err
	}
	return n.Float64()
}

func BuildSnapshot(symbol, interval string, bars []Bar, now time.Time, maxStale time.Duration) Snapshot {
	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		Source:        "binance-usdm-public-klines",
		Symbol:        symbol,
		Interval:      interval,
		FetchedAt:     now.UTC().Format(time.RFC3339Nano),
		Bars:          bars,
		Gaps:          []Gap{},
	}
	d, ok := intervalDurations[interval]
	if !ok {
		snap.Error = "unsupported interval"
		return snap
	}
	if maxStale <= 0 {
		maxStale = 2 * d
	}
	if len(bars) > 0 {
		snap.FirstOpenTime = bars[0].OpenTime
		snap.LastCloseTime = bars[len(bars)-1].CloseTime
	}
	// Bars from the parser are already ordered; this check also guards callers
	// that assemble bars directly.
	for i := 1; i < len(bars); i++ {
		if bars[i].OpenTime <= bars[i-1].OpenTime {
			snap.Error = "bars out of order or duplicate"
			break
		}
		if bars[i].OpenTime-bars[i-1].OpenTime > d.Milliseconds() {
			snap.Gaps = append(snap.Gaps, Gap{
				PrevCloseTime: bars[i-1].CloseTime,
				NextOpenTime:  bars[i].OpenTime,
			})
		}
	}
	if len(bars) > 0 {
		snap.Fresh = bars[len(bars)-1].CloseTime >= now.Add(-maxStale).UnixMilli()
	}
	snap.Ready = len(bars) > 0 && len(snap.Gaps) == 0 && snap.Fresh && snap.Error == ""
	snap.ContentHash = contentHash(snap)
	return snap
}

func contentHash(snap Snapshot) string {
	copySnap := snap
	copySnap.ContentHash = ""
	payload, _ := json.Marshal(copySnap)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

type Fetcher interface {
	Fetch(ctx context.Context, symbol, interval string) ([]byte, error)
}

type BinanceFetcher struct {
	BaseURL string
	Client  *http.Client
}

func NewBinanceFetcher(proxy string) *BinanceFetcher {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if proxy != "" {
		if u, err := url.Parse(proxy); err == nil {
			transport.Proxy = http.ProxyURL(u)
		}
	}
	return &BinanceFetcher{
		BaseURL: "https://fapi.binance.com",
		Client:  &http.Client{Timeout: 20 * time.Second, Transport: transport},
	}
}

func (f *BinanceFetcher) Fetch(ctx context.Context, symbol, interval string) ([]byte, error) {
	u, err := url.Parse(strings.TrimRight(f.BaseURL, "/") + "/fapi/v1/klines")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("symbol", symbol)
	q.Set("interval", interval)
	q.Set("limit", "500")
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "emx-marketdata/read-only")
	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s %s: %w", symbol, interval, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s %s: HTTP %d", symbol, interval, resp.StatusCode)
	}
	// Guard against accidental giant payloads. 500 klines is far below this.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20+1))
	if err != nil {
		return nil, err
	}
	if len(body) > 8<<20 {
		return nil, errors.New("kline payload exceeds 8 MiB limit")
	}
	return body, nil
}

type Service struct {
	Fetcher   Fetcher
	Store     *Store
	Now       func() time.Time
	Symbols   []string
	Intervals []string
	MaxStale  time.Duration

	mu    sync.RWMutex
	snaps map[string]Snapshot
}

func NewService(fetcher Fetcher, store *Store, symbols, intervals []string, maxStale time.Duration) *Service {
	return &Service{
		Fetcher: fetcher, Store: store, Now: time.Now,
		Symbols: symbols, Intervals: intervals, MaxStale: maxStale,
		snaps: map[string]Snapshot{},
	}
}

func key(symbol, interval string) string { return symbol + "|" + interval }

func (s *Service) Refresh(ctx context.Context) error {
	var errs []error
	for _, symbol := range s.Symbols {
		for _, interval := range s.Intervals {
			now := s.Now()
			payload, err := s.Fetcher.Fetch(ctx, symbol, interval)
			if err != nil {
				s.mu.Lock()
				s.snaps[key(symbol, interval)] = failedSnapshot(symbol, interval, now, err)
				s.mu.Unlock()
				errs = append(errs, fmt.Errorf("%s %s: %w", symbol, interval, err))
				continue
			}
			bars, err := ParseKlines(payload, symbol, interval, now)
			if err != nil {
				s.mu.Lock()
				s.snaps[key(symbol, interval)] = failedSnapshot(symbol, interval, now, err)
				s.mu.Unlock()
				errs = append(errs, fmt.Errorf("%s %s: %w", symbol, interval, err))
				continue
			}
			if s.Store != nil {
				if _, err := s.Store.Append(symbol, interval, bars); err != nil {
					s.mu.Lock()
					s.snaps[key(symbol, interval)] = failedSnapshot(symbol, interval, now, err)
					s.mu.Unlock()
					errs = append(errs, fmt.Errorf("%s %s: %w", symbol, interval, err))
					continue
				}
			}
			snap := BuildSnapshot(symbol, interval, bars, now, s.MaxStale)
			s.mu.Lock()
			s.snaps[key(symbol, interval)] = snap
			s.mu.Unlock()
		}
	}
	return errors.Join(errs...)
}

func failedSnapshot(symbol, interval string, now time.Time, err error) Snapshot {
	return Snapshot{
		SchemaVersion: SchemaVersion, Source: "binance-usdm-public-klines",
		Symbol: symbol, Interval: interval, FetchedAt: now.UTC().Format(time.RFC3339Nano),
		Bars: []Bar{}, Gaps: []Gap{}, Error: err.Error(),
	}
}

func (s *Service) Snapshot(symbol, interval string) (Snapshot, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snap, ok := s.snaps[key(symbol, interval)]
	return snap, ok
}

func (s *Service) Ready() (bool, []string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var failures []string
	for _, symbol := range s.Symbols {
		for _, interval := range s.Intervals {
			snap, ok := s.snaps[key(symbol, interval)]
			if !ok {
				failures = append(failures, symbol+" "+interval+": not fetched")
			} else if !snap.Ready {
				reason := snap.Error
				if reason == "" {
					reason = "stale or gaps"
				}
				failures = append(failures, symbol+" "+interval+": "+reason)
			}
		}
	}
	sort.Strings(failures)
	return len(failures) == 0, failures
}

type Store struct {
	dir string
	mu  sync.Mutex
}

func NewStore(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("empty data dir")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

func (s *Store) path(symbol, interval string) string {
	return filepath.Join(s.dir, symbol+"_"+interval+".jsonl")
}

func (s *Store) Append(symbol, interval string, bars []Bar) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := s.path(symbol, interval)
	seen := map[int64]bool{}
	if data, err := os.ReadFile(path); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var b Bar
			if err := json.Unmarshal([]byte(line), &b); err != nil {
				return 0, fmt.Errorf("corrupt store %s: %w", path, err)
			}
			seen[b.CloseTime] = true
		}
	} else if !os.IsNotExist(err) {
		return 0, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	appended := 0
	for _, b := range bars {
		if seen[b.CloseTime] {
			continue
		}
		line, err := json.Marshal(b)
		if err != nil {
			return appended, err
		}
		if _, err := f.Write(append(line, '\n')); err != nil {
			return appended, err
		}
		seen[b.CloseTime] = true
		appended++
	}
	if appended > 0 {
		if err := f.Sync(); err != nil {
			return appended, err
		}
	}
	return appended, nil
}
