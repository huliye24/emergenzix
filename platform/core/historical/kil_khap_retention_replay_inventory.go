package historical

// KILKHAPKH02Policy represents the preservation policy for a research episode.
// RetentionHorizon defines how long data should be retained and must be > 0.
// SourcePermissions indicates allowed source identifiers for data.
// LegalHoldFlag enforces a legal hold requirement for the episode.
// DependencyIDs lists unique identifiers of required supporting resources.
type KILKHAPKH02Policy struct {
	RetentionHorizon  int
	SourcePermissions map[string]bool
	LegalHoldFlag     bool
	DependencyIDs     []string
}

// KILKHAPKH02DetermineEligibility determines whether a given policy warrants preservation.
// It returns true if the policy is valid and all dependencies are satisfied;
// otherwise it returns false along with a slice of identifiers that caused
// the eligibility check to fail. The function performs bounded allocations
// and finite arithmetic checks to keep the decision deterministic.
func KILKHAPKH02DetermineEligibility(policy KILKHAPKH02Policy) (bool, []string) {
	missing := make([]string, 0, len(policy.DependencyIDs)+1)

	// Validate each dependency ID.
	for _, id := range policy.DependencyIDs {
		if id == "" {
			missing = append(missing, "<empty-id>")
			continue
		}
		if policy.SourcePermissions != nil {
			if _, ok := policy.SourcePermissions[id]; !ok {
				missing = append(missing, id)
			}
		}
	}

	// Validate retention horizon.
	if policy.RetentionHorizon <= 0 {
		missing = append(missing, "<invalid-horizon>")
	}

	// Legal hold does not invalidate eligibility – it merely requires
	// that the episode be retained if all other criteria pass.
	return len(missing) == 0, missing
}
