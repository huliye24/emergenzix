// kil_mdp_bellman_policy_eval_test.go
package strategy

import (
	"math"
	"reflect"
	"testing"
)

// KILMDP03testChainInput is a hand-calculable two-state, one-action, two-stage
// deterministic chain: state 0 moves to state 1 with reward 1, and state 1
// moves to state 0 with reward 2.
func KILMDP03testChainInput(gamma float64) KILMDP03Input {
	return KILMDP03Input{
		States:  2,
		Actions: 1,
		Horizon: 2,
		Gamma:   gamma,
		Transitions: [][][]KILMDP03Outcome{
			{{{NextState: 1, Reward: 1, Probability: 1}}},
			{{{NextState: 0, Reward: 2, Probability: 1}}},
		},
		Policy: [][][]float64{
			{{1}, {1}},
			{{1}, {1}},
		},
	}
}

// KILMDP03testCloneInput returns a deep copy that preserves nil slices.
func KILMDP03testCloneInput(in KILMDP03Input) KILMDP03Input {
	out := KILMDP03Input{
		States:  in.States,
		Actions: in.Actions,
		Horizon: in.Horizon,
		Gamma:   in.Gamma,
	}
	if in.LegalActions != nil {
		out.LegalActions = make([][]bool, len(in.LegalActions))
		for s := range in.LegalActions {
			out.LegalActions[s] = append([]bool(nil), in.LegalActions[s]...)
		}
	}
	if in.Transitions != nil {
		out.Transitions = make([][][]KILMDP03Outcome, len(in.Transitions))
		for s := range in.Transitions {
			out.Transitions[s] = make([][]KILMDP03Outcome, len(in.Transitions[s]))
			for a := range in.Transitions[s] {
				out.Transitions[s][a] = append([]KILMDP03Outcome(nil), in.Transitions[s][a]...)
			}
		}
	}
	if in.Policy != nil {
		out.Policy = make([][][]float64, len(in.Policy))
		for t := range in.Policy {
			out.Policy[t] = make([][]float64, len(in.Policy[t]))
			for s := range in.Policy[t] {
				out.Policy[t][s] = append([]float64(nil), in.Policy[t][s]...)
			}
		}
	}
	return out
}

// KILMDP03testNear fails when got and want differ by more than 1e-12.
func KILMDP03testNear(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("%s=%v want %v", name, got, want)
	}
}

// TestKILMDP03HandCalculatedTwoStageChain verifies the backward recurrence on
// a hand-calculated deterministic two-stage chain with gamma 0.5.
func TestKILMDP03HandCalculatedTwoStageChain(t *testing.T) {
	got := KILMDP03BellmanPolicyEval(KILMDP03testChainInput(0.5))
	if got.Status != KILMDP03StatusKnown {
		t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
	}
	wantV := [][]float64{
		{2, 2.5},
		{1, 2},
		{0, 0},
	}
	wantQ := [][][]float64{
		{{2}, {2.5}},
		{{1}, {2}},
	}
	if len(got.V) != len(wantV) || len(got.Q) != len(wantQ) {
		t.Fatalf("V time slices=%d want %d, Q time slices=%d want %d",
			len(got.V), len(wantV), len(got.Q), len(wantQ))
	}
	for time := range wantV {
		for state := range wantV[time] {
			KILMDP03testNear(t, "V", got.V[time][state], wantV[time][state])
		}
	}
	for time := range wantQ {
		for state := range wantQ[time] {
			for action := range wantQ[time][state] {
				KILMDP03testNear(t, "Q", got.Q[time][state][action], wantQ[time][state][action])
			}
		}
	}
	for _, value := range got.V[got.Horizon] {
		if value != 0 {
			t.Fatalf("end-horizon V_T=%v, want 0", value)
		}
	}
}

