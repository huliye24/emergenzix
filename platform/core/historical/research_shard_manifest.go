package historical

import (
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type T900x215Shard struct {
	ID, Experiment, ConfigHash string
	Start, End                 int64
	Outcome                    string
}
type T900x215ShardManifestResult struct {
	Status                                     string
	Expected, Covered, Missing                 int64
	Failed, Pending                            int // shard counts, not seed counts
	SuccessfulSeeds, FailedSeeds, PendingSeeds int64
	CoverageDefined, OutcomesDefined, Overlap  bool
	Complete, AllSuccessful                    bool
}

func T900x215validSHA256(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) || s == strings.Repeat("0", 64) {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32
}
func T900x215validID(s string) bool {
	return len(s) > 0 && len(s) <= 256 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}

// ValidateShardManifest validates the complete structural census before any
// sums. For a structurally valid but overlapping manifest, Covered/Missing
// describe the exact union only; overlap is always INVALID and no outcome
// seed/shard counts are defined because attribution is ambiguous. Missing
// or empty manifests have a valid denominator but can never be complete.
func T900x215ValidateShardManifest(experiment, configHash string, seedStart, seedEnd int64, shards []T900x215Shard) (T900x215ShardManifestResult, error) {
	out := T900x215ShardManifestResult{Status: "INVALID"}
	if !T900x215validID(experiment) || !T900x215validSHA256(configHash) || seedStart < 0 || seedEnd <= seedStart ||
		seedEnd > 1<<62 || len(shards) > 100000 {
		return out, errors.New("invalid manifest bounds or identity")
	}
	out.Expected = seedEnd - seedStart
	seen := map[string]bool{}
	cp := append([]T900x215Shard(nil), shards...)
	for _, s := range cp {
		if !T900x215validID(s.ID) || seen[s.ID] || s.Experiment != experiment || s.ConfigHash != configHash ||
			s.Start < seedStart || s.End > seedEnd || s.End <= s.Start {
			return out, errors.New("invalid duplicate or out-of-scope shard")
		}
		switch s.Outcome {
		case "success", "failed", "pending":
		default:
			return out, errors.New("invalid shard outcome")
		}
		seen[s.ID] = true
	}
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].Start != cp[j].Start {
			return cp[i].Start < cp[j].Start
		}
		if cp[i].End != cp[j].End {
			return cp[i].End < cp[j].End
		}
		return cp[i].ID < cp[j].ID
	})
	// Union sweep: each seed counted at most once regardless of shard ordering.
	// Because ranges stay within [seedStart,seedEnd), all sums <= Expected.
	cursor := seedStart
	for _, s := range cp {
		if s.Start < cursor {
			out.Overlap = true
		}
		if s.End > cursor {
			left := cursor
			if s.Start > left {
				left = s.Start
			}
			out.Covered += s.End - left
			cursor = s.End
		}
	}
	out.CoverageDefined = true
	out.Missing = out.Expected - out.Covered
	if out.Overlap {
		return out, errors.New("overlapping shard ranges")
	}
	out.OutcomesDefined = true
	for _, s := range cp {
		n := s.End - s.Start
		switch s.Outcome {
		case "success":
			out.SuccessfulSeeds += n
		case "failed":
			out.Failed++
			out.FailedSeeds += n
		case "pending":
			out.Pending++
			out.PendingSeeds += n
		}
	}
	out.Complete = out.Missing == 0 && out.Covered == out.Expected
	out.AllSuccessful = out.Complete && out.SuccessfulSeeds == out.Expected
	if !out.Complete {
		out.Status = "INCOMPLETE_COVERAGE"
	} else if out.AllSuccessful {
		out.Status = "COMPLETE"
	} else {
		out.Status = "INCOMPLETE_OUTCOMES"
	}
	return out, nil
}
