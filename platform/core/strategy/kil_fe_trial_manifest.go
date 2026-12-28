package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"sort"
)

const (
	KILFE08Train       = "TRAIN"
	KILFE08Development = "DEVELOPMENT"
	KILFE08Sealed      = "SEALED"
	KILFE08MaxAttempts = 10000
	KILFE08Evaluated   = "EVALUATED"
	KILFE08Rejected    = "REJECTED"
	KILFE08Missing     = "MISSING"
)

// KILFE08Partition is a half-open interval of UTC decision seconds with
// content hash of that exact frozen slice (not the common source file hash).
type KILFE08Partition struct {
	Role             string
	StartUTC, EndUTC int64
	ContentSHA       string
}
type KILFE08Manifest struct {
	ExpressionSHA, SourceManifestSHA                   string
	FeatureVersion, CostEvaluatorVersion, ComparatorID string
	Partitions                                         []KILFE08Partition
	SearchRoles                                        []string
	// Caller-declared freeze must precede all evaluation/rejection events.
	// Last search-label and receipt availability allowed, never in sealed.
	FrozenAtUTC, DecisionCutoffUTC      int64
	LabelHorizonSeconds, EmbargoSeconds int64
	Seed                                int64
	TrialBudget                         int
}
type KILFE08FrozenManifest struct {
	ID        string
	Canonical KILFE08Manifest
}

// KILFE08PartitionRef identifies the actual declared search slice consumed by
// an attempt; it binds both role and exact content SHA.
type KILFE08PartitionRef struct {
	Role, ContentSHA string
}
type KILFE08Outcome struct {
	ManifestID                string
	Attempt                   int // predeclared 1..TrialBudget
	State                     string
	HasScore                  bool
	Score                     float64
	EvidenceSHA               string
	EvalAtUTC, AvailableAtUTC int64
	UsedPartitions            []KILFE08PartitionRef
	// Only an explicit, unscored pre-data rejection can have no partition use.
	NoPartitionUsed bool
}
type KILFE08OutcomeCensus struct {
	ManifestID, Status                                     string
	Expected, Evaluated, Rejected, Missing, NegativeScores int
	Records                                                []KILFE08Outcome // canonical attempt order; rejected/negative retained
}

func KILFE08validSHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	nonzero := false
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
		nonzero = nonzero || c != '0'
	}
	return nonzero
}
func KILFE08validIdentity(s string) bool {
	if len(s) == 0 || len(s) > 256 {
		return false
	}
	for _, c := range s {
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '.' || c == '-' || c == '_' || c == ':' || c == '/') {
			return false
		}
	}
	return true
}
func KILFE08roleIndex(s string) int {
	switch s {
	case KILFE08Train:
		return 0
	case KILFE08Development:
		return 1
	case KILFE08Sealed:
		return 2
	}
	return -1
}

// Last possible label end is EndUTC-1+horizon, from integer seconds and
// half-open decision spans. It must precede next.Start after embargo.
func KILFE08lastLabel(p KILFE08Partition, horizon int64) (int64, bool) {
	last := p.EndUTC - 1
	if last > math.MaxInt64-horizon {
		return 0, false
	}
	return last + horizon, true
}