// TestKILMDP03StochasticOutcome verifies an expectation over two stochastic
// outcomes across two stages with gamma 1.
func TestKILMDP03StochasticOutcome(t *testing.T) {
	in := KILMDP03Input{
		States:  1,
		Actions: 1,
		Horizon: 2,
		Gamma:   1,
		Transitions: [][][]KILMDP03Outcome{
			{{
				{NextState: 0, Reward: 4, Probability: 0.5},
				{NextState: 0, Reward: 0, Probability: 0.5},
			}},
		},
		Policy: [][][]float64{
			{{1}},
			{{1}},
		},
	}
	got := KILMDP03BellmanPolicyEval(in)
	if got.Status != KILMDP03StatusKnown {
		t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
	}
	// V_2=0; Q_1=0.5*4=2, V_1=2; Q_0=0.5*(4+2)+0.5*(0+2)=4, V_0=4.
	KILMDP03testNear(t, "V_0", got.V[0][0], 4)
	KILMDP03testNear(t, "V_1", got.V[1][0], 2)
	KILMDP03testNear(t, "V_2", got.V[2][0], 0)
	KILMDP03testNear(t, "Q_0", got.Q[0][0][0], 4)
	KILMDP03testNear(t, "Q_1", got.Q[1][0][0], 2)
}

// TestKILMDP03PolicyMixtureAndGammaBoundaries covers a frozen mixed policy
// and gamma 0 and 1.
func TestKILMDP03PolicyMixtureAndGammaBoundaries(t *testing.T) {
	mixed := KILMDP03Input{
		States:  1,
		Actions: 2,
		Horizon: 1,
		Gamma:   0.5,
		Transitions: [][][]KILMDP03Outcome{
			{
				{{NextState: 0, Reward: 4, Probability: 1}},
				{{NextState: 0, Reward: 8, Probability: 1}},
			},
		},
		Policy: [][][]float64{
			{{0.25, 0.75}},
		},
	}
	got := KILMDP03BellmanPolicyEval(mixed)
	if got.Status != KILMDP03StatusKnown {
		t.Fatalf("mixed policy: status=%q reason=%q", got.Status, got.Reason)
	}
	KILMDP03testNear(t, "Q_0_a0", got.Q[0][0][0], 4)
	KILMDP03testNear(t, "Q_0_a1", got.Q[0][0][1], 8)
	KILMDP03testNear(t, "V_0", got.V[0][0], 7)

	// Gamma 0 keeps only immediate reward on both stages.
	gammaZero := KILMDP03BellmanPolicyEval(KILMDP03testChainInput(0))
	if gammaZero.Status != KILMDP03StatusKnown {
		t.Fatalf("gamma 0: status=%q reason=%q", gammaZero.Status, gammaZero.Reason)
	}
	KILMDP03testNear(t, "gamma0_V_0_s0", gammaZero.V[0][0], 1)
	KILMDP03testNear(t, "gamma0_V_0_s1", gammaZero.V[0][1], 2)
	KILMDP03testNear(t, "gamma0_V_1_s0", gammaZero.V[1][0], 1)
	KILMDP03testNear(t, "gamma0_V_1_s1", gammaZero.V[1][1], 2)

	// Gamma 1 sums future value: V_0(s0)=1+2=3 and V_0(s1)=2+1=3.
	gammaOne := KILMDP03BellmanPolicyEval(KILMDP03testChainInput(1))
	if gammaOne.Status != KILMDP03StatusKnown {
		t.Fatalf("gamma 1: status=%q reason=%q", gammaOne.Status, gammaOne.Reason)
	}
	KILMDP03testNear(t, "gamma1_V_0_s0", gammaOne.V[0][0], 3)
	KILMDP03testNear(t, "gamma1_V_0_s1", gammaOne.V[0][1], 3)
	KILMDP03testNear(t, "gamma1_V_1_s0", gammaOne.V[1][0], 1)
	KILMDP03testNear(t, "gamma1_V_1_s1", gammaOne.V[1][1], 2)
	KILMDP03testNear(t, "gamma1_Q_0_s0", gammaOne.Q[0][0][0], 3)
	KILMDP03testNear(t, "gamma1_Q_0_s1", gammaOne.Q[0][1][0], 3)

	// Invalid gamma values are rejected.
	for _, gamma := range []float64{-0.001, 1.001, math.NaN(), math.Inf(1)} {
		in := KILMDP03testChainInput(gamma)
		bad := KILMDP03BellmanPolicyEval(in)
		if bad.Status != KILMDP03StatusUnknown || bad.Reason != KILMDP03ReasonGamma {
			t.Fatalf("gamma=%v: status=%q reason=%q, want unknown/%q",
				gamma, bad.Status, bad.Reason, KILMDP03ReasonGamma)
		}
	}
}

