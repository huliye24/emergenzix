package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strconv"
)

// KIL-RL v0 RL02: immutable token episode record for synthetic factor generation.
//
// The record joins the frozen episode binding (grammar, model, seed, context),
// the start-prefix identity, each selected token with its exact grammar-mask
// receipt and old-policy log-probability, the consecutive step ordinal and the
// final termination status. It is a pure data contract: it never runs a model,
// infers policy behaviour from token text, reads a clock or touches I/O. All
// arithmetic is finite and all caller slices are copied on construction.

const (
	KILRL02MaxSteps       = 4096
	KILRL02MaxMaskTokens  = 4096
	KILRL02MaxTokenID     = 1_000_000
	KILRL02MaxStringLen   = 128
	KILRL02DigestHexBytes = 32
)

// KILRL02ErrInvalid marks every rejected episode, step, mask or digest input.
var KILRL02ErrInvalid = errors.New("kilrl02: invalid token episode")

// KILRL02Terminal is the declared final episode status.
type KILRL02Terminal string

const (
	KILRL02TerminalValid   KILRL02Terminal = "valid"
	KILRL02TerminalInvalid KILRL02Terminal = "invalid"
	KILRL02TerminalTimeout KILRL02Terminal = "timeout"
)

// KILRL02Binding freezes the generation context for one episode.
type KILRL02Binding struct {
	Grammar string
	Model   string
	Seed    uint64
	Context string
}

// KILRL02Step is one immutable action receipt. MaskAllowedTokens is the exact
// ordered token set of the mask receipt for this step; IsEnd marks the
// terminating END action.
type KILRL02Step struct {
	BindingDigest     string
	Ordinal           int
	PrefixHash        string
	NextPrefixHash    string
	TokenID           int
	MaskAllowedTokens []int
	MaskDigest        string
	OldLogProb        float64
	IsEnd             bool
}

// KILRL02EpisodeInput is the caller-supplied, pre-validation episode.
type KILRL02EpisodeInput struct {
	Binding         KILRL02Binding
	StartPrefixHash string
	MaxSteps        int
	Steps           []KILRL02Step
	Terminal        KILRL02Terminal
}

// KILRL02Episode is the validated immutable token episode record.
type KILRL02Episode struct {
	Binding         KILRL02Binding
	BindingDigest   string
	StartPrefixHash string
	MaxSteps        int
	Steps           []KILRL02Step
	Terminal        KILRL02Terminal
	Digest          string
}