// KILFE08Freeze is a pure, content-addressed declaration, not a mutable trial
// ledger or an observation-level split firewall. It binds declared slices and
// provenance; supplied hashes are identities, not verification of actual data.
// Actual data/label availability and sealed nonuse require independent evidence.
func KILFE08Freeze(m KILFE08Manifest) (KILFE08FrozenManifest, error) {
	bad := func(s string) (KILFE08FrozenManifest, error) { return KILFE08FrozenManifest{}, errors.New(s) }
	if !KILFE08validSHA(m.ExpressionSHA) || !KILFE08validSHA(m.SourceManifestSHA) ||
		!KILFE08validIdentity(m.FeatureVersion) || !KILFE08validIdentity(m.CostEvaluatorVersion) || !KILFE08validIdentity(m.ComparatorID) {
		return bad("missing or invalid provenance")
	}
	if len(m.Partitions) != 3 || len(m.SearchRoles) == 0 || len(m.SearchRoles) > 2 ||
		m.FrozenAtUTC <= 0 || m.DecisionCutoffUTC <= m.FrozenAtUTC || m.LabelHorizonSeconds <= 0 || m.EmbargoSeconds < 0 || m.Seed < 0 ||
		m.TrialBudget <= 0 || m.TrialBudget > KILFE08MaxAttempts {
		return bad("invalid contract dimensions, times or budget")
	}
	// Fixed sizes checked before copying. Canonicalize by role, not input order.
	var canonical [3]KILFE08Partition
	var seen [3]bool
	hashes := make(map[string]bool, 3)
	var ends [3]int64
	for _, p := range m.Partitions {
		idx := KILFE08roleIndex(p.Role)
		if idx < 0 || seen[idx] || !KILFE08validSHA(p.ContentSHA) || hashes[p.ContentSHA] ||
			p.StartUTC <= 0 || p.EndUTC <= p.StartUTC {
			return bad("invalid or reused partition")
		}
		end, ok := KILFE08lastLabel(p, m.LabelHorizonSeconds)
		if !ok || end > math.MaxInt64-m.EmbargoSeconds {
			return bad("label/embargo overflow")
		}
		seen[idx], hashes[p.ContentSHA] = true, true
		canonical[idx], ends[idx] = p, end
	}
	for i := 0; i < 2; i++ {
		if ends[i]+m.EmbargoSeconds >= canonical[i+1].StartUTC {
			return bad("label horizon or embargo overlaps next partition")
		}
	}
	if m.DecisionCutoffUTC < ends[1] || m.DecisionCutoffUTC >= canonical[2].StartUTC {
		return bad("search cutoff outside development label readiness / before sealed")
	}
	var search [2]bool
	for _, s := range m.SearchRoles {
		idx := KILFE08roleIndex(s)
		if idx < 0 || idx >= 2 || search[idx] {
			return bad("sealed/invalid/repeated search role")
		}
		search[idx] = true
	}
	if !search[0] {
		return bad("train search role required")
	}
	m.Partitions = append([]KILFE08Partition(nil), canonical[:]...)
	m.SearchRoles = make([]string, 0, 2)
	for i, use := range search {
		if use {
			m.SearchRoles = append(m.SearchRoles, canonical[i].Role)
		}
	}
	payload, err := json.Marshal(struct {
		Schema   string
		Manifest KILFE08Manifest
	}{"KIL-FE08/v1", m})
	if err != nil {
		return bad("cannot encode manifest")
	}
	h := sha256.Sum256(payload)
	return KILFE08FrozenManifest{ID: hex.EncodeToString(h[:]), Canonical: m}, nil
}