// TestKILMDP03ZeroHorizonAndTerminal covers explicit zero horizon and the
// zero terminal continuation value at the end of a one-stage horizon.
func TestKILMDP03ZeroHorizonAndTerminal(t *testing.T) {
	zero := KILMDP03Input{
		States:  2,
		Actions: 1,
		Horizon: 0,
		Gamma:   0.5,
		Transitions: [][][]KILMDP03Outcome{
			{{{NextState: 0, Reward: 1, Probability: 1}}},
			{{{NextState: 1, Reward: 1, Probability: 1}}},
		},
		Policy: [][][]float64{},
	}
	got := KILMDP03BellmanPolicyEval(zero)
	if got.Status != KILMDP03StatusKnown {
		t.Fatalf("zero horizon: status=%q reason=%q", got.Status, got.Reason)
	}
	if len(got.V) != 1 || len(got.V[0]) != 2 {
		t.Fatalf("zero horizon V shape=%d rows, want 1x2", len(got.V))
	}
	if got.V[0][0] != 0 || got.V[0][1] != 0 {
		t.Fatalf("zero horizon V_0=%v, want zeros", got.V[0])
	}
	if len(got.Q) != 0 {
		t.Fatalf("zero horizon Q time slices=%d, want 0", len(got.Q))
	}

	oneStage := KILMDP03Input{
		States:  2,
		Actions: 1,
		Horizon: 1,
		Gamma:   0.9,
		Transitions: [][][]KILMDP03Outcome{
			{{{NextState: 1, Reward: 1, Probability: 1}}},
			{{{NextState: 0, Reward: 2, Probability: 1}}},
		},
		Policy: [][][]float64{
			{{1}, {1}},
		},
	}
	terminal := KILMDP03BellmanPolicyEval(oneStage)
	if terminal.Status != KILMDP03StatusKnown {
		t.Fatalf("one stage: status=%q reason=%q", terminal.Status, terminal.Reason)
	}
	if terminal.V[1][0] != 0 || terminal.V[1][1] != 0 {
		t.Fatalf("V_1=%v, want explicit zero terminal continuation", terminal.V[1])
	}
	KILMDP03testNear(t, "Q_0_s0", terminal.Q[0][0][0], 1)
	KILMDP03testNear(t, "Q_0_s1", terminal.Q[0][1][0], 2)
	KILMDP03testNear(t, "V_0_s0", terminal.V[0][0], 1)
	KILMDP03testNear(t, "V_0_s1", terminal.V[0][1], 2)
}

// TestKILMDP03LegalMaskSupport verifies that zero policy mass on an illegal
// action is accepted, its Q is reported as zero, and its transitions are
// ignored.
func TestKILMDP03LegalMaskSupport(t *testing.T) {
	in := KILMDP03Input{
		States:  1,
		Actions: 2,
		Horizon: 1,
		Gamma:   0.5,
		LegalActions: [][]bool{
			{true, false},
		},
		Transitions: [][][]KILMDP03Outcome{
			{
				{{NextState: 0, Reward: 4, Probability: 1}},
				{{NextState: 99, Reward: 0, Probability: 1}},
			},
		},
		Policy: [][][]float64{
			{{1, 0}},
		},
	}
	got := KILMDP03BellmanPolicyEval(in)
	if got.Status != KILMDP03StatusKnown {
		t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
	}
	KILMDP03testNear(t, "Q_0_legal", got.Q[0][0][0], 4)
	if got.Q[0][0][1] != 0 {
		t.Fatalf("Q_0_illegal=%v, want documented zero convention", got.Q[0][0][1])
	}
	KILMDP03testNear(t, "V_0", got.V[0][0], 4)

	again := KILMDP03BellmanPolicyEval(in)
	if !reflect.DeepEqual(got, again) {
		t.Fatalf("non-deterministic result: %+v vs %+v", got, again)
	}
}

