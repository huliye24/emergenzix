package historical

import (
	"testing"
)

func TestKILDA09RunBenchmarkQuality(t *testing.T) {
	const seed = 12345
	raw := KILDA09RunBenchmark(1000, false, seed)
	cur := KILDA09RunBenchmark(1000, true, seed)
	if raw.CurationQuality != false || cur.CurationQuality != true {
		t.Fatalf("curation flags incorrect")
	}
	if raw.QualityScore >= cur.QualityScore {
		t.Fatalf("curated quality score %v should exceed raw %v", cur.QualityScore, raw.QualityScore)
	}
}

func TestKILDA09RunBenchmarkQuantitativeImpact(t *testing.T) {
	const seed = 98765
	baseline := KILDA09RunBenchmark(1000, false, seed)
	larger := KILDA09RunBenchmark(2000, false, seed)
	if larger.QualityScore <= baseline.QualityScore {
		t.Fatalf("larger corpus did not increase quality score as expected")
	}
	// quality improvement should not exceed 90% of data size scaling
	expectedMax := float64(baseline.DataSize) * 0.9
	if larger.QualityScore > expectedMax {
		t.Errorf("quality score %v exceeds expected max %v for quantity increase", larger.QualityScore, expectedMax)
	}
}

func TestKILDA09FingerprintConsistency(t *testing.T) {
	const seed = 55555
	benchmark1 := KILDA09RunBenchmark(500, false, seed)
	benchmark2 := KILDA09RunBenchmark(500, false, seed)
	if benchmark1.Signature != benchmark2.Signature {
		t.Fatalf("signatures differ for same input: %s vs %s", benchmark1.Signature, benchmark2.Signature)
	}
	if benchmark1.DataVersion != benchmark2.DataVersion {
		t.Fatalf("data versions differ for same input")
	}
}
