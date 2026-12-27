package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"testing"
)

func KILRL02kilrl02TestHash(label string) string {
	sum := sha256.Sum256([]byte("kilrl02-test:" + label))
	return hex.EncodeToString(sum[:])
}

func KILRL02kilrl02TestBinding() KILRL02Binding {
	return KILRL02Binding{
		Grammar: "kilrl02-grammar-v1",
		Model:   "kilrl02-synthetic-policy-v1",
		Seed:    42,
		Context: "kilrl02-dev-cohort",
	}
}

func KILRL02kilrl02TestInput(t *testing.T, tokens []int, end bool, terminal KILRL02Terminal, maxSteps int) KILRL02EpisodeInput {
	t.Helper()
	binding := KILRL02kilrl02TestBinding()
	if maxSteps <= 0 {
		maxSteps = len(tokens)
	}
	startPrefix := KILRL02kilrl02TestHash("start")
	bindingDigest, err := KILRL02BindingDigest(binding, startPrefix, maxSteps)
	if err != nil {
		t.Fatalf("kilrl02 fixture binding digest: %v", err)
	}
	steps := make([]KILRL02Step, 0, len(tokens))
	previous := startPrefix
	for index, token := range tokens {
		allowed := []int{token}
		maskDigest, err := KILRL02MaskDigest(binding.Grammar, index, allowed)
		if err != nil {
			t.Fatalf("kilrl02 fixture mask digest: %v", err)
		}
		next := KILRL02kilrl02TestHash(fmt.Sprintf("state-%d", index+1))
		steps = append(steps, KILRL02Step{
			BindingDigest:     bindingDigest,
			Ordinal:           index,
			PrefixHash:        previous,
			NextPrefixHash:    next,
			TokenID:           token,
			MaskAllowedTokens: allowed,
			MaskDigest:        maskDigest,
			OldLogProb:        -0.5,
			IsEnd:             end && index == len(tokens)-1,
		})
		previous = next
	}
	return KILRL02EpisodeInput{
		Binding:         binding,
		StartPrefixHash: startPrefix,
		MaxSteps:        maxSteps,
		Steps:           steps,
		Terminal:        terminal,
	}
}

func KILRL02kilrl02TestCloneStep(step KILRL02Step) KILRL02Step {
	step.MaskAllowedTokens = append([]int(nil), step.MaskAllowedTokens...)
	return step
}

func KILRL02kilrl02TestCloneInput(input KILRL02EpisodeInput) KILRL02EpisodeInput {
	steps := make([]KILRL02Step, len(input.Steps))
	for index, step := range input.Steps {
		steps[index] = KILRL02kilrl02TestCloneStep(step)
	}
	input.Steps = steps
	return input
}

func KILRL02kilrl02TestRequireInvalid(t *testing.T, err error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("kilrl02: expected error for %s", context)
	}
	if !errors.Is(err, KILRL02ErrInvalid) {
		t.Fatalf("kilrl02: error for %s does not wrap KILRL02ErrInvalid: %v", context, err)
	}
}

