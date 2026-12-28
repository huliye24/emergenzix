package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strings"
)

const KILFE07MaxCandidates = 128

// Minimum matched Pearson support policy: fewer than three paired samples
// cannot establish redundancy (even a pair with two points is degenerate).
const KILFE07MinMatchedSupport = 3
const KILFE07MaxPairs = KILFE07MaxCandidates * (KILFE07MaxCandidates - 1) / 2

type KILFE07Plan struct {
	Scope, DatasetVersion, RankingSHA, MeasureSHA, SimilarityKind string
	FrozenAt, Cutoff                                              int64
	AbsThreshold                                                  float64
	MinCoverageBP, MaxSelected                                    int
}
type KILFE07Candidate struct {
	FactorSHA, Regime, Family, EvidenceSHA, Revision, RankingSHA string
	Rank                                                         int
	AvailableAt                                                  int64
	Eligible, CoverageKnown                                      bool
	Expected, Observed                                           int
}
type KILFE07Comparison struct {
	A, B, Regime, MeasureSHA, EvidenceSHA string
	AvailableAt                           int64
	Known                                 bool
	Expected, Observed                    int
	Similarity                            float64
}
type KILFE07Rejection struct{ FactorSHA, OtherSHA, Reason string }
type KILFE07Snapshot struct {
	MinimumMatchedSupport                                                   int
	Plan                                                                    KILFE07Plan
	Status                                                                  string
	CandidateCount, EligibleCount, RequiredPairs, KnownPairs, SelectedCount int
	Selected                                                                []KILFE07Candidate
	Rejections                                                              []KILFE07Rejection
	SnapshotSHA                                                             string
	ActualVerified                                                          bool
}
type KILFE07Archive struct{ snapshot KILFE07Snapshot }

