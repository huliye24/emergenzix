package historical

import (
	"encoding/hex"
	"sort"
	"strings"
)

type SeedPlan struct {
	Experiment, Fingerprint string
	Start, End              int64
}
type SeedShard struct {
	SeedPlan
	ID        string
	Succeeded bool
}
type ShardCoverage struct {
	Expected, Covered, Missing, Successful, Failed int64
	Overlap, Invalid, Complete, AllSucceeded       bool
}

func CheckSeedShards(plan SeedPlan, shards []SeedShard) ShardCoverage {
	r := ShardCoverage{Invalid: true}
	if len(shards) > 100000 || strings.TrimSpace(plan.Experiment) == "" || plan.Start < 0 || plan.End <= plan.Start || len(plan.Fingerprint) != 64 || strings.ToLower(plan.Fingerprint) != plan.Fingerprint {
		return r
	}
	if _, e := hex.DecodeString(plan.Fingerprint); e != nil {
		return r
	}
	r.Expected = plan.End - plan.Start
	v := append([]SeedShard(nil), shards...)
	sort.Slice(v, func(i, j int) bool { return v[i].Start < v[j].Start })
	seen := map[string]bool{}
	end := plan.Start
	for _, s := range v {
		if s.Experiment != plan.Experiment || s.Fingerprint != plan.Fingerprint || strings.TrimSpace(s.ID) == "" || seen[s.ID] || s.Start < plan.Start || s.Start >= s.End || s.End > plan.End {
			return r
		}
		if s.Start < end {
			r.Overlap = true
			return r
		}
		seen[s.ID] = true
		end = s.End
		n := end - s.Start
		r.Covered += n
		if s.Succeeded {
			r.Successful += n
		} else {
			r.Failed += n
		}
	}
	r.Invalid = false
	r.Missing = r.Expected - r.Covered
	r.Complete = r.Missing == 0
	r.AllSucceeded = r.Complete && r.Failed == 0
	return r
}
