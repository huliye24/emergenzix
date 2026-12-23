package ktb

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"sync"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func makeBar(instrument string) domain.Bar {
	return domain.Bar{
		Instrument:    instrument,
		Interval:      "1h",
		OpenTime:      0,
		CloseTime:     0,
		Open:          0.0,
		High:          0.0,
		Low:           0.0,
		Close:         0.0,
		Volume:        0.0,
		QuoteVolume:   0.0,
		TakerBuyQuote: 0.0,
	}
}

// Test that concurrent writes of different instruments correctly update manifest without loss.
func TestV1T154_2_ConcurrentDifferentInstruments(t *testing.T) {
	tmp := t.TempDir()
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	bars := []domain.Bar{makeBar("BTC")}
	instruments := []string{"BTC", "ETH"}

	var wg sync.WaitGroup
	hashes := make(map[string]string, len(instruments))
	var mu sync.Mutex

	for _, inst := range instruments {
		wg.Add(1)
		go func(inst string) {
			defer wg.Done()
			h, err := SaveHistoricalCache(inst, bars)
			if err != nil {
				t.Errorf("SaveHistoricalCache %s returned error: %v", inst, err)
				return
			}
			mu.Lock()
			hashes[inst] = h
			mu.Unlock()
		}(inst)
	}
	wg.Wait()

	// Verify manifest
	const manifestPath = "manifest.json"
	data, err := os.ReadFile(tmp + "/" + manifestPath)
	if err != nil {
		t.Fatalf("reading manifest: %v", err)
	}
	var manifest map[string]string
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}
	for _, inst := range instruments {
		if _, ok := manifest[inst]; !ok {
			t.Errorf("manifest missing key %s", inst)
		}
		// Verify returned hash matches stored hash
		expected, _ := hashes[inst]
		if expected != manifest[inst] {
			t.Errorf("hash mismatch for %s: expected %s got %s", inst, expected, manifest[inst])
		}
	}

	// Verify cache files are readable and hash matches
	for _, inst := range instruments {
		loaded, err := LoadHistoricalCache(inst)
		if err != nil {
			t.Errorf("LoadHistoricalCache %s error: %v", inst, err)
			continue
		}
		if len(loaded) == 0 {
			t.Errorf("no bars loaded for %s", inst)
			continue
		}
		// Compare hash of loaded file to expected hash
		rec := HistoricalRecord{Instrument: inst, Bars: bars}
		raw, _ := json.Marshal(rec)
		h := sha256.Sum256(raw)
		if hex.EncodeToString(h[:]) != hashes[inst] {
			t.Errorf("hash mismatch after load for %s", inst)
		}
	}
}