func (a *KILFE07Archive) KILFE07Snapshot() KILFE07Snapshot {
	if a == nil {
		return KILFE07Snapshot{}
	}
	s := a.snapshot
	s.Selected = append([]KILFE07Candidate(nil), s.Selected...)
	s.Rejections = append([]KILFE07Rejection(nil), s.Rejections...)
	return s
}
func kilFE07ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func kilFE07SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, x := range []byte(s) {
		if !(x >= '0' && x <= '9' || x >= 'a' && x <= 'f') {
			return false
		}
	}
	return true
}
func kilFE07Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func kilFE07Coverage(e, o, min int) bool {
	return e > 0 && e <= 1000000 && o >= 0 && o <= e && int64(o)*10000 >= int64(e)*int64(min)
}
func kilFE07Pair(a, b string) [2]string {
	if b < a {
		return [2]string{b, a}
	}
	return [2]string{a, b}
}
func kilFE07Digest(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// KILFE07BuildArchive creates one immutable deterministic synthetic archive
// from a complete frozen candidate cohort. Redundancy is abs(signed Pearson)
// within the SAME regime, across families; no cross-regime similarity is
// inferred. Caller evidence and ranking hashes are assertions, not verification.
// Missing pair evidence blocks the whole archive, never counts as zero.
func KILFE07BuildArchive(p KILFE07Plan, candidates []KILFE07Candidate, comparisons []KILFE07Comparison) (*KILFE07Archive, error) {
	bad := func() (*KILFE07Archive, error) { return nil, errors.New("invalid KILFE07 frozen archive evidence") }
	if p.Scope != "SYNTHETIC_OFFLINE" || !kilFE07ID(p.DatasetVersion) || !kilFE07SHA(p.RankingSHA) || !kilFE07SHA(p.MeasureSHA) || p.SimilarityKind != "SIGNED_PEARSON_ABSOLUTE_REDUNDANCY" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || !kilFE07Finite(p.AbsThreshold) || p.AbsThreshold <= 0 || p.AbsThreshold > 1 || p.MinCoverageBP <= 0 || p.MinCoverageBP > 10000 || p.MaxSelected <= 0 || p.MaxSelected > KILFE07MaxCandidates || len(candidates) == 0 || len(candidates) > KILFE07MaxCandidates || len(comparisons) > KILFE07MaxPairs {
		return bad()
	}
	cs := append([]KILFE07Candidate(nil), candidates...)
	ps := append([]KILFE07Comparison(nil), comparisons...)
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].Rank != cs[j].Rank {
			return cs[i].Rank < cs[j].Rank
		}
		return cs[i].FactorSHA < cs[j].FactorSHA
	})
	s := KILFE07Snapshot{Plan: p, MinimumMatchedSupport: KILFE07MinMatchedSupport, Status: "SYNTHETIC_SELECTION", CandidateCount: len(cs)}
	by := map[string]KILFE07Candidate{}
	eligible := map[string]bool{}
	evidence := map[string]bool{}
	reject := func(a, b, reason string) { s.Rejections = append(s.Rejections, KILFE07Rejection{a, b, reason}) }
	for _, c := range cs {
		if !kilFE07SHA(c.FactorSHA) || !kilFE07ID(c.Regime) || !kilFE07ID(c.Family) || !kilFE07SHA(c.EvidenceSHA) || !kilFE07ID(c.Revision) || c.RankingSHA != p.RankingSHA || c.Rank < 0 || c.AvailableAt <= 0 || c.Expected < 0 || c.Expected > 1000000 || c.Observed < 0 || c.Observed > c.Expected || (!c.CoverageKnown && (c.Expected != 0 || c.Observed != 0)) {
			return bad()
		}
		if _, ok := by[c.FactorSHA]; ok || evidence[c.EvidenceSHA] {
			return bad()
		}
		by[c.FactorSHA] = c
		evidence[c.EvidenceSHA] = true
		switch {
		case c.AvailableAt > p.Cutoff:
			reject(c.FactorSHA, "", "UNKNOWN_LATE_EVIDENCE")
		case !c.CoverageKnown:
			reject(c.FactorSHA, "", "UNKNOWN_COVERAGE")
		case !kilFE07Coverage(c.Expected, c.Observed, p.MinCoverageBP):
			reject(c.FactorSHA, "", "INSUFFICIENT_COVERAGE")
		case !c.Eligible:
			reject(c.FactorSHA, "", "CALLER_INELIGIBLE")
		default:
			eligible[c.FactorSHA] = true
			s.EligibleCount++
		}
	}
	// Canonicalize pair order without mutating inputs.
	for i := range ps {
		k := kilFE07Pair(ps[i].A, ps[i].B)
		ps[i].A, ps[i].B = k[0], k[1]
	}
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].A != ps[j].A {
			return ps[i].A < ps[j].A
		}
		return ps[i].B < ps[j].B
	})
	pairs := map[[2]string]KILFE07Comparison{}
	for _, v := range ps {
		a, ao := by[v.A]
		b, bo := by[v.B]
		key := [2]string{v.A, v.B}
		if !ao || !bo || v.A == v.B || a.Regime != b.Regime || v.Regime != a.Regime || v.MeasureSHA != p.MeasureSHA || !kilFE07SHA(v.EvidenceSHA) || evidence[v.EvidenceSHA] || v.AvailableAt <= 0 || v.Expected < 0 || v.Expected > 1000000 || v.Observed < 0 || v.Observed > v.Expected || !kilFE07Finite(v.Similarity) || math.Abs(v.Similarity) > 1 || (!v.Known && (v.Similarity != 0 || v.Observed != 0 || v.Expected != 0)) {
			return bad()
		}
		// Matched support cannot exceed either declared candidate census.
		if a.CoverageKnown && (v.Expected > a.Expected || v.Observed > a.Observed) || b.CoverageKnown && (v.Expected > b.Expected || v.Observed > b.Observed) {
			return bad()
		}
		if _, ok := pairs[key]; ok {
			return bad()
		}
		pairs[key] = v
		evidence[v.EvidenceSHA] = true
	}
	for i, a := range cs {
		if !eligible[a.FactorSHA] {
			continue
		}
		for _, b := range cs[i+1:] {
			if !eligible[b.FactorSHA] || a.Regime != b.Regime {
				continue
			}
			s.RequiredPairs++
			v, ok := pairs[kilFE07Pair(a.FactorSHA, b.FactorSHA)]
			if !ok || !v.Known || v.AvailableAt > p.Cutoff || v.Observed < KILFE07MinMatchedSupport || !kilFE07Coverage(v.Expected, v.Observed, p.MinCoverageBP) {
				reject(b.FactorSHA, a.FactorSHA, "UNKNOWN_MISSING_PAIR_EVIDENCE")
				continue
			}
			s.KnownPairs++
		}
	}
	if s.KnownPairs != s.RequiredPairs {
		s.Status = "UNKNOWN_INCOMPLETE_COMPARISONS"
	} else if s.EligibleCount == 0 {
		s.Status = "UNKNOWN_NO_ELIGIBLE_FACTORS"
	} else {
		for _, c := range cs {
			if !eligible[c.FactorSHA] {
				continue
			}
			blocker := ""
			for _, a := range s.Selected {
				if a.Regime == c.Regime && math.Abs(pairs[kilFE07Pair(a.FactorSHA, c.FactorSHA)].Similarity) >= p.AbsThreshold {
					blocker = a.FactorSHA
					break
				}
			}
			if blocker != "" {
				reject(c.FactorSHA, blocker, "REDUNDANT_ABSOLUTE_SIMILARITY")
				continue
			}
			if len(s.Selected) >= p.MaxSelected {
				reject(c.FactorSHA, "", "ARCHIVE_CAP")
				continue
			}
			s.Selected = append(s.Selected, c)
		}
	}
	s.SelectedCount = len(s.Selected)
	// Hash all canonical caller assertions as well as decisions.
	s.SnapshotSHA = kilFE07Digest(struct {
		Domain      string
		Candidates  []KILFE07Candidate
		Comparisons []KILFE07Comparison
		Snapshot    KILFE07Snapshot
	}{"KILFE07_ARCHIVE_V0", cs, ps, s})
	if s.SnapshotSHA == "" {
		return bad()
	}
	return &KILFE07Archive{snapshot: s}, nil
}
