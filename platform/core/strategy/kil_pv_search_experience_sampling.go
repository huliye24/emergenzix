package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"sort"
	"strings"
)

const KILPV05MaxExperiences = 4096
const KILPV05MaxSearchBudget = 1000000000

type KILPV05Identity struct{ Scope, DatasetSHA, SplitSHA, PoolSHA, RewardSHA, EvaluatorSHA string }

// Expected descriptors are caller-declared before outcomes, not authenticated receipts.
type KILPV05Expected struct {
	ID, TrajectorySHA, StateSHA, Mechanism, SeedFamily string
	Generation                                         uint64
	EventAt, StateAvailableAt, SearchBudget            int64
}
type KILPV05Plan struct {
	Identity                                                        KILPV05Identity
	FrozenAt, Cutoff, RecentAge, MaxAge                             int64
	MinGeneration, MaxGeneration, Seed                              uint64
	Expected                                                        []KILPV05Expected
	RecentQuota, HistoricalQuota, PerMechanismCap, PerSeedFamilyCap int
	PerSearchBudget, BatchSearchBudget                              int64
}
type KILPV05Experience struct {
	Identity                                                                                              KILPV05Identity
	PlanSHA, ID, TrajectorySHA, StateSHA, VisitSHA, OutcomeSHA, ReceiptSHA, Mechanism, SeedFamily, Status string
	Generation                                                                                            uint64
	EventAt, StateAvailableAt, VisitAvailableAt, OutcomeAvailableAt, AvailableAt, SearchBudget            int64
	RewardKnown                                                                                           bool
	Reward                                                                                                float64
}
type KILPV05Decision struct{ ID, Stratum, Status string }
type KILPV05Report struct {
	Status                                                                                                                                                                                                      string
	Expected, Received, Missing, Failed, Unknown, Stale, Eligible, RecentEligible, HistoricalEligible, RecentSelected, HistoricalSelected, MechanismExcluded, SeedFamilyExcluded, BudgetExcluded, QuotaExcluded int
	RecentShortfall, HistoricalShortfall                                                                                                                                                                        int
	SelectedBudget                                                                                                                                                                                              int64
	ActualVerified                                                                                                                                                                                              bool
	Selected                                                                                                                                                                                                    []KILPV05Experience
	Decisions                                                                                                                                                                                                   []KILPV05Decision
}

