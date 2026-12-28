package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
)

const KILSN09MaxBudget = 1000000
const KILSN09MaxAttempts = 4096

type KILSN09Arm struct {
	ID         string
	Floor, Cap int
}
type KILSN09Plan struct {
	Scope, ProtocolSHA, CohortSHA, Unit, ScoreRule string
	Budget                                         int
	FrozenAt, Cutoff                               int64
	Arms                                           []KILSN09Arm
}
type KILSN09Receipt struct {
	PlanSHA, ArmID, ReceiptID, Status, CostUnit string
	AvailableAt                                 int64
	Attempts, Failed, Unknown, Duplicates       int
	VerifiedIDs                                 []string
	CostKnown, UncertaintyKnown                 bool
	Cost                                        int64
	UncertaintyPPM                              int64
}
type KILSN09Allocation struct {
	ArmID, Status, Score                                                                                                               string
	Floor, Cap, Allocated, Attempts, Failed, Unknown, ReportedDuplicates, SharedVerified, ExclusiveVerified, ObservedExclusiveVerified int
	CostKnown, UncertaintyKnown, ExclusivityKnown                                                                                      bool
	Cost, UncertaintyPPM                                                                                                               int64
}
type KILSN09Report struct {
	PlanSHA, Status, Unit                                                              string
	Budget, Allocated, Unspent                                                         int
	Arms                                                                               []KILSN09Allocation
	ActualAllocationChanged, TrainingPermitted, ActualVerified, IdentityCensusComplete bool
}

