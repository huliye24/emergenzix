package ktb

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

// Additional tests for VerifyCacheHash
func TestEmptyFile(t *testing.T) {
	tmp, err := os.MkdirTemp("", "ktb-cache-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "empty"
	path := filepath.Join(tmp, instrument+".json")
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		panic(err)
	}

	h := sha256.Sum256([]byte{})
	ok, err := VerifyCacheHash(instrument, hex.EncodeToString(h[:]))
	if err != nil || !ok {
		t.Fatalf("empty file hash verification failed: %v %v", err, !ok)
	}
}

func TestExactHash(t *testing.T) {
	tmp, err := os.MkdirTemp("", "ktb-cache-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "exact"
	data := []byte("sample data")
	path := filepath.Join(tmp, instrument+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}

	h := sha256.Sum256(data)
	ok, err := VerifyCacheHash(instrument, hex.EncodeToString(h[:]))
	if err != nil || !ok {
		t.Fatalf("hash should match: %v %v", err, !ok)
	}
}

func TestMismatchedHash(t *testing.T) {
	tmp, err := os.MkdirTemp("", "ktb-cache-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "mismatch"
	data := []byte("data")
	path := filepath.Join(tmp, instrument+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}

	sum := sha256.Sum256(data)
	correct := hex.EncodeToString(sum[:])
	wrong := "0000000000000000000000000000000000000000000000000000000000000000"
	ok, err := VerifyCacheHash(instrument, wrong)
	if err == nil && ok {
		t.Fatalf("verification should have failed for mismatched hash")
	}
	// compare with correct hash to ensure false
	ok, err = VerifyCacheHash(instrument, correct)
	if err != nil || !ok {
		t.Fatalf("verification should succeed with correct hash")
	}
}

func TestUppercaseHash(t *testing.T) {
	tmp, err := os.MkdirTemp("", "ktb-cache-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "uppercase"
	data := []byte("some data")
	path := filepath.Join(tmp, instrument+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}

	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	upper := strings.ToUpper(hash)
	ok, err := VerifyCacheHash(instrument, upper)
	if err == nil && ok {
		t.Fatalf("verification should have failed for uppercase hash")
	}
}

func TestAlteredBytes(t *testing.T) {
	tmp, err := os.MkdirTemp("", "ktb-cache-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "altered"
	data1 := []byte("first")
	path := filepath.Join(tmp, instrument+".json")
	if err := os.WriteFile(path, data1, 0644); err != nil {
		panic(err)
	}

	h1 := sha256.Sum256(data1)
	ok, err := VerifyCacheHash(instrument, hex.EncodeToString(h1[:]))
	if err != nil || !ok {
		t.Fatalf("initial verification failed")
	}

	// overwrite file with different data
	target := []byte("second")
	if err := os.WriteFile(path, target, 0644); err != nil {
		panic(err)
	}

	ok, err = VerifyCacheHash(instrument, hex.EncodeToString(h1[:]))
	if err == nil && ok {
		t.Fatalf("verification should have failed after altering bytes")
	}
}

func TestMissingFile(t *testing.T) {
	tmp, err := os.MkdirTemp("", "ktb-cache-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "doesnotexist"
	_, err = VerifyCacheHash(instrument, "anyhash")
	if err == nil {
		t.Fatalf("expected error for missing file")
	}
}

func TestBinaryContent(t *testing.T) {
	tmp, err := os.MkdirTemp("", "ktb-cache-test-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	os.Setenv("KTB_CACHE_DIR", tmp)
	defer os.Unsetenv("KTB_CACHE_DIR")

	instrument := "binary"
	data := []byte{0x00, 0xFF, 0xAB, 0x00, 0x11}
	path := filepath.Join(tmp, instrument+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}

	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	ok, err := VerifyCacheHash(instrument, hash)
	if err != nil || !ok {
		t.Fatalf("binary content verification failed: %v %v", err, !ok)
	}
}

// Benchmarks
func BenchmarkVerifyCacheHash_4KiB(b *testing.B) {
	inst := "4k"
	size := 4 * 1024
	data := make([]byte, size)
	for i := 0; i < size; i++ {
		data[i] = 'A'
	}

	cacheDir := b.TempDir()
	os.Setenv("KTB_CACHE_DIR", cacheDir)
	defer os.Unsetenv("KTB_CACHE_DIR")
	path := filepath.Join(cacheDir, inst+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		b.Fatalf("write file: %v", err)
	}

	h := sha256.Sum256(data)
	expected := hex.EncodeToString(h[:])

	for i := 0; i < b.N; i++ {
		_, err := VerifyCacheHash(inst, expected)
		if err != nil {
			b.Fatalf("verify error: %v", err)
		}
	}
}

func BenchmarkVerifyCacheHash_1MiB(b *testing.B) {
	inst := "1m"
	size := 1 * 1024 * 1024
	data := make([]byte, size)
	for i := 0; i < size; i++ {
		data[i] = 'B'
	}

	cacheDir := b.TempDir()
	os.Setenv("KTB_CACHE_DIR", cacheDir)
	defer os.Unsetenv("KTB_CACHE_DIR")
	path := filepath.Join(cacheDir, inst+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		b.Fatalf("write file: %v", err)
	}

	h := sha256.Sum256(data)
	expected := hex.EncodeToString(h[:])

	for i := 0; i < b.N; i++ {
		_, err := VerifyCacheHash(inst, expected)
		if err != nil {
			b.Fatalf("verify error: %v", err)
		}
	}
}

func BenchmarkVerifyCacheHash_16MiB(b *testing.B) {
	inst := "16m"
	size := 16 * 1024 * 1024
	data := make([]byte, size)
	for i := 0; i < size; i++ {
		data[i] = 'C'
	}

	cacheDir := b.TempDir()
	os.Setenv("KTB_CACHE_DIR", cacheDir)
	defer os.Unsetenv("KTB_CACHE_DIR")
	path := filepath.Join(cacheDir, inst+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		b.Fatalf("write file: %v", err)
	}

	h := sha256.Sum256(data)
	expected := hex.EncodeToString(h[:])

	for i := 0; i < b.N; i++ {
		_, err := VerifyCacheHash(inst, expected)
		if err != nil {
			b.Fatalf("verify error: %v", err)
		}
	}
}

// The reference is exactly the former complete-byte read and SHA-256;
// preserve its original hex comparison, including malformed expectations.
func cache159Reference(instrument, expected string) (bool, error) {
	path := filepath.Join(getCacheDir(), fmt.Sprintf("%s.json", instrument))
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)) == expected, nil
}

func cache159Fixture(t testing.TB, n int) (string, string, []byte) {
	t.Helper()
	t.Setenv("KTB_CACHE_DIR", t.TempDir())
	p := filepath.Join(getCacheDir(), "x.json")
	// Non-UTF8, NUL, newline and space exercise complete raw-byte hashing.
	data := bytes.Repeat([]byte{0, 255, 10, 32}, (n+3)/4)[:n]
	if err := os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
	return p, fmt.Sprintf("%x", sha256.Sum256(data)), data
}

func TestCache159BytesReferenceAndImmutability(t *testing.T) {
	for _, n := range []int{0, 4, 4095, 4096, 4097, 8191, 8192, 8193, 1 << 20, 16 << 20} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			path, hash, original := cache159Fixture(t, n)
			for _, expect := range []string{hash, strings.ToUpper(hash), "not-a-hash", "", strings.Repeat("0", 64)} {
				want, refErr := cache159Reference("x", expect)
				got, err := VerifyCacheHash("x", expect)
				if refErr != nil || err != nil || got != want || got != (expect == hash) {
					t.Fatalf("hash comparison n=%d got=%v err=%v reference=%v %v", n, got, err, want, refErr)
				}
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(original, after) {
				t.Fatalf("hash verification mutated source bytes: %v", err)
			}
			if err := os.WriteFile(path, append(append([]byte(nil), original...), 0x88), 0600); err != nil {
				t.Fatal(err)
			}
			want, refErr := cache159Reference("x", hash)
			got, err := VerifyCacheHash("x", hash)
			if refErr != nil || err != nil || got != want || got {
				t.Fatalf("modified file accepted got=%v err=%v ref=%v %v", got, err, want, refErr)
			}
		})
	}
}

func TestCache159ReferencePathErrors(t *testing.T) {
	t.Setenv("KTB_CACHE_DIR", t.TempDir())
	// A missing path and a directory instead of raw data are portable
	// synthetic OS-error cases (no privilege or external path assumption).
	if err := os.Mkdir(filepath.Join(getCacheDir(), "directory.json"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"missing", "directory"} {
		want, refErr := cache159Reference(n, "")
		got, err := VerifyCacheHash(n, "")
		var refPath, gotPath *os.PathError
		if want || got || !errors.As(refErr, &refPath) || !errors.As(err, &gotPath) {
			t.Fatalf("%s must fail with PathError: ref=%v %v got=%v %v", n, want, refErr, got, err)
		}
		if !errors.Is(err, refPath.Err) || gotPath.Path != refPath.Path {
			t.Fatalf("%s OS error class or path changed: %v vs %v", n, err, refErr)
		}
		if n == "missing" && !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("missing path lost sentinel: %v", err)
		}
	}
}

func BenchmarkCache159(b *testing.B) {
	for _, n := range []int{4096, 1 << 20, 16 << 20} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			_, hash, _ := cache159Fixture(b, n)
			b.SetBytes(int64(n))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got, err := VerifyCacheHash("x", hash)
				if err != nil || !got {
					b.Fatalf("hash failed: %v %v", got, err)
				}
			}
		})
	}
}
