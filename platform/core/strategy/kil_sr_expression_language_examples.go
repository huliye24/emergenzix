package strategy

import "errors"

// This file implements a minimal encoder for synthetic expression language
// token sequences into supervised next‑token examples. It is intentionally
// isolated and contains only the required features for the T900.748 task.

// Token IDs used for the synthetic expression language.
const (
	KILSR05Pad   = 0 // padding token
	KILSR05Begin = 1 // beginning of sequence
	KILSR05End   = 2 // end of sequence
	KILSR05Add   = 3 // addition operator
	KILSR05Sub   = 4 // subtraction operator
	KILSR05Mul   = 5 // multiplication operator
	KILSR05Div   = 6 // division operator
	// Constant tokens are encoded as KILSR05ConstantBase + value.
	KILSR05ConstantBase = 100 // base for numeric constants
)

// kilsr05IsValidToken returns true if the token falls within the defined token space.
func kilsr05IsValidToken(t int) bool {
	if t == KILSR05Pad || t == KILSR05Begin || t == KILSR05End || t == KILSR05Add || t == KILSR05Sub || t == KILSR05Mul || t == KILSR05Div {
		return true
	}
	if t >= KILSR05ConstantBase {
		return true
	}
	return false
}

// KILSR05Example represents a single supervised learning instance consisting of
// the input sequence, the target sequence (shifted by one token), and a
// boolean mask indicating which target positions are valid.
type KILSR05Example struct {
	Input     []int
	Target    []int
	ValidMask []bool
}

// KILSR05ErrMalformed indicates the token sequence is empty or too short.
var KILSR05ErrMalformed = errors.New("token sequence malformed: too short")

// KILSR05ErrMissingEnd indicates the EOS token is missing.
var KILSR05ErrMissingEnd = errors.New("token sequence missing EOS")

// KILSR05ErrInvalidToken indicates an unrecognized token value.
var KILSR05ErrInvalidToken = errors.New("token sequence contains invalid token")

// KILSR05EncodeExpression validates the provided token sequence and produces a
// flattened padded KILSR05Example suitable for training. The maxLen argument
// specifies the maximum sequence length for both input and target.
//
// The input is the original sequence without the last token (EOS), while the
// target is the original sequence shifted left by one token. Any positions
// beyond maxLen are truncated. The remaining positions up to maxLen are
// filled with the padding token. A trace mask marks positions where the
// target token is not the padding token.
func KILSR05EncodeExpression(tokens []int, maxLen int) (*KILSR05Example, error) {
	if len(tokens) < 2 {
		return nil, KILSR05ErrMalformed
	}
	if tokens[0] != KILSR05Begin {
		return nil, KILSR05ErrMalformed
	}
	if tokens[len(tokens)-1] != KILSR05End {
		return nil, KILSR05ErrMissingEnd
	}
	// Validate tokens.
	for _, t := range tokens {
		if !kilsr05IsValidToken(t) {
			return nil, KILSR05ErrInvalidToken
		}
	}

	// Determine usable input length.
	totalInputLen := len(tokens) - 1 // exclude EOS for input
	if totalInputLen > maxLen {
		totalInputLen = maxLen
	}
	input := make([]int, maxLen)
	target := make([]int, maxLen)
	mask := make([]bool, maxLen)

	// Copy input tokens.
	copy(input[:totalInputLen], tokens[:totalInputLen])
	// Copy target tokens (shifted).
	copy(target[:totalInputLen], tokens[1:totalInputLen+1])
	// Set mask.
	for i := 0; i < totalInputLen; i++ {
		mask[i] = target[i] != KILSR05Pad
	}

	return &KILSR05Example{Input: input, Target: target, ValidMask: mask}, nil
}
