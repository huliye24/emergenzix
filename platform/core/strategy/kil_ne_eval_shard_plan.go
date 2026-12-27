package strategy

// PlanNeShardPlan determines deterministic coalesced shards of candidate IDs
// for a CPU worker pool. The function takes a frozen ordered slice of candidate
// identifiers, a slice of known worker capacities, and an optional maximum
// number of jobs per shard. Each worker receives up to its capacity or the
// maxJobsPerShard, whichever is smaller. The assignment is deterministic
// and preserves the order of the input candidates.
//
// If the workerCap slice is empty, the function returns an error indicating
// unknown worker capacity.
//
// The function returns two values:
//   - shards: a slice of shards where each shard is the subset of candidates
//     assigned to a particular worker.
//   - remainder: a slice of candidate IDs that could not be scheduled due to
//     capacity limits.
//
// The function is safe for concurrent use.
func KILNE22PlanNeShardPlan(candidates []string, workerCaps []int, maxJobsPerShard int) ([][]string, []string, error) {
	if len(workerCaps) == 0 {
		return nil, nil, &KILNE22unknownWorkerCapacity{len(candidates)}
	}

	shards := make([][]string, 0, len(workerCaps))
	remainder := make([]string, 0, len(candidates))
	idx := 0
	for w := 0; w < len(workerCaps) && idx < len(candidates); w++ {
		cap := workerCaps[w]
		if cap <= 0 {
			continue
		}
		remainingCap := cap
		for remainingCap > 0 && idx < len(candidates) {
			take := remainingCap
			if maxJobsPerShard > 0 && take > maxJobsPerShard {
				take = maxJobsPerShard
			}
			end := idx + take
			if end > len(candidates) {
				end = len(candidates)
			}
			shard := make([]string, end-idx)
			copy(shard, candidates[idx:end])
			shards = append(shards, shard)
			idx = end
			remainingCap -= take
			if end == len(candidates) {
				break
			}
		}
	}
	if idx < len(candidates) {
		remainder = candidates[idx:]
	}
	return shards, remainder, nil
}

// unknownWorkerCapacity is returned when the worker capacity slice is empty.
// This indicates that the caller provided insufficient capacity information.
// It implements the error interface.
type KILNE22unknownWorkerCapacity struct {
	candidateCount int
}

func (e *KILNE22unknownWorkerCapacity) Error() string {
	return "unknown worker capacity provided; cannot schedule jobs"
}

// Example usage:
//
//    candidates := []string{"cand1", "cand2", "cand3"}
//    caps := []int{2, 1}
//    shards, rem, err := PlanNeShardPlan(candidates, caps, 2)
//    // shards will contain: [["cand1", "cand2"], ["cand3"]], rem empty.
