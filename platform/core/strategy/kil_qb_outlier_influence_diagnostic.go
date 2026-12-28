package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"sort"
	"strings"
)

const KILQB04MaxRows = 256

type KILQB04Identity struct{ Scope, Dataset, Version, Metric, Unit, RewardContract, ScoreContract string }
type KILQB04Plan struct {
	Identity                  KILQB04Identity
	FrozenAt, Cutoff          int64
	CandidateID               string
	AttemptIDs, CompetitorIDs []string
	K, TailK                  int
	BaseReward, Beta          float64
}
type KILQB04Reward struct {
	Identity                     KILQB04Identity
	ID, Receipt, Status, PlanSHA string
	EventAt, AvailableAt         int64
	Value                        float64
}
type KILQB04Competitor struct {
	Identity                     KILQB04Identity
	ID, Receipt, Status, PlanSHA string
	EventAt, AvailableAt         int64
	Score                        float64
}
type KILQB04Deletion struct {
	ID, Status                 string
	BlendExact, InfluenceExact string
	Rank                       int
	RankKnown, RankChanged     bool
}
type KILQB04Report struct {
	Status, Interpretation                                                                                                               string
	Expected, Observed, Valid, Failed, Unknown, CompetitorsExpected, CompetitorsKnown, DeletionExpected, DeletionKnown, RankChangedCount int
	FullKnown, RankKnown, ShareKnown                                                                                                     bool
	BaseBlend, FullMean, LowerTailMean, LargestInfluence, LargestInfluenceShare                                                          float64
	BaseBlendExact, FullMeanExact, LowerTailExact, LargestInfluenceExact, ShareExact                                                     string
	Rank                                                                                                                                 int
	Deletions                                                                                                                            []KILQB04Deletion
	ActualVerified                                                                                                                       bool
}