func TestKILRL02LegalEpisodeCanonicalHashAndImmutability(t *testing.T) {
	input := KILRL02kilrl02TestInput(t, []int{1, 4, 9}, true, KILRL02TerminalValid, 5)
	episode, err := KILRL02NewEpisode(input)
	if err != nil {
		t.Fatalf("kilrl02 legal episode rejected: %v", err)
	}
	if len(episode.Steps) != 3 || episode.Terminal != KILRL02TerminalValid {
		t.Fatalf("kilrl02 unexpected episode shape: %+v", episode)
	}
	if len(episode.Digest) != 64 || !KILRL02kilrl02ValidDigest(episode.Digest) {
		t.Fatalf("kilrl02 digest is not 64 lowercase hex digits: %q", episode.Digest)
	}
	if err := KILRL02ValidateEpisode(episode); err != nil {
		t.Fatalf("kilrl02 built episode failed validation: %v", err)
	}
	hash, err := KILRL02EpisodeHash(episode)
	if err != nil || hash != episode.Digest {
		t.Fatalf("kilrl02 episode hash mismatch: hash=%q digest=%q err=%v", hash, episode.Digest, err)
	}

	replayed, err := KILRL02NewEpisode(KILRL02kilrl02TestCloneInput(input))
	if err != nil {
		t.Fatalf("kilrl02 replay rejected: %v", err)
	}
	if replayed.Digest != episode.Digest || replayed.BindingDigest != episode.BindingDigest {
		t.Fatalf("kilrl02 replay produced a different canonical hash")
	}

	changedLogProb := KILRL02kilrl02TestInput(t, []int{1, 4, 9}, true, KILRL02TerminalValid, 5)
	changedLogProb.Steps[1].OldLogProb = -0.25
	changedEpisode, err := KILRL02NewEpisode(changedLogProb)
	if err != nil {
		t.Fatalf("kilrl02 changed log-prob episode rejected: %v", err)
	}
	if changedEpisode.Digest == episode.Digest {
		t.Fatalf("kilrl02 digest ignored old policy log-prob")
	}
	changedSeed := KILRL02kilrl02TestInput(t, []int{1, 4, 9}, true, KILRL02TerminalValid, 5)
	changedSeed.Binding.Seed = 43
	seedBindingDigest, err := KILRL02BindingDigest(changedSeed.Binding, changedSeed.StartPrefixHash, changedSeed.MaxSteps)
	if err != nil {
		t.Fatalf("kilrl02 changed seed binding digest: %v", err)
	}
	for index := range changedSeed.Steps {
		changedSeed.Steps[index].BindingDigest = seedBindingDigest
	}
	seedComponent, err := KILRL02NewEpisode(changedSeed)
	if err != nil {
		t.Fatalf("kilrl02 changed seed episode rejected: %v", err)
	}
	if seedComponent.Digest == episode.Digest {
		t.Fatalf("kilrl02 digest ignored frozen seed binding")
	}

	input.Steps[0].MaskAllowedTokens[0] = 99
	input.Steps[0].OldLogProb = -9
	input.Steps = nil
	if err := KILRL02ValidateEpisode(episode); err != nil {
		t.Fatalf("kilrl02 episode aliased caller input after construction: %v", err)
	}
	if err := KILRL02ValidateEpisode(replayed); err != nil {
		t.Fatalf("kilrl02 replay episode is not immutable: %v", err)
	}

	tampered := episode
	tampered.Steps = make([]KILRL02Step, len(episode.Steps))
	copy(tampered.Steps, episode.Steps)
	tampered.Steps[0].TokenID = 4
	KILRL02kilrl02TestRequireInvalid(t, KILRL02ValidateEpisode(tampered), "tampered stored token")
}

func TestKILRL02RejectsIllegalSelectionWrongMaskAndNonfiniteLogProb(t *testing.T) {
	base := KILRL02kilrl02TestInput(t, []int{1, 4}, true, KILRL02TerminalValid, 4)

	illegal := KILRL02kilrl02TestCloneInput(base)
	illegal.Steps[0].MaskAllowedTokens = []int{2}
	maskDigest, err := KILRL02MaskDigest(illegal.Binding.Grammar, 0, []int{2})
	if err != nil {
		t.Fatalf("kilrl02 helper mask digest: %v", err)
	}
	illegal.Steps[0].MaskDigest = maskDigest
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(illegal)
		return err
	}(), "selected token not in recorded mask")

	wrongDigest := KILRL02kilrl02TestCloneInput(base)
	wrongDigest.Steps[0].MaskDigest = KILRL02kilrl02TestHash("wrong-mask")
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(wrongDigest)
		return err
	}(), "wrong mask digest")

	wrongGrammarMask := KILRL02kilrl02TestCloneInput(base)
	otherMask, err := KILRL02MaskDigest("other-grammar", 0, wrongGrammarMask.Steps[0].MaskAllowedTokens)
	if err != nil {
		t.Fatalf("kilrl02 other mask digest: %v", err)
	}
	wrongGrammarMask.Steps[0].MaskDigest = otherMask
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(wrongGrammarMask)
		return err
	}(), "mask bound to another grammar")

	wrongOrdinalMask := KILRL02kilrl02TestCloneInput(base)
	otherOrdinal, err := KILRL02MaskDigest(wrongOrdinalMask.Binding.Grammar, 1, wrongOrdinalMask.Steps[0].MaskAllowedTokens)
	if err != nil {
		t.Fatalf("kilrl02 other ordinal mask digest: %v", err)
	}
	wrongOrdinalMask.Steps[0].MaskDigest = otherOrdinal
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(wrongOrdinalMask)
		return err
	}(), "mask bound to another step ordinal")

	for _, badLogProb := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 0.5, 1e-9} {
		bad := KILRL02kilrl02TestCloneInput(base)
		bad.Steps[0].OldLogProb = badLogProb
		KILRL02kilrl02TestRequireInvalid(t, func() error {
			_, err := KILRL02NewEpisode(bad)
			return err
		}(), fmt.Sprintf("nonfinite or positive log-prob %v", badLogProb))
	}

	allowedUnsorted := KILRL02kilrl02TestCloneInput(base)
	allowedUnsorted.Steps[0].MaskAllowedTokens = []int{4, 2}
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(allowedUnsorted)
		return err
	}(), "mask allowed tokens not strictly increasing")

	allowedDuplicate := KILRL02kilrl02TestCloneInput(base)
	allowedDuplicate.Steps[0].MaskAllowedTokens = []int{2, 2}
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(allowedDuplicate)
		return err
	}(), "mask allowed tokens duplicated")
}

