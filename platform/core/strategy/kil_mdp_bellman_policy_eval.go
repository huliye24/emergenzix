// kil_mdp_bellman_policy_eval.go
//
// KILMDP03: KIL-MDP v0 MD03, exact finite-horizon reference expected V_t(s)
// and Q_t(s,a) for a bounded supplied finite MDP and frozen time-indexed
// policy distributions.
//
// Recurrence and end-horizon convention
// -------------------------------------
// For decision epochs t = 0, ..., T-1, states s, actions a, and outcomes
// (s', r) with supplied probability p:
//
//	Q_t(s,a) = sum_(s',r) p * (r + gamma * V_(t+1)(s'))
//	V_t(s)   = sum_a pi_t(a|s) * Q_t(s,a)
//
// The end-horizon continuation value is explicit and zero:
//
//	V_T(s) = 0 for every state s.
//
// Therefore Q_{T-1}(s,a) = sum p * r and no reward is earned beyond time
// T-1. V has T+1 time slices (indices 0..T); Q has T time slices (0..T-1).
// A horizon of T=0 returns V_0(s)=0 for every state and an empty Q.
//
// Legal support
// -------------
// Transitions are time-homogeneous [state][action][]outcome. LegalActions,
// when non-nil, is [state][action]; a nil LegalActions means every action is
// legal. Every legal state-action pair must have at least one finite outcome
// with probabilities that are non-negative and sum to one within tolerance.
// Policy mass on an illegal action must be zero within tolerance, and every
// policy row must be a distribution summing to one. Policy rows are validated
// for each state so that `pi_t(a|s)` is a frozen distribution. Q_t(s,a) for an
// illegal action is reported as zero by convention and is not used in V_t(s);
// transitions supplied for illegal actions are ignored.
//
// The primitive is deterministic (fixed order, supplied outcome order, no
// randomness), treats all inputs as immutable, returns explicit UNKNOWN with
// no partial V/Q on invalid or overflowing input, and has no I/O, clock,
// network, external model, or market/account access.
package strategy

import "math"

// KILMDP03Outcome is one (next state, reward, probability) transition entry.
type KILMDP03Outcome struct {
	NextState   int
	Reward      float64
	Probability float64
}

// KILMDP03Input is one immutable, caller-supplied finite MDP and frozen
// policy. Transitions is [state][action][]outcome and Policy is
// [time][state][action] probability. LegalActions, when non-nil, is
// [state][action].
type KILMDP03Input struct {
	States       int
	Actions      int
	Horizon      int
	Gamma        float64
	LegalActions [][]bool
	Transitions  [][][]KILMDP03Outcome
	Policy       [][][]float64
}

// Fixed numerical and resource bounds for KILMDP03.
const (
	KILMDP03MaxStates   = 1024
	KILMDP03MaxActions  = 64
	KILMDP03MaxHorizon  = 1024
	KILMDP03MaxOutcomes = 4096
	KILMDP03MaxCells    = 1 << 22
	KILMDP03MaxWork     = 50000000
	KILMDP03ProbTol     = 1e-9
)

// KILMDP03Status reports whether a result is known or explicitly unknown.
type KILMDP03Status string

const (
	KILMDP03StatusKnown   KILMDP03Status = "known"
	KILMDP03StatusUnknown KILMDP03Status = "unknown"
)

// KILMDP03Reason classifies why a result is unknown. KILMDP03ReasonOK is
// used for known results.
type KILMDP03Reason string

const (
	KILMDP03ReasonOK             KILMDP03Reason = ""
	KILMDP03ReasonDimension      KILMDP03Reason = "dimension_mismatch"
	KILMDP03ReasonLimit          KILMDP03Reason = "limit_or_work_cap"
	KILMDP03ReasonGamma          KILMDP03Reason = "gamma_invalid"
	KILMDP03ReasonMask           KILMDP03Reason = "legal_action_mask_invalid"
	KILMDP03ReasonTransition     KILMDP03Reason = "transition_invalid"
	KILMDP03ReasonPolicy         KILMDP03Reason = "policy_invalid"
	KILMDP03ReasonNonFinite      KILMDP03Reason = "non_finite_evidence"
	KILMDP03ReasonOverflow       KILMDP03Reason = "arithmetic_not_finite"
	KILMDP03ReasonInternalResult KILMDP03Reason = "internal_invalid_result"
)

// KILMDP03Result is the outcome of KILMDP03BellmanPolicyEval. When Status is
// KILMDP03StatusUnknown, V and Q are nil and every numeric field is zero.
type KILMDP03Result struct {
	Status  KILMDP03Status
	Reason  KILMDP03Reason
	States  int
	Actions int
	Horizon int
	Gamma   float64
	V       [][]float64   // [Horizon+1][States]
	Q       [][][]float64 // [Horizon][States][Actions]
}

