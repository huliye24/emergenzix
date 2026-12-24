package historical

import (
	"fmt"
	"math"
	"sort"
)

// MatchupEvidence represents a matched pair entry between two participants in a frozen matchup contract.
// All textual identifiers are case sensitive. The Metric must be antisymmetric across the pair.
// It is assumed that when an evidence entry is logged, its partner should also be logged with
// the same contract metadata and the Metric value inverted.
// The Orientation field can be used by callers to indicate which side the record represents
// relative to the other side. ReciprocalMatchups requires opposite orientations.
//
// Example: a matchup between ArmA and ArmB may have a record
//
//	LeftID: "ArmA", RightID: "ArmB", LeftVersion: "v1", RightVersion: "v1", Metric: 10,
//
// and its counterpart would have
//
//	LeftID: "ArmB", RightID: "ArmA", LeftVersion: "v1", RightVersion: "v1", Metric: -10.
//
// Other fields describe immutable metadata used to qualify a reciprocal match.
type MatchupEvidence struct {
	MatchupID    string
	LeftID       string
	RightID      string
	LeftVersion  string
	RightVersion string
	World        string
	Seed         string
	Cost         string
	Contract     string
	Calendar     string
	Orientation  string
	Metric       float64
}

// auditReciprocalKeys performs a consistency check on a slice of evidence records. It validates that
// every record has a reciprocal partner with all matching non‑symbolic fields and that
// the Metric values are antisymmetric within the provided tolerance.
//
// If the audit passes, nil is returned. If any issue is found, the first will be turned
// into an error containing a human readable description.
func auditReciprocalKeys(evidence []MatchupEvidence, tolerance float64) error {
	// Map key -> index.
	type key struct {
		MatchupID    string
		LeftID       string
		RightID      string
		LeftVersion  string
		RightVersion string
		World        string
		Seed         string
		Cost         string
		Contract     string
		Calendar     string
	}
	m := make(map[key]int)
	for i, e := range evidence {
		k := key{e.MatchupID, e.LeftID, e.RightID, e.LeftVersion, e.RightVersion, e.World, e.Seed, e.Cost, e.Contract, e.Calendar}
		if _, ok := m[k]; ok {
			return fmt.Errorf("duplicate evidence for key %v at index %d", k, i)
		}
		m[k] = i
	}

	seen := make(map[int]struct{})
	for i, e := range evidence {
		ck := key{e.MatchupID, e.RightID, e.LeftID, e.RightVersion, e.LeftVersion, e.World, e.Seed, e.Cost, e.Contract, e.Calendar}
		j, ok := m[ck]
		if !ok {
			return fmt.Errorf("missing reciprocal entry for evidence at index %d: %+v", i, e)
		}
		if i == j {
			return fmt.Errorf("evidence at index %d maps to itself", i)
		}
		if _, ok := seen[i]; ok {
			continue
		}
		seen[i] = struct{}{}
		seen[j] = struct{}{}

		if math.IsNaN(e.Metric) || math.IsNaN(evidence[j].Metric) {
			return fmt.Errorf("NaN metric detected at indices %d or %d", i, j)
		}
		if math.IsInf(e.Metric, 0) || math.IsInf(evidence[j].Metric, 0) {
			return fmt.Errorf("infinite metric detected at indices %d or %d", i, j)
		}
		residual := e.Metric + evidence[j].Metric
		if math.Abs(residual) >= tolerance {
			return fmt.Errorf("metric antisymmetry residual %g exceeds tolerance %g for indices %d and %d", residual, tolerance, i, j)
		}
	}
	return nil
}

type ReciprocalArm struct {
	ID string
	MatchupEvidence
}
type ReciprocalAudit struct {
	Complete, Missing, Duplicate, Mismatched, Conflict []string
	Residual                                           map[string]float64
}

// ReciprocalMatchups groups by frozen matchup ID. Each matchup requires
// distinct arm IDs, opposite LR/RL orientations and antisymmetric values.
func ReciprocalMatchups(a []ReciprocalArm, antisymmetric bool, tol float64) (ReciprocalAudit, error) {
	bad := fmt.Errorf("invalid reciprocal evidence")
	if !antisymmetric || len(a) == 0 || len(a) > 100000 || tol < 0 || math.IsInf(tol, 0) || math.IsNaN(tol) {
		return ReciprocalAudit{}, bad
	}
	m := map[string][]MatchupEvidence{}
	arms := map[string]int{}
	dup := map[string]bool{}
	ids := []string{}
	for _, x := range a {
		if x.ID == "" || x.MatchupID == "" || x.LeftID == "" || x.RightID == "" || x.LeftID == x.RightID || x.LeftVersion == "" || x.RightVersion == "" || x.World == "" || x.Contract == "" || x.Seed == "" || x.Calendar == "" || x.Cost == "" || x.Orientation != "LR" && x.Orientation != "RL" || math.IsNaN(x.Metric) || math.IsInf(x.Metric, 0) {
			return ReciprocalAudit{}, bad
		}
		arms[x.ID]++
		if m[x.MatchupID] == nil {
			ids = append(ids, x.MatchupID)
		}
		m[x.MatchupID] = append(m[x.MatchupID], x.MatchupEvidence)
	}
	for _, x := range a {
		if arms[x.ID] > 1 {
			dup[x.MatchupID] = true
		}
	}
	sort.Strings(ids)
	r := ReciprocalAudit{Residual: map[string]float64{}}
	for _, id := range ids {
		p := m[id]
		switch {
		case dup[id] || len(p) > 2 || len(p) == 2 && p[0].Orientation == p[1].Orientation:
			r.Duplicate = append(r.Duplicate, id)
		case len(p) == 1:
			r.Missing = append(r.Missing, id)
		case math.IsInf(p[0].Metric+p[1].Metric, 0):
			return ReciprocalAudit{}, bad
		case auditReciprocalKeys(p, math.MaxFloat64) != nil:
			r.Mismatched = append(r.Mismatched, id)
		default:
			d := p[0].Metric + p[1].Metric
			if math.IsInf(d, 0) {
				return ReciprocalAudit{}, bad
			}
			r.Residual[id] = d
			if math.Abs(d) > tol {
				r.Conflict = append(r.Conflict, id)
			} else {
				r.Complete = append(r.Complete, id)
			}
		}
	}
	return r, nil
}
