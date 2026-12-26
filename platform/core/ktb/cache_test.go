package ktb

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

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

func file159(t testing.TB, n int) string {
	dir := t.TempDir()
	t.Setenv("KTB_CACHE_DIR", dir)
	data := bytes.Repeat([]byte{0, 255, 10, 32}, n/4)
	if e := os.WriteFile(filepath.Join(dir, "x.json"), data, 0600); e != nil {
		t.Fatal(e)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
func TestCache159Bytes(t *testing.T) {
	for _, n := range []int{0, 4, 1 << 20} {
		h := file159(t, n)
		for _, s := range []string{h, strings.ToUpper(h), "bad", ""} {
			if ok, e := VerifyCacheHash("x", s); e != nil || ok != (h == s) {
				t.Fatal(n, s, e)
			}
		}
		if _, e := VerifyCacheHash("y", h); !errors.Is(e, os.ErrNotExist) {
			t.Fatal(e)
		}
		if err := os.WriteFile(filepath.Join(getCacheDir(), "x.json"), []byte("changed"), 0600); err != nil {
			t.Fatal(err)
		}
		if ok, e := VerifyCacheHash("x", h); ok || e != nil {
			t.Fatal(ok, e)
		}
	}
}
func BenchmarkCache159(b *testing.B) {
	for _, n := range []int{4096, 1 << 20, 16 << 20} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			h := file159(b, n)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if ok, e := VerifyCacheHash("x", h); !ok || e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
