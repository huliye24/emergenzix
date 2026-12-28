package ktb

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

var manifestMu sync.Mutex

// getCacheDir retrieves the cache directory from the environment variable.
func getCacheDir() string {
	return os.Getenv("KTB_CACHE_DIR")
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer func() { _ = tmp.Close() }()
	if _, err = tmp.Write(data); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err = tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

type HistoricalRecord struct {
	Instrument string       `json:"instrument"`
	Bars       []domain.Bar `json:"bars"`
}

func SaveHistoricalCache(instrument string, bars []domain.Bar) (string, error) {
	cacheDir := getCacheDir()
	if instrument == "" {
		return "", fmt.Errorf("instrument required")
	}
	rec := HistoricalRecord{Instrument: instrument, Bars: bars}
	data, err := json.Marshal(rec)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(cacheDir, 0755); err != nil {
		return "", err
	}
	path := filepath.Join(cacheDir, fmt.Sprintf("%s.json", instrument))
	if err = writeFileAtomic(path, data); err != nil {
		return "", err
	}
	h := sha256.Sum256(data)
	if err = updateManifest(instrument, hex.EncodeToString(h[:])); err != nil {
		return "", err
	}
	return hex.EncodeToString(h[:]), nil
}

func LoadHistoricalCache(instrument string) ([]domain.Bar, error) {
	cacheDir := getCacheDir()
	if instrument == "" {
		return nil, fmt.Errorf("instrument required")
	}
	path := filepath.Join(cacheDir, fmt.Sprintf("%s.json", instrument))
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rec HistoricalRecord
	if err = json.Unmarshal(raw, &rec); err != nil {
		return nil, err
	}
	return rec.Bars, nil
}

func getManifest() (map[string]string, error) {
	cacheDir := getCacheDir()
	path := filepath.Join(cacheDir, "manifest.json")
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	var m map[string]string
	if err = json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func updateManifest(instrument, hash string) error {
	manifestMu.Lock()
	defer manifestMu.Unlock()
	cacheDir := getCacheDir()
	m, err := getManifest()
	if err != nil {
		return err
	}
	m[instrument] = hash
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(cacheDir, "manifest.json"), data)
}

func VerifyCacheHash(instrument, expected string) (matches bool, err error) {
	cacheDir := getCacheDir()
	path := filepath.Join(cacheDir, fmt.Sprintf("%s.json", instrument))
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer func() {
		// Close on all paths. Never report a pass if closing the opened
		// handle failed, and preserve the first read error if present.
		if closeErr := file.Close(); closeErr != nil && err == nil {
			matches, err = false, closeErr
		}
	}()
	h := sha256.New()
	// Small files use only a 4 KiB buffer; after two read attempts,
	// continue streaming the same open handle with io.Copy's bounded
	// transfer buffer. No second open, seek, or re-read of source bytes.
	buf := make([]byte, 4096)
	for i := 0; i < 2; i++ {
		n, readErr := file.Read(buf)
		if n > 0 {
			_, _ = h.Write(buf[:n]) // hash.Hash.Write never returns an error.
		}
		if readErr == io.EOF {
			return hex.EncodeToString(h.Sum(nil)) == expected, nil
		}
		if readErr != nil {
			return false, readErr
		}
	}
	if _, err = io.Copy(h, file); err != nil {
		return false, err
	}
	return hex.EncodeToString(h.Sum(nil)) == expected, nil
}
