package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"testing"
)

func KILRL08kilrl08TestHash(label string) string {
	sum := sha256.Sum256([]byte("kilrl08-test:" + label))
	return hex.EncodeToString(sum[:])
}

func KILRL08kilrl08TestMask(t *testing.T, state KILRL08State, allowed []int, endAllowed bool) KILRL08Mask {
	t.Helper()
	mask, err := KILRL08BindMask(state.Grammar, state.StateHash, allowed, endAllowed)
	if err != nil {
		t.Fatalf("kilrl08 fixture mask bind: %v", err)
	}
	return mask
}

func KILRL08kilrl08TestAppend(t *testing.T, state KILRL08State, token int, endAllowed bool) KILRL08Transition {
	t.Helper()
	mask := KILRL08kilrl08TestMask(t, state, []int{token}, endAllowed)
	transition, err := KILRL08Step(state, mask, KILRL08Action{TokenID: token})
	if err != nil {
		t.Fatalf("kilrl08 append token %d rejected: %v", token, err)
	}
	return transition
}

func KILRL08kilrl08TestEnd(t *testing.T, state KILRL08State) KILRL08Transition {
	t.Helper()
	mask := KILRL08kilrl08TestMask(t, state, nil, true)
	transition, err := KILRL08Step(state, mask, KILRL08Action{IsEnd: true})
	if err != nil {
		t.Fatalf("kilrl08 END rejected: %v", err)
	}
	return transition
}

func KILRL08kilrl08TestRequireError(t *testing.T, err error, sentinel error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("kilrl08: expected error for %s", context)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("kilrl08: error for %s = %v, want %v", context, err, sentinel)
	}
}

func KILRL08kilrl08TestCloneState(state KILRL08State) KILRL08State {
	state.Tokens = append([]int{}, state.Tokens...)
	state.Evaluation.Tokens = append([]int{}, state.Evaluation.Tokens...)
	return state
}

func TestKILRL08ValidAppendAndEndTransition(t *testing.T) {
	state, err := KILRL08NewState("kilrl08-grammar-v1", 4, 8)
	if err != nil {
		t.Fatalf("kilrl08 new state rejected: %v", err)
	}
	if err := KILRL08ValidateState(state); err != nil {
		t.Fatalf("kilrl08 initial state invalid: %v", err)
	}

	appendOne := KILRL08kilrl08TestAppend(t, state, 1, true)
	if appendOne.Reward != 0 || math.Signbit(appendOne.Reward) {
		t.Fatalf("kilrl08 ordinary token reward = %v, want exact +0", appendOne.Reward)
	}
	if appendOne.Phase != KILRL08PhaseGenerating || appendOne.Next.Phase != KILRL08PhaseGenerating {
		t.Fatalf("kilrl08 ordinary token phase = %q, want generating", appendOne.Phase)
	}
	if len(appendOne.Next.Tokens) != 1 || appendOne.Next.Tokens[0] != 1 || appendOne.Next.StepsUsed != 1 || appendOne.Next.WorkUsed != 1 {
		t.Fatalf("kilrl08 ordinary token did not extend prefix and consume fixed budget: %+v", appendOne.Next)
	}
	if appendOne.Next.HasEvaluation || appendOne.EvaluationDigest != "" {
		t.Fatalf("kilrl08 ordinary token must not create an evaluation request")
	}
	if err := KILRL08ValidateState(appendOne.Next); err != nil {
		t.Fatalf("kilrl08 appended state invalid: %v", err)
	}
	if len(state.Tokens) != 0 || state.StepsUsed != 0 || state.WorkUsed != 0 {
		t.Fatalf("kilrl08 append mutated the caller-supplied state")
	}

	appendTwo := KILRL08kilrl08TestAppend(t, appendOne.Next, 2, true)
	if len(appendTwo.Next.Tokens) != 2 || appendTwo.Next.Tokens[0] != 1 || appendTwo.Next.Tokens[1] != 2 {
		t.Fatalf("kilrl08 second append prefix mismatch: %+v", appendTwo.Next.Tokens)
	}

	end := KILRL08kilrl08TestEnd(t, appendTwo.Next)
	if end.Reward != 0 || math.Signbit(end.Reward) {
		t.Fatalf("kilrl08 END reward = %v, want exact +0", end.Reward)
	}
	if end.Phase != KILRL08PhasePending || end.Next.Phase != KILRL08PhasePending {
		t.Fatalf("kilrl08 END phase = %q, want pending", end.Phase)
	}
	if !end.Next.HasEvaluation || end.Next.Evaluation.Grammar != appendTwo.Next.Grammar ||
		len(end.Next.Evaluation.Tokens) != 2 || end.Next.Evaluation.Tokens[0] != 1 || end.Next.Evaluation.Tokens[1] != 2 {
		t.Fatalf("kilrl08 END did not freeze the complete-expression request: %+v", end.Next.Evaluation)
	}
	expectedDigest, err := KILRL08ExpressionDigest(appendTwo.Next.Grammar, appendTwo.Next.Tokens)
	if err != nil {
		t.Fatalf("kilrl08 expression digest: %v", err)
	}
	if end.Next.Evaluation.Digest != expectedDigest || end.EvaluationDigest != expectedDigest {
		t.Fatalf("kilrl08 END expression digest mismatch: eval=%q transition=%q want=%q", end.Next.Evaluation.Digest, end.EvaluationDigest, expectedDigest)
	}
	if end.Next.StepsUsed != appendTwo.Next.StepsUsed || end.Next.WorkUsed != appendTwo.Next.WorkUsed {
		t.Fatalf("kilrl08 END must not consume step or work budget: %+v", end.Next)
	}
	if err := KILRL08ValidateState(end.Next); err != nil {
		t.Fatalf("kilrl08 pending state invalid: %v", err)
	}
}

