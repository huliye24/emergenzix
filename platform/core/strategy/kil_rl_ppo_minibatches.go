package strategy

import (
	"errors"
	"math"
	"math/rand"
)

type KILRL20Sample struct {
	ID        string
	LogProb   float64
	Advantage float64
}

type KILRL20Batch struct {
	Epoch      int
	BatchIndex int
	SampleIDs  []string
	LogProbs   []float64
	Advantages []float64
}

type KILRL20Schedule struct {
	BatchDigest   string
	Seed          int64
	Epochs        int
	MinibatchSize int
	Batches       []KILRL20Batch
	TotalUpdates  int
}

// KILRL20Build creates a deterministic frozen-batch epoch/minibatch schedule.
// It does not sample trajectories or evaluate anything.
func KILRL20Build(batchDigest string, seed int64, epochs, minibatchSize, maxUpdates int, samples []KILRL20Sample) (KILRL20Schedule, error) {
	out := KILRL20Schedule{BatchDigest: batchDigest, Seed: seed, Epochs: epochs, MinibatchSize: minibatchSize}
	if batchDigest == "" || epochs <= 0 || minibatchSize <= 0 || maxUpdates < 0 || len(samples) == 0 || len(samples) > 100000 {
		return out, errors.New("invalid batch or schedule bounds")
	}
	if epochs > 1000 || int64(epochs)*int64(len(samples)) > 10_000_000 {
		return out, errors.New("schedule exceeds bounded work")
	}
	seen := map[string]bool{}
	for _, s := range samples {
		if s.ID == "" || seen[s.ID] || math.IsNaN(s.LogProb) || math.IsInf(s.LogProb, 0) ||
			math.IsNaN(s.Advantage) || math.IsInf(s.Advantage, 0) {
			return out, errors.New("invalid or duplicate sample")
		}
		seen[s.ID] = true
	}
	if maxUpdates == 0 {
		maxUpdates = math.MaxInt
	}
	for epoch := 0; epoch < epochs && len(out.Batches) < maxUpdates; epoch++ {
		idx := make([]int, len(samples))
		for i := range idx {
			idx[i] = i
		}
		r := rand.New(rand.NewSource(seed + int64(epoch)*1_000_003))
		r.Shuffle(len(idx), func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })
		batchIndex := 0
		for start := 0; start < len(idx); start += minibatchSize {
			if len(out.Batches) >= maxUpdates {
				break
			}
			end := start + minibatchSize
			if end > len(idx) {
				end = len(idx)
			}
			b := KILRL20Batch{Epoch: epoch, BatchIndex: batchIndex}
			for _, j := range idx[start:end] {
				b.SampleIDs = append(b.SampleIDs, samples[j].ID)
				b.LogProbs = append(b.LogProbs, samples[j].LogProb)
				b.Advantages = append(b.Advantages, samples[j].Advantage)
			}
			out.Batches = append(out.Batches, b)
			batchIndex++
		}
	}
	out.TotalUpdates = len(out.Batches)
	return out, nil
}

// KILRL20Resume returns only the remaining scheduled updates; it never adds
// extra updates or regenerates a different sample order.
func KILRL20Resume(s KILRL20Schedule, completedUpdates int) (KILRL20Schedule, error) {
	if completedUpdates < 0 || completedUpdates > len(s.Batches) {
		return KILRL20Schedule{}, errors.New("invalid completed update count")
	}
	out := s
	out.Batches = append([]KILRL20Batch(nil), s.Batches[completedUpdates:]...)
	out.TotalUpdates = len(out.Batches)
	return out, nil
}
