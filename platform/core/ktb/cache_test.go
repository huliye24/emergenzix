package ktb

import (
    "os"
    "path/filepath"
    "reflect"
    "testing"

    "github.com/huliye24/emergenzix/platform/core/domain"
)

func sampleBars() []domain.Bar {
    return []domain.Bar{{
        Instrument:    "XYZ",
        Interval:      "1m",
        OpenTime:      0,
        CloseTime:     0,
        Open:          100.0,
        High:          110.0,
        Low:           90.0,
        Close:         105.0,
        Volume:        10.0,
        QuoteVolume:   1050.0,
        TakerBuyQuote: 500.0,
    }}
}

func TestSaveAndLoadHistoricalCache(t *testing.T) {
    tmp, err := os.MkdirTemp("", "ktb-cache-test-")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(tmp)
    os.Setenv("KTB_CACHE_DIR", tmp)
    defer os.Unsetenv("KTB_CACHE_DIR")

    bars := sampleBars()
    instrument := "ABC"
    hash, err := SaveHistoricalCache(instrument, bars)
    if err != nil {
        t.Fatalf("SaveHistoricalCache error: %v", err)
    }
    if hash == "" {
        t.Fatalf("expected non-empty hash")
    }
    ok, err := VerifyCacheHash(instrument, hash)
    if err != nil || !ok {
        t.Fatalf("hash verification failed: %v %v", err, !ok)
    }
    loaded, err := LoadHistoricalCache(instrument)
    if err != nil {
        t.Fatalf("LoadHistoricalCache error: %v", err)
    }
    if !reflect.DeepEqual(bars, loaded) {
        t.Fatalf("loaded bars differ from original")
    }
}

func TestMissingInstrument(t *testing.T) {
    if _, err := SaveHistoricalCache("", sampleBars()); err == nil {
        t.Fatalf("expected error for missing instrument")
    }
}

func TestMalformedManifest(t *testing.T) {
    tmp, err := os.MkdirTemp("", "ktb-cache-test-")
    if err != nil {
        t.Fatalf("failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(tmp)
    os.Setenv("KTB_CACHE_DIR", tmp)
    defer os.Unsetenv("KTB_CACHE_DIR")

    // Write bad manifest
    if err := os.WriteFile(filepath.Join(tmp, "manifest.json"), []byte("{invalid}"), 0644); err != nil {
        t.Fatalf("failed to write bad manifest: %v", err)
    }
    if _, err := SaveHistoricalCache("DEF", sampleBars()); err == nil {
        t.Fatalf("expected error due to malformed manifest")
    }
}