func kilQB04id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func kilQB04finite(v float64) bool  { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kilQB04rat(v float64) *big.Rat { return new(big.Rat).SetFloat64(v) }
func kilQB04display(v *big.Rat) (float64, bool) {
	f, _ := v.Float64()
	return f, kilQB04finite(f) && (f != 0 || v.Sign() == 0)
}
func kilQB04mean(a []KILQB04Reward) *big.Rat {
	r := new(big.Rat)
	for _, v := range a {
		r.Add(r, kilQB04rat(v.Value))
	}
	return r.Quo(r, big.NewRat(int64(len(a)), 1))
}
func kilQB04blend(p KILQB04Plan, sorted []KILQB04Reward, skip string) *big.Rat {
	top := make([]KILQB04Reward, 0, p.K)
	for _, v := range sorted {
		if v.ID == skip {
			continue
		}
		top = append(top, v)
		if len(top) == p.K {
			break
		}
	}
	b := kilQB04rat(p.Beta)
	a := new(big.Rat).Sub(big.NewRat(1, 1), b)
	return new(big.Rat).Add(kilQB04rat(p.BaseReward), new(big.Rat).Add(new(big.Rat).Mul(b, kilQB04mean(top)), new(big.Rat).Mul(a, kilQB04rat(top[0].Value))))
}
func KILQB04PlanDigest(p KILQB04Plan) string {
	if len(p.AttemptIDs) > KILQB04MaxRows || len(p.CompetitorIDs) > KILQB04MaxRows {
		return ""
	}
	id := p.Identity
	for _, v := range []string{id.Scope, id.Dataset, id.Version, id.Metric, id.Unit, id.RewardContract, id.ScoreContract, p.CandidateID} {
		if !kilQB04id(v) {
			return ""
		}
	}
	for _, a := range [][]string{p.AttemptIDs, p.CompetitorIDs} {
		for _, v := range a {
			if !kilQB04id(v) {
				return ""
			}
		}
	}
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func KILQB04Audit(p KILQB04Plan, attempts []KILQB04Reward, competitors []KILQB04Competitor) (KILQB04Report, error) {
	bad := func() (KILQB04Report, error) {
		return KILQB04Report{Status: "INVALID"}, errors.New("invalid frozen KILQB04 cohort")
	}
	id := p.Identity
	n := len(p.AttemptIDs)
	m := len(p.CompetitorIDs)
	if id.Scope != "SYNTHETIC_OFFLINE" || id.ScoreContract != "TOP_K_BLEND_FIXED_K_BINARY64_RANK_V2" || !kilQB04id(id.Dataset) || !kilQB04id(id.Version) || !kilQB04id(id.Metric) || !kilQB04id(id.Unit) || !kilQB04id(id.RewardContract) || !kilQB04id(p.CandidateID) || p.FrozenAt < 0 || p.Cutoff <= p.FrozenAt || n < 1 || n > KILQB04MaxRows || m < 1 || m > KILQB04MaxRows || len(attempts) > KILQB04MaxRows || len(competitors) > KILQB04MaxRows || p.K < 1 || p.K > n || p.TailK < 1 || p.TailK > n || !kilQB04finite(p.BaseReward) || !kilQB04finite(p.Beta) || p.Beta < 0 || p.Beta > 1 {
		return bad()
	}
	ex := map[string]bool{}
	ce := map[string]bool{}
	for _, s := range p.AttemptIDs {
		if !kilQB04id(s) || s == p.CandidateID || ex[s] {
			return bad()
		}
		ex[s] = true
	}
	for _, s := range p.CompetitorIDs {
		if !kilQB04id(s) || s == p.CandidateID || ex[s] || ce[s] {
			return bad()
		}
		ce[s] = true
	}
	out := KILQB04Report{Status: "UNKNOWN_INCOMPLETE_REWARD_COHORT", Interpretation: "SYNTHETIC_MAX_ABS_LEAVE_ONE_OUT_INFLUENCE_SHARE_NOT_REWARD_SHARE_OR_CAUSATION", Expected: n, CompetitorsExpected: m, DeletionExpected: n}
	ps := KILQB04PlanDigest(p)
	if ps == "" {
		return bad()
	}
	proofs := map[string]bool{}
	seen := map[string]bool{}
	valid := []KILQB04Reward{}
	for _, v := range attempts {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.Identity != id || v.PlanSHA != ps || !ex[v.ID] || seen[v.ID] || !kilQB04id(v.Receipt) || proofs[v.Receipt] || v.EventAt <= p.FrozenAt || v.AvailableAt < v.EventAt || !kilQB04finite(v.Value) {
			return bad()
		}
		seen[v.ID] = true
		proofs[v.Receipt] = true
		out.Observed++
		switch v.Status {
		case "VALID":
			valid = append(valid, v)
			out.Valid++
		case "FAILED":
			if v.Value != 0 {
				return bad()
			}
			out.Failed++
		case "UNKNOWN":
			if v.Value != 0 {
				return bad()
			}
		default:
			return bad()
		}
	}
	out.Unknown = n - out.Valid - out.Failed
	cs := []KILQB04Competitor{}
	seen = map[string]bool{}
	for _, v := range competitors {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.Identity != id || v.PlanSHA != ps || !ce[v.ID] || seen[v.ID] || !kilQB04id(v.Receipt) || proofs[v.Receipt] || v.EventAt <= p.FrozenAt || v.AvailableAt < v.EventAt || !kilQB04finite(v.Score) {
			return bad()
		}
		seen[v.ID] = true
		proofs[v.Receipt] = true
		switch v.Status {
		case "VALID":
			cs = append(cs, v)
			out.CompetitorsKnown++
		case "FAILED", "UNKNOWN":
			if v.Score != 0 {
				return bad()
			}
		default:
			return bad()
		}
	}
	if out.Valid != n {
		return out, nil
	}
	sort.Slice(valid, func(i, j int) bool {
		if valid[i].Value != valid[j].Value {
			return valid[i].Value > valid[j].Value
		}
		return valid[i].ID < valid[j].ID
	})
	q := kilQB04blend(p, valid, "")
	mean := kilQB04mean(valid)
	tail := kilQB04mean(valid[n-p.TailK:])
	var ok bool
	if out.BaseBlend, ok = kilQB04display(q); !ok {
		return bad()
	}
	if out.FullMean, ok = kilQB04display(mean); !ok {
		return bad()
	}
	if out.LowerTailMean, ok = kilQB04display(tail); !ok {
		return bad()
	}
	out.FullKnown = true
	out.BaseBlendExact = q.RatString()
	out.FullMeanExact = mean.RatString()
	out.LowerTailExact = tail.RatString()
	// All ranks compare the same binary64 display, not exact candidate rational
	// against rounded competitor scores. Exact influence remains separate.
	rank := func(v *big.Rat) int {
		f, _ := v.Float64()
		r := 1
		for _, s := range cs {
			if s.Score > f {
				r++
			}
		}
		return r
	}
	if out.CompetitorsKnown == m {
		out.RankKnown = true
		out.Rank = rank(q)
	}
	// Fixed K: never shrink K after deletion. Ties share competition rank.
	if n-1 < p.K {
		out.Status = "UNKNOWN_INSUFFICIENT_AFTER_DELETION"
		return out, nil
	}
	ids := append([]string(nil), p.AttemptIDs...)
	sort.Strings(ids)
	max, total := new(big.Rat), new(big.Rat)
	for _, s := range ids {
		v := kilQB04blend(p, valid, s)
		if _, ok = kilQB04display(v); !ok {
			return bad()
		}
		d := new(big.Rat).Sub(v, q)
		abs := new(big.Rat).Abs(d)
		if _, ok = kilQB04display(abs); !ok {
			return bad()
		}
		total.Add(total, abs)
		if abs.Cmp(max) > 0 {
			max.Set(abs)
		}
		z := KILQB04Deletion{ID: s, Status: "KNOWN", BlendExact: v.RatString(), InfluenceExact: d.RatString()}
		out.DeletionKnown++
		if out.RankKnown {
			z.RankKnown = true
			z.Rank = rank(v)
			z.RankChanged = z.Rank != out.Rank
			if z.RankChanged {
				out.RankChangedCount++
			}
		}
		out.Deletions = append(out.Deletions, z)
	}
	out.LargestInfluence, ok = kilQB04display(max)
	if !ok {
		return bad()
	}
	out.LargestInfluenceExact = max.RatString()
	if total.Sign() > 0 {
		share := new(big.Rat).Quo(max, total)
		out.LargestInfluenceShare, ok = kilQB04display(share)
		if !ok {
			return bad()
		}
		out.ShareExact = share.RatString()
		out.ShareKnown = true
	}
	out.Status = "KNOWN_INFLUENCE_RANK_UNKNOWN"
	if out.RankKnown {
		out.Status = "KNOWN_SYNTHETIC_INFLUENCE"
	}
	return out, nil
}
