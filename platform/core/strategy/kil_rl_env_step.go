package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
)

// KIL-RL v0 RL08: pure one-action transition for the synthetic factor
// generation environment.
//
// The primitive consumes a caller-supplied validated state plus the current
// grammar-mask receipt and returns a new immutable state. It does not generate
// masks, sample tokens, score expressions or run models. An ordinary legal
// token extends the prefix, consumes one fixed step and one fixed work unit and
// emits an intermediate reward of exactly zero. A legal END freezes the
// complete-expression evaluation request and moves to the pending phase without
// any self-reported score. Illegal, stale-mask, overbudget or non-generating
// actions are rejected with the original state unchanged. The caller closes a
// pending episode explicitly to enter the terminal phase.

const (
	KILRL08MaxSteps      = 4096
	KILRL08MaxWork       = 1 << 20
	KILRL08MaxTokenID    = 1_000_000
	KILRL08MaxMaskTokens = 4096
	KILRL08MaxStringLen  = 128
	KILRL08DigestHex     = 32
	KILRL08TokenStepCost = 1
	KILRL08TokenWorkCost = 1
)

// KILRL08Phase is the explicit environment phase.
type KILRL08Phase string

const (
	KILRL08PhaseGenerating KILRL08Phase = "generating"
	KILRL08PhasePending    KILRL08Phase = "pending"
	KILRL08PhaseTerminal   KILRL08Phase = "terminal"
)

var (
	KILRL08ErrInvalid       = errors.New("kilrl08: invalid environment state or receipt")
	KILRL08ErrMask          = errors.New("kilrl08: stale or invalid grammar mask")
	KILRL08ErrIllegalAction = errors.New("kilrl08: illegal action")
	KILRL08ErrBudget        = errors.New("kilrl08: step or work budget exceeded")
	KILRL08ErrPhase         = errors.New("kilrl08: phase does not permit transition")
)

// KILRL08EvaluationRequest is the frozen complete-expression request created
// by a legal END action. It carries no score.
type KILRL08EvaluationRequest struct {
	Grammar string
	Tokens  []int
	Digest  string
}

// KILRL08State is the immutable environment state. StateHash covers every field.
type KILRL08State struct {
	Grammar       string
	Tokens        []int
	StepsUsed     int
	WorkUsed      int
	MaxSteps      int
	MaxWork       int
	Phase         KILRL08Phase
	HasEvaluation bool
	Evaluation    KILRL08EvaluationRequest
	StateHash     string
}

// KILRL08Mask is the caller-supplied grammar-mask receipt bound to the exact
// state hash and grammar. AllowedTokens must be strictly increasing; use
// KILRL08BindMask to normalize and digest a caller token set.
type KILRL08Mask struct {
	Grammar       string
	StateHash     string
	AllowedTokens []int
	EndAllowed    bool
	Digest        string
}

// KILRL08Action is either an ordinary token append or the END action.
type KILRL08Action struct {
	TokenID int
	IsEnd   bool
}

// KILRL08Transition is the result of one accepted action. Reward is always
// exactly zero: ordinary tokens earn no intermediate reward and END defers
// evaluation, so no self-reported score exists.
type KILRL08Transition struct {
	Next             KILRL08State
	Reward           float64
	Phase            KILRL08Phase
	EvaluationDigest string
}