func TestKILRL02SemanticsConflictReplayAndCrossEpisodeReuse(t *testing.T) {
	base := KILRL02kilrl02TestInput(t, []int{1, 4}, true, KILRL02TerminalValid, 4)

	duplicateOrdinal := KILRL02kilrl02TestCloneInput(base)
	duplicateOrdinal.Steps[1].Ordinal = 0
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(duplicateOrdinal)
		return err
	}(), "duplicate step ordinal")

	conflictingPrefix := KILRL02kilrl02TestCloneInput(base)
	conflictingPrefix.Steps[1].PrefixHash = conflictingPrefix.StartPrefixHash
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(conflictingPrefix)
		return err
	}(), "conflicting prefix chain")

	staleMaskReplay := KILRL02kilrl02TestCloneInput(base)
	staleMaskReplay.Steps[1].MaskDigest = base.Steps[0].MaskDigest
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(staleMaskReplay)
		return err
	}(), "stale mask reused on later step")

	crossEpisode := KILRL02kilrl02TestCloneInput(base)
	crossEpisode.Binding.Seed = 99
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(crossEpisode)
		return err
	}(), "steps reused across episodes with a different seed binding")

	if _, err := KILRL02NewEpisode(KILRL02kilrl02TestCloneInput(base)); err != nil {
		t.Fatalf("kilrl02 control replay rejected: %v", err)
	}
}

func TestKILRL02TerminalAndBudgetBoundaries(t *testing.T) {
	validNoEnd := KILRL02kilrl02TestInput(t, []int{1, 2}, false, KILRL02TerminalValid, 4)
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(validNoEnd)
		return err
	}(), "valid terminal without END")

	validEarlyEnd := KILRL02kilrl02TestInput(t, []int{1, 2}, true, KILRL02TerminalValid, 4)
	validEarlyEnd.Steps[0].IsEnd = true
	validEarlyEnd.Steps[1].IsEnd = false
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(validEarlyEnd)
		return err
	}(), "valid terminal with END before the last step")

	invalidWithEnd := KILRL02kilrl02TestInput(t, []int{1, 2}, true, KILRL02TerminalInvalid, 4)
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(invalidWithEnd)
		return err
	}(), "invalid terminal containing END")

	timeoutWithEnd := KILRL02kilrl02TestInput(t, []int{1, 2}, true, KILRL02TerminalTimeout, 2)
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(timeoutWithEnd)
		return err
	}(), "timeout terminal containing END")

	timeoutEarly := KILRL02kilrl02TestInput(t, []int{1, 2}, false, KILRL02TerminalTimeout, 3)
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(timeoutEarly)
		return err
	}(), "timeout terminal that did not exhaust the step budget")

	timeoutExact := KILRL02kilrl02TestInput(t, []int{1, 2}, false, KILRL02TerminalTimeout, 2)
	if _, err := KILRL02NewEpisode(timeoutExact); err != nil {
		t.Fatalf("kilrl02 exact timeout budget rejected: %v", err)
	}

	invalidExact := KILRL02kilrl02TestInput(t, []int{1}, false, KILRL02TerminalInvalid, 1)
	if _, err := KILRL02NewEpisode(invalidExact); err != nil {
		t.Fatalf("kilrl02 bounded invalid terminal rejected: %v", err)
	}

	overBudget := KILRL02kilrl02TestInput(t, []int{1, 2, 3}, true, KILRL02TerminalValid, 2)
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(overBudget)
		return err
	}(), "episode longer than max steps")

	zeroBudget := KILRL02kilrl02TestInput(t, []int{1}, false, KILRL02TerminalInvalid, 1)
	zeroBudget.MaxSteps = 0
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(zeroBudget)
		return err
	}(), "zero max steps")

	emptySteps := KILRL02kilrl02TestInput(t, []int{1}, false, KILRL02TerminalInvalid, 2)
	emptySteps.Steps = nil
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(emptySteps)
		return err
	}(), "episode without any step")

	unknownTerminal := KILRL02kilrl02TestInput(t, []int{1}, true, KILRL02Terminal("unknown"), 2)
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(unknownTerminal)
		return err
	}(), "unknown terminal status")

	badStart := KILRL02kilrl02TestInput(t, []int{1}, true, KILRL02TerminalValid, 2)
	badStart.StartPrefixHash = "not-a-digest"
	KILRL02kilrl02TestRequireInvalid(t, func() error {
		_, err := KILRL02NewEpisode(badStart)
		return err
	}(), "malformed start prefix hash")
}
