package strategy

import (
	"testing"
)

func TestKILFE20KILFE_FingerprintSameOutputs_Matches(t *testing.T) {
	probes := map[string]KILFE20Probe{
		"probe1": {Output: 1.23, Available: true},
		"probe2": {Output: 0.0, Available: true},
	}
	fp, err := KILFE_KTB_Fingerprint(probes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Repeat to ensure determinism
	fp2, err := KILFE_KTB_Fingerprint(probes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for id, h := range fp {
		h2 := fp2[id]
		if h != h2 {
			t.Errorf("fingerprint for %s changed between identical inputs", id)
		}
	}
}

func TestKILFE20KILFE_FingerprintDifferentOutputs_Mismatch(t *testing.T) {
	p1 := map[string]KILFE20Probe{"probe": {Output: 1.23, Available: true}}
	p2 := map[string]KILFE20Probe{"probe": {Output: 4.56, Available: true}}
	fp1, _ := KILFE_KTB_Fingerprint(p1)
	fp2, _ := KILFE_KTB_Fingerprint(p2)
	if fp1["probe"] == fp2["probe"] {
		t.Errorf("fingerprint matched for different outputs")
	}
}

func TestKILFE20KILFE_FingerprintMissingVsZero_Distinct(t *testing.T) {
	missing := map[string]KILFE20Probe{"probe": {Output: 0, Available: false}}
	zero := map[string]KILFE20Probe{"probe": {Output: 0, Available: true}}
	fpMissing, _ := KILFE_KTB_Fingerprint(missing)
	fpZero, _ := KILFE_KTB_Fingerprint(zero)
	if fpMissing["probe"] == fpZero["probe"] {
		t.Errorf("fingerprint for missing output equals zero output")
	}
}

func TestKILFE20KILFE_SimilarityWithTolerance(t *testing.T) {
	base := map[string]KILFE20Probe{"probe": {Output: 1.0000, Available: true}}
	near := map[string]KILFE20Probe{"probe": {Output: 1.0001, Available: true}}
	fpBase, _ := KILFE_KTB_Fingerprint(base)
	fpNear, _ := KILFE_KTB_Fingerprint(near)
	// With tolerance 0.001 should be similar
	if !KILFE_KTB_Similar(fpBase, fpNear, base, near, 0.001) {
		t.Errorf("fingerprints should be similar within tolerance")
	}
	// With zero tolerance should not match
	if KILFE_KTB_Similar(fpBase, fpNear, base, near, 0) {
		t.Errorf("fingerprints should not match with zero tolerance")
	}
}

func TestKILFE20KILFE_ProbeIDPrefix(t *testing.T) {
	id := KILFE_KTB_ProbeID("test", 42)
	if id != "test42" {
		t.Errorf("expected 'test42', got %s", id)
	}
}

func TestKILFE20KILFE_FingerprintBinaryOutput(t *testing.T) {
	probes := map[string]KILFE20Probe{"probe": {Output: 123.456, Available: true}}
	fp, _ := KILFE_KTB_Fingerprint(probes)
	// Verify that the fingerprint is 32 bytes.
	if len(fp["probe"]) != 32 {
		t.Errorf("expected 32‑byte fingerprint, got %d", len(fp["probe"]))
	}
}
