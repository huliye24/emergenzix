package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
)

const C110MaxPaths = 128
const C110MaxSteps = 256
const C110MaxShock int64 = 1000000000

type C110Stress struct {
	ID     string
	Shocks []int64
}
type C110Plan struct {
	Scope, Unit, DatasetSHA                                                           string
	InitialAtoms, RuinFloorAtoms, RestrictedStopAtoms, CostPerUnitAtoms, RandomRadius int64
	PrototypeUnits, RestrictedUnits                                                   int64
	Steps, TailBP                                                                     int
	Seeds                                                                             []uint64
	Stresses                                                                          []C110Stress
}
type C110PathResult struct {
	ID, Kind, PathSHA, Arm, Status                 string
	Seed                                           uint64
	Steps                                          int
	FinalEquity, NetChange, CostAtoms, MaxDrawdown int64
}
type C110ArmReport struct {
	Paths, Ruined, RiskTerminated, EarlyTerminated, HorizonCompleted, TailCount int
	RuinRate, TerminationRate, EarlyTerminationRate, TailMean, MedianNet        string
	WorstNet, TailQuantile, MaxDrawdown                                         int64
	Rows                                                                        []C110PathResult
}
type C110Report struct {
	Scope, PlanSHA, Status           string
	ExpectedPaths                    int
	Prototype, Restricted            C110ArmReport
	ActualVerified, TradingPermitted bool
}

func c110DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func c110Token(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, r := range s {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}
func c110Hash(domain string, v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte(domain+"\x00"), b...))
	return hex.EncodeToString(h[:])
}
func C110PlanSHA(p C110Plan) string {
	if p.Scope != "SYNTHETIC_STRESS_ONLY" || p.Unit != "ABSTRACT_CASH_ATOMS" || !c110DigestOK(p.DatasetSHA) || p.InitialAtoms <= 0 || p.InitialAtoms > 1000000000000 || p.RuinFloorAtoms < 0 || p.RestrictedStopAtoms <= p.RuinFloorAtoms || p.RestrictedStopAtoms >= p.InitialAtoms || p.CostPerUnitAtoms < 0 || p.CostPerUnitAtoms > C110MaxShock || p.RandomRadius <= 0 || p.RandomRadius > C110MaxShock || p.PrototypeUnits <= 0 || p.PrototypeUnits > 100 || p.RestrictedUnits < 0 || p.RestrictedUnits >= p.PrototypeUnits || p.Steps < 1 || p.Steps > C110MaxSteps || p.TailBP < 1 || p.TailBP > 10000 || len(p.Seeds) < 1 || len(p.Seeds) > C110MaxPaths || len(p.Stresses) < 1 || len(p.Stresses) > C110MaxPaths || len(p.Seeds)+len(p.Stresses) > C110MaxPaths {
		return ""
	}
	seen := map[uint64]bool{}
	for _, v := range p.Seeds {
		if v == 0 || seen[v] {
			return ""
		}
		seen[v] = true
	}
	ids := map[string]bool{}
	for _, v := range p.Stresses {
		if !c110Token(v.ID) || ids[v.ID] || len(v.Shocks) != p.Steps {
			return ""
		}
		ids[v.ID] = true
		for _, s := range v.Shocks {
			if s < -C110MaxShock || s > C110MaxShock {
				return ""
			}
		}
	}
	return c110Hash("C110-plan-v1", p)
}

