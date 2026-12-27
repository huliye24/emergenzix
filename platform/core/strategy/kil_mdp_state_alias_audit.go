package strategy

// StateIdentity represents the minimal immutable context needed to uniquely
// identify a state in the controlled Alpha‑search environment.
// All fields are purposely kept simple to avoid dependencies on unfinished
// sibling packages. The semantics of each field are intentionally
// conservative: any missing or zero value is treated as insufficient
// evidence for a reliable comparison.
//
// Prefix   – the unique string that identifies the strategy or module.
// FactorPoolRev – the revision number of the factor pool used to generate
//                 the state.
// EvalData   – an opaque identifier for the evaluator data/reference.
// Reward    – pointer to a struct because a missing reward should be
//             considered unknown rather than zero.
// GrammarVersion – explicit version of the reward/evaluation grammar.
// RemainingBudget – remaining monetary or computational budget remaining.
// Phase – operational phase of the state (e.g., "init", "run", "final").
//
// The audit logic below is intentionally minimal: it compares the
// provided identities and reports whether they are equivalent, whether they
// differ in a way that would change the transition or reward logic, or
// whether the evidence is insufficient to be reliable.
//
// The function returns one of "OK", "ALIAS", or "UNKNOWN".
//
// TODO: Expand this model as the surrounding architecture evolves.

type KILMDP02Reward struct {
	Value float64
}

type KILMDP02StateIdentity struct {
	Prefix          string
	FactorPoolRev   int
	EvalData        string
	KILMDP02Reward  *KILMDP02Reward
	GrammarVersion  string
	RemainingBudget int
	Phase           string
}

// Audit compares two StateIdentity values and determines whether they
// represent the same underlying state, whether they alias (i.e., differ in\n// a way that would alter the transition/rule logic), or whether the
// evidence is insufficient (UNKNOWN).
func KILMDP02Audit(a, b KILMDP02StateIdentity) string {
	// If any critical field is missing or zero, we cannot reliably
	// compare. This includes an empty Prefix, empty EvalData,
	// missing Reward, or empty GrammarVersion.
	if a.Prefix == "" || b.Prefix == "" || a.EvalData == "" || b.EvalData == "" || a.GrammarVersion == "" || b.GrammarVersion == "" {
		return "UNKNOWN"
	}
	if a.KILMDP02Reward == nil || b.KILMDP02Reward == nil {
		return "UNKNOWN"
	}

	// First check full equivalence.
	if a.Prefix == b.Prefix && a.FactorPoolRev == b.FactorPoolRev && a.EvalData == b.EvalData && a.KILMDP02Reward.Value == b.KILMDP02Reward.Value && a.GrammarVersion == b.GrammarVersion && a.RemainingBudget == b.RemainingBudget && a.Phase == b.Phase {
		return "OK"
	}

	// If the reward or remaining budget or pool revision differ, the
	// kernel/reward law would differ.
	if a.KILMDP02Reward.Value != b.KILMDP02Reward.Value || a.RemainingBudget != b.RemainingBudget || a.FactorPoolRev != b.FactorPoolRev {
		return "ALIAS"
	}

	// Any other difference is considered non‑critical for the kernel
	// but sufficient to declare the states distinct.
	return "ALIAS"
}
