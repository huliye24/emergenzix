package strategy

import (
	"math"
	"testing"
)

func TestKILRL01DeterministicSampling(t *testing.T) {
	logits := []float64{0.1, 0.2, 0.3}
	mask := []bool{true, true, true}
	seed := int64(12345)
	res1, err := KILRL01MaskedCategoricalSample(logits, mask, seed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// repeat
	res2, err := KILRL01MaskedCategoricalSample(logits, mask, seed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res1.Token != res2.Token {
		t.Errorf("deterministic sampling produced different token: %d vs %d", res1.Token, res2.Token)
	}
	if math.Abs(res1.Prob-res2.Prob) > 1e-12 {
		t.Errorf("probabilities differ: %f vs %f", res1.Prob, res2.Prob)
	}
}

func TestKILRL01ProbabilitiesSumToOne(t *testing.T) {
	logits := []float64{1.0, 2.0, 3.0}
	mask := []bool{true, true, true}
	seed := int64(67890)
	res, err := KILRL01MaskedCategoricalSample(logits, mask, seed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// compute expected probs
	maxLogit := math.Max(math.Max(logits[0], logits[1]), logits[2])
	sum := 0.0
	for _, v := range logits {
		sum += math.Exp(v - maxLogit)
	}
	probs := []float64{math.Exp(logits[0]-maxLogit) / sum, math.Exp(logits[1]-maxLogit) / sum, math.Exp(logits[2]-maxLogit) / sum}
	if math.Abs(probs[res.Token]-res.Prob) > 1e-12 {
		t.Fatalf("reported prob %f does not match expected %f", res.Prob, probs[res.Token])
	}
}

func TestKILRL01OneLegalToken(t *testing.T) {
	logits := []float64{0.0, 5.0, -1.0}
	mask := []bool{false, true, false}
	seed := int64(0)
	res, err := KILRL01MaskedCategoricalSample(logits, mask, seed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Token != 1 {
		t.Errorf("expected token 1, got %d", res.Token)
	}
	if math.Abs(res.Prob-1.0) > 1e-12 {
		t.Errorf("expected prob 1.0, got %f", res.Prob)
	}
}

func TestKILRL01AllMaskedError(t *testing.T) {
	logits := []float64{0.0, 1.0, 2.0}
	mask := []bool{false, false, false}
	_, err := KILRL01MaskedCategoricalSample(logits, mask, 1)
	if err == nil {
		t.Fatalf("expected error for all masked, got nil")
	}
	if err != KILRL01ErrAllMasked {
		t.Fatalf("expected ErrAllMasked, got %v", err)
	}
}

func TestKILRL01MismatchedLengths(t *testing.T) {
	logits := []float64{0.0, 1.0}
	mask := []bool{true, false, true}
	_, err := KILRL01MaskedCategoricalSample(logits, mask, 1)
	if err == nil {
		t.Fatalf("expected error for mismatched lengths, got nil")
	}
	if err != KILRL01ErrMismatchedLengths {
		t.Fatalf("expected ErrMismatchedLengths, got %v", err)
	}
}

func TestKILRL01NaNInfLogit(t *testing.T) {
	logits := []float64{math.NaN(), 1.0}
	mask := []bool{true, true}
	_, err := KILRL01MaskedCategoricalSample(logits, mask, 1)
	if err == nil {
		t.Fatalf("expected error for NaN logit, got nil")
	}
	if err != KILRL01ErrInvalidLogit {
		t.Fatalf("expected ErrInvalidLogit, got %v", err)
	}
}

func TestKILRL01InputUnchanged(t *testing.T) {
	logits := []float64{0.1, 0.2, 0.3}
	mask := []bool{true, true, true}
	seed := int64(99)
	logitsCopy := append([]float64{}, logits...)
	maskCopy := append([]bool{}, mask...)
	_, err := KILRL01MaskedCategoricalSample(logits, mask, seed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !KILRL01equalSlices(logits, logitsCopy) {
		t.Errorf("logits slice mutated")
	}
	if !KILRL01equalBoolSlices(mask, maskCopy) {
		t.Errorf("mask slice mutated")
	}
}

func KILRL01equalSlices(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func KILRL01equalBoolSlices(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
