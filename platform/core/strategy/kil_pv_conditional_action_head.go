package strategy

import "math"

// KILPV02ActionTuple represents a legal instruction tuple consisting of an opcode
// and two registers.
// This is a minimal plural representation sufficient for
// the KIL-PV conditional head tests.
//
// In the real implementation this type would likely be more elaborate.
// opcodes: ADD, SUB, MOV (example set). registers: R0, R1, R2.

type KILPV02ActionTuple struct {
	Opcode string
	Src    string
	Dst    string
}

// kilpv02LegalTuples contains a static enumeration of all legal op‑code + reg
// combinations. The combinations are deliberately simple: a source and
// destination register may not be identical.  A tuple where src==dst
// is considered illegal.
var kilpv02LegalTuples = []KILPV02ActionTuple{
	{Opcode: "ADD", Src: "R0", Dst: "R1"},
	{Opcode: "ADD", Src: "R0", Dst: "R2"},
	{Opcode: "ADD", Src: "R1", Dst: "R0"},
	{Opcode: "ADD", Src: "R1", Dst: "R2"},
	{Opcode: "ADD", Src: "R2", Dst: "R0"},
	{Opcode: "ADD", Src: "R2", Dst: "R1"},

	{Opcode: "SUB", Src: "R0", Dst: "R1"},
	{Opcode: "SUB", Src: "R0", Dst: "R2"},
	{Opcode: "SUB", Src: "R1", Dst: "R0"},
	{Opcode: "SUB", Src: "R1", Dst: "R2"},
	{Opcode: "SUB", Src: "R2", Dst: "R0"},
	{Opcode: "SUB", Src: "R2", Dst: "R1"},

	{Opcode: "MOV", Src: "R0", Dst: "R1"},
	{Opcode: "MOV", Src: "R0", Dst: "R2"},
	{Opcode: "MOV", Src: "R1", Dst: "R0"},
	{Opcode: "MOV", Src: "R1", Dst: "R2"},
	{Opcode: "MOV", Src: "R2", Dst: "R0"},
	{Opcode: "MOV", Src: "R2", Dst: "R1"},
}

// KILPV02ComputeProbabilities maps an array of action‑head logits to a probability
// distribution over the legal instruction tuples.  The order of logits must
// match the order of kilpv02LegalTuples as defined above.  The optional mask can
// zero‑out any subset of tuples; a mask value of false causes the tuple to
// be omitted from the result.  Mask must be the same length as logits.
//
// The function performs a log‑sum‑exp (LSE) stable normalisation.  Logits
// that are NaN, ±Inf, or whose corresponding mask is false are excluded.
// If no valid logits remain, the function returns an empty map.
func KILPV02ComputeProbabilities(logits []float64, mask []bool) map[KILPV02ActionTuple]float64 {
	if len(logits) != len(mask) || len(logits) != len(kilpv02LegalTuples) {
		return map[KILPV02ActionTuple]float64{}
	}
	type pair struct {
		idx int
		val float64
	}
	var valid []pair
	maxLog := math.Inf(-1)
	for i, l := range logits {
		if !mask[i] || math.IsNaN(l) || math.IsInf(l, 0) {
			continue
		}
		if l > maxLog {
			maxLog = l
		}
		valid = append(valid, pair{i, l})
	}
	if len(valid) == 0 {
		return map[KILPV02ActionTuple]float64{}
	}
	// Stable exp
	var sum float64
	probs := make(map[KILPV02ActionTuple]float64, len(valid))
	for _, p := range valid {
		expv := math.Exp(p.val - maxLog)
		probs[kilpv02LegalTuples[p.idx]] = expv
		sum += expv
	}
	if sum == 0 {
		return map[KILPV02ActionTuple]float64{}
	}
	// Normalise
	for k, v := range probs {
		probs[k] = v / sum
	}
	return probs
}

// KILPV02LegalTuples returns a copy of the static legal tuples.
func KILPV02LegalTuples() []KILPV02ActionTuple {
	return append([]KILPV02ActionTuple(nil), kilpv02LegalTuples...)
}
