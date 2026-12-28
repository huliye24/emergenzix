package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
)

const KILSN05MaxSlots = 2048
const KILSN05MaxRuns = 64

type KILSN05Slot struct {
	At            int64
	Split, Regime string
}
type KILSN05Seed struct {
	ID    string
	Value int64
}
type KILSN05Plan struct {
	Scope, Method, Exchangeability, JustificationSHA, SearchSHA, SelectionSHA string
	FrozenAt, Step                                                            int64
	Block, Gap, Embargo, Budget                                               int
	Assets, Features                                                          []string
	Slots                                                                     []KILSN05Slot
	Seeds                                                                     []KILSN05Seed
}
type KILSN05Map struct{ Destination, Source int64 }
type KILSN05Receipt struct {
	SeedID, PlanSHA, MappingSHA, SearchSHA, SelectionSHA, Status string
	Budget, Attempted                                            int
}
type KILSN05Run struct {
	SeedID, MappingSHA, MappingContentSHA, Status string
	RepeatedMapping, IdentityMapping              bool
	Mapping                                       []KILSN05Map
	Attempted                                     int
}
type KILSN05Report struct {
	PlanSHA, Status                                                                  string
	Excluded, Eligible, Failed, Completed, Missing, UniqueMappings, RepeatedMappings int
	Runs                                                                             []KILSN05Run
	ActualVerified, InferentialValid                                                 bool
}

func kILSN05SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kILSN05Token(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}
func kILSN05Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("KILSN05-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func kILSN05List(v []string) bool {
	if len(v) == 0 || len(v) > 128 {
		return false
	}
	seen := map[string]bool{}
	for _, x := range v {
		if !kILSN05Token(x) || seen[x] {
			return false
		}
		seen[x] = true
	}
	return true
}

// Each contiguous development, same-regime segment is separately trimmed on
// both boundaries, then partitioned into complete equal blocks separated by
// omitted gaps. The incomplete tail is excluded rather than padded or mixed.
// A single timestamp map applies to every declared asset and feature.
func KILSN05Build(p KILSN05Plan, receipts []KILSN05Receipt) (KILSN05Report, error) {
	bad := func() (KILSN05Report, error) {
		return KILSN05Report{}, fmt.Errorf("INVALID frozen synthetic null plan")
	}
	if p.Scope != "SYNTHETIC_DEVELOPMENT" || p.Method != "COMMON_ORDERED_BLOCK_PERMUTATION" || (p.Exchangeability != "DECLARED" && p.Exchangeability != "UNKNOWN") || !kILSN05SHA(p.SearchSHA) || !kILSN05SHA(p.SelectionSHA) || (p.Exchangeability == "DECLARED" && !kILSN05SHA(p.JustificationSHA)) || (p.Exchangeability == "UNKNOWN" && p.JustificationSHA != "") || p.FrozenAt <= 0 || p.Step <= 0 || p.Block < 1 || p.Block > KILSN05MaxSlots || p.Gap < 0 || p.Gap > KILSN05MaxSlots || p.Embargo < 0 || p.Embargo > KILSN05MaxSlots || p.Budget < 1 || p.Budget > 1000000 || !kILSN05List(p.Assets) || !kILSN05List(p.Features) || len(p.Slots) < 1 || len(p.Slots) > KILSN05MaxSlots || len(p.Seeds) < 1 || len(p.Seeds) > KILSN05MaxRuns || len(receipts) > len(p.Seeds) {
		return bad()
	}
	for i, v := range p.Slots {
		if v.At <= p.FrozenAt || !kILSN05Token(v.Regime) || (v.Split != "DEVELOPMENT" && v.Split != "TRAIN" && v.Split != "SEALED") {
			return bad()
		}
		if i > 0 && (p.Slots[i-1].At > math.MaxInt64-p.Step || v.At != p.Slots[i-1].At+p.Step) {
			return bad()
		}
	}
	seeds := map[string]bool{}
	seedVals := map[int64]bool{}
	for _, v := range p.Seeds {
		if !kILSN05Token(v.ID) || seeds[v.ID] || seedVals[v.Value] || v.Value < 1 || v.Value > 2147483646 {
			return bad()
		}
		seeds[v.ID] = true
		seedVals[v.Value] = true
	}
	by := map[string]KILSN05Receipt{}
	for _, r := range receipts {
		if !kILSN05Token(r.SeedID) || !seeds[r.SeedID] {
			return bad()
		}
		if _, ok := by[r.SeedID]; ok {
			return bad()
		}
		by[r.SeedID] = r
	}
	// Blocks indexed by independent segment; sealed and train never permuted.
	var groups [][]int
	eligible := 0
	permutable := false
	for lo := 0; lo < len(p.Slots); {
		hi := lo + 1
		for hi < len(p.Slots) && p.Slots[hi].Regime == p.Slots[lo].Regime && p.Slots[hi].Split == p.Slots[lo].Split {
			hi++
		}
		if p.Slots[lo].Split == "DEVELOPMENT" {
			a, b := lo+p.Embargo, hi-p.Embargo
			g := []int{}
			for at := a; at <= b-p.Block; at += p.Block + p.Gap {
				g = append(g, at)
			}
			if len(g) >= 2 {
				permutable = true
			}
			if len(g) > 0 {
				groups = append(groups, g)
				eligible += len(g) * p.Block
			}
		}
		lo = hi
	}
	h := kILSN05Hash(p)
	out := KILSN05Report{PlanSHA: h, Status: "DESCRIPTIVE_ONLY", Eligible: eligible, Excluded: len(p.Slots) - eligible}
	if p.Exchangeability == "DECLARED" && permutable {
		out.Status = "SYNTHETIC_NULL_PLAN_DECLARED_NOT_VERIFIED"
	}
	seenMappings := map[string]bool{}
	for _, seed := range p.Seeds {
		rng := rand.New(rand.NewSource(seed.Value))
		run := KILSN05Run{SeedID: seed.ID, Status: "MISSING"}
		for _, g := range groups {
			perm := rng.Perm(len(g))
			for j, dst := range g {
				src := g[perm[j]]
				for k := 0; k < p.Block; k++ {
					run.Mapping = append(run.Mapping, KILSN05Map{p.Slots[dst+k].At, p.Slots[src+k].At})
				}
			}
		}
		run.MappingContentSHA = kILSN05Hash(run.Mapping)
		run.IdentityMapping = true
		for _, x := range run.Mapping {
			if x.Source != x.Destination {
				run.IdentityMapping = false
				break
			}
		}
		if seenMappings[run.MappingContentSHA] {
			run.RepeatedMapping = true
			out.RepeatedMappings++
		} else {
			seenMappings[run.MappingContentSHA] = true
			out.UniqueMappings++
		}
		run.MappingSHA = kILSN05Hash(struct {
			Plan, Seed string
			Map        []KILSN05Map
		}{h, seed.ID, run.Mapping})
		if r, ok := by[seed.ID]; ok {
			if r.PlanSHA != h || r.MappingSHA != run.MappingSHA || r.SearchSHA != p.SearchSHA || r.SelectionSHA != p.SelectionSHA || r.Budget != p.Budget || r.Attempted < 0 || r.Attempted > p.Budget {
				return bad()
			}
			switch r.Status {
			case "COMPLETE":
				if r.Attempted != p.Budget {
					return bad()
				}
				out.Completed++
			case "FAILED":
				out.Failed++
			default:
				return bad()
			}
			run.Status = r.Status
			run.Attempted = r.Attempted
		} else {
			out.Missing++
		}
		out.Runs = append(out.Runs, run)
	}
	return out, nil
}