// TestKILMDP03InvalidInputsReturnUnknown exercises adversarial dimension,
// gamma, mask, transition, policy, non-finite, and limit failures. Every
// unknown result must carry no partial V/Q or metadata.
func TestKILMDP03InvalidInputsReturnUnknown(t *testing.T) {
	valid := func() KILMDP03Input {
		return KILMDP03testChainInput(0.5)
	}

	cases := []struct {
		name   string
		mutate func(*KILMDP03Input)
		reason KILMDP03Reason
	}{
		{
			name:   "states_zero",
			mutate: func(in *KILMDP03Input) { in.States = 0 },
			reason: KILMDP03ReasonDimension,
		},
		{
			name:   "actions_zero",
			mutate: func(in *KILMDP03Input) { in.Actions = 0 },
			reason: KILMDP03ReasonDimension,
		},
		{
			name:   "negative_horizon",
			mutate: func(in *KILMDP03Input) { in.Horizon = -1 },
			reason: KILMDP03ReasonDimension,
		},
		{
			name:   "states_over_limit",
			mutate: func(in *KILMDP03Input) { in.States = KILMDP03MaxStates + 1 },
			reason: KILMDP03ReasonLimit,
		},
		{
			name:   "actions_over_limit",
			mutate: func(in *KILMDP03Input) { in.Actions = KILMDP03MaxActions + 1 },
			reason: KILMDP03ReasonLimit,
		},
		{
			name:   "horizon_over_limit",
			mutate: func(in *KILMDP03Input) { in.Horizon = KILMDP03MaxHorizon + 1 },
			reason: KILMDP03ReasonLimit,
		},
		{
			name:   "policy_time_dimension",
			mutate: func(in *KILMDP03Input) { in.Policy = in.Policy[:1] },
			reason: KILMDP03ReasonDimension,
		},
		{
			name:   "policy_state_dimension",
			mutate: func(in *KILMDP03Input) { in.Policy[0] = in.Policy[0][:1] },
			reason: KILMDP03ReasonDimension,
		},
		{
			name:   "policy_action_dimension",
			mutate: func(in *KILMDP03Input) { in.Policy[0][0] = in.Policy[0][0][:0] },
			reason: KILMDP03ReasonDimension,
		},
		{
			name:   "transition_state_dimension",
			mutate: func(in *KILMDP03Input) { in.Transitions = in.Transitions[:1] },
			reason: KILMDP03ReasonDimension,
		},
		{
			name:   "transition_action_dimension",
			mutate: func(in *KILMDP03Input) { in.Transitions[0] = in.Transitions[0][:0] },
			reason: KILMDP03ReasonDimension,
		},
		{
			name:   "legal_mask_state_dimension",
			mutate: func(in *KILMDP03Input) { in.LegalActions = [][]bool{{true}} },
			reason: KILMDP03ReasonMask,
		},
		{
			name: "legal_mask_action_dimension",
			mutate: func(in *KILMDP03Input) {
				in.LegalActions = [][]bool{{true, false}, {true}}
			},
			reason: KILMDP03ReasonMask,
		},
		{
			name: "no_legal_action",
			mutate: func(in *KILMDP03Input) {
				in.LegalActions = [][]bool{{false}, {false}}
			},
			reason: KILMDP03ReasonMask,
		},
		{
			name:   "policy_row_sum_not_one",
			mutate: func(in *KILMDP03Input) { in.Policy[0][0][0] = 0.5 },
			reason: KILMDP03ReasonPolicy,
		},
		{
			name:   "policy_negative_probability",
			mutate: func(in *KILMDP03Input) { in.Policy[0][0][0] = -0.1 },
			reason: KILMDP03ReasonPolicy,
		},
		{
			name:   "policy_nan",
			mutate: func(in *KILMDP03Input) { in.Policy[1][1][0] = math.NaN() },
			reason: KILMDP03ReasonNonFinite,
		},
		{
			name: "policy_mass_on_illegal_action",
			mutate: func(in *KILMDP03Input) {
				*in = KILMDP03Input{
					States:       1,
					Actions:      2,
					Horizon:      1,
					Gamma:        0,
					LegalActions: [][]bool{{true, false}},
					Transitions: [][][]KILMDP03Outcome{
						{
							{{NextState: 0, Reward: 1, Probability: 1}},
							{{NextState: 0, Reward: 1, Probability: 1}},
						},
					},
					Policy: [][][]float64{
						{{0.5, 0.5}},
					},
				}
			},
			reason: KILMDP03ReasonPolicy,
		},
		{
			name: "transition_probability_sum_not_one",
			mutate: func(in *KILMDP03Input) {
				in.Transitions[0][0][0].Probability = 0.5
			},
			reason: KILMDP03ReasonTransition,
		},
		{
			name: "transition_negative_probability",
			mutate: func(in *KILMDP03Input) {
				in.Transitions[0][0][0].Probability = -0.5
			},
			reason: KILMDP03ReasonTransition,
		},
		{
			name: "transition_next_state_out_of_range",
			mutate: func(in *KILMDP03Input) {
				in.Transitions[0][0][0].NextState = 2
			},
			reason: KILMDP03ReasonTransition,
		},
		{
			name: "transition_next_state_negative",
			mutate: func(in *KILMDP03Input) {
				in.Transitions[0][0][0].NextState = -1
			},
			reason: KILMDP03ReasonTransition,
		},
		{
			name: "transition_no_outcomes",
			mutate: func(in *KILMDP03Input) {
				in.Transitions[0][0] = nil
			},
			reason: KILMDP03ReasonTransition,
		},
		{
			name: "transition_nan_reward",
			mutate: func(in *KILMDP03Input) {
				in.Transitions[0][0][0].Reward = math.NaN()
			},
			reason: KILMDP03ReasonNonFinite,
		},
		{
			name: "transition_inf_probability",
			mutate: func(in *KILMDP03Input) {
				in.Transitions[0][0][0].Probability = math.Inf(1)
			},
			reason: KILMDP03ReasonNonFinite,
		},
		{
			name: "too_many_outcomes",
			mutate: func(in *KILMDP03Input) {
				in.Transitions[0][0] = make([]KILMDP03Outcome, KILMDP03MaxOutcomes+1)
			},
			reason: KILMDP03ReasonLimit,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := valid()
			tc.mutate(&in)
			got := KILMDP03BellmanPolicyEval(in)
			if got.Status != KILMDP03StatusUnknown {
				t.Fatalf("status=%q reason=%q, want unknown", got.Status, got.Reason)
			}
			if got.Reason != tc.reason {
				t.Fatalf("reason=%q, want %q", got.Reason, tc.reason)
			}
			if got.V != nil || got.Q != nil ||
				got.States != 0 || got.Actions != 0 || got.Horizon != 0 || got.Gamma != 0 {
				t.Fatalf("unknown result carried partial data: %+v", got)
			}
		})
	}
}

// TestKILMDP03NoCallerMutation verifies that the primitive does not modify
// any caller-supplied slice.
func TestKILMDP03NoCallerMutation(t *testing.T) {
	in := KILMDP03testChainInput(0.5)
	in.LegalActions = [][]bool{{true}, {true}}
	before := KILMDP03testCloneInput(in)

	got := KILMDP03BellmanPolicyEval(in)
	if got.Status != KILMDP03StatusKnown {
		t.Fatalf("status=%q reason=%q, want known", got.Status, got.Reason)
	}
	if !reflect.DeepEqual(in, before) {
		t.Fatalf("input mutated: got %+v want %+v", in, before)
	}
}

// TestKILMDP03Deterministic verifies repeated calls produce identical results.
func TestKILMDP03Deterministic(t *testing.T) {
	in := KILMDP03testChainInput(0.5)
	first := KILMDP03BellmanPolicyEval(in)
	second := KILMDP03BellmanPolicyEval(in)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("non-deterministic results: %+v vs %+v", first, second)
	}
}