func KILSN09DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func kilSN09ArmOK(s string) bool {
	switch s {
	case "GPT_OSS", "GP", "PPO", "MCTS", "NE":
		return true
	}
	return false
}
func KILSN09Digest(p KILSN09Plan) string {
	if p.Scope != "SYNTHETIC_DEVELOPMENT" || !KILSN09DigestOK(p.ProtocolSHA) || !KILSN09DigestOK(p.CohortSHA) || p.Unit != "ABSTRACT_WORK_UNITS" || p.ScoreRule != "EXCLUSIVE_VERIFIED_TIMES_CONFIDENCE_PER_WORK" || p.Budget < 0 || p.Budget > KILSN09MaxBudget || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Arms) != 5 {
		return ""
	}
	seen := map[string]bool{}
	for _, a := range p.Arms {
		if !kilSN09ArmOK(a.ID) || seen[a.ID] || a.Floor < 0 || a.Cap < a.Floor || a.Cap > KILSN09MaxBudget || (p.Budget > 0 && a.Floor == 0) {
			return ""
		}
		seen[a.ID] = true
	}
	q := p
	q.Arms = append([]KILSN09Arm(nil), p.Arms...)
	sort.Slice(q.Arms, func(i, j int) bool { return q.Arms[i].ID < q.Arms[j].ID })
	b, _ := json.Marshal(q)
	h := sha256.Sum256(append([]byte("KILSN09/plan/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// One synthetic suggestion only: reserve each arm's exploration floor,
// price only globally exclusive verified IDs after a complete identity
// census; reported duplicate attempts are repetitions represented by the
// arm's distinct verified-ID set, not hidden candidate identities. Discount by preregistered
// confidence (1−uncertainty), divide by same-unit measured work. Shared IDs
// receive no attribution credit. Unknown costs/evidence do not gain
// discretionary units; the floor preserves independent arms. Allocate
// remaining units by deterministic capped largest remainder, never schedule.
func KILSN09PlanBudget(p KILSN09Plan, receipts []KILSN09Receipt) (KILSN09Report, error) {
	fail := func() (KILSN09Report, error) { return KILSN09Report{}, fmt.Errorf("INVALID synthetic budget plan") }
	h := KILSN09Digest(p)
	if h == "" || len(receipts) > 10 {
		return fail()
	}
	arms := append([]KILSN09Arm(nil), p.Arms...)
	sort.Slice(arms, func(i, j int) bool { return arms[i].ID < arms[j].ID })
	floor := 0
	for _, a := range arms {
		floor += a.Floor
	}
	if floor > p.Budget {
		return fail()
	}
	by := map[string]KILSN09Receipt{}
	used := map[string]bool{}
	owners := map[string]int{}
	for _, v := range receipts {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.PlanSHA != h || !kilSN09ArmOK(v.ArmID) || !KILSN09DigestOK(v.ReceiptID) || v.AvailableAt <= p.FrozenAt || v.Attempts < 0 || v.Attempts > KILSN09MaxAttempts || v.Failed < 0 || v.Failed > v.Attempts || v.Unknown < 0 || v.Unknown > v.Attempts-v.Failed || v.Duplicates < 0 || v.Duplicates > v.Attempts-v.Failed-v.Unknown || len(v.VerifiedIDs) != v.Attempts-v.Failed-v.Unknown-v.Duplicates || v.Duplicates > 0 && len(v.VerifiedIDs) == 0 || v.CostKnown && (v.CostUnit != p.Unit || v.Cost <= 0 || v.Cost > KILSN09MaxBudget) || !v.CostKnown && (v.Cost != 0 || v.CostUnit != "") || v.UncertaintyKnown && (v.UncertaintyPPM < 0 || v.UncertaintyPPM > 1000000) || !v.UncertaintyKnown && v.UncertaintyPPM != 0 {
			return fail()
		}
		if _, ok := by[v.ArmID]; ok || used[v.ReceiptID] {
			return fail()
		}
		if v.Status != "COMPLETE" && v.Status != "FAILED" && v.Status != "PARTIAL" {
			return fail()
		}
		if v.Status == "COMPLETE" && v.Unknown != 0 || v.Status == "FAILED" && len(v.VerifiedIDs) != 0 || v.Status == "PARTIAL" && v.Unknown == 0 {
			return fail()
		}
		seen := map[string]bool{}
		for _, id := range v.VerifiedIDs {
			if !KILSN09DigestOK(id) || seen[id] {
				return fail()
			}
			seen[id] = true
			owners[id]++
		}
		by[v.ArmID] = v
		used[v.ReceiptID] = true
	}
	complete := len(by) == len(arms)
	for _, v := range by {
		if v.Unknown != 0 || v.Status == "PARTIAL" {
			complete = false
		}
	}
	r := KILSN09Report{PlanSHA: h, Status: "SYNTHETIC_FLOOR_ONLY", Unit: p.Unit, Budget: p.Budget, Allocated: floor, IdentityCensusComplete: complete}
	if !complete {
		r.Status = "HOLD_INCOMPLETE_IDENTITY_CENSUS"
	}
	score := make([]*big.Rat, len(arms))
	for i, a := range arms {
		q := KILSN09Allocation{ArmID: a.ID, Status: "UNKNOWN_MISSING_RECEIPT", Floor: a.Floor, Cap: a.Cap, Allocated: a.Floor}
		score[i] = new(big.Rat)
		if v, ok := by[a.ID]; ok {
			q.Attempts, q.Failed, q.Unknown, q.ReportedDuplicates = v.Attempts, v.Failed, v.Unknown, v.Duplicates
			q.CostKnown, q.UncertaintyKnown, q.Cost, q.UncertaintyPPM = v.CostKnown, v.UncertaintyKnown, v.Cost, v.UncertaintyPPM
			for _, id := range v.VerifiedIDs {
				if owners[id] == 1 {
					q.ObservedExclusiveVerified++
					if complete {
						q.ExclusiveVerified++
					}
				} else {
					q.SharedVerified++
				}
			}
			q.ExclusivityKnown = complete
			q.Status = "UNKNOWN_INCOMPARABLE_PROGRESS"
			if !complete {
				q.Status = "UNKNOWN_GLOBAL_EXCLUSIVITY"
			}
			if complete && v.Status == "COMPLETE" && v.CostKnown && v.UncertaintyKnown {
				score[i].SetFrac64(int64(q.ExclusiveVerified)*(1000000-v.UncertaintyPPM), v.Cost*1000000)
				q.Score = score[i].RatString()
				q.Status = "KNOWN_SYNTHETIC_SCORE"
			} else if v.Status == "FAILED" {
				q.Status = "FAILED_FLOOR_RETAINED"
			}
		}
		r.Arms = append(r.Arms, q)
	}
	remaining := p.Budget - floor
	for remaining > 0 {
		total := new(big.Rat)
		for i, q := range r.Arms {
			if q.Allocated < q.Cap {
				total.Add(total, score[i])
			}
		}
		if total.Sign() == 0 {
			break
		}
		// Weighted shares with exact fractional remainder and bounded cap.
		type frac struct {
			i int
			v *big.Rat
		}
		var fs []frac
		initial := remaining
		for i, q := range r.Arms {
			if q.Allocated >= q.Cap || score[i].Sign() == 0 {
				continue
			}
			share := new(big.Rat).Quo(new(big.Rat).Mul(big.NewRat(int64(initial), 1), score[i]), total)
			whole := new(big.Int).Quo(share.Num(), share.Denom()).Int64()
			give := int(whole)
			if give > q.Cap-q.Allocated {
				give = q.Cap - q.Allocated
			}
			r.Arms[i].Allocated += give
			remaining -= give
			if r.Arms[i].Allocated < q.Cap {
				fs = append(fs, frac{i, new(big.Rat).Sub(share, big.NewRat(whole, 1))})
			}
		}
		sort.SliceStable(fs, func(i, j int) bool { return fs[i].v.Cmp(fs[j].v) > 0 })
		for _, v := range fs {
			if remaining == 0 {
				break
			}
			if r.Arms[v.i].Allocated < r.Arms[v.i].Cap {
				r.Arms[v.i].Allocated++
				remaining--
			}
		}
		if remaining == initial {
			break
		}
	}
	r.Unspent = remaining
	r.Allocated = p.Budget - remaining
	if p.Budget == 0 {
		r.Status = "HOLD_EXHAUSTED_BUDGET"
	} else if r.Allocated > floor {
		r.Status = "SYNTHETIC_ADAPTIVE_SUGGESTION"
	}
	return r, nil
}