func TestKILRL08StaleMaskAndInvalidTokenRejectedWithoutMutation(t *testing.T) {
	state, err := KILRL08NewState("kilrl08-grammar-v1", 4, 8)
	if err != nil {
		t.Fatalf("kilrl08 new state rejected: %v", err)
	}
	mask := KILRL08kilrl08TestMask(t, state, []int{1, 2}, true)
	first, err := KILRL08Step(state, mask, KILRL08Action{TokenID: 1})
	if err != nil {
		t.Fatalf("kilrl08 first append rejected: %v", err)
	}
	next := first.Next

	_, err = KILRL08Step(next, mask, KILRL08Action{TokenID: 2})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrMask, "stale mask after state change")

	wrongGrammar, err := KILRL08BindMask("kilrl08-other-grammar", state.StateHash, []int{1}, false)
	if err != nil {
		t.Fatalf("kilrl08 bind wrong-grammar mask: %v", err)
	}
	_, err = KILRL08Step(state, wrongGrammar, KILRL08Action{TokenID: 1})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrMask, "mask bound to another grammar")

	tamperedMask := mask
	tamperedMask.Digest = KILRL08kilrl08TestHash("tampered-mask")
	_, err = KILRL08Step(state, tamperedMask, KILRL08Action{TokenID: 1})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrMask, "tampered mask digest")

	unsortedMask := KILRL08Mask{
		Grammar:       state.Grammar,
		StateHash:     state.StateHash,
		AllowedTokens: []int{2, 1},
		EndAllowed:    false,
		Digest:        KILRL08kilrl08TestHash("unsorted-mask"),
	}
	_, err = KILRL08Step(state, unsortedMask, KILRL08Action{TokenID: 1})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrMask, "non-canonical mask allowed tokens")

	_, err = KILRL08Step(state, mask, KILRL08Action{TokenID: 3})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrIllegalAction, "token not allowed by mask")

	_, err = KILRL08Step(state, mask, KILRL08Action{TokenID: -1})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrIllegalAction, "negative token id")

	noEndMask := KILRL08kilrl08TestMask(t, state, []int{1}, false)
	_, err = KILRL08Step(state, noEndMask, KILRL08Action{IsEnd: true})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrIllegalAction, "END not allowed by mask")

	_, err = KILRL08Step(state, mask, KILRL08Action{TokenID: 1, IsEnd: true})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrIllegalAction, "END with non-zero token id")

	if err := KILRL08ValidateState(state); err != nil {
		t.Fatalf("kilrl08 rejected actions mutated the original state: %v", err)
	}
	if len(state.Tokens) != 0 || state.StepsUsed != 0 || state.WorkUsed != 0 {
		t.Fatalf("kilrl08 rejected actions produced partial mutation: %+v", state)
	}
	if err := KILRL08ValidateState(next); err != nil {
		t.Fatalf("kilrl08 rejected second action mutated the next state: %v", err)
	}
}

