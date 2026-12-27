package strategy

import (
	"math/rand"
	"time"
)

// KILSR07Partition represents a synthetic corpus slice with associated metadata.
// The semantic meaning of the fields follows the requirement for
// "synthetic corpus partitions/difficulty/operation families".
// Empty Name or negative Difficulty are considered invalid.
type KILSR07Partition struct {
	Name       string
	Difficulty int
	Family     string
}

// KILSR07Step is a single learning step in the curriculum.
// At this stage we simply wrap a KILSR07Partition; future extensions can add progress
// state, metadata, etc.
type KILSR07Step struct {
	KILSR07Partition KILSR07Partition
}

// KILSR07Curriculum is the planning object produced by KILSR07BuildCurriculum.
// It contains an ordered slice of Steps, a quota map per difficulty level,
// and counters for failed and invalid partitions detected during construction.
// The design intentionally keeps the fields exportable (capitalized) so they
// can be inspected in tests.
type KILSR07Curriculum struct {
	Steps             []KILSR07Step
	QuotaPerDiff      map[int]int
	FailedExamples    int
	InvalidPartitions int
}

// KILSR07BuildCurriculum builds a deterministic, bounded curriculum schedule from
// the supplied partitions. The returned KILSR07Curriculum includes:
//   - Steps – the order in which the partitions will be presented
//   - QuotaPerDiff – the count of partitions for each difficulty level
//   - FailedExamples – number of duplicate Names detected across partitions
//   - InvalidPartitions – partitions with empty Name or negative Difficulty
//
// The schedule is deterministic for a given seed; callers can supply a
// random seed via the seed parameter. If seed is zero, the current time
// is used.
func KILSR07BuildCurriculum(partitions []KILSR07Partition, seed int64) KILSR07Curriculum {
	// First pass: filter invalids and deduplicate, preserving original order.
	nameSet := make(map[string]struct{})
	unique := make([]KILSR07Partition, 0, len(partitions))
	var dupCount, invalidCount int
	for _, p := range partitions {
		// Detect invalid partitions.
		if p.Name == "" || p.Difficulty < 0 {
			invalidCount++
			continue
		}
		// Detect duplicates based on original order.
		if _, ok := nameSet[p.Name]; ok {
			dupCount++
			continue
		}
		nameSet[p.Name] = struct{}{}
		unique = append(unique, p)
	}

	// Apply deterministic shuffle to the unique slice.
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(unique), func(i, j int) { unique[i], unique[j] = unique[j], unique[i] })

	curriculum := KILSR07Curriculum{
		Steps:             make([]KILSR07Step, 0, len(unique)),
		QuotaPerDiff:      make(map[int]int),
		FailedExamples:    dupCount,
		InvalidPartitions: invalidCount,
	}

	for _, p := range unique {
		curriculum.Steps = append(curriculum.Steps, KILSR07Step{KILSR07Partition: p})
		curriculum.QuotaPerDiff[p.Difficulty]++
	}
	return curriculum
}

// NewKILSR07Curriculum is a convenience wrapper that uses the current UTC timestamp
// as a seed. It is intended to be used in non‑deterministic contexts.
func NewKILSR07Curriculum(partitions []KILSR07Partition) KILSR07Curriculum {
	return KILSR07BuildCurriculum(partitions, time.Now().UTC().UnixNano())
}

// NumSteps returns the total number of scheduled steps.
func (c *KILSR07Curriculum) NumSteps() int { return len(c.Steps) }

// Quota returns the scheduled count for the supplied difficulty level.
func (c *KILSR07Curriculum) Quota(difficulty int) int { return c.QuotaPerDiff[difficulty] }

// Example: quick deterministic schedule creation.
//   parts := []KILSR07Partition{{"p1",1,"opA"},{"p2",2,"opB"}}
//   curr := KILSR07BuildCurriculum(parts, 42)
//   fmt.Printf("%+v", curr)
