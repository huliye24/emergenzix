package strategy

import (
	"errors"
	"fmt"
	"math"
)

type KILSR08Op int

const (
	KILSR08Identity KILSR08Op = iota
	KILSR08Add
	KILSR08Mul
	KILSR08SinBounded
)

type KILSR08Node struct {
	KILSR08Op KILSR08Op
	InIdx     []int
}

type KILSR08Network struct {
	nodes      []KILSR08Node
	inputCount int
}

func NewKILSR08Network(nodes []KILSR08Node) (*KILSR08Network, error) {
	if len(nodes) == 0 {
		return nil, errors.New("nodes empty")
	}
	maxExt := -1
	for _, n := range nodes {
		for _, idx := range n.InIdx {
			if idx >= len(nodes) && idx > maxExt {
				maxExt = idx
			}
		}
	}
	if maxExt < 0 {
		return nil, errors.New("no external inputs")
	}
	inputCount := maxExt + 1

	for i, n := range nodes {
		for _, idx := range n.InIdx {
			if idx < 0 {
				return nil, fmt.Errorf("node %d negative index", i)
			}
			if idx >= len(nodes) {
				if idx >= inputCount {
					return nil, fmt.Errorf("node %d out-of-range external input", i)
				}
				// external input: allowed regardless of ordering
				continue
			}
			// Treat indices < len(nodes) as references to other nodes.
			if idx >= i {
				return nil, fmt.Errorf("node %d references later node", i)
			}
		}
		want := 0
		switch n.KILSR08Op {
		case KILSR08Identity, KILSR08SinBounded:
			want = 1
		case KILSR08Add, KILSR08Mul:
			want = 2
		}
		if len(n.InIdx) != want {
			return nil, fmt.Errorf("node %d wrong operand count", i)
		}
	}

	return &KILSR08Network{nodes: nodes, inputCount: inputCount}, nil
}

func kilsr08BoundedSine(x float64) float64 {
	v := math.Sin(x)
	if v > 1 {
		return 1
	}
	if v < -1 {
		return -1
	}
	return v
}

func (n *KILSR08Network) Forward(in []float64) (float64, error) {
	if len(in) < n.inputCount {
		return 0, fmt.Errorf("insufficient inputs")
	}
	vals := make([]float64, len(n.nodes))
	for i, node := range n.nodes {
		getVal := func(idx int) float64 {
			if idx < len(n.nodes) && idx < i {
				return vals[idx]
			}
			return in[idx]
		}
		switch node.KILSR08Op {
		case KILSR08Identity, KILSR08SinBounded:
			vals[i] = getVal(node.InIdx[0])
			if node.KILSR08Op == KILSR08SinBounded {
				vals[i] = kilsr08BoundedSine(vals[i])
			}
		case KILSR08Add:
			vals[i] = getVal(node.InIdx[0]) + getVal(node.InIdx[1])
		case KILSR08Mul:
			vals[i] = getVal(node.InIdx[0]) * getVal(node.InIdx[1])
		}
		if math.IsNaN(vals[i]) || math.IsInf(vals[i], 0) {
			return 0, fmt.Errorf("non‑finite at node")
		}
	}
	return vals[len(vals)-1], nil
}

func (n *KILSR08Network) Grad(in []float64) ([]float64, error) {
	if len(in) < n.inputCount {
		return nil, fmt.Errorf("insufficient inputs")
	}
	vals := make([]float64, len(n.nodes))
	getVal := func(idx int) float64 {
		if idx < len(n.nodes) {
			return vals[idx]
		}
		return in[idx]
	}
	for i, node := range n.nodes {
		switch node.KILSR08Op {
		case KILSR08Identity, KILSR08SinBounded:
			vals[i] = getVal(node.InIdx[0])
			if node.KILSR08Op == KILSR08SinBounded {
				vals[i] = kilsr08BoundedSine(vals[i])
			}
		case KILSR08Add:
			vals[i] = getVal(node.InIdx[0]) + getVal(node.InIdx[1])
		case KILSR08Mul:
			vals[i] = getVal(node.InIdx[0]) * getVal(node.InIdx[1])
		}
	}
	grads := make([]float64, len(n.nodes))
	gradsOut := make([]float64, n.inputCount)
	grads[len(grads)-1] = 1
	for i := len(n.nodes) - 1; i >= 0; i-- {
		node := n.nodes[i]
		local := grads[i]
		switch node.KILSR08Op {
		case KILSR08Identity, KILSR08SinBounded:
			src := node.InIdx[0]
			if src < len(n.nodes) {
				if src < i {
					grads[src] += local
				} else {
					gradsOut[src] += local
				}
			} else {
				gradsOut[src] += local
			}
		case KILSR08Add:
			for _, src := range node.InIdx {
				if src < len(n.nodes) {
					if src < i {
						grads[src] += local
					} else {
						gradsOut[src] += local
					}
				} else {
					gradsOut[src] += local
				}
			}
		case KILSR08Mul:
			aIdx := node.InIdx[0]
			bIdx := node.InIdx[1]
			aVal := getVal(aIdx)
			bVal := getVal(bIdx)
			if aIdx < len(n.nodes) {
				if aIdx < i {
					grads[aIdx] += local * bVal
				} else {
					gradsOut[aIdx] += local * bVal
				}
			} else {
				gradsOut[aIdx] += local * bVal
			}
			if bIdx < len(n.nodes) {
				if bIdx < i {
					grads[bIdx] += local * aVal
				} else {
					gradsOut[bIdx] += local * aVal
				}
			} else {
				gradsOut[bIdx] += local * aVal
			}
		}
	}
	return gradsOut, nil
}
