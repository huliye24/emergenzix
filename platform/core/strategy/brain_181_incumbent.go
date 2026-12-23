package strategy

// Brain181C1 contains the logic to decide whether to keep the incumbent
// strategy or switch to a new candidate based on scoring and qualification.
// It follows the rules of T181.1: unless the candidate is at least 3
// points better and both are qualified, the incumbent should stay.
// An incumbent that is not qualified cannot be kept by inertia.

type Brain181C1 struct{}

// CandidateRecord holds a strategy's evaluation score and a flag indicating
// whether it is currently qualified to be considered.
type CandidateRecord struct {
	Score     int
	Qualified bool
}

// Brain181C1 evaluates incumbent vs candidate. It returns true if the
// candidate should be used, false to keep the incumbent.
func (b *Brain181C1) Decide(incumbent, candidate CandidateRecord) bool {
	// Cannot keep an unqualified incumbent.
	if !incumbent.Qualified {
		return candidate.Qualified
	}
	// Only consider a qualified candidate.
	if !candidate.Qualified {
		return false
	}
	// Candidate must beat incumbent by at least 3 points.
	if candidate.Score-incumbent.Score >= 3 {
		return true
	}
	return false
}