// KILFE08AuditOutcomes binds supplied attempt receipts to a frozen manifest
// without updating its identity, allocating attempts, searching or selecting.
// Explicit missing records and unobserved budget slots remain UNKNOWN.
// Caller-declared freeze/evaluation/availability times and exact role/slice
// identities must agree; they cannot certify actual chronology or data use.
// Each evidence digest binds one attempt, not a shared reusable receipt.
func KILFE08AuditOutcomes(frozen KILFE08FrozenManifest, records []KILFE08Outcome) (KILFE08OutcomeCensus, error) {
	bad := func(s string) (KILFE08OutcomeCensus, error) { return KILFE08OutcomeCensus{}, errors.New(s) }
	check, err := KILFE08Freeze(frozen.Canonical)
	if err != nil || check.ID != frozen.ID {
		return bad("manifest identity conflict")
	}
	budget := check.Canonical.TrialBudget
	if len(records) > budget {
		return bad("attempt budget exceeded")
	}
	out := KILFE08OutcomeCensus{ManifestID: check.ID, Expected: budget, Missing: budget - len(records)}
	seen := make(map[int]bool, len(records))
	seenEvidence := make(map[string]bool, len(records))
	var allowedRoles [2]bool
	for _, role := range check.Canonical.SearchRoles {
		allowedRoles[KILFE08roleIndex(role)] = true
	}
	out.Records = make([]KILFE08Outcome, 0, len(records))
	for _, r := range records {
		if r.ManifestID != check.ID || r.Attempt <= 0 || r.Attempt > budget || seen[r.Attempt] {
			return bad("invalid or duplicate attempt binding")
		}
		seen[r.Attempt] = true
		if r.HasScore {
			if math.IsNaN(r.Score) || math.IsInf(r.Score, 0) {
				return bad("nonfinite score")
			}
			if r.Score < 0 {
				out.NegativeScores++
			}
		} else if r.Score != 0 {
			return bad("unmarked score")
		}
		switch r.State {
		case KILFE08Evaluated:
			if !r.HasScore {
				return bad("evaluated outcome lacks score")
			}
			out.Evaluated++
		case KILFE08Rejected:
			out.Rejected++
		case KILFE08Missing:
			if r.HasScore || r.EvidenceSHA != "" || r.EvalAtUTC != 0 || r.AvailableAtUTC != 0 || len(r.UsedPartitions) != 0 || r.NoPartitionUsed {
				return bad("missing outcome has conflicting evidence")
			}
			out.Missing++
		default:
			return bad("unknown outcome state")
		}
		if r.State != KILFE08Missing {
			// Declared clocks only: require strict freeze-before-event and
			// availability by the frozen search cutoff, never in sealed.
			if r.EvalAtUTC <= check.Canonical.FrozenAtUTC || r.AvailableAtUTC < r.EvalAtUTC || r.AvailableAtUTC > check.Canonical.DecisionCutoffUTC {
				return bad("receipt not frozen before evaluation or not available at cutoff")
			}
			if !KILFE08validSHA(r.EvidenceSHA) || seenEvidence[r.EvidenceSHA] {
				return bad("missing or reused attempt evidence digest")
			}
			seenEvidence[r.EvidenceSHA] = true
			if r.NoPartitionUsed {
				if r.State != KILFE08Rejected || r.HasScore || len(r.UsedPartitions) != 0 {
					return bad("conflicting no-partition rejection")
				}
			} else {
				if len(r.UsedPartitions) == 0 || len(r.UsedPartitions) > 2 {
					return bad("missing or excessive search partition binding")
				}
				var used [2]bool
				var refs [2]KILFE08PartitionRef
				for _, ref := range r.UsedPartitions {
					idx := KILFE08roleIndex(ref.Role)
					if idx < 0 || idx >= 2 || !allowedRoles[idx] || used[idx] {
						return bad("sealed, unplanned or duplicate receipt role")
					}
					p := check.Canonical.Partitions[idx]
					if ref.ContentSHA != p.ContentSHA {
						return bad("receipt partition identity mismatch")
					}
					last, ok := KILFE08lastLabel(p, check.Canonical.LabelHorizonSeconds)
					if !ok || r.EvalAtUTC < last {
						return bad("evaluation before declared labels available")
					}
					used[idx], refs[idx] = true, ref
				}
				r.UsedPartitions = make([]KILFE08PartitionRef, 0, len(r.UsedPartitions))
				for i, yes := range used {
					if yes {
						r.UsedPartitions = append(r.UsedPartitions, refs[i])
					}
				}
			}
		}
		if len(r.UsedPartitions) == 0 {
			r.UsedPartitions = nil
		}
		out.Records = append(out.Records, r)
	}
	sort.Slice(out.Records, func(i, j int) bool { return out.Records[i].Attempt < out.Records[j].Attempt })
	out.Status = "COMPLETE_CENSUS_NOT_ACCEPTANCE"
	if out.Missing > 0 {
		out.Status = "UNKNOWN"
	}
	return out, nil
}