// KILMDP03BellmanPolicyEval computes the exact finite-horizon reference V and
// Q from the supplied finite MDP and frozen policy. It never mutates its
// input and returns no partial result for invalid evidence.
func KILMDP03BellmanPolicyEval(in KILMDP03Input) KILMDP03Result {
	unknown := func(reason KILMDP03Reason) KILMDP03Result {
		return KILMDP03Result{Status: KILMDP03StatusUnknown, Reason: reason}
	}

	if in.States < 1 || in.Actions < 1 || in.Horizon < 0 {
		return unknown(KILMDP03ReasonDimension)
	}
	if in.States > KILMDP03MaxStates || in.Actions > KILMDP03MaxActions || in.Horizon > KILMDP03MaxHorizon {
		return unknown(KILMDP03ReasonLimit)
	}
	if !KILMDP03isFinite(in.Gamma) || in.Gamma < 0 || in.Gamma > 1 {
		return unknown(KILMDP03ReasonGamma)
	}

	s64 := int64(in.States)
	a64 := int64(in.Actions)
	t64 := int64(in.Horizon)

	// Checked allocation bounds for result arrays and policy.
	timeStates, ok := KILMDP03checkedMul(t64, s64)
	if !ok {
		return unknown(KILMDP03ReasonLimit)
	}
	policyCells, ok := KILMDP03checkedMul(timeStates, a64)
	if !ok || policyCells > KILMDP03MaxCells {
		return unknown(KILMDP03ReasonLimit)
	}
	valueCells, ok := KILMDP03checkedMul(t64+1, s64)
	if !ok || valueCells > KILMDP03MaxCells {
		return unknown(KILMDP03ReasonLimit)
	}

	// Legal action support: nil means all actions are legal.
	legal := make([][]bool, in.States)
	if in.LegalActions == nil {
		for s := 0; s < in.States; s++ {
			row := make([]bool, in.Actions)
			for a := 0; a < in.Actions; a++ {
				row[a] = true
			}
			legal[s] = row
		}
	} else {
		if len(in.LegalActions) != in.States {
			return unknown(KILMDP03ReasonMask)
		}
		for s := 0; s < in.States; s++ {
			if len(in.LegalActions[s]) != in.Actions {
				return unknown(KILMDP03ReasonMask)
			}
			hasLegal := false
			for a := 0; a < in.Actions; a++ {
				if in.LegalActions[s][a] {
					hasLegal = true
				}
			}
			if !hasLegal {
				return unknown(KILMDP03ReasonMask)
			}
			legal[s] = in.LegalActions[s]
		}
	}

	// Transition dimensions.
	if len(in.Transitions) != in.States {
		return unknown(KILMDP03ReasonDimension)
	}
	for s := 0; s < in.States; s++ {
		if len(in.Transitions[s]) != in.Actions {
			return unknown(KILMDP03ReasonDimension)
		}
	}

	// Frozen policy dimensions and distribution validation for every time and
	// state. Illegal actions must carry zero mass within tolerance.
	if len(in.Policy) != in.Horizon {
		return unknown(KILMDP03ReasonDimension)
	}
	for t := 0; t < in.Horizon; t++ {
		if len(in.Policy[t]) != in.States {
			return unknown(KILMDP03ReasonDimension)
		}
		for s := 0; s < in.States; s++ {
			probs := in.Policy[t][s]
			if len(probs) != in.Actions {
				return unknown(KILMDP03ReasonDimension)
			}
			var rowSum, rowComp float64
			for a := 0; a < in.Actions; a++ {
				p := probs[a]
				if !KILMDP03isFinite(p) {
					return unknown(KILMDP03ReasonNonFinite)
				}
				if p < 0 {
					return unknown(KILMDP03ReasonPolicy)
				}
				if !legal[s][a] && p > KILMDP03ProbTol {
					return unknown(KILMDP03ReasonPolicy)
				}
				rowSum, rowComp = KILMDP03neumaierAdd(rowSum, rowComp, p)
			}
			total := rowSum + rowComp
			if !KILMDP03isFinite(total) {
				return unknown(KILMDP03ReasonNonFinite)
			}
			if math.Abs(total-1) > KILMDP03ProbTol {
				return unknown(KILMDP03ReasonPolicy)
			}
		}
	}

	// Validate transitions for every legal state-action pair and bound work.
	var perStepWork int64
	for s := 0; s < in.States; s++ {
		for a := 0; a < in.Actions; a++ {
			if !legal[s][a] {
				continue
			}
			outcomes := in.Transitions[s][a]
			if len(outcomes) == 0 {
				return unknown(KILMDP03ReasonTransition)
			}
			if len(outcomes) > KILMDP03MaxOutcomes {
				return unknown(KILMDP03ReasonLimit)
			}
			var probSum, probComp float64
			for _, outcome := range outcomes {
				if !KILMDP03isFinite(outcome.Probability) || !KILMDP03isFinite(outcome.Reward) {
					return unknown(KILMDP03ReasonNonFinite)
				}
				if outcome.Probability < 0 {
					return unknown(KILMDP03ReasonTransition)
				}
				if outcome.NextState < 0 || outcome.NextState >= in.States {
					return unknown(KILMDP03ReasonTransition)
				}
				probSum, probComp = KILMDP03neumaierAdd(probSum, probComp, outcome.Probability)
			}
			probability := probSum + probComp
			if !KILMDP03isFinite(probability) {
				return unknown(KILMDP03ReasonNonFinite)
			}
			if math.Abs(probability-1) > KILMDP03ProbTol {
				return unknown(KILMDP03ReasonTransition)
			}
			perStepWork += int64(len(outcomes)) + 1
			if perStepWork < 0 {
				return unknown(KILMDP03ReasonLimit)
			}
		}
	}
	stepWork := perStepWork + s64*a64
	if stepWork < 0 {
		return unknown(KILMDP03ReasonLimit)
	}
	work, ok := KILMDP03checkedMul(t64, stepWork)
	if !ok || work > KILMDP03MaxWork {
		return unknown(KILMDP03ReasonLimit)
	}

	// Allocate bounded results. V[T] stays zero (terminal end-horizon value).
	v := make([][]float64, in.Horizon+1)
	for t := range v {
		v[t] = make([]float64, in.States)
	}
	q := make([][][]float64, in.Horizon)
	for t := range q {
		q[t] = make([][]float64, in.States)
		for s := range q[t] {
			q[t][s] = make([]float64, in.Actions)
		}
	}

	// Backward Bellman recurrence.
	for t := in.Horizon - 1; t >= 0; t-- {
		next := v[t+1]
		for s := 0; s < in.States; s++ {
			var valueSum, valueComp float64
			for a := 0; a < in.Actions; a++ {
				if !legal[s][a] {
					q[t][s][a] = 0
					continue
				}
				var qSum, qComp float64
				for _, outcome := range in.Transitions[s][a] {
					future := in.Gamma * next[outcome.NextState]
					if !KILMDP03isFinite(future) {
						return unknown(KILMDP03ReasonOverflow)
					}
					combinedReward := outcome.Reward + future
					if !KILMDP03isFinite(combinedReward) {
						return unknown(KILMDP03ReasonOverflow)
					}
					term := outcome.Probability * combinedReward
					if !KILMDP03isFinite(term) {
						return unknown(KILMDP03ReasonOverflow)
					}
					qSum, qComp = KILMDP03neumaierAdd(qSum, qComp, term)
				}
				qValue := qSum + qComp
				if !KILMDP03isFinite(qValue) {
					return unknown(KILMDP03ReasonOverflow)
				}
				q[t][s][a] = qValue

				pi := in.Policy[t][s][a]
				if pi != 0 {
					term := pi * qValue
					if !KILMDP03isFinite(term) {
						return unknown(KILMDP03ReasonOverflow)
					}
					valueSum, valueComp = KILMDP03neumaierAdd(valueSum, valueComp, term)
				}
			}
			value := valueSum + valueComp
			if !KILMDP03isFinite(value) {
				return unknown(KILMDP03ReasonOverflow)
			}
			v[t][s] = value
		}
	}

	result := KILMDP03Result{
		Status:  KILMDP03StatusKnown,
		Reason:  KILMDP03ReasonOK,
		States:  in.States,
		Actions: in.Actions,
		Horizon: in.Horizon,
		Gamma:   in.Gamma,
		V:       v,
		Q:       q,
	}
	if !KILMDP03resultFinite(result) {
		return unknown(KILMDP03ReasonInternalResult)
	}
	return result
}