// Deterministic artificial xorshift path, not a calibrated random market.
// Modulo maps to a declared bounded discrete shock range; no inference of
// an empirical ruin probability. Same path passed to both synthetic arms.
func c110SeedPath(seed uint64, n int, radius int64) []int64 {
	v := make([]int64, n)
	for i := range v {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		v[i] = int64(seed%uint64(2*radius+1)) - radius
	}
	return v
}
func c110Path(p C110Plan, id, kind string, seed uint64, shocks []int64, restricted bool) C110PathResult {
	r := C110PathResult{ID: id, Kind: kind, Seed: seed, PathSHA: c110Hash("C110-path-v1", shocks), Arm: "PROTOTYPE_STRESS_ONLY", Status: "HORIZON_COMPLETE", FinalEquity: p.InitialAtoms}
	u := p.PrototypeUnits
	if restricted {
		u = p.RestrictedUnits
		r.Arm = "RESTRICTED_SYNTHETIC"
	}
	peak := p.InitialAtoms
	for i, s := range shocks {
		// Each hypothetical unit receives the same shock atom payoff and
		// declared adverse cost; no orders, leverage or fills are simulated.
		cost := p.CostPerUnitAtoms * u
		r.CostAtoms += cost
		r.FinalEquity += s*u - cost
		r.Steps = i + 1
		if r.FinalEquity > peak {
			peak = r.FinalEquity
		}
		if peak-r.FinalEquity > r.MaxDrawdown {
			r.MaxDrawdown = peak - r.FinalEquity
		}
		if r.FinalEquity <= p.RuinFloorAtoms {
			r.Status = "RUIN_THRESHOLD_HIT"
			break
		}
		if restricted && r.FinalEquity <= p.RestrictedStopAtoms {
			r.Status = "RESTRICTED_STOP_THRESHOLD_HIT"
			break
		}
	}
	r.NetChange = r.FinalEquity - p.InitialAtoms
	return r
}
func c110Summarize(rows []C110PathResult, steps, tailBP int) C110ArmReport {
	r := C110ArmReport{Paths: len(rows), Rows: rows}
	v := make([]int64, 0, len(rows))
	for _, x := range rows {
		v = append(v, x.NetChange)
		if x.Status == "RUIN_THRESHOLD_HIT" {
			r.Ruined++
		}
		if x.Status == "HORIZON_COMPLETE" {
			r.HorizonCompleted++
		} else {
			r.RiskTerminated++
			if x.Steps < steps {
				r.EarlyTerminated++
			}
		}
		if x.MaxDrawdown > r.MaxDrawdown {
			r.MaxDrawdown = x.MaxDrawdown
		}
	}
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	n := len(v)
	r.TailCount = (n*tailBP + 9999) / 10000
	r.WorstNet = v[0]
	r.TailQuantile = v[r.TailCount-1]
	var sum int64
	for _, x := range v[:r.TailCount] {
		sum += x
	}
	r.TailMean = big.NewRat(sum, int64(r.TailCount)).RatString()
	r.MedianNet = big.NewRat(v[(n-1)/2]+v[n/2], 2).RatString()
	r.RuinRate = big.NewRat(int64(r.Ruined), int64(n)).RatString()
	r.TerminationRate = big.NewRat(int64(r.RiskTerminated), int64(n)).RatString()
	r.EarlyTerminationRate = big.NewRat(int64(r.EarlyTerminated), int64(n)).RatString()
	return r
}

// Full predeclared artificial seed/stress suite, matched prototype and
// restricted diagnostic arms. Ruin and termination rates are empirical
// fractions of this artificial suite, not market probabilities. Terminal
// equity retains deficits and no post-stop resurrection is permitted.
func C110Audit(p C110Plan) (C110Report, error) {
	h := C110PlanSHA(p)
	if h == "" {
		return C110Report{}, fmt.Errorf("invalid frozen synthetic C110 suite")
	}
	var a, b []C110PathResult
	for _, seed := range p.Seeds {
		v := c110SeedPath(seed, p.Steps, p.RandomRadius)
		id := fmt.Sprintf("SEED:%d", seed)
		a = append(a, c110Path(p, id, "SEEDED_ARTIFICIAL", seed, v, false))
		b = append(b, c110Path(p, id, "SEEDED_ARTIFICIAL", seed, v, true))
	}
	for _, s := range p.Stresses {
		a = append(a, c110Path(p, s.ID, "FROZEN_STRESS", 0, s.Shocks, false))
		b = append(b, c110Path(p, s.ID, "FROZEN_STRESS", 0, s.Shocks, true))
	}
	return C110Report{Scope: "SYNTHETIC_MATCHED_STRESS_ONLY", PlanSHA: h, Status: "COMPLETE_ARTIFICIAL_PATH_SUITE_NOT_MARKET_PROBABILITY", ExpectedPaths: len(a), Prototype: c110Summarize(a, p.Steps, p.TailBP), Restricted: c110Summarize(b, p.Steps, p.TailBP)}, nil
}
