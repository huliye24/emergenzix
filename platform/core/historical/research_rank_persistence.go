package historical

import (
	"errors"
	"math"
	"sort"
	"strings"
)

// TurnoverResult holds metrics for comparing top‑k rankings over two windows.
// Candidate IDs are strings; score values are float64.
// All ID sets must be identical and non-empty.
// k must be >=1 and <=size of universe.
// The function does not mutate the input maps.
const T900x173MaxCandidates = 100000

type T900x173RankEntry struct {
	ID    string
	Score float64
}

// Use the slice entry point before collapsing IDs if source rows may contain
// duplicates. The legacy map entry point cannot observe duplicates erased by
// the caller. Both enforce identical nonblank canonical candidate universes.
func T900x173TurnoverEntries(k int, a, b []T900x173RankEntry) (*T900x173TurnoverResult, error) {
	if len(a) == 0 || len(a) > T900x173MaxCandidates || len(b) != len(a) {
		return nil, errors.New("invalid candidate count")
	}
	convert := func(xs []T900x173RankEntry) (map[string]float64, error) {
		m := make(map[string]float64, len(xs))
		for _, x := range xs {
			if _, ok := m[x.ID]; ok {
				return nil, errors.New("duplicate candidate")
			}
			m[x.ID] = x.Score
		}
		return m, nil
	}
	ma, e := convert(a)
	if e != nil {
		return nil, e
	}
	mb, e := convert(b)
	if e != nil {
		return nil, e
	}
	return T900x173Turnover(k, ma, mb)
}

type T900x173TurnoverResult struct {
	N, K                int
	IntersectCount      int
	UnionCount          int
	Jaccard             float64
	RetainedFraction    float64
	ReplacementFraction float64
	Entered             []string
	Exited              []string
	TopK1               []string
	TopK2               []string
	TiedCount1          int
	TiedCount2          int
}

// Turnover compares the top‑k of two windows of candidate scores.
func T900x173Turnover(k int, a, b map[string]float64) (*T900x173TurnoverResult, error) {
	if a == nil || b == nil {
		return nil, errors.New("score maps cannot be nil")
	}
	if len(a) == 0 || len(b) == 0 || len(a) > T900x173MaxCandidates || len(b) > T900x173MaxCandidates {
		return nil, errors.New("score maps cannot be empty")
	}
	if len(a) != len(b) {
		return nil, errors.New("candidate universes differ in size")
	}
	for id, sa := range a {
		if len(id) == 0 || len(id) > 128 || strings.TrimSpace(id) != id {
			return nil, errors.New("invalid candidate ID")
		}
		sb, ok := b[id]
		if !ok {
			return nil, errors.New("candidate universe mismatched")
		}
		if T900x173isNonFinite(sa) || T900x173isNonFinite(sb) {
			return nil, errors.New("non‑finite score in window")
		}
	}
	n := len(a)
	if k < 1 || k > n {
		return nil, errors.New("k out of bounds")
	}
	top1, tie1, err := T900x173topK(a, k)
	if err != nil {
		return nil, err
	}
	top2, tie2, err := T900x173topK(b, k)
	if err != nil {
		return nil, err
	}
	set1 := make(map[string]struct{}, k)
	for _, id := range top1 {
		set1[id] = struct{}{}
	}
	set2 := make(map[string]struct{}, k)
	for _, id := range top2 {
		set2[id] = struct{}{}
	}
	intersect := 0
	for id := range set1 {
		if _, ok := set2[id]; ok {
			intersect++
		}
	}
	union := len(set1) + len(set2) - intersect
	var jaccard float64
	if union > 0 {
		jaccard = float64(intersect) / float64(union)
	}
	retained := float64(intersect) / float64(k)
	replacement := float64(k-intersect) / float64(k)
	entered := make([]string, 0, k)
	for id := range set2 {
		if _, ok := set1[id]; !ok {
			entered = append(entered, id)
		}
	}
	exited := make([]string, 0, k)
	for id := range set1 {
		if _, ok := set2[id]; !ok {
			exited = append(exited, id)
		}
	}
	sort.Strings(entered)
	sort.Strings(exited)
	res := &T900x173TurnoverResult{
		N: n, K: k,
		IntersectCount:      intersect,
		UnionCount:          union,
		Jaccard:             jaccard,
		RetainedFraction:    retained,
		ReplacementFraction: replacement,
		Entered:             entered,
		Exited:              exited,
		TopK1:               top1,
		TopK2:               top2,
		TiedCount1:          tie1,
		TiedCount2:          tie2,
	}
	return res, nil
}

func T900x173topK(scores map[string]float64, k int) ([]string, int, error) {
	type kv struct {
		id    string
		score float64
	}
	kvs := make([]kv, 0, len(scores))
	for id, s := range scores {
		if T900x173isNonFinite(s) {
			return nil, 0, errors.New("non‑finite score for id: " + id)
		}
		kvs = append(kvs, kv{id: id, score: s})
	}
	sort.Slice(kvs, func(i, j int) bool {
		if kvs[i].score == kvs[j].score {
			return kvs[i].id < kvs[j].id
		}
		return kvs[i].score > kvs[j].score
	})
	if k <= 0 || k > len(kvs) {
		return nil, 0, errors.New("k out of bounds in topK")
	}
	top := make([]string, 0, k)
	for i := 0; i < k; i++ {
		top = append(top, kvs[i].id)
	}
	cutoffScore := kvs[k-1].score
	tieCount := 0
	for _, kv := range kvs {
		if kv.score == cutoffScore {
			tieCount++
		}
	}
	return top, tieCount, nil
}

func T900x173isNonFinite(v float64) bool {
	return math.IsNaN(v) || math.IsInf(v, 0)
}

// End of file