func kILPV05sha(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) || s == strings.Repeat("0", 64) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func kILPV05id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func kILPV05finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kILPV05hash(domain string, ss []string, ns []uint64) string {
	h := sha256.New()
	num := func(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); h.Write(b[:]) }
	str := func(s string) { num(uint64(len(s))); h.Write([]byte(s)) }
	str(domain)
	num(uint64(len(ss)))
	for _, s := range ss {
		str(s)
	}
	num(uint64(len(ns)))
	for _, v := range ns {
		num(v)
	}
	return hex.EncodeToString(h.Sum(nil))
}
func kILPV05identity(id KILPV05Identity) bool {
	return id.Scope == "SYNTHETIC_TRAIN_ONLY" && kILPV05sha(id.DatasetSHA) && kILPV05sha(id.SplitSHA) && kILPV05sha(id.PoolSHA) && kILPV05sha(id.RewardSHA) && kILPV05sha(id.EvaluatorSHA)
}
func KILPV05PlanDigest(p KILPV05Plan) string {
	n := len(p.Expected)
	if !kILPV05identity(p.Identity) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.RecentAge < 0 || p.MaxAge < p.RecentAge || p.MinGeneration > p.MaxGeneration || n < 1 || n > KILPV05MaxExperiences || p.RecentQuota < 0 || p.HistoricalQuota < 0 || p.RecentQuota > n || p.HistoricalQuota > n-p.RecentQuota || p.RecentQuota+p.HistoricalQuota < 1 || p.PerMechanismCap < 1 || p.PerMechanismCap > n || p.PerSeedFamilyCap < 1 || p.PerSeedFamilyCap > n || p.PerSearchBudget < 1 || p.PerSearchBudget > KILPV05MaxSearchBudget || p.BatchSearchBudget < 1 || p.BatchSearchBudget > KILPV05MaxSearchBudget*int64(n) {
		return ""
	}
	expected := append([]KILPV05Expected(nil), p.Expected...)
	sort.Slice(expected, func(a, b int) bool { return expected[a].ID < expected[b].ID })
	id := p.Identity
	ss := []string{id.Scope, id.DatasetSHA, id.SplitSHA, id.PoolSHA, id.RewardSHA, id.EvaluatorSHA}
	ns := []uint64{uint64(p.FrozenAt), uint64(p.Cutoff), uint64(p.RecentAge), uint64(p.MaxAge), p.MinGeneration, p.MaxGeneration, p.Seed, uint64(p.RecentQuota), uint64(p.HistoricalQuota), uint64(p.PerMechanismCap), uint64(p.PerSeedFamilyCap), uint64(p.PerSearchBudget), uint64(p.BatchSearchBudget)}
	proofs := map[string]string{}
	for j, x := range expected {
		if !kILPV05id(x.ID) || j > 0 && expected[j-1].ID == x.ID ||
			!kILPV05sha(x.TrajectorySHA) || !kILPV05sha(x.StateSHA) || !kILPV05id(x.Mechanism) || !kILPV05id(x.SeedFamily) ||
			x.EventAt <= p.FrozenAt || x.EventAt > p.Cutoff || x.StateAvailableAt <= 0 || x.StateAvailableAt > x.EventAt || x.SearchBudget < 0 || x.SearchBudget > p.PerSearchBudget ||
			!kILPV05claim(proofs, x.TrajectorySHA, "trajectory") || !kILPV05claim(proofs, x.StateSHA, "state") {
			return ""
		}
		ss = append(ss, x.ID, x.TrajectorySHA, x.StateSHA, x.Mechanism, x.SeedFamily)
		ns = append(ns, x.Generation, uint64(x.EventAt), uint64(x.StateAvailableAt), uint64(x.SearchBudget))
	}
	return kILPV05hash("KILPV05-plan-v2", ss, ns)
}

// Only identical state content may be shared, and only in its own role.
// Trajectory, visit, outcome and receipt have one owner across all roles.
func kILPV05claim(ownership map[string]string, digest, role string) bool {
	if old, exists := ownership[digest]; exists {
		return old == "state" && role == "state"
	}
	ownership[digest] = role
	return true
}
func kILPV05descriptor(e KILPV05Experience) KILPV05Expected {
	return KILPV05Expected{e.ID, e.TrajectorySHA, e.StateSHA, e.Mechanism, e.SeedFamily, e.Generation, e.EventAt, e.StateAvailableAt, e.SearchBudget}
}

