package ktb

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// LoadHistoricalCacheStrict loads the historical cache for the given instrument
// while performing strict integrity checks. It verifies the presence of a
// manifest entry, that the hash matches, that the file content is well
// formed, and that the instrument stored in the file matches the requested
// instrument. It returns an error if any check fails.
func LoadHistoricalCacheStrict(instrument string) ([]domain.Bar, error) {
	cacheDir := getCacheDir()
	if instrument == "" {
		return nil, fmt.Errorf("instrument required")
	}

	// Verify manifest exists and contains an entry for this instrument.
	m, err := getManifest()
	if err != nil {
		return nil, fmt.Errorf("could not read manifest: %w", err)
	}
	hash, ok := m[instrument]
	if !ok {
		return nil, fmt.Errorf("manifest missing hash for instrument %s", instrument)
	}

	path := filepath.Join(cacheDir, fmt.Sprintf("%s.json", instrument))
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read cache file: %w", err)
	}

	// Verify hash matches manifest.
	h := sha256.Sum256(raw)
	if hex.EncodeToString(h[:]) != hash {
		return nil, fmt.Errorf("cache hash mismatch for instrument %s", instrument)
	}

	var rec HistoricalRecord
	if err = json.Unmarshal(raw, &rec); err != nil {
		return nil, fmt.Errorf("invalid cache data for instrument %s: %w", instrument, err)
	}

	// Verify the top-level instrument matches.
	if rec.Instrument != instrument {
		return nil, fmt.Errorf("instrument in cache %s does not match requested %s", rec.Instrument, instrument)
	}

	return rec.Bars, nil
}

// LegacyLoadHistoricalCache is maintained for backward compatibility.
// It behaves identically to LoadHistoricalCache but performs no strict checks.
func LegacyLoadHistoricalCache(instrument string) ([]domain.Bar, error) {
	return LoadHistoricalCache(instrument)
}

// LegacyVerifyCacheHash is kept for backward compatibility. It delegates to
// VerifyCacheHash and should not be used for strict validation.
func LegacyVerifyCacheHash(instrument, expected string) (bool, error) {
	return VerifyCacheHash(instrument, expected)
}