func TestKILRL08BudgetBoundary(t *testing.T) {
	stepBound, err := KILRL08NewState("kilrl08-step-bound", 2, 10)
	if err != nil {
		t.Fatalf("kilrl08 step-bound state: %v", err)
	}
	stepBound = KILRL08kilrl08TestAppend(t, stepBound, 1, true).Next
	stepBound = KILRL08kilrl08TestAppend(t, stepBound, 1, true).Next
	if stepBound.StepsUsed != 2 || stepBound.WorkUsed != 2 {
		t.Fatalf("kilrl08 step-bound accounting mismatch: %+v", stepBound)
	}
	stepBoundMask := KILRL08kilrl08TestMask(t, stepBound, []int{1}, true)
	_, err = KILRL08Step(stepBound, stepBoundMask, KILRL08Action{TokenID: 1})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrBudget, "step budget boundary")
	if err := KILRL08ValidateState(stepBound); err != nil {
		t.Fatalf("kilrl08 overbudget action mutated state: %v", err)
	}
	endAtBoundary, err := KILRL08Step(stepBound, stepBoundMask, KILRL08Action{IsEnd: true})
	if err != nil {
		t.Fatalf("kilrl08 END at exhausted budget rejected: %v", err)
	}
	if endAtBoundary.Next.Phase != KILRL08PhasePending || endAtBoundary.Next.StepsUsed != 2 {
		t.Fatalf("kilrl08 END at budget boundary outcome mismatch: %+v", endAtBoundary.Next)
	}

	workBound, err := KILRL08NewState("kilrl08-work-bound", 10, 1)
	if err != nil {
		t.Fatalf("kilrl08 work-bound state: %v", err)
	}
	workBound = KILRL08kilrl08TestAppend(t, workBound, 2, false).Next
	if workBound.StepsUsed != 1 || workBound.WorkUsed != 1 {
		t.Fatalf("kilrl08 work-bound accounting mismatch: %+v", workBound)
	}
	workBoundMask := KILRL08kilrl08TestMask(t, workBound, []int{2}, false)
	_, err = KILRL08Step(workBound, workBoundMask, KILRL08Action{TokenID: 2})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrBudget, "work budget boundary")
	if err := KILRL08ValidateState(workBound); err != nil {
		t.Fatalf("kilrl08 overbudget work action mutated state: %v", err)
	}

	justBelow, err := KILRL08NewState("kilrl08-just-below", 2, 2)
	if err != nil {
		t.Fatalf("kilrl08 just-below state: %v", err)
	}
	justBelow = KILRL08kilrl08TestAppend(t, justBelow, 3, true).Next
	justBelow = KILRL08kilrl08TestAppend(t, justBelow, 4, true).Next
	justBelowMask := KILRL08kilrl08TestMask(t, justBelow, []int{5}, true)
	_, err = KILRL08Step(justBelow, justBelowMask, KILRL08Action{TokenID: 5})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrBudget, "exact combined budget boundary")
}

