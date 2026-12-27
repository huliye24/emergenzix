package historical

import "strings"

// Receipt represents a validated grade receipt for a training dataset sample.
// The fields are intentionally minimal to keep the implementation pure and
// fully deterministic. They capture the essential attributes that influence
// eligibility: the grade letter, whether the data is empirical, whether the
// split is locked, whether the rights are expired or revoked, and the
// availability of the data.
// Example construction in tests:
//
//	r := Receipt{Grade: "S", Empirical: true, LockedSplit: false, Expired: false,
//	     Revoked: false, Availability: true}
//
// All fields are exported so callers can build test fixtures.
// The struct stays lightweight to support deterministic evaluation without
// any runtime side‑effects.
// Note: the Empirical flag is used only to distinguish S‑real from S‑fixture.
// The lock and rights flags implement the hard blocks described in the
// specification.
// Importantly, this code does not touch the filesystem, clock or external
// services, making it suitable for the offline contract required by the
// task.
type KILDNEDN06Receipt struct {
	Grade        string
	Empirical    bool
	LockedSplit  bool
	Expired      bool
	Revoked      bool
	Availability bool
}

// AdmissionResult is the outcome of evaluating a Receipt.
// Allowed indicates whether the sample may be used for the requested task.
// Reason provides a concise explanation for the decision.
// The struct is deliberately simple and comparable.
// Example: result := AdmitGrade(r); if result.Allowed { /* proceed */ }
// The received grade may be an undefined letter; in that case the result
// contains the reason "unknown grade".
// The function is deterministic: the same Receipt always yields the same
// AdmissionResult.
type KILDNEDN06AdmissionResult struct {
	Allowed bool
	Reason  string
}

// AdmitGrade evaluates the given Receipt according to the rules of the
// "Single‑Use Registration & Versioning" admission contract.
// The function implements: S and A are allowed when not expired, revoked or
// locked; B, C, D are rejected; unknown grades are rejected. Empirical flag
// only distinguishes S‑real from S‑fixture but both are permitted.
func KILDNEDN06AdmitGrade(r KILDNEDN06Receipt) KILDNEDN06AdmissionResult {
	// First, hard block conditions – rights may be expired or revoked.
	if r.Expired {
		return KILDNEDN06AdmissionResult{Allowed: false, Reason: "rights expired"}
	}
	if r.Revoked {
		return KILDNEDN06AdmissionResult{Allowed: false, Reason: "grade revoked"}
	}

	// Normalize grade to upper case to avoid case sensitivity issues.
	grade := strings.ToUpper(r.Grade)

	switch grade {
	case "S":
		if r.LockedSplit {
			return KILDNEDN06AdmissionResult{Allowed: false, Reason: "locked split"}
		}
		if !r.Availability {
			return KILDNEDN06AdmissionResult{Allowed: false, Reason: "data unavailable"}
		}
		return KILDNEDN06AdmissionResult{Allowed: true, Reason: "S grade eligible"}
	case "A":
		if r.LockedSplit {
			return KILDNEDN06AdmissionResult{Allowed: false, Reason: "locked split"}
		}
		if !r.Availability {
			return KILDNEDN06AdmissionResult{Allowed: false, Reason: "data unavailable"}
		}
		return KILDNEDN06AdmissionResult{Allowed: true, Reason: "A grade eligible"}
	case "B":
		return KILDNEDN06AdmissionResult{Allowed: false, Reason: "B research only"}
	case "C":
		return KILDNEDN06AdmissionResult{Allowed: false, Reason: "C processing only"}
	case "D":
		return KILDNEDN06AdmissionResult{Allowed: false, Reason: "D isolated no training"}
	default:
		return KILDNEDN06AdmissionResult{Allowed: false, Reason: "unknown grade"}
	}
}

// IsEligible is a convenience wrapper that returns only the boolean outcome
// of AdmitGrade.
func KILDNEDN06IsEligible(r KILDNEDN06Receipt) bool {
	return KILDNEDN06AdmitGrade(r).Allowed
}
