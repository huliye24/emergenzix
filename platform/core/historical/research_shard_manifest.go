package historical

import (
	"encoding/hex"
	"errors"
	"sort"
)

type T900x215Shard struct {
	ID         string
	Experiment string
	ConfigHash string
	Start      int64
	End        int64
	Outcome    string
}

type T900x215ShardManifestResult struct {
	Status        string
	Expected      int64
	Covered       int64
	Missing       int64
	Failed        int
	Pending       int
	Complete      bool
	AllSuccessful bool
}

func T900x215validSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 {
		return false
	}
	return true
}

// ValidateShardManifest verifies exactly-once coverage of a frozen seed range
// using bounded arithmetic and a defensive deterministic copy of shards.
func T900x215ValidateShardManifest(experiment, configHash string, seedStart, seedEnd int64, shards []T900x215Shard) (T900x215ShardManifestResult, error) {
	out := T900x215ShardManifestResult{Status: "INVALID"}
	if experiment == "" || !T900x215validSHA256(configHash) || seedStart < 0 || seedEnd <= seedStart || len(shards) == 0 ||
		seedEnd-seedStart <= 0 || seedEnd > 1<<62 || len(shards) > 100000 {
		return out, errors.New("invalid manifest bounds or identity")
	}
	out.Expected = seedEnd - seedStart
	seen := map[string]bool{}
	cp := make([]T900x215Shard, len(shards))
	copy(cp, shards)
	for i, s := range cp {
		if s.ID == "" || seen[s.ID] || s.Experiment != experiment || s.ConfigHash != configHash ||
			s.Start < seedStart || s.End > seedEnd || s.End <= s.Start || s.Start < 0 {
			return out, errors.New("invalid, duplicate or out-of-scope shard")
		}
		switch s.Outcome {
		case "success", "failed", "pending":
		default:
			return out, errors.New("invalid shard outcome")
		}
		seen[s.ID] = true
		cp[i] = s
	}
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].Start == cp[j].Start {
			return cp[i].End < cp[j].End
		}
		return cp[i].Start < cp[j].Start
	})
	cursor := seedStart
	for _, s := range cp {
		if s.Start < cursor {
			return out, errors.New("overlapping shard ranges")
		}
		if s.Start > cursor {
			out.Missing += s.Start - cursor
		}
		if s.End > cursor {
			out.Covered += s.End - s.Start
			cursor = s.End
		}
		switch s.Outcome {
		case "failed":
			out.Failed++
		case "pending":
			out.Pending++
		}
	}
	if cursor < seedEnd {
		out.Missing += seedEnd - cursor
	}
	out.Complete = out.Missing == 0 && out.Covered == out.Expected
	if out.Complete {
		out.Status = "COMPLETE"
		out.AllSuccessful = out.Failed == 0 && out.Pending == 0
		if out.Failed > 0 || out.Pending > 0 {
			out.Status = "INCOMPLETE_OUTCOMES"
		}
	} else {
		out.Status = "INCOMPLETE_COVERAGE"
	}
	return out, nil
}