func TestKILRL08DuplicateTransitionPendingTerminalReentry(t *testing.T) {
	state, err := KILRL08NewState("kilrl08-reentry", 4, 8)
	if err != nil {
		t.Fatalf("kilrl08 new state: %v", err)
	}
	mask := KILRL08kilrl08TestMask(t, state, []int{1}, false)
	first, err := KILRL08Step(state, mask, KILRL08Action{TokenID: 1})
	if err != nil {
		t.Fatalf("kilrl08 first transition: %v", err)
	}
	replay, err := KILRL08Step(state, mask, KILRL08Action{TokenID: 1})
	if err != nil {
		t.Fatalf("kilrl08 duplicate transition from the same state: %v", err)
	}
	if first.Next.StateHash != replay.Next.StateHash || first.Reward != 0 || replay.Reward != 0 {
		t.Fatalf("kilrl08 duplicate transition is not deterministic: first=%+v replay=%+v", first, replay)
	}
	_, err = KILRL08Step(first.Next, mask, KILRL08Action{TokenID: 1})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrMask, "duplicate transition applied to the already-advanced state")

	appended := KILRL08kilrl08TestAppend(t, first.Next, 2, true).Next
	pending := KILRL08kilrl08TestEnd(t, appended).Next
	if pending.Phase != KILRL08PhasePending || !pending.HasEvaluation {
		t.Fatalf("kilrl08 expected pending state with frozen evaluation: %+v", pending)
	}
	pendingMask := KILRL08kilrl08TestMask(t, pending, []int{3}, true)
	_, err = KILRL08Step(pending, pendingMask, KILRL08Action{TokenID: 3})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrPhase, "pending phase ordinary action reentry")
	_, err = KILRL08Step(pending, pendingMask, KILRL08Action{IsEnd: true})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrPhase, "pending phase END reentry")
	if err := KILRL08ValidateState(pending); err != nil {
		t.Fatalf("kilrl08 pending reentry mutated state: %v", err)
	}

	terminal, err := KILRL08ClosePending(pending)
	if err != nil {
		t.Fatalf("kilrl08 close pending rejected: %v", err)
	}
	if terminal.Phase != KILRL08PhaseTerminal || terminal.Evaluation.Digest != pending.Evaluation.Digest {
		t.Fatalf("kilrl08 terminal state mismatch: %+v", terminal)
	}
	if err := KILRL08ValidateState(terminal); err != nil {
		t.Fatalf("kilrl08 terminal state invalid: %v", err)
	}
	if pending.Phase != KILRL08PhasePending || pending.StateHash == terminal.StateHash {
		t.Fatalf("kilrl08 close pending mutated pending state or reused hash")
	}
	terminalMask := KILRL08kilrl08TestMask(t, terminal, []int{3}, true)
	_, err = KILRL08Step(terminal, terminalMask, KILRL08Action{TokenID: 3})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrPhase, "terminal phase ordinary action reentry")
	_, err = KILRL08Step(terminal, terminalMask, KILRL08Action{IsEnd: true})
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrPhase, "terminal phase END reentry")
	_, err = KILRL08ClosePending(terminal)
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrPhase, "close terminal state")
	_, err = KILRL08ClosePending(state)
	KILRL08kilrl08TestRequireError(t, err, KILRL08ErrPhase, "close generating state")
}

func TestKILRL08DeterministicStateHashAndImmutability(t *testing.T) {
	run := func(grammar string, maxSteps, maxWork int) (KILRL08State, KILRL08State, KILRL08State) {
		initial, err := KILRL08NewState(grammar, maxSteps, maxWork)
		if err != nil {
			t.Fatalf("kilrl08 deterministic new state: %v", err)
		}
		first := KILRL08kilrl08TestAppend(t, initial, 3, true).Next
		second := KILRL08kilrl08TestAppend(t, first, 1, true).Next
		pending := KILRL08kilrl08TestEnd(t, second).Next
		return initial, second, pending
	}
	initialA, secondA, pendingA := run("kilrl08-grammar-v1", 4, 8)
	initialB, secondB, pendingB := run("kilrl08-grammar-v1", 4, 8)
	if initialA.StateHash != initialB.StateHash || secondA.StateHash != secondB.StateHash || pendingA.StateHash != pendingB.StateHash {
		t.Fatalf("kilrl08 state hashes are not deterministic across identical runs")
	}
	if pendingA.Evaluation.Digest != pendingB.Evaluation.Digest {
		t.Fatalf("kilrl08 evaluation digests are not deterministic across identical runs")
	}
	if len(pendingA.StateHash) != 64 || !KILRL08kilrl08ValidDigest(pendingA.StateHash) {
		t.Fatalf("kilrl08 state hash is not 64 lowercase hex digits: %q", pendingA.StateHash)
	}

	initialOtherGrammar, _, _ := run("kilrl08-grammar-v2", 4, 8)
	if initialOtherGrammar.StateHash == initialA.StateHash {
		t.Fatalf("kilrl08 state hash ignored grammar binding")
	}
	initialOtherBudget, _, _ := run("kilrl08-grammar-v1", 5, 8)
	if initialOtherBudget.StateHash == initialA.StateHash {
		t.Fatalf("kilrl08 state hash ignored step budget")
	}

	if len(initialA.Tokens) != 0 || initialA.StepsUsed != 0 || initialA.WorkUsed != 0 {
		t.Fatalf("kilrl08 transitions mutated the initial state")
	}
	secondB.Tokens[0] = 99
	if err := KILRL08ValidateState(secondB); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 mutated token slice was not rejected, err=%v", err)
	}
	if err := KILRL08ValidateState(secondA); err != nil {
		t.Fatalf("kilrl08 separate deterministic run was affected by mutation: %v", err)
	}
	pendingCopy := KILRL08kilrl08TestCloneState(pendingA)
	pendingCopy.Evaluation.Tokens[0] = 42
	if err := KILRL08ValidateState(pendingCopy); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 mutated frozen evaluation request was not rejected, err=%v", err)
	}
}

