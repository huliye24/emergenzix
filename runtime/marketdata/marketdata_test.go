package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func klineRow(open int64, openTime, closeTime int64, price string) string {
	return fmt.Sprintf(`[%d,"%s","%s","%s","%s","10.0",%d,"1000","10","5","500","0"]`,
		openTime, price, price, price, price, closeTime)
}

func fixtureNow() time.Time {
	return time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
}

func TestParseKlinesExcludesFormingBar(t *testing.T) {
	now := fixtureNow()
	ms := func(tm time.Time) int64 { return tm.UnixMilli() }
	closed := []string{
		klineRow(ms(now.Add(-48*time.Hour)), ms(now.Add(-48*time.Hour)), ms(now.Add(-24*time.Hour)), "100"),
		klineRow(ms(now.Add(-24*time.Hour)), ms(now.Add(-24*time.Hour)), ms(now.Add(-time.Hour)), "101"),
		klineRow(ms(now.Add(-time.Hour)), ms(now.Add(-time.Hour)), ms(now.Add(1*time.Hour)), "102"),
	}
	bars, err := ParseKlines([]byte("["+strings.Join(closed, ",")+"]"), "BTCUSDT", "1d", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 2 {
		t.Fatalf("want 2 closed bars, got %d", len(bars))
	}
}

func TestParseKlinesRejectsDuplicateAndUnsupportedInterval(t *testing.T) {
	now := fixtureNow()
	ms := func(tm time.Time) int64 { return tm.UnixMilli() }
	row := klineRow(101, ms(now.Add(-48*time.Hour)), ms(now.Add(-24*time.Hour)), "100")
	if _, err := ParseKlines([]byte("["+row+","+row+"]"), "BTCUSDT", "1d", now); err == nil {
		t.Fatal("duplicate rows must fail")
	}
	if _, err := ParseKlines([]byte("["+row+"]"), "BTCUSDT", "2d", now); err == nil {
		t.Fatal("unsupported interval must fail")
	}
}

type staticFetcher struct {
	payload []byte
	err     error
}

func (s staticFetcher) Fetch(context.Context, string, string) ([]byte, error) {
	return s.payload, s.err
}

func TestSnapshotReadinessAndGap(t *testing.T) {
	now := fixtureNow()
	bars := []Bar{
		{OpenTime: now.Add(-72 * time.Hour).UnixMilli(), CloseTime: now.Add(-48 * time.Hour).UnixMilli(), Open: 1, High: 1, Low: 1, Close: 1, Volume: 1},
		{OpenTime: now.Add(-24 * time.Hour).UnixMilli(), CloseTime: now.Add(-time.Hour).UnixMilli(), Open: 2, High: 2, Low: 2, Close: 2, Volume: 1},
	}
	snap := BuildSnapshot("BTCUSDT", "1d", bars, now, 0)
	if snap.Ready {
		t.Fatal("gap snapshot must not be ready")
	}
	if len(snap.Gaps) == 0 {
		t.Fatal("expected gap")
	}
}

func TestStoreAppendIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	bars := []Bar{{OpenTime: 1, CloseTime: 2, Open: 1, High: 1, Low: 1, Close: 1, Volume: 1}}
	if n, err := store.Append("BTCUSDT", "1d", bars); err != nil || n != 1 {
		t.Fatalf("first append: n=%d err=%v", n, err)
	}
	if n, err := store.Append("BTCUSDT", "1d", bars); err != nil || n != 0 {
		t.Fatalf("second append: n=%d err=%v", n, err)
	}
}

func TestHTTPReadOnlySnapshot(t *testing.T) {
	now := fixtureNow()
	ms := func(tm time.Time) int64 { return tm.UnixMilli() }
	rows := []string{
		klineRow(ms(now.Add(-48*time.Hour)), ms(now.Add(-48*time.Hour)), ms(now.Add(-24*time.Hour)), "100"),
		klineRow(ms(now.Add(-24*time.Hour)), ms(now.Add(-24*time.Hour)), ms(now.Add(-time.Hour)), "101"),
	}
	svc := NewService(staticFetcher{payload: []byte("[" + strings.Join(rows, ",") + "]")}, nil,
		[]string{"BTCUSDT"}, []string{"1d"}, 0)
	svc.Now = func() time.Time { return now }
	if err := svc.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(svc)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/snapshot?symbol=BTCUSDT&interval=1d", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("snapshot HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var snap Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.SchemaVersion != SchemaVersion || !snap.Ready || len(snap.Bars) != 2 {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/snapshot", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST snapshot should be 405, got %d", rec.Code)
	}
}
