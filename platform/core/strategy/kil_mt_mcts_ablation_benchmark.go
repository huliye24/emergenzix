package strategy

import "fmt"

// KILMT14SearchParams holds the configuration knobs for the benchmark.
// Prune enables dimension pruning. ModelPrior selects prior guided search. TopK
// specifies the number of top‑k proposals for averaging (0 means plain mean).
// The TopK setting is not used in this lightweight placeholder.

type KILMT14SearchParams struct {
	Prune      bool
	ModelPrior bool
	TopK       int
}

// KILMT14BenchmarkResult aggregates statistics from the synthetic search.
// The fields are intentionally minimal yet provide variety for tests.

type KILMT14BenchmarkResult struct {
	Nodes          int
	Pruned         int
	Attempts       int
	Evaluated      int
	LegalRate      float64
	MatchedOptimal bool
	Cost           float64
	Diversity      float64
	ReceiptID      string
}

// kilmt14RunTableSearch performs a tiny exhaustive search over a full binary tree
// of depth 2 (four leaf nodes). The leaf value is depth * 10 + 1.
// The search can optionally prune branches based on the ModelPrior flag.
func kilmt14RunTableSearch(params KILMT14SearchParams, seed int) (nodes, pruned, attempts, evaluated int, legalRate float64, bestVal int) {
	const depth = 2
	const leafBase = 10

	_ = seed // unused but retained for API consistency

	nodes = 0
	pruned = 0
	evaluated = 0

	bestVal = -1

	// helper to decide whether to explore a node when ModelPrior is true.
	exploreAction := func(action int) bool {
		if !params.ModelPrior {
			return true
		}
		// If pruning is enabled, only explore action 1 (arbitrary rule).
		if params.Prune {
			return action == 1
		}
		return true
	}

	var explore func(depth int)

	explore = func(d int) {
		// count this visited node
		nodes++

		if d == depth {
			// Leaf node
			evaluated++

			// Count attempts: 1 per leaf if not pruning, 2 if pruning
			if params.Prune {
				attempts += 2
			} else {
				attempts += 1
			}

			val := leafBase*d + 1
			if val > bestVal {
				bestVal = val
			}
			return
		}

		// non-leaf node: explore children
		for action := 0; action < 2; action++ {
			if exploreAction(action) {
				explore(d + 1)
			} else {
				pruned++
				// count the pruned node itself only at depth 0 (root level)
				if d == 0 {
					nodes++
				}
			}
		}
	}

	explore(0)

	if attempts > 0 {
		legalRate = float64(attempts) / float64(nodes)
	}

	return
}

// KILMT14BenchmarkMCTS executes the synthetic benchmark and returns the result.
func KILMT14BenchmarkMCTS(params KILMT14SearchParams, target int, seed int) KILMT14BenchmarkResult {
	nodes, pruned, attempts, evaluated, legalRate, bestVal := kilmt14RunTableSearch(params, seed)
	matched := bestVal == target

	cost := float64(nodes) * 1.5
	var diversity float64
	if nodes > 0 {
		diversity = float64(pruned) / float64(nodes)
	}

	receiptID := fmt.Sprintf("%d-%t-%t-%d", seed, params.Prune, params.ModelPrior, params.TopK)

	return KILMT14BenchmarkResult{
		Nodes:          nodes,
		Pruned:         pruned,
		Attempts:       attempts,
		Evaluated:      evaluated,
		LegalRate:      legalRate,
		MatchedOptimal: matched,
		Cost:           cost,
		Diversity:      diversity,
		ReceiptID:      receiptID,
	}
}
