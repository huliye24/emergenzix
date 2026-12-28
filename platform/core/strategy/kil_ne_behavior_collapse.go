package strategy

import "errors"

const (
	KILNE12StatusOK       = "OK"
	KILNE12StatusCollapse = "COLLAPSE"
	KILNE12StatusUnknown  = "UNKNOWN"
)

type KILNE12Candidate struct {
	ID                string
	Generation        int
	GenomeHash        string
	BehaviorSignature string
	DescriptorSchema  string
	BehaviorFixture   string
	Observations      int
	EvidenceKnown     bool
}

type KILNE12Thresholds struct {
	CollapseConcentration float64
	MinCandidates         int
}

type KILNE12Group struct {
	Signature string
	IDs       []string
}

type KILNE12Result struct {
	Status             string
	DistinctSignatures int
	CloneGroups        int
	Missing            int
	Concentration      float64
	Collapsed          bool
	Groups             []KILNE12Group
}

// KILNE12Audit compares a complete preregistered candidate set using actual
// frozen behavioral signatures, not genome hashes alone.
func KILNE12Audit(candidates []KILNE12Candidate, th KILNE12Thresholds) (KILNE12Result, error) {
	out := KILNE12Result{Status: KILNE12StatusUnknown}
	if len(candidates) == 0 || len(candidates) > 100000 || th.CollapseConcentration <= 0 || th.CollapseConcentration > 1 || th.MinCandidates <= 0 {
		return out, errors.New("invalid bounds or thresholds")
	}
	if len(candidates) < th.MinCandidates {
		out.Missing = th.MinCandidates - len(candidates)
		return out, nil
	}
	ids := make(map[string]bool, len(candidates))
	schema, fixture := "", ""
	bySig := map[string][]string{}
	known := 0
	for _, c := range candidates {
		if c.ID == "" || c.Generation < 0 || c.GenomeHash == "" || c.DescriptorSchema == "" || c.BehaviorFixture == "" ||
			c.Observations < 0 || ids[c.ID] {
			return out, errors.New("invalid candidate identity, schema or counts")
		}
		ids[c.ID] = true
		if schema == "" {
			schema, fixture = c.DescriptorSchema, c.BehaviorFixture
		}
		if c.DescriptorSchema != schema || c.BehaviorFixture != fixture {
			return out, errors.New("scope drift across candidates")
		}
		if !c.EvidenceKnown || c.Observations == 0 || c.BehaviorSignature == "" {
			out.Missing++
			continue
		}
		known++
		bySig[c.BehaviorSignature] = append(bySig[c.BehaviorSignature], c.ID)
	}
	if out.Missing > 0 {
		return out, nil
	}
	out.DistinctSignatures = len(bySig)
	out.CloneGroups = 0
	maxGroup := 0
	for sig, list := range bySig {
		if len(list) > 1 {
			out.CloneGroups++
		}
		if len(list) > maxGroup {
			maxGroup = len(list)
		}
		// deterministic ordering of ids
		for i := 1; i < len(list); i++ {
			for j := i; j > 0 && list[j] < list[j-1]; j-- {
				list[j], list[j-1] = list[j-1], list[j]
			}
		}
		out.Groups = append(out.Groups, KILNE12Group{Signature: sig, IDs: list})
	}
	for i := 1; i < len(out.Groups); i++ {
		for j := i; j > 0 && out.Groups[j].Signature < out.Groups[j-1].Signature; j-- {
			out.Groups[j], out.Groups[j-1] = out.Groups[j-1], out.Groups[j]
		}
	}
	out.Concentration = float64(maxGroup) / float64(known)
	out.Collapsed = out.Concentration >= th.CollapseConcentration
	out.Status = KILNE12StatusOK
	if out.Collapsed {
		out.Status = KILNE12StatusCollapse
	}
	return out, nil
}