func KILRL02kilrl02HashParts(parts ...string) string {
	hasher := sha256.New()
	for _, part := range parts {
		_, _ = hasher.Write([]byte(strconv.Itoa(len(part))))
		_, _ = hasher.Write([]byte(":"))
		_, _ = hasher.Write([]byte(part))
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func KILRL02kilrl02ValidText(value string) bool {
	return len(value) > 0 && len(value) <= KILRL02MaxStringLen
}

func KILRL02kilrl02ValidDigest(value string) bool {
	if len(value) != KILRL02DigestHexBytes*2 {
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

func KILRL02kilrl02ValidateAllowedTokens(allowedTokens []int) error {
	if len(allowedTokens) == 0 || len(allowedTokens) > KILRL02MaxMaskTokens {
		return fmt.Errorf("%w: mask token count %d outside 1..%d", KILRL02ErrInvalid, len(allowedTokens), KILRL02MaxMaskTokens)
	}
	previous := -1
	for _, token := range allowedTokens {
		if token < 0 || token > KILRL02MaxTokenID {
			return fmt.Errorf("%w: token id %d outside 0..%d", KILRL02ErrInvalid, token, KILRL02MaxTokenID)
		}
		if token <= previous {
			return fmt.Errorf("%w: mask tokens must be strictly increasing", KILRL02ErrInvalid)
		}
		previous = token
	}
	return nil
}

func KILRL02kilrl02Allowed(allowedTokens []int, token int) bool {
	for _, candidate := range allowedTokens {
		if candidate == token {
			return true
		}
		if candidate > token {
			return false
		}
	}
	return false
}

func KILRL02kilrl02ValidTerminal(terminal KILRL02Terminal) bool {
	switch terminal {
	case KILRL02TerminalValid, KILRL02TerminalInvalid, KILRL02TerminalTimeout:
		return true
	default:
		return false
	}
}

// KILRL02BindingDigest returns the canonical digest of the frozen episode
// binding, the start-prefix identity and the step budget.
func KILRL02BindingDigest(binding KILRL02Binding, startPrefixHash string, maxSteps int) (string, error) {
	if !KILRL02kilrl02ValidText(binding.Grammar) || !KILRL02kilrl02ValidText(binding.Model) || !KILRL02kilrl02ValidText(binding.Context) {
		return "", fmt.Errorf("%w: grammar, model and context must be 1..%d bytes", KILRL02ErrInvalid, KILRL02MaxStringLen)
	}
	if !KILRL02kilrl02ValidDigest(startPrefixHash) {
		return "", fmt.Errorf("%w: start prefix hash must be 64 lowercase hex digits", KILRL02ErrInvalid)
	}
	if maxSteps < 1 || maxSteps > KILRL02MaxSteps {
		return "", fmt.Errorf("%w: max steps %d outside 1..%d", KILRL02ErrInvalid, maxSteps, KILRL02MaxSteps)
	}
	return KILRL02kilrl02HashParts(
		"KILRL02-binding",
		binding.Grammar,
		binding.Model,
		strconv.FormatUint(binding.Seed, 10),
		binding.Context,
		startPrefixHash,
		strconv.Itoa(maxSteps),
	), nil
}

// KILRL02MaskDigest returns the canonical digest binding a mask receipt to the
// grammar, the step ordinal and the exact ordered legal-token set.
func KILRL02MaskDigest(grammar string, ordinal int, allowedTokens []int) (string, error) {
	if !KILRL02kilrl02ValidText(grammar) {
		return "", fmt.Errorf("%w: grammar must be 1..%d bytes", KILRL02ErrInvalid, KILRL02MaxStringLen)
	}
	if ordinal < 0 || ordinal >= KILRL02MaxSteps {
		return "", fmt.Errorf("%w: ordinal %d outside 0..%d", KILRL02ErrInvalid, ordinal, KILRL02MaxSteps-1)
	}
	if err := KILRL02kilrl02ValidateAllowedTokens(allowedTokens); err != nil {
		return "", err
	}
	parts := make([]string, 0, 4+len(allowedTokens))
	parts = append(parts, "KILRL02-mask", grammar, strconv.Itoa(ordinal), strconv.Itoa(len(allowedTokens)))
	for _, token := range allowedTokens {
		parts = append(parts, strconv.Itoa(token))
	}
	return KILRL02kilrl02HashParts(parts...), nil
}

func KILRL02kilrl02EpisodeDigest(input KILRL02EpisodeInput, bindingDigest string) string {
	parts := []string{
		"KILRL02-episode",
		input.Binding.Grammar,
		input.Binding.Model,
		strconv.FormatUint(input.Binding.Seed, 10),
		input.Binding.Context,
		bindingDigest,
		input.StartPrefixHash,
		strconv.Itoa(input.MaxSteps),
		string(input.Terminal),
		strconv.Itoa(len(input.Steps)),
	}
	for _, step := range input.Steps {
		bits := math.Float64bits(step.OldLogProb)
		if step.OldLogProb == 0 {
			bits = 0
		}
		endFlag := "0"
		if step.IsEnd {
			endFlag = "1"
		}
		parts = append(parts,
			step.BindingDigest,
			strconv.Itoa(step.Ordinal),
			step.PrefixHash,
			step.NextPrefixHash,
			strconv.Itoa(step.TokenID),
			strconv.Itoa(len(step.MaskAllowedTokens)),
		)
		for _, token := range step.MaskAllowedTokens {
			parts = append(parts, strconv.Itoa(token))
		}
		parts = append(parts, step.MaskDigest, strconv.FormatUint(bits, 16), endFlag)
	}
	return KILRL02kilrl02HashParts(parts...)
}

// KILRL02NewEpisode validates all episode semantics, copies every caller slice
// and returns the canonical immutable record. A valid terminal requires exactly
// one END token as the final step; invalid and timeout terminals forbid END;
// timeout requires the step budget to be exhausted exactly.
func KILRL02NewEpisode(input KILRL02EpisodeInput) (KILRL02Episode, error) {
	bindingDigest, err := KILRL02BindingDigest(input.Binding, input.StartPrefixHash, input.MaxSteps)
	if err != nil {
		return KILRL02Episode{}, err
	}
	if !KILRL02kilrl02ValidTerminal(input.Terminal) {
		return KILRL02Episode{}, fmt.Errorf("%w: unsupported terminal status %q", KILRL02ErrInvalid, input.Terminal)
	}
	if len(input.Steps) == 0 || len(input.Steps) > input.MaxSteps {
		return KILRL02Episode{}, fmt.Errorf("%w: step count %d outside 1..%d", KILRL02ErrInvalid, len(input.Steps), input.MaxSteps)
	}
	endCount := 0
	previousNext := input.StartPrefixHash
	for index, step := range input.Steps {
		if step.Ordinal != index {
			return KILRL02Episode{}, fmt.Errorf("%w: step %d has ordinal %d", KILRL02ErrInvalid, index, step.Ordinal)
		}
		if step.BindingDigest != bindingDigest {
			return KILRL02Episode{}, fmt.Errorf("%w: step %d is bound to a different episode", KILRL02ErrInvalid, index)
		}
		if step.PrefixHash != previousNext {
			return KILRL02Episode{}, fmt.Errorf("%w: step %d prefix does not extend the previous state", KILRL02ErrInvalid, index)
		}
		if !KILRL02kilrl02ValidDigest(step.NextPrefixHash) {
			return KILRL02Episode{}, fmt.Errorf("%w: step %d next prefix hash must be 64 lowercase hex digits", KILRL02ErrInvalid, index)
		}
		if step.TokenID < 0 || step.TokenID > KILRL02MaxTokenID {
			return KILRL02Episode{}, fmt.Errorf("%w: step %d token id %d outside 0..%d", KILRL02ErrInvalid, index, step.TokenID, KILRL02MaxTokenID)
		}
		if err := KILRL02kilrl02ValidateAllowedTokens(step.MaskAllowedTokens); err != nil {
			return KILRL02Episode{}, err
		}
		if !KILRL02kilrl02Allowed(step.MaskAllowedTokens, step.TokenID) {
			return KILRL02Episode{}, fmt.Errorf("%w: step %d token %d is not legal for its mask", KILRL02ErrInvalid, index, step.TokenID)
		}
		expectedMask, err := KILRL02MaskDigest(input.Binding.Grammar, index, step.MaskAllowedTokens)
		if err != nil {
			return KILRL02Episode{}, err
		}
		if step.MaskDigest != expectedMask {
			return KILRL02Episode{}, fmt.Errorf("%w: step %d mask digest does not match grammar/ordinal/allowed tokens", KILRL02ErrInvalid, index)
		}
		if math.IsNaN(step.OldLogProb) || math.IsInf(step.OldLogProb, 0) || step.OldLogProb > 0 {
			return KILRL02Episode{}, fmt.Errorf("%w: step %d old policy log-prob must be finite and non-positive", KILRL02ErrInvalid, index)
		}
		if step.IsEnd {
			endCount++
		}
		previousNext = step.NextPrefixHash
	}
	switch input.Terminal {
	case KILRL02TerminalValid:
		if endCount != 1 || !input.Steps[len(input.Steps)-1].IsEnd {
			return KILRL02Episode{}, fmt.Errorf("%w: valid terminal requires exactly one END step at the end", KILRL02ErrInvalid)
		}
	case KILRL02TerminalInvalid, KILRL02TerminalTimeout:
		if endCount != 0 {
			return KILRL02Episode{}, fmt.Errorf("%w: %s terminal must not contain an END step", KILRL02ErrInvalid, input.Terminal)
		}
		if input.Terminal == KILRL02TerminalTimeout && len(input.Steps) != input.MaxSteps {
			return KILRL02Episode{}, fmt.Errorf("%w: timeout terminal must consume the exact step budget", KILRL02ErrInvalid)
		}
	}
	episode := KILRL02Episode{
		Binding:         input.Binding,
		BindingDigest:   bindingDigest,
		StartPrefixHash: input.StartPrefixHash,
		MaxSteps:        input.MaxSteps,
		Steps:           make([]KILRL02Step, len(input.Steps)),
		Terminal:        input.Terminal,
		Digest:          KILRL02kilrl02EpisodeDigest(input, bindingDigest),
	}
	for index, step := range input.Steps {
		step.MaskAllowedTokens = append([]int(nil), step.MaskAllowedTokens...)
		episode.Steps[index] = step
	}
	return episode, nil
}

// KILRL02ValidateEpisode revalidates an existing episode and its stored
// binding digest and canonical digest.
func KILRL02ValidateEpisode(episode KILRL02Episode) error {
	rebuilt, err := KILRL02NewEpisode(KILRL02EpisodeInput{
		Binding:         episode.Binding,
		StartPrefixHash: episode.StartPrefixHash,
		MaxSteps:        episode.MaxSteps,
		Steps:           episode.Steps,
		Terminal:        episode.Terminal,
	})
	if err != nil {
		return err
	}
	if rebuilt.BindingDigest != episode.BindingDigest {
		return fmt.Errorf("%w: stored binding digest does not match the episode binding", KILRL02ErrInvalid)
	}
	if rebuilt.Digest != episode.Digest {
		return fmt.Errorf("%w: stored episode digest does not match canonical content", KILRL02ErrInvalid)
	}
	return nil
}

// KILRL02EpisodeHash validates the episode and returns its canonical digest.
func KILRL02EpisodeHash(episode KILRL02Episode) (string, error) {
	if err := KILRL02ValidateEpisode(episode); err != nil {
		return "", err
	}
	return episode.Digest, nil
}
