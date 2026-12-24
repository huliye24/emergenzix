package historical

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// TournamentResult holds the result of a tournament cycle analysis.
// CycleTriples contains all sorted witness triples of directed 3-cycles.
// Counts are per the analysis of all unordered triples of the candidate set.
// TotalTriples is nC3.
// In case of an error during input validation, the function returns an
// empty result and the error.

type TournamentResult struct {
	CycleTriples [][]string
	CycleCount   int
	AcyclicCount int
	TieCount     int
	UnknownCount int
	TotalTriples int
}

// AnalyzeTournament receives a candidate ID list and a map of unordered pair
// outcomes. Keys must be formatted as "ID1:ID2" with IDs sorted lexicographically.
// Values can be one of:
//   - the winner ID (must be one of the two IDs)
//   - the string "Tie" (case insensitive)
//
// If a key is missing, the pair is considered unknown.
// The function validates the input against the constraints described in the problem
// specification and returns a TournamentResult or an error on validation failure.
func AnalyzeTournament(candidates []string, outcomes map[string]string) (TournamentResult, error) {
	// Basic validation: count of candidates
	n := len(candidates)
	if n < 2 || n > 100 {
		return TournamentResult{}, fmt.Errorf("candidate count %d outside allowed range [2,100]", n)
	}

	// Ensure unique non‑blank IDs
	idSet := make(map[string]bool, n)
	for _, id := range candidates {
		if strings.TrimSpace(id) == "" || strings.Contains(id, ":") || strings.EqualFold(id, "tie") {
			return TournamentResult{}, errors.New("candidate IDs must be non‑blank")
		}
		if idSet[id] {
			return TournamentResult{}, fmt.Errorf("duplicate candidate ID %s", id)
		}
		idSet[id] = true
	}

	// Map ID to index for matrix lookup
	idx := make(map[string]int, n)
	for i, id := range candidates {
		idx[id] = i
	}

	// Matrices for known outcomes
	win := make([][]bool, n)
	tie := make([][]bool, n)
	for i := 0; i < n; i++ {
		win[i] = make([]bool, n)
		tie[i] = make([]bool, n)
	}

	// Validate outcome keys
	for key, val := range outcomes {
		// key format must be ID1:ID2
		parts := splitPairKey(key)
		if len(parts) != 2 {
			return TournamentResult{}, fmt.Errorf("invalid key format %s", key)
		}
		a, b := parts[0], parts[1]
		if a == b {
			return TournamentResult{}, fmt.Errorf("self‑edge detected %s", key)
		}
		iIdx, aOk := idx[a]
		jIdx, bOk := idx[b]
		if !aOk || !bOk {
			return TournamentResult{}, fmt.Errorf("pair contains unknown ID %s", key)
		}
		// Ensure key is sorted lexicographically to match our convention
		sortedKey := fmt.Sprintf("%s:%s", minString(a, b), maxString(a, b))
		if key != sortedKey {
			return TournamentResult{}, fmt.Errorf("key %s is not sorted; expected %s", key, sortedKey)
		}
		// Process outcome
		v := val
		switch {
		case v == "Tie" || v == "tie" || v == "TIE":
			tie[iIdx][jIdx] = true
			tie[jIdx][iIdx] = true
		case v == a:
			win[iIdx][jIdx] = true
		case v == b:
			win[jIdx][iIdx] = true
		default:
			return TournamentResult{}, fmt.Errorf("invalid outcome %s for pair %s", v, key)
		}
	}

	// Now iterate over all unordered triples
	res := TournamentResult{}
	res.TotalTriples = combinatorialC(n, 3)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				// Check ties first
				// An explicit tie takes precedence over an unknown edge.
				if tie[i][j] || tie[i][k] || tie[j][k] {
					res.TieCount++
					continue
				}
				// Determine unknowns
				unk := !win[i][j] && !win[j][i] || !win[i][k] && !win[k][i] || !win[j][k] && !win[k][j]
				if unk {
					res.UnknownCount++
					continue
				}
				// All pairs known and no ties
				// Determine if directed cycle
				if (win[i][j] && win[j][k] && win[k][i]) ||
					(win[j][i] && win[k][j] && win[i][k]) {
					// cycle detected
					res.CycleCount++
					triple := []string{candidates[i], candidates[j], candidates[k]}
					sort.Strings(triple)
					res.CycleTriples = append(res.CycleTriples, triple)
				} else {
					res.AcyclicCount++
				}
			}
		}
	}
	// Sort cycles for deterministic output
	sort.Slice(res.CycleTriples, func(p, q int) bool {
		for idx := 0; idx < 3; idx++ {
			if res.CycleTriples[p][idx] != res.CycleTriples[q][idx] {
				return res.CycleTriples[p][idx] < res.CycleTriples[q][idx]
			}
		}
		return false
	})
	return res, nil
}

// Helper: split key into two parts.
func splitPairKey(key string) []string {
	var parts []string
	start := 0
	for i, ch := range key {
		if ch == ':' {
			parts = append(parts, key[start:i])
			start = i + 1
			break
		}
	}
	if start < len(key) {
		parts = append(parts, key[start:])
	}
	return parts
}

// Helper: combinatorial C(n, k) for small n.
func combinatorialC(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k == 0 || k == n {
		return 1
	}
	if k > n-k {
		k = n - k
	}
	res := 1
	for i := 1; i <= k; i++ {
		res = res * (n - k + i) / i
	}
	return res
}

func minString(a, b string) string {
	if a <= b {
		return a
	}
	return b
}

func maxString(a, b string) string {
	if a >= b {
		return a
	}
	return b
}

type TournamentEdge struct{ Contract, Left, Right, Winner string }

// TournamentCensus requires a single declared experiment. Missing pairs remain unknown.
func TournamentCensus(contract string, ids []string, edges []TournamentEdge) (TournamentResult, error) {
	bad := errors.New("invalid tournament contract or duplicate")
	if contract == "" || len(edges) > 4950 {
		return TournamentResult{}, bad
	}
	m := map[string]string{}
	for _, e := range edges {
		if e.Contract != contract || strings.Contains(e.Left+e.Right, ":") {
			return TournamentResult{}, bad
		}
		k := minString(e.Left, e.Right) + ":" + maxString(e.Left, e.Right)
		if _, ok := m[k]; ok {
			return TournamentResult{}, bad
		}
		m[k] = e.Winner
	}
	return AnalyzeTournament(ids, m)
}
