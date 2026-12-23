package ktb

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func sampleCacheBars154() []domain.Bar {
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

func TestStrictLoadValid(t *testing.T) {
	tmp := t.TempDir()
	if err := os.Setenv("KTB_CACHE_DIR", tmp); err != nil {
		t.Fatalf("failed to set KTB_CACHE_DIR: %v", err)
	}
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "ABC"
	bars := sampleCacheBars154()
	_, err := SaveHistoricalCache(instrument, bars)
	if err != nil {
		t.Fatalf("SaveHistoricalCache error: %v", err)
	}

	loaded, err := LoadHistoricalCacheStrict(instrument)
	if err != nil {
		t.Fatalf("LoadHistoricalCacheStrict error: %v", err)
	}
	if !reflect.DeepEqual(bars, loaded) {
		t.Fatalf("loaded bars do not match expected")
	}
}

func TestMissingManifest(t *testing.T) {
	tmp := t.TempDir()
	if err := os.Setenv("KTB_CACHE_DIR", tmp); err != nil {
		t.Fatalf("set env: %v", err)
	}
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "DEF"
	bars := sampleCacheBars154()
	_, err := SaveHistoricalCache(instrument, bars)
	if err != nil {
		t.Fatalf("SaveHistoricalCache error: %v", err)
	}
	// Remove manifest
	if err := os.Remove(filepath.Join(tmp, "manifest.json")); err != nil {
		t.Fatalf("remove manifest: %v", err)
	}

	_, err = LoadHistoricalCacheStrict(instrument)
	if err == nil {
		t.Fatalf("expected error due to missing manifest")
	}
}

func TestIncorrectHash(t *testing.T) {
	tmp := t.TempDir()
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "GHI"
	bars := sampleCacheBars154()
	_, err := SaveHistoricalCache(instrument, bars)
	if err != nil {
		t.Fatalf("SaveHistoricalCache error: %v", err)
	}
	// Corrupt manifest hash
	_, err = os.ReadFile(filepath.Join(tmp, "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	corrupt := []byte(fmt.Sprintf("{\"%s\":\"%s\"}", instrument, "deadbeef"))
	if err := os.WriteFile(filepath.Join(tmp, "manifest.json"), corrupt, 0644); err != nil {
		t.Fatalf("write corrupt manifest: %v", err)
	}

	_, err = LoadHistoricalCacheStrict(instrument)
	if err == nil {
		t.Fatalf("expected error due to incorrect hash")
	}
}

func TestTruncatedContent(t *testing.T) {
	tmp := t.TempDir()
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "JKL"
	bars := sampleCacheBars154()
	_, err := SaveHistoricalCache(instrument, bars)
	if err != nil {
		t.Fatalf("SaveHistoricalCache error: %v", err)
	}
	// Truncate file
	path := filepath.Join(tmp, fmt.Sprintf("%s.json", instrument))
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if len(raw) == 0 {
		t.Fatalf("empty file, cannot truncate")
	}
	if err := os.WriteFile(path, raw[:len(raw)-1], 0644); err != nil {
		t.Fatalf("write truncated: %v", err)
	}

	_, err = LoadHistoricalCacheStrict(instrument)
	if err == nil {
		t.Fatalf("expected error due to truncated content")
	}
}

func TestInstrumentMismatch(t *testing.T) {
	tmp := t.TempDir()
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "MNO"
	bars := sampleCacheBars154()
	_, err := SaveHistoricalCache(instrument, bars)
	if err != nil {
		t.Fatalf("SaveHistoricalCache error: %v", err)
	}

	_, err = LoadHistoricalCacheStrict("PQR")
	if err == nil {
		t.Fatalf("expected error due to instrument mismatch")
	}
}

func TestLegacyCompatibility(t *testing.T) {
	tmp := t.TempDir()
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "STU"
	bars := sampleCacheBars154()
	_, err := SaveHistoricalCache(instrument, bars)
	if err != nil {
		t.Fatalf("SaveHistoricalCache error: %v", err)
	}

	loaded, err := LegacyLoadHistoricalCache(instrument)
	if err != nil {
		t.Fatalf("LegacyLoadHistoricalCache error: %v", err)
	}
	if !reflect.DeepEqual(bars, loaded) {
		t.Fatalf("legacy load mismatch")
	}
}
