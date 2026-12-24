package historical

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func btcReadinessFixture(t *testing.T) (BTCReadinessManifest, []domain.Bar, []domain.Bar) {
	t.Helper()
	const hour int64 = 3_600_000
	m := BTCReadinessManifest{DatasetID: "fixture-v1", Source: "synthetic", Instrument: "BTCUSDT", Interval: "1h",
		CutoffMs: 10 * hour, Train: BTCReadinessRange{0, 3 * hour}, Development: BTCReadinessRange{6 * hour, 9 * hour}, SealedTest: BTCReadinessRange{12 * hour, 15 * hour},
		ForecastHorizonsBars: []int64{1, 2}, PurgeBars: 2, EmbargoBars: 1}
	makeRange := func(w BTCReadinessRange) []domain.Bar {
		var bars []domain.Bar
		for tm := w.StartMs; tm < w.EndMs; tm += hour {
			bars = append(bars, domain.Bar{Instrument: "BTCUSDT", Interval: "1h", OpenTime: tm, CloseTime: tm + hour, Open: 10, High: 12, Low: 9, Close: 11, Volume: 2, QuoteVolume: 20, TakerBuyQuote: 10})
		}
		return bars
	}
	train, dev := makeRange(m.Train), makeRange(m.Development)
	var err error
	m.ExpectedBarsSHA256, err = BTCReadinessBarsSHA256(train, dev)
	if err != nil {
		t.Fatal(err)
	}
	return m, train, dev
}

func TestBTCReadinessValidFrozenContract(t *testing.T) {
	m, train, dev := btcReadinessFixture(t)
	beforeTrain, beforeDev := append([]domain.Bar(nil), train...), append([]domain.Bar(nil), dev...)
	a, b := AuditBTCReadiness(m, train, dev), AuditBTCReadiness(m, train, dev)
	if !a.Ready || !reflect.DeepEqual(a, b) || a.BarsSHA256 != m.ExpectedBarsSHA256 || len(a.ProtocolSHA256) != 64 || a.ModelReady || a.OrderPermission {
		t.Fatalf("unexpected audit: %+v", a)
	}
	if !reflect.DeepEqual(train, beforeTrain) || !reflect.DeepEqual(dev, beforeDev) {
		t.Fatal("input mutated")
	}
	if _, err := json.Marshal(a); err != nil {
		t.Fatal(err)
	}
	changed := m
	changed.ForecastHorizonsBars = []int64{1}
	if x := AuditBTCReadiness(changed, train, dev); !x.Ready || x.ProtocolSHA256 == a.ProtocolSHA256 {
		t.Fatalf("horizon not bound: %+v", x)
	}
	changed = m
	changed.SealedTest.EndMs += 3_600_000
	if x := AuditBTCReadiness(changed, train, dev); !x.Ready || x.ProtocolSHA256 == a.ProtocolSHA256 {
		t.Fatalf("sealed metadata not bound: %+v", x)
	}
	altered := append([]domain.Bar(nil), train...)
	altered[0].Volume++
	x := AuditBTCReadiness(m, altered, dev)
	if x.Ready || x.BarsSHA256 == a.BarsSHA256 {
		t.Fatal("changed data accepted")
	}
}

func TestBTCReadinessRejectsInvalidEvidence(t *testing.T) {
	const hour int64 = 3_600_000
	cases := []struct {
		name, code string
		change     func(*BTCReadinessManifest, *[]domain.Bar, *[]domain.Bar)
	}{
		{"missing identity", "MISSING_IDENTITY", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.Source = "" }},
		{"instrument", "UNSUPPORTED_INSTRUMENT", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.Instrument = "ETHUSDT" }},
		{"interval", "UNSUPPORTED_INTERVAL", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.Interval = "15s" }},
		{"missing bars", "COVERAGE_MISMATCH", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { *a = (*a)[:2] }},
		{"empty bars", "EMPTY_DATA", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { *a = nil }},
		{"duplicate", "DUPLICATE_OR_OUT_OF_ORDER", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[1] = (*a)[0] }},
		{"out of order", "DUPLICATE_OR_OUT_OF_ORDER", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[0], (*a)[1] = (*a)[1], (*a)[0] }},
		{"misaligned", "BAR_TIME_INVALID", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[1].OpenTime++ }},
		{"wrong interval", "BAR_IDENTITY_MISMATCH", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[0].Interval = "4h" }},
		{"nonfinite OHLC", "BAR_OHLC_INVALID", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[0].Open = math.NaN() }},
		{"invalid high", "BAR_OHLC_INVALID", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[0].High = 8 }},
		{"negative volume", "BAR_VOLUME_INVALID", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[0].Volume = -1 }},
		{"nonfinite volume", "BAR_VOLUME_INVALID", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[0].QuoteVolume = math.Inf(1) }},
		{"stale coverage", "COVERAGE_MISMATCH", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.Development.EndMs += hour }},
		{"after cutoff", "BAR_AFTER_CUTOFF", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.CutoffMs = 8 * hour }},
		{"overlap", "PARTITION_OVERLAP", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.Development.StartMs = 2 * hour }},
		{"gap", "INSUFFICIENT_PURGE_EMBARGO", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.SealedTest.StartMs = 11 * hour }},
		{"sealed access", "SEALED_ACCESS", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*b)[2].CloseTime = 13 * hour }},
		{"no horizon", "INVALID_HORIZON", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.ForecastHorizonsBars = nil }},
		{"bad purge", "INVALID_PURGE_EMBARGO", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.PurgeBars = 1 }},
		{"unbounded gap", "INVALID_PURGE_EMBARGO", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.PurgeBars = math.MaxInt64 }},
		{"missing digest", "EXPECTED_HASH_INVALID", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { m.ExpectedBarsSHA256 = "" }},
		{"tamper digest", "DATA_HASH_MISMATCH", func(m *BTCReadinessManifest, a, b *[]domain.Bar) { (*a)[0].Volume++ }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, a, b := btcReadinessFixture(t)
			tc.change(&m, &a, &b)
			r := AuditBTCReadiness(m, a, b)
			if r.Ready || r.ModelReady || r.OrderPermission {
				t.Fatalf("invalid evidence accepted: %+v", r)
			}
			for _, v := range r.Violations {
				if v.Code == tc.code {
					return
				}
			}
			t.Fatalf("missing %s in %+v", tc.code, r.Violations)
		})
	}
}

func TestBTCReadinessZeroValueFailsClosed(t *testing.T) {
	r := AuditBTCReadiness(BTCReadinessManifest{}, nil, nil)
	if r.Ready || len(r.Violations) == 0 || r.ModelReady || r.OrderPermission {
		t.Fatalf("empty accepted: %+v", r)
	}
}

// Corrupting an unauthorized payload must not change metadata-only findings
// or yield any digest: sealed content is never inspected by the audit.
func TestBTCReadinessUnauthorizedPayloadNotInspected(t *testing.T) {
	m, train, dev := btcReadinessFixture(t)
	dev[2].OpenTime = m.SealedTest.StartMs
	dev[2].CloseTime = m.SealedTest.StartMs + 3_600_000
	first := AuditBTCReadiness(m, train, dev)
	dev[2].Open = math.NaN()
	dev[2].Volume = math.Inf(1)
	second := AuditBTCReadiness(m, train, dev)
	if first.Ready || first.BarsSHA256 != "" || !reflect.DeepEqual(first, second) {
		t.Fatalf("unauthorized content affected the result: %+v vs %+v", first, second)
	}
}