// Content receipt structurally binds exact synthetic identity, availability,
// provenance and outcome. It is not authentication of actual search or reward.
func KILPV05ExperienceDigest(e KILPV05Experience) string {
	if !kILPV05identity(e.Identity) || !kILPV05sha(e.PlanSHA) || !kILPV05id(e.ID) || !kILPV05sha(e.TrajectorySHA) || !kILPV05id(e.Mechanism) || !kILPV05id(e.SeedFamily) || !kILPV05sha(e.StateSHA) || e.EventAt <= 0 || e.StateAvailableAt <= 0 || e.AvailableAt < e.EventAt || e.SearchBudget < 0 || e.SearchBudget > KILPV05MaxSearchBudget || !kILPV05finite(e.Reward) {
		return ""
	}
	if e.StateAvailableAt > e.EventAt {
		return ""
	}
	latest := e.EventAt
	switch e.Status {
	case "VALID":
		if !e.RewardKnown || math.Abs(e.Reward) > 1 || !kILPV05sha(e.VisitSHA) || !kILPV05sha(e.OutcomeSHA) || e.VisitSHA == e.OutcomeSHA || e.VisitSHA == e.StateSHA || e.OutcomeSHA == e.StateSHA || e.VisitAvailableAt < e.StateAvailableAt || e.OutcomeAvailableAt < e.EventAt || e.OutcomeAvailableAt < e.VisitAvailableAt || e.SearchBudget == 0 {
			return ""
		}
	case "FAILED":
		if e.RewardKnown || e.Reward != 0 || e.VisitSHA != "" || e.VisitAvailableAt != 0 || !kILPV05sha(e.OutcomeSHA) || e.OutcomeSHA == e.StateSHA || e.OutcomeAvailableAt < e.EventAt {
			return ""
		}
	case "UNKNOWN":
		if e.RewardKnown || e.Reward != 0 || e.VisitSHA != "" || e.OutcomeSHA != "" || e.VisitAvailableAt != 0 || e.OutcomeAvailableAt != 0 {
			return ""
		}
	default:
		return ""
	}
	for _, at := range []int64{e.StateAvailableAt, e.VisitAvailableAt, e.OutcomeAvailableAt} {
		if at > latest {
			latest = at
		}
	}
	if latest != e.AvailableAt {
		return ""
	}
	id := e.Identity
	known := uint64(0)
	if e.RewardKnown {
		known = 1
	}
	return kILPV05hash("KILPV05-experience-v1", []string{id.Scope, id.DatasetSHA, id.SplitSHA, id.PoolSHA, id.RewardSHA, id.EvaluatorSHA, e.PlanSHA, e.ID, e.TrajectorySHA, e.StateSHA, e.VisitSHA, e.OutcomeSHA, e.Mechanism, e.SeedFamily, e.Status}, []uint64{e.Generation, uint64(e.EventAt), uint64(e.StateAvailableAt), uint64(e.VisitAvailableAt), uint64(e.OutcomeAvailableAt), uint64(e.AvailableAt), uint64(e.SearchBudget), known, math.Float64bits(e.Reward)})
}

