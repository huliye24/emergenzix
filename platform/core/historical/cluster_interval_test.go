package historical

import (
	"math"
	"testing"
)

func TestClusterIntervalSampleConstantMatrix(t *testing.T) {
	const val = 7.5
	matrix := [][]float64{{val, val, val}, {val, val, val}, {val, val, val}}
	seed := int64(12345)
	drawCount := 10
	tailProb := 0.5

	result, err := ClusterIntervalSample(matrix, seed, drawCount, tailProb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := len(result), drawCount; got != want {
		t.Fatalf("expected %d results, got %d", want, got)
	}
	for i, v := range result {
		if v != val {
			t.Fatalf("index %d: expected %v, got %v", i, val, v)
		}
	}

	// Replay test: same seed should produce same result
	result2, err := ClusterIntervalSample(matrix, seed, drawCount, tailProb)
	if err != nil {
		t.Fatalf("unexpected error on replay: %v", err)
	}
	for i := range result {
		if result[i] != result2[i] {
			t.Fatalf("replay mismatch at index %d: %v vs %v", i, result[i], result2[i])
		}
	}

	// Translation test: add 5 to all entries, expected values increased by 5
	matrixPlus := make([][]float64, len(matrix))
	for i := range matrix {
		matrixPlus[i] = make([]float64, len(matrix[i]))
		for j := range matrix[i] {
			matrixPlus[i][j] = matrix[i][j] + 5
		}
	}
	result3, err := ClusterIntervalSample(matrixPlus, seed, drawCount, tailProb)
	if err != nil {
		t.Fatalf("unexpected error on translation: %v", err)
	}
	for i, v := range result3 {
		if v != val+5 {
			t.Fatalf("translation mismatch at index %d: expected %v, got %v", i, val+5, v)
		}
	}
}

func TestClusterIntervalSampleInvalid(t *testing.T) {
	// Ragged matrix
	ragged := [][]float64{{1, 2}, {3}}
	if _, err := ClusterIntervalSample(ragged, 0, 5, 0.5); err == nil {
		t.Fatalf("expected error for ragged matrix")
	}

	// Non-finite value
	bad := [][]float64{{math.NaN(), 1}, {2, 3}}
	if _, err := ClusterIntervalSample(bad, 0, 5, 0.5); err == nil {
		t.Fatalf("expected error for non-finite value")
	}

	// drawCount zero
	matrix := [][]float64{{1, 2}, {3, 4}}
	if _, err := ClusterIntervalSample(matrix, 0, 0, 0.5); err == nil {
		t.Fatalf("expected error for zero drawCount")
	}

	// tailProb out of range
	if _, err := ClusterIntervalSample(matrix, 0, 5, -0.1); err == nil {
		t.Fatalf("expected error for tailProb <0")
	}
	if _, err := ClusterIntervalSample(matrix, 0, 5, 1.1); err == nil {
		t.Fatalf("expected error for tailProb >1")
	}
}
