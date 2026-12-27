package historical

import (
	"errors"
	"strings"
)

// KILDA22Status represents the state of a claim in the evidence graph.
// Each value is immutable once the claim is created; to change a claim’s
// status a new KILDA22Claim instance is produced.
//
// The ordering of the constants is not significant but convenient for
// comparison and serialization.
//
// KILDA22 status names stem from the task id to keep the API separate from
// unrelated status enumerations.

type KILDA22Status int

const (
	KILDA22StatusProposed     KILDA22Status = iota // a new claim has been preregistered but not evaluated
	KILDA22StatusSupported                         // evidence supports the claim
	KILDA22StatusRefuted                           // evidence refutes the claim
	KILDA22StatusInconclusive                      // evidence is insufficient to decide
	KILDA22StatusSuperseded                        // the claim has been replaced by a newer version
)

func (s KILDA22Status) String() string {
	switch s {
	case KILDA22StatusProposed:
		return "proposed"
	case KILDA22StatusSupported:
		return "supported"
	case KILDA22StatusRefuted:
		return "refuted"
	case KILDA22StatusInconclusive:
		return "inconclusive"
	case KILDA22StatusSuperseded:
		return "superseded"
	default:
		return "unknown"
	}
}

// KILDA22Claim is a minimal, immutable data structure that models a mechanism
// claim and its evidence.
//
// The struct contains no private fields to keep the type serializable and
// easy to copy.
//
// Fields that derive from other claims (e.g., ParentID) are retained for
// ancestry tracking.
//
// All mutating operations produce a new KILDA22Claim instance and leave the
// original untouched.

type KILDA22Claim struct {
	ID            string
	Description   string
	Scope         string
	Horizon       string
	Regime        string
	PreregID      string
	EvidenceIDs   []string
	KILDA22Status KILDA22Status
	ParentID      string
}

// KILDA22NewClaim creates a new immutable KILDA22Claim instance.
// Duplicate evidence IDs or invalid status values cause an error.
func KILDA22NewClaim(id string, description string, scope string, horizon string, regime string, preregID string, evidenceIDs []string, status KILDA22Status) (*KILDA22Claim, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("claim ID cannot be empty")
	}
	if status < KILDA22StatusProposed || status > KILDA22StatusSuperseded {
		return nil, errors.New("invalid status")
	}
	seen := map[string]bool{}
	for _, e := range evidenceIDs {
		if seen[e] {
			return nil, errors.New("duplicate evidence ID")
		}
		seen[e] = true
	}
	c := &KILDA22Claim{
		ID:            id,
		Description:   description,
		Scope:         scope,
		Horizon:       horizon,
		Regime:        regime,
		PreregID:      preregID,
		EvidenceIDs:   append([]string{}, evidenceIDs...),
		KILDA22Status: status,
	}
	return c, nil
}

// KILDA22AddEvidence returns a new KILDA22Claim instance with the supplied evidence
// attached. Duplicate evidence IDs are rejected.
func (c *KILDA22Claim) KILDA22AddEvidence(evid string) (*KILDA22Claim, error) {
	if strings.TrimSpace(evid) == "" {
		return nil, errors.New("evidence ID cannot be empty")
	}
	for _, e := range c.EvidenceIDs {
		if e == evid {
			return nil, errors.New("duplicate evidence ID")
		}
	}
	newC := *c
	newC.EvidenceIDs = append([]string{}, c.EvidenceIDs...)
	newC.EvidenceIDs = append(newC.EvidenceIDs, evid)
	return &newC, nil
}

// KILDA22SetStatus returns a new KILDA22Claim instance with the status updated.
func (c *KILDA22Claim) KILDA22SetStatus(status KILDA22Status) (*KILDA22Claim, error) {
	if status < KILDA22StatusProposed || status > KILDA22StatusSuperseded {
		return nil, errors.New("invalid status")
	}
	newC := *c
	newC.KILDA22Status = status
	return &newC, nil
}

// KILDA22ClaimEvolutionGraph maintains a map of claim ID to KILDA22Claim.
// All operations are focused on the map; the Claims themselves remain immutable.

type KILDA22ClaimEvolutionGraph struct {
	claims map[string]*KILDA22Claim
}

// KILDA22NewGraph creates an empty graph.
func KILDA22NewGraph() *KILDA22ClaimEvolutionGraph {
	return &KILDA22ClaimEvolutionGraph{claims: make(map[string]*KILDA22Claim)}
}

// KILDA22AddClaim inserts a claim into the graph. An error is produced if
// a claim with the same ID already exists.
func (g *KILDA22ClaimEvolutionGraph) KILDA22AddClaim(c *KILDA22Claim) error {
	if _, exists := g.claims[c.ID]; exists {
		return errors.New("claim ID already exists")
	}
	g.claims[c.ID] = c
	return nil
}

// KILDA22GetClaim retrieves a claim by ID. The returned value may be nil if
// the claim is not present.
func (g *KILDA22ClaimEvolutionGraph) KILDA22GetClaim(id string) (*KILDA22Claim, bool) {
	c, ok := g.claims[id]
	return c, ok
}

// KILDA22UpdateClaimStatus updates the status of an existing claim using
// a new immutable instance. The graph’s map entry is replaced.
func (g *KILDA22ClaimEvolutionGraph) KILDA22UpdateClaimStatus(id string, newStatus KILDA22Status) error {
	c, ok := g.claims[id]
	if !ok {
		return errors.New("claim not found")
	}
	updated, err := c.KILDA22SetStatus(newStatus)
	if err != nil {
		return err
	}
	g.claims[id] = updated
	return nil
}

// KILDA22RegisterHypothesis creates a new claim that represents the
// prerequisite registration of a hypothesis. It returns a KILDA22Claim with status
// KILDA22StatusProposed.
func KILDA22RegisterHypothesis(id string, preregID string) (*KILDA22Claim, error) {
	return KILDA22NewClaim(id, "hypothesis", "", "", "", preregID, nil, KILDA22StatusProposed)
}

// KILDA22TransformClaim creates a new immutable KILDA22Claim that derives from an
// existing claim. The ParentID field links the ancestry.
func KILDA22TransformClaim(prevID string, newID string, newStatus KILDA22Status, evidenceIDs []string) (*KILDA22Claim, error) {
	// The parent claim’s presence is not verified here; the caller may choose
	// to validate against a graph if required.
	c, err := KILDA22NewClaim(newID, "transformed", "", "", "", "", evidenceIDs, newStatus)
	if err != nil {
		return nil, err
	}
	c.ParentID = prevID
	return c, nil
}