func KILRL08kilrl08HashParts(parts ...string) string {
	hasher := sha256.New()
	for _, part := range parts {
		_, _ = hasher.Write([]byte(strconv.Itoa(len(part))))
		_, _ = hasher.Write([]byte(":"))
		_, _ = hasher.Write([]byte(part))
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func KILRL08kilrl08ValidText(value string) bool {
	return len(value) > 0 && len(value) <= KILRL08MaxStringLen
}

func KILRL08kilrl08ValidDigest(value string) bool {
	if len(value) != KILRL08DigestHex*2 {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

func KILRL08kilrl08ValidTokenID(token int) bool {
	return token >= 0 && token <= KILRL08MaxTokenID
}

func KILRL08kilrl08ValidateTokenSequence(tokens []int) error {
	if len(tokens) > KILRL08MaxSteps {
		return fmt.Errorf("%w: token sequence length %d exceeds %d", KILRL08ErrInvalid, len(tokens), KILRL08MaxSteps)
	}
	for index, token := range tokens {
		if !KILRL08kilrl08ValidTokenID(token) {
			return fmt.Errorf("%w: token %d at index %d outside 0..%d", KILRL08ErrInvalid, token, index, KILRL08MaxTokenID)
		}
	}
	return nil
}

func KILRL08kilrl08NormalizeMaskTokens(tokens []int) ([]int, error) {
	if len(tokens) > KILRL08MaxMaskTokens {
		return nil, fmt.Errorf("%w: mask token count %d exceeds %d", KILRL08ErrInvalid, len(tokens), KILRL08MaxMaskTokens)
	}
	normalized := make([]int, 0, len(tokens))
	for _, token := range tokens {
		if !KILRL08kilrl08ValidTokenID(token) {
			return nil, fmt.Errorf("%w: mask token id %d outside 0..%d", KILRL08ErrInvalid, token, KILRL08MaxTokenID)
		}
		normalized = append(normalized, token)
	}
	sort.Ints(normalized)
	deduplicated := normalized[:0]
	for _, token := range normalized {
		if len(deduplicated) == 0 || deduplicated[len(deduplicated)-1] != token {
			deduplicated = append(deduplicated, token)
		}
	}
	return deduplicated, nil
}

func KILRL08kilrl08SameTokens(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func KILRL08kilrl08CopyTokens(tokens []int) []int {
	return append([]int{}, tokens...)
}

func KILRL08kilrl08ContainsToken(tokens []int, token int) bool {
	for _, candidate := range tokens {
		if candidate == token {
			return true
		}
		if candidate > token {
			return false
		}
	}
	return false
}

// KILRL08ExpressionDigest returns the canonical digest of a complete token
// sequence under a grammar. Token order is significant.
func KILRL08ExpressionDigest(grammar string, tokens []int) (string, error) {
	if !KILRL08kilrl08ValidText(grammar) {
		return "", fmt.Errorf("%w: grammar must be 1..%d bytes", KILRL08ErrInvalid, KILRL08MaxStringLen)
	}
	if err := KILRL08kilrl08ValidateTokenSequence(tokens); err != nil {
		return "", err
	}
	parts := make([]string, 0, 3+len(tokens))
	parts = append(parts, "KILRL08-expression", grammar, strconv.Itoa(len(tokens)))
	for _, token := range tokens {
		parts = append(parts, strconv.Itoa(token))
	}
	return KILRL08kilrl08HashParts(parts...), nil
}

// KILRL08MaskDigest returns the canonical digest binding a mask receipt to the
// grammar, the exact state hash and the canonicalized legal-token set plus the
// END allowance. Allowed tokens are sorted and deduplicated for hashing.
func KILRL08MaskDigest(grammar, stateHash string, allowedTokens []int, endAllowed bool) (string, error) {
	if !KILRL08kilrl08ValidText(grammar) {
		return "", fmt.Errorf("%w: grammar must be 1..%d bytes", KILRL08ErrInvalid, KILRL08MaxStringLen)
	}
	if !KILRL08kilrl08ValidDigest(stateHash) {
		return "", fmt.Errorf("%w: state hash must be 64 lowercase hex digits", KILRL08ErrInvalid)
	}
	normalized, err := KILRL08kilrl08NormalizeMaskTokens(allowedTokens)
	if err != nil {
		return "", err
	}
	endFlag := "0"
	if endAllowed {
		endFlag = "1"
	}
	parts := make([]string, 0, 5+len(normalized))
	parts = append(parts, "KILRL08-mask", grammar, stateHash, strconv.Itoa(len(normalized)))
	for _, token := range normalized {
		parts = append(parts, strconv.Itoa(token))
	}
	parts = append(parts, endFlag)
	return KILRL08kilrl08HashParts(parts...), nil
}

// KILRL08BindMask validates a mask receipt, normalizes its allowed token set
// into canonical order and returns it with the exact digest.
func KILRL08BindMask(grammar, stateHash string, allowedTokens []int, endAllowed bool) (KILRL08Mask, error) {
	normalized, err := KILRL08kilrl08NormalizeMaskTokens(allowedTokens)
	if err != nil {
		return KILRL08Mask{}, err
	}
	digest, err := KILRL08MaskDigest(grammar, stateHash, normalized, endAllowed)
	if err != nil {
		return KILRL08Mask{}, err
	}
	return KILRL08Mask{
		Grammar:       grammar,
		StateHash:     stateHash,
		AllowedTokens: normalized,
		EndAllowed:    endAllowed,
		Digest:        digest,
	}, nil
}

func KILRL08kilrl08ComputeStateHash(state KILRL08State) string {
	parts := make([]string, 0, 12+len(state.Tokens))
	parts = append(parts, "KILRL08-state", state.Grammar, strconv.Itoa(len(state.Tokens)))
	for _, token := range state.Tokens {
		parts = append(parts, strconv.Itoa(token))
	}
	parts = append(parts,
		strconv.Itoa(state.StepsUsed),
		strconv.Itoa(state.WorkUsed),
		strconv.Itoa(state.MaxSteps),
		strconv.Itoa(state.MaxWork),
		string(state.Phase),
	)
	if state.HasEvaluation {
		parts = append(parts, "1", state.Evaluation.Digest)
	} else {
		parts = append(parts, "0", "-")
	}
	return KILRL08kilrl08HashParts(parts...)
}

// KILRL08NewState creates a validated generating state with an empty prefix and
// zero consumed budget.
func KILRL08NewState(grammar string, maxSteps, maxWork int) (KILRL08State, error) {
	if !KILRL08kilrl08ValidText(grammar) {
		return KILRL08State{}, fmt.Errorf("%w: grammar must be 1..%d bytes", KILRL08ErrInvalid, KILRL08MaxStringLen)
	}
	if maxSteps < 1 || maxSteps > KILRL08MaxSteps {
		return KILRL08State{}, fmt.Errorf("%w: max steps %d outside 1..%d", KILRL08ErrInvalid, maxSteps, KILRL08MaxSteps)
	}
	if maxWork < KILRL08TokenWorkCost || maxWork > KILRL08MaxWork {
		return KILRL08State{}, fmt.Errorf("%w: max work %d outside %d..%d", KILRL08ErrInvalid, maxWork, KILRL08TokenWorkCost, KILRL08MaxWork)
	}
	state := KILRL08State{
		Grammar:  grammar,
		Tokens:   []int{},
		MaxSteps: maxSteps,
		MaxWork:  maxWork,
		Phase:    KILRL08PhaseGenerating,
	}
	state.StateHash = KILRL08kilrl08ComputeStateHash(state)
	return state, nil
}

// KILRL08ValidateState verifies all bounds, budget accounting, phase/evaluation
// consistency and the canonical state hash. Any mutated or crafted state fails.
func KILRL08ValidateState(state KILRL08State) error {
	if !KILRL08kilrl08ValidText(state.Grammar) {
		return fmt.Errorf("%w: grammar must be 1..%d bytes", KILRL08ErrInvalid, KILRL08MaxStringLen)
	}
	if err := KILRL08kilrl08ValidateTokenSequence(state.Tokens); err != nil {
		return err
	}
	if state.MaxSteps < 1 || state.MaxSteps > KILRL08MaxSteps {
		return fmt.Errorf("%w: max steps %d outside 1..%d", KILRL08ErrInvalid, state.MaxSteps, KILRL08MaxSteps)
	}
	if state.MaxWork < KILRL08TokenWorkCost || state.MaxWork > KILRL08MaxWork {
		return fmt.Errorf("%w: max work %d outside %d..%d", KILRL08ErrInvalid, state.MaxWork, KILRL08TokenWorkCost, KILRL08MaxWork)
	}
	if state.StepsUsed < 0 || state.StepsUsed > state.MaxSteps {
		return fmt.Errorf("%w: steps used %d outside 0..%d", KILRL08ErrInvalid, state.StepsUsed, state.MaxSteps)
	}
	if state.WorkUsed < 0 || state.WorkUsed > state.MaxWork {
		return fmt.Errorf("%w: work used %d outside 0..%d", KILRL08ErrInvalid, state.WorkUsed, state.MaxWork)
	}
	if len(state.Tokens) > state.MaxSteps/KILRL08TokenStepCost || state.StepsUsed != len(state.Tokens)*KILRL08TokenStepCost {
		return fmt.Errorf("%w: step accounting does not match the token prefix", KILRL08ErrInvalid)
	}
	if len(state.Tokens) > state.MaxWork/KILRL08TokenWorkCost || state.WorkUsed != len(state.Tokens)*KILRL08TokenWorkCost {
		return fmt.Errorf("%w: work accounting does not match the token prefix", KILRL08ErrInvalid)
	}
	switch state.Phase {
	case KILRL08PhaseGenerating, KILRL08PhasePending, KILRL08PhaseTerminal:
	default:
		return fmt.Errorf("%w: unsupported phase %q", KILRL08ErrInvalid, state.Phase)
	}
	if state.Phase == KILRL08PhaseGenerating {
		if state.HasEvaluation || state.Evaluation.Grammar != "" || len(state.Evaluation.Tokens) != 0 || state.Evaluation.Digest != "" {
			return fmt.Errorf("%w: generating state must not carry an evaluation request", KILRL08ErrInvalid)
		}
	} else {
		if !state.HasEvaluation {
			return fmt.Errorf("%w: %s state requires a frozen evaluation request", KILRL08ErrInvalid, state.Phase)
		}
		if state.Evaluation.Grammar != state.Grammar || !KILRL08kilrl08SameTokens(state.Evaluation.Tokens, state.Tokens) {
			return fmt.Errorf("%w: evaluation request does not match the complete prefix", KILRL08ErrInvalid)
		}
		if !KILRL08kilrl08ValidDigest(state.Evaluation.Digest) {
			return fmt.Errorf("%w: evaluation request digest must be 64 lowercase hex digits", KILRL08ErrInvalid)
		}
		expressionDigest, err := KILRL08ExpressionDigest(state.Grammar, state.Tokens)
		if err != nil {
			return err
		}
		if state.Evaluation.Digest != expressionDigest {
			return fmt.Errorf("%w: evaluation request digest does not match the complete prefix", KILRL08ErrInvalid)
		}
	}
	if state.StateHash != KILRL08kilrl08ComputeStateHash(state) {
		return fmt.Errorf("%w: state hash does not match canonical content", KILRL08ErrInvalid)
	}
	return nil
}

func KILRL08kilrl08ValidateMaskForState(state KILRL08State, mask KILRL08Mask) error {
	if mask.Grammar != state.Grammar {
		return fmt.Errorf("%w: mask grammar %q does not match state grammar %q", KILRL08ErrMask, mask.Grammar, state.Grammar)
	}
	if mask.StateHash != state.StateHash {
		return fmt.Errorf("%w: mask state hash does not match the exact current state", KILRL08ErrMask)
	}
	if len(mask.AllowedTokens) > KILRL08MaxMaskTokens {
		return fmt.Errorf("%w: mask token count %d exceeds %d", KILRL08ErrMask, len(mask.AllowedTokens), KILRL08MaxMaskTokens)
	}
	previous := -1
	for _, token := range mask.AllowedTokens {
		if !KILRL08kilrl08ValidTokenID(token) {
			return fmt.Errorf("%w: mask token id %d outside 0..%d", KILRL08ErrMask, token, KILRL08MaxTokenID)
		}
		if token <= previous {
			return fmt.Errorf("%w: mask tokens must be strictly increasing", KILRL08ErrMask)
		}
		previous = token
	}
	if !KILRL08kilrl08ValidDigest(mask.Digest) {
		return fmt.Errorf("%w: mask digest must be 64 lowercase hex digits", KILRL08ErrMask)
	}
	expectedDigest, err := KILRL08MaskDigest(state.Grammar, state.StateHash, mask.AllowedTokens, mask.EndAllowed)
	if err != nil {
		return fmt.Errorf("%w: %v", KILRL08ErrMask, err)
	}
	if mask.Digest != expectedDigest {
		return fmt.Errorf("%w: mask digest does not match grammar, state and allowed tokens", KILRL08ErrMask)
	}
	return nil
}

// KILRL08Step applies exactly one action to a validated generating state under
// a current mask receipt. Rejected actions return an error and no next state,
// so there is no partial mutation. Accepted transitions always carry reward 0.
func KILRL08Step(state KILRL08State, mask KILRL08Mask, action KILRL08Action) (KILRL08Transition, error) {
	if err := KILRL08ValidateState(state); err != nil {
		return KILRL08Transition{}, err
	}
	if state.Phase != KILRL08PhaseGenerating {
		return KILRL08Transition{}, fmt.Errorf("%w: state phase %s is not generating", KILRL08ErrPhase, state.Phase)
	}
	if err := KILRL08kilrl08ValidateMaskForState(state, mask); err != nil {
		return KILRL08Transition{}, err
	}
	if action.IsEnd {
		if action.TokenID != 0 {
			return KILRL08Transition{}, fmt.Errorf("%w: END action must carry token id 0", KILRL08ErrIllegalAction)
		}
		if !mask.EndAllowed {
			return KILRL08Transition{}, fmt.Errorf("%w: END is not legal for the current mask", KILRL08ErrIllegalAction)
		}
		expressionDigest, err := KILRL08ExpressionDigest(state.Grammar, state.Tokens)
		if err != nil {
			return KILRL08Transition{}, err
		}
		next := KILRL08State{
			Grammar:       state.Grammar,
			Tokens:        KILRL08kilrl08CopyTokens(state.Tokens),
			StepsUsed:     state.StepsUsed,
			WorkUsed:      state.WorkUsed,
			MaxSteps:      state.MaxSteps,
			MaxWork:       state.MaxWork,
			Phase:         KILRL08PhasePending,
			HasEvaluation: true,
			Evaluation: KILRL08EvaluationRequest{
				Grammar: state.Grammar,
				Tokens:  KILRL08kilrl08CopyTokens(state.Tokens),
				Digest:  expressionDigest,
			},
		}
		next.StateHash = KILRL08kilrl08ComputeStateHash(next)
		if err := KILRL08ValidateState(next); err != nil {
			return KILRL08Transition{}, err
		}
		return KILRL08Transition{
			Next:             next,
			Reward:           0,
			Phase:            next.Phase,
			EvaluationDigest: expressionDigest,
		}, nil
	}
	if !KILRL08kilrl08ValidTokenID(action.TokenID) {
		return KILRL08Transition{}, fmt.Errorf("%w: token id %d outside 0..%d", KILRL08ErrIllegalAction, action.TokenID, KILRL08MaxTokenID)
	}
	if !KILRL08kilrl08ContainsToken(mask.AllowedTokens, action.TokenID) {
		return KILRL08Transition{}, fmt.Errorf("%w: token %d is not legal for the current mask", KILRL08ErrIllegalAction, action.TokenID)
	}
	if state.StepsUsed+KILRL08TokenStepCost > state.MaxSteps {
		return KILRL08Transition{}, fmt.Errorf("%w: step budget %d already consumed", KILRL08ErrBudget, state.MaxSteps)
	}
	if state.WorkUsed+KILRL08TokenWorkCost > state.MaxWork {
		return KILRL08Transition{}, fmt.Errorf("%w: work budget %d exhausted", KILRL08ErrBudget, state.MaxWork)
	}
	tokens := append(KILRL08kilrl08CopyTokens(state.Tokens), action.TokenID)
	next := KILRL08State{
		Grammar:   state.Grammar,
		Tokens:    tokens,
		StepsUsed: state.StepsUsed + KILRL08TokenStepCost,
		WorkUsed:  state.WorkUsed + KILRL08TokenWorkCost,
		MaxSteps:  state.MaxSteps,
		MaxWork:   state.MaxWork,
		Phase:     KILRL08PhaseGenerating,
	}
	next.StateHash = KILRL08kilrl08ComputeStateHash(next)
	if err := KILRL08ValidateState(next); err != nil {
		return KILRL08Transition{}, err
	}
	return KILRL08Transition{
		Next:   next,
		Reward: 0,
		Phase:  next.Phase,
	}, nil
}

// KILRL08ClosePending freezes a pending episode into the terminal phase without
// producing any reward or score. Non-pending states are rejected.
func KILRL08ClosePending(state KILRL08State) (KILRL08State, error) {
	if err := KILRL08ValidateState(state); err != nil {
		return KILRL08State{}, err
	}
	if state.Phase != KILRL08PhasePending {
		return KILRL08State{}, fmt.Errorf("%w: state phase %s is not pending", KILRL08ErrPhase, state.Phase)
	}
	next := state
	next.Tokens = KILRL08kilrl08CopyTokens(state.Tokens)
	next.Evaluation.Tokens = KILRL08kilrl08CopyTokens(state.Evaluation.Tokens)
	next.Phase = KILRL08PhaseTerminal
	next.StateHash = KILRL08kilrl08ComputeStateHash(next)
	if err := KILRL08ValidateState(next); err != nil {
		return KILRL08State{}, err
	}
	return next, nil
}
