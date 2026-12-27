package historical

import "strconv"

// KILDNEDN15Claim represents a logical claim.
// Its expression is a simple string.
// In a real system this might be a parsed expression tree.
// For this toy example we treat strings as atomic.
type KILDNEDN15Claim struct {
	Expr string
}

// KILDNEDN15Premise represents a premise that can be used to derive claims.
type KILDNEDN15Premise struct {
	Expr string
}

// KILDNEDN15Step is a single inference step.
// The Claim is the result, Premises are the supporting premises or previous claims.
type KILDNEDN15Step struct {
	Claim    KILDNEDN15Claim
	Premises []KILDNEDN15Premise
}

// kildnedn15KnownPremises holds premises that are considered global for the proof.
var kildnedn15KnownPremises map[string]struct{}

func init() {
	kildnedn15KnownPremises = make(map[string]struct{})
}

// AddPremise registers a new premise globally.
func KILDNEDN15AddPremise(p KILDNEDN15Premise) {
	kildnedn15KnownPremises[p.Expr] = struct{}{}
}

// ClearPremises resets the global premises set.
func KILDNEDN15ClearPremises() {
	kildnedn15KnownPremises = make(map[string]struct{})
}

// KILDNEDN15VerifyProof checks that each step in a proof can be derived
// from either the given premises or from an earlier step's claim.
// It returns true if all steps are valid, otherwise false and an error
// message describing the first invalid step.
func KILDNEDN15VerifyProof(steps []KILDNEDN15Step) (bool, string) {
	proven := make(map[string]struct{})
	for i, step := range steps {
		valid := false
		if len(step.Premises) == 0 {
			if _, ok := proven[step.Claim.Expr]; ok {
				valid = true
			}
		} else {
			for _, p := range step.Premises {
				if p.Expr == step.Claim.Expr {
					if _, ok := kildnedn15KnownPremises[p.Expr]; ok {
						valid = true
						break
					}
					if _, ok := proven[p.Expr]; ok {
						valid = true
						break
					}
				}
			}
		}
		if !valid {
			return false, "step " + strconv.Itoa(i+1) + " invalid: claim \"" + step.Claim.Expr + "\" cannot be derived"
		}
		proven[step.Claim.Expr] = struct{}{}
	}
	return true, ""
}
