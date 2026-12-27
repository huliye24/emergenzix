package strategy

import (
	"container/heap"
	"errors"
	"math"
)

// KILMT07TopKAccumulator is a bounded top‑k terminal‑value accumulator.
// It keeps the largest k finite values, rejects NaN / Inf, enforces
// attempt‑id idempotency, and records counts of known/unknown/negative/etc.
// Public API names are prefixed with KILMT07.

type KILMT07TopKAccumulator struct {
	k           int
	beta        float64
	heap        kilmt07MinFloatHeap
	sumTopK     float64
	seenIDs     map[string]struct{}
	knownCount  int
	unknownCnt  int
	negativeCnt int
	zeroCnt     int
}

func NewKILMT07TopKAccumulator(k int, beta float64) (*KILMT07TopKAccumulator, error) {
	if k <= 0 {
		return nil, errors.New("k must be > 0")
	}
	if beta < 0.0 || beta > 1.0 {
		return nil, errors.New("beta must be between 0 and 1")
	}
	return &KILMT07TopKAccumulator{
		k:       k,
		beta:    beta,
		seenIDs: make(map[string]struct{}),
		heap:    make(kilmt07MinFloatHeap, 0),
	}, nil
}

// Add inserts a value with the given receipt id and a flag indicating
// whether the value is a known finite reward. Unknown values are ignored.
func (a *KILMT07TopKAccumulator) Add(id string, value float64, known bool) error {
	if known {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return errors.New("known value must be finite")
		}
		if _, ok := a.seenIDs[id]; ok {
			return nil // idempotent: ignore duplicate
		}
		a.seenIDs[id] = struct{}{}
		a.knownCount++
		if value < 0 {
			a.negativeCnt++
		} else if value == 0 {
			a.zeroCnt++
		}
		// maintain top‑k heap
		if len(a.heap) < a.k {
			heap.Push(&a.heap, value)
			a.sumTopK += value
		} else if value > a.heap[0] {
			old := a.heap[0]
			a.sumTopK = a.sumTopK - old + value
			heap.Pop(&a.heap)
			heap.Push(&a.heap, value)
		}
	} else {
		a.unknownCnt++
	}
	return nil
}

// Support returns the number of known values that have been considered.
func (a *KILMT07TopKAccumulator) Support() int { return a.knownCount }

// Max returns the maximum value among the top‑k. If no known values, returns NaN.
func (a *KILMT07TopKAccumulator) Max() float64 {
	if len(a.heap) == 0 {
		return math.NaN()
	}
	max := a.heap[0]
	for _, v := range a.heap {
		if v > max {
			max = v
		}
	}
	return max
}

// Mean returns the mean of the current top‑k values. If no values, NaN.
func (a *KILMT07TopKAccumulator) Mean() float64 {
	if len(a.heap) == 0 {
		return math.NaN()
	}
	return a.sumTopK / float64(len(a.heap))
}

// Blended returns β·mean + (1−β)·max.
func (a *KILMT07TopKAccumulator) Blended() float64 {
	if len(a.heap) == 0 {
		return math.NaN()
	}
	return a.beta*a.Mean() + (1.0-a.beta)*a.Max()
}

// NegativeCount returns how many known values were negative.
func (a *KILMT07TopKAccumulator) NegativeCount() int { return a.negativeCnt }

// ZeroCount returns how many known values were zero.
func (a *KILMT07TopKAccumulator) ZeroCount() int { return a.zeroCnt }

// UnknownCount returns how many unknown values were added.
func (a *KILMT07TopKAccumulator) UnknownCount() int { return a.unknownCnt }

// IsComplete indicates whether the accumulator has collected k known values.
func (a *KILMT07TopKAccumulator) IsComplete() bool { return len(a.heap) == a.k }

// internal min‑heap implementation for float64

type kilmt07MinFloatHeap []float64

func (h kilmt07MinFloatHeap) Len() int           { return len(h) }
func (h kilmt07MinFloatHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h kilmt07MinFloatHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *kilmt07MinFloatHeap) Push(x interface{}) {
	*h = append(*h, x.(float64))
}
func (h *kilmt07MinFloatHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}
