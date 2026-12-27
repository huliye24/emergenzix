package strategy

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"math"
	"math/rand"
)

// SampleResult holds the result of a masked categorical sample.
// Token is the chosen index, Prob is the normalized probability (0-1),
// LogProb is the natural logarithm of Prob, and Digest is a deterministic
// fingerprint of the sampled token used for logging or debugging.
type KILRL01SampleResult struct {
	Token   int
	Prob    float64
	LogProb float64
	Digest  string
}

// ErrAllMasked is returned when the mask excludes all tokens.
var KILRL01ErrAllMasked = errors.New("all tokens masked")

// ErrMismatchedLengths is returned when logits and mask have different lengths.
var KILRL01ErrMismatchedLengths = errors.New("logits and mask length mismatch")

// ErrInvalidLogit is returned when a legal logit is NaN or Inf.
var KILRL01ErrInvalidLogit = errors.New("invalid logit: NaN or Inf")

// MaskedCategoricalSample performs a deterministic seeded masked categorical
// sampling on the provided logits.  The mask indicates which indices are
// allowed.  The function computes a stable softmax over the legal logits
// using a max‑subtraction trick for numerical stability.  Tokens that are
// masked out receive probability zero.
//
// Parameters:
//
//	logits []float64  – raw logits for each token.
//	mask   []bool     – same length as logits; true means the token is
//	                     allowed.
//	seed   int64      – explicit deterministic seed.
//
// Returns:
//
//	SampleResult   with the selected token, its probability and log‑prob,
//	a deterministic digest and error if any.
func KILRL01MaskedCategoricalSample(logits []float64, mask []bool, seed int64) (KILRL01SampleResult, error) {
	if len(logits) != len(mask) {
		return KILRL01SampleResult{}, KILRL01ErrMismatchedLengths
	}
	// Count legal tokens
	legalIndices := make([]int, 0, len(logits))
	for i, ok := range mask {
		if ok {
			legalIndices = append(legalIndices, i)
		}
	}
	if len(legalIndices) == 0 {
		return KILRL01SampleResult{}, KILRL01ErrAllMasked
	}

	// Validate logits and find max logit among legal tokens for stable softmax.
	maxLogit := logits[legalIndices[0]]
	if math.IsNaN(maxLogit) || math.IsInf(maxLogit, 0) {
		return KILRL01SampleResult{}, KILRL01ErrInvalidLogit
	}
	for _, idx := range legalIndices[1:] {
		v := logits[idx]
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return KILRL01SampleResult{}, KILRL01ErrInvalidLogit
		}
		if v > maxLogit {
			maxLogit = v
		}
	}

	// Compute exponents and sum.
	exps := make([]float64, len(legalIndices))
	sum := 0.0
	for i, idx := range legalIndices {
		e := math.Exp(logits[idx] - maxLogit)
		exps[i] = e
		sum += e
	}

	if sum == 0 || math.IsNaN(sum) || math.IsInf(sum, 0) {
		// Should not happen unless all exps zero.
		return KILRL01SampleResult{}, KILRL01ErrInvalidLogit
	}

	// Cumulative probabilities for sampling.
	cum := make([]float64, len(exps))
	c := 0.0
	for i, e := range exps {
		c += e / sum
		cum[i] = c
	}

	// Deterministic RNG
	r := rand.New(rand.NewSource(seed))
	x := r.Float64()
	// Find first cumulative >= x
	chosenIdx := legalIndices[len(legalIndices)-1]
	for i, cval := range cum {
		if x < cval {
			chosenIdx = legalIndices[i]
			break
		}
	}

	// Compute chosen probability accurately
	prob := 0.0
	for i, idx := range legalIndices {
		if idx == chosenIdx {
			prob = exps[i] / sum
			break
		}
	}
	logProb := math.Log(prob)

	// Compute deterministic digest of the token
	h := md5.New()
	h.Write([]byte{byte(chosenIdx >> 24), byte(chosenIdx >> 16), byte(chosenIdx >> 8), byte(chosenIdx)})
	digest := hex.EncodeToString(h.Sum(nil))

	return KILRL01SampleResult{Token: chosenIdx, Prob: prob, LogProb: logProb, Digest: digest}, nil
}