// KILMDP03checkedMul multiplies two non-negative int64 values with overflow
// detection.
func KILMDP03checkedMul(a, b int64) (int64, bool) {
	if a < 0 || b < 0 {
		return 0, false
	}
	if a == 0 || b == 0 {
		return 0, true
	}
	if a > (1<<63-1)/b {
		return 0, false
	}
	return a * b, true
}

// KILMDP03isFinite reports whether v is neither NaN nor an infinity.
func KILMDP03isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// KILMDP03neumaierAdd performs one Neumaier-compensated addition step.
func KILMDP03neumaierAdd(sum, comp, value float64) (float64, float64) {
	next := sum + value
	if math.Abs(sum) >= math.Abs(value) {
		comp += (sum - next) + value
	} else {
		comp += (value - next) + sum
	}
	return next, comp
}

// KILMDP03resultFinite validates result shapes, all derived values, and the
// explicit zero end-horizon continuation value.
func KILMDP03resultFinite(result KILMDP03Result) bool {
	if !KILMDP03isFinite(result.Gamma) {
		return false
	}
	if len(result.V) != result.Horizon+1 {
		return false
	}
	for _, row := range result.V {
		if len(row) != result.States {
			return false
		}
		for _, value := range row {
			if !KILMDP03isFinite(value) {
				return false
			}
		}
	}
	if len(result.Q) != result.Horizon {
		return false
	}
	for _, slice := range result.Q {
		if len(slice) != result.States {
			return false
		}
		for _, row := range slice {
			if len(row) != result.Actions {
				return false
			}
			for _, value := range row {
				if !KILMDP03isFinite(value) {
					return false
				}
			}
		}
	}
	for _, value := range result.V[result.Horizon] {
		if value != 0 {
			return false
		}
	}
	return true
}