func TestKILRL08RejectsInvalidInputsAndForgedStates(t *testing.T) {
	for _, testCase := range []struct {
		grammar  string
		maxSteps int
		maxWork  int
	}{
		{"", 4, 8},
		{"kilrl08-valid", 0, 8},
		{"kilrl08-valid", KILRL08MaxSteps + 1, 8},
		{"kilrl08-valid", 4, 0},
		{"kilrl08-valid", 4, KILRL08MaxWork + 1},
	} {
		_, err := KILRL08NewState(testCase.grammar, testCase.maxSteps, testCase.maxWork)
		KILRL08kilrl08TestRequireError(t, err, KILRL08ErrInvalid, "invalid new state parameters")
	}

	if _, err := KILRL08ExpressionDigest("", []int{1}); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 expression digest accepted empty grammar: %v", err)
	}
	if _, err := KILRL08ExpressionDigest("kilrl08-grammar", []int{-1}); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 expression digest accepted negative token: %v", err)
	}
	if _, err := KILRL08MaskDigest("kilrl08-grammar", "not-a-digest", []int{1}, false); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 mask digest accepted malformed state hash: %v", err)
	}
	tooManyTokens := make([]int, KILRL08MaxMaskTokens+1)
	for index := range tooManyTokens {
		tooManyTokens[index] = index
	}
	if _, err := KILRL08BindMask("kilrl08-grammar", KILRL08kilrl08TestHash("state"), tooManyTokens, false); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 bind mask accepted over-bound token set: %v", err)
	}
	if _, err := KILRL08BindMask("kilrl08-grammar", KILRL08kilrl08TestHash("state"), []int{-1}, false); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 bind mask accepted negative token: %v", err)
	}
	normalized, err := KILRL08BindMask("kilrl08-grammar", KILRL08kilrl08TestHash("state"), []int{3, 1, 3}, false)
	if err != nil {
		t.Fatalf("kilrl08 bind mask canonicalization rejected: %v", err)
	}
	if len(normalized.AllowedTokens) != 2 || normalized.AllowedTokens[0] != 1 || normalized.AllowedTokens[1] != 3 {
		t.Fatalf("kilrl08 bind mask did not canonicalize tokens: %+v", normalized.AllowedTokens)
	}

	state, err := KILRL08NewState("kilrl08-forged", 4, 8)
	if err != nil {
		t.Fatalf("kilrl08 forged test state: %v", err)
	}
	forgedHash := state
	forgedHash.StateHash = KILRL08kilrl08TestHash("forged")
	if err := KILRL08ValidateState(forgedHash); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 accepted forged state hash: %v", err)
	}
	forgedPhase := state
	forgedPhase.Phase = KILRL08Phase("bogus")
	if err := KILRL08ValidateState(forgedPhase); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 accepted unknown phase: %v", err)
	}
	forgedGeneratingEval := state
	forgedGeneratingEval.HasEvaluation = true
	if err := KILRL08ValidateState(forgedGeneratingEval); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 accepted generating state with evaluation: %v", err)
	}
	forgedAccounting := KILRL08kilrl08TestCloneState(state)
	forgedAccounting.Tokens = []int{1}
	forgedAccounting.StepsUsed = 1
	forgedAccounting.WorkUsed = 1
	if err := KILRL08ValidateState(forgedAccounting); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 accepted state with stale hash after accounting change: %v", err)
	}

	appended := KILRL08kilrl08TestAppend(t, state, 7, true).Next
	pending := KILRL08kilrl08TestEnd(t, appended).Next
	forgedPending := KILRL08kilrl08TestCloneState(pending)
	forgedPending.Evaluation.Tokens[0] = 8
	if err := KILRL08ValidateState(forgedPending); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 accepted pending state with mismatched evaluation tokens: %v", err)
	}
	forgedPendingDigest := KILRL08kilrl08TestCloneState(pending)
	forgedPendingDigest.Evaluation.Digest = KILRL08kilrl08TestHash("forged-eval")
	if err := KILRL08ValidateState(forgedPendingDigest); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 accepted pending state with forged evaluation digest: %v", err)
	}
	forgedPendingPhase := KILRL08kilrl08TestCloneState(pending)
	forgedPendingPhase.Phase = KILRL08PhaseGenerating
	if err := KILRL08ValidateState(forgedPendingPhase); !errors.Is(err, KILRL08ErrInvalid) {
		t.Fatalf("kilrl08 accepted generating state that still carried evaluation: %v", err)
	}
}