// Deterministic no-replacement selection, quotas are not silently reallocated.
// Recent stratum is considered first, then historical; caps and total budget
// are shared. Within a stratum, SHA256(seed,frozen expected ID) order is independent
// of reward and caller input order. Negative valid rewards remain eligible.
// No actual training, scheduler, replay registry or source authentication.
func KILPV05Sample(p KILPV05Plan, rows []KILPV05Experience) (KILPV05Report, error) {
	bad := func() (KILPV05Report, error) {
		return KILPV05Report{Status: "INVALID"}, errors.New("invalid KILPV05 frozen experience cohort")
	}
	planSHA := KILPV05PlanDigest(p)
	if planSHA == "" || len(rows) > KILPV05MaxExperiences {
		return bad()
	}
	expected := map[string]KILPV05Expected{}
	proofs := map[string]string{}
	ids := make([]string, 0, len(p.Expected))
	for _, x := range p.Expected {
		expected[x.ID] = x
		ids = append(ids, x.ID)
		// Plan validation already checked these owners, including missing rows.
		kILPV05claim(proofs, x.TrajectorySHA, "trajectory")
		kILPV05claim(proofs, x.StateSHA, "state")
	}
	by := map[string]KILPV05Experience{}
	for _, e := range rows {
		if e.AvailableAt > p.Cutoff {
			continue
		}
		x, exists := expected[e.ID]
		if !exists || x != kILPV05descriptor(e) || e.Identity != p.Identity || e.PlanSHA != planSHA || !kILPV05sha(e.ReceiptSHA) || KILPV05ExperienceDigest(e) != e.ReceiptSHA || e.VisitSHA != "" && e.VisitAvailableAt <= p.FrozenAt {
			return bad()
		}
		if _, ok := by[e.ID]; ok {
			return bad()
		}
		if !kILPV05claim(proofs, e.ReceiptSHA, "receipt") || e.OutcomeSHA != "" && !kILPV05claim(proofs, e.OutcomeSHA, "outcome") || e.VisitSHA != "" && !kILPV05claim(proofs, e.VisitSHA, "visit") {
			return bad()
		}
		by[e.ID] = e
	}
	r := KILPV05Report{Status: "UNKNOWN_NO_ELIGIBLE_EXPERIENCES", Expected: len(expected), Received: len(by), Missing: len(expected) - len(by)}
	sort.Strings(ids)
	dec := map[string]KILPV05Decision{}
	recent, historical := []KILPV05Experience{}, []KILPV05Experience{}
	for _, id := range ids {
		e, ok := by[id]
		d := KILPV05Decision{ID: id, Status: "MISSING"}
		if ok {
			switch {
			case e.Status == "FAILED":
				d.Status = "FAILED_NO_TARGET"
				r.Failed++
			case e.Status == "UNKNOWN":
				d.Status = "UNKNOWN_NO_TARGET"
				r.Unknown++
			case e.Generation < p.MinGeneration || e.Generation > p.MaxGeneration || p.Cutoff-e.EventAt > p.MaxAge:
				d.Status = "STALE_OR_OUT_OF_GENERATION"
				r.Stale++
			default:
				r.Eligible++
				d.Status = "ELIGIBLE"
				if p.Cutoff-e.EventAt <= p.RecentAge {
					d.Stratum = "RECENT"
					r.RecentEligible++
					recent = append(recent, e)
				} else {
					d.Stratum = "HISTORICAL"
					r.HistoricalEligible++
					historical = append(historical, e)
				}
			}
		}
		dec[id] = d
	}
	mechanisms, families := map[string]int{}, map[string]int{}
	pick := func(v []KILPV05Experience, quota int) int {
		sort.Slice(v, func(i, j int) bool {
			a := kILPV05hash("KILPV05-sample-order-v2", []string{expected[v[i].ID].ID}, []uint64{p.Seed})
			b := kILPV05hash("KILPV05-sample-order-v2", []string{expected[v[j].ID].ID}, []uint64{p.Seed})
			if a != b {
				return a < b
			}
			return v[i].ID < v[j].ID
		})
		n := 0
		for _, e := range v {
			d := dec[e.ID]
			switch {
			case n >= quota:
				d.Status = "QUOTA_EXHAUSTED"
				r.QuotaExcluded++
			case mechanisms[e.Mechanism] >= p.PerMechanismCap:
				d.Status = "MECHANISM_CAP"
				r.MechanismExcluded++
			case families[e.SeedFamily] >= p.PerSeedFamilyCap:
				d.Status = "SEED_FAMILY_CAP"
				r.SeedFamilyExcluded++
			case e.SearchBudget > p.BatchSearchBudget-r.SelectedBudget:
				d.Status = "BUDGET_CAP"
				r.BudgetExcluded++
			default:
				d.Status = "SELECTED"
				n++
				mechanisms[e.Mechanism]++
				families[e.SeedFamily]++
				r.SelectedBudget += e.SearchBudget
				r.Selected = append(r.Selected, e)
			}
			dec[e.ID] = d
		}
		return n
	}
	r.RecentSelected = pick(recent, p.RecentQuota)
	r.HistoricalSelected = pick(historical, p.HistoricalQuota)
	r.RecentShortfall = p.RecentQuota - r.RecentSelected
	r.HistoricalShortfall = p.HistoricalQuota - r.HistoricalSelected
	for _, id := range ids {
		r.Decisions = append(r.Decisions, dec[id])
	}
	if len(r.Selected) > 0 {
		r.Status = "PARTIAL_SYNTHETIC_BATCH"
		if r.RecentShortfall == 0 && r.HistoricalShortfall == 0 {
			r.Status = "COMPLETE_SYNTHETIC_BATCH"
		}
	}
	return r, nil
}
